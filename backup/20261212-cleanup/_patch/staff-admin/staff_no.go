package service

import (
	"fmt"
	"regexp"
	"strings"

	"gorm.io/gorm"

	adminModels "go-admin/app/admin/models"
	bizModels "go-admin/app/biz/models"
)

// 员工编号：YG + 三位序号（YG001）。超过 999 自然扩位，不做定长截断。
//
// 编号是员工的业务标识，现在同时是登录账号（两者已合并）：新建员工不用再
// 另起一个用户名，直接用编号登录，少一个要记的东西。
const staffNoPrefix = "YG"

// staffNoRetry 撞唯一索引后的重试次数。
//
// 取号是「读最大值 + 1」，两条并发请求会拿到同一个号，第二条必然撞索引。
// 正常业务里并发创建员工几乎不存在，重试三次足够兜住极端情况。
const staffNoRetry = 3

// staffNoPattern 编号格式：YG + 至少三位数字。允许扩位（YG1000），
// 但不允许小写、空格或其它前缀——它是登录账号，格式必须能一眼认出来。
var staffNoPattern = regexp.MustCompile(`^YG\d{3,}$`)

const staffNoLedgerAssign = "assign"
const staffNoLedgerChange = "change"

func formatStaffNo(seq int) string {
	return fmt.Sprintf("%s%03d", staffNoPrefix, seq)
}

// normalizeStaffNo 统一编号写法：去空格、转大写。登录时也走同一个归一化，
// 避免大小写差异导致「后台看得到、员工登不上」。
func normalizeStaffNo(no string) string {
	return strings.ToUpper(strings.TrimSpace(no))
}

// validStaffNo 判断是否符合编号格式。
func validStaffNo(no string) bool {
	return staffNoPattern.MatchString(no)
}

// nextStaffNo 取下一个可用编号：台账与 sys_user 两边取大。
//
// 用 MAX 而不是 COUNT：删过人之后 COUNT 会回退，发出去的号就会重复。
// 台账那边内存的是「发出过就算数」的历史（改号留下的旧号也在里），
// 所以即使员工把编号从 YG005 改成 YG002，新号也不会回退到 YG003。
func nextStaffNo(tx *gorm.DB) (string, error) {
	var maxLedger, maxUser int
	if err := tx.Raw(
		"SELECT COALESCE(MAX(CAST(SUBSTRING(staff_no, 3) AS UNSIGNED)), 0) FROM biz_staff_no_ledger",
	).Scan(&maxLedger).Error; err != nil {
		return "", fmt.Errorf("query staff no ledger: %w", err)
	}
	if err := tx.Raw(
		"SELECT COALESCE(MAX(CAST(SUBSTRING(staff_no, 3) AS UNSIGNED)), 0) FROM sys_user WHERE staff_no LIKE ?",
		staffNoPrefix+"%",
	).Scan(&maxUser).Error; err != nil {
		return "", fmt.Errorf("query next staff no: %w", err)
	}
	if maxUser > maxLedger {
		maxLedger = maxUser
	}
	return formatStaffNo(maxLedger + 1), nil
}

// reserveStaffNo 在台账里占位。撞唯一索引说明这个号已经被别人拿走，
// 调用方应换号重试。
func reserveStaffNo(tx *gorm.DB, no string, userId int, action string) error {
	row := bizModels.BizStaffNoLedger{StaffNo: no, UserId: userId, Action: action}
	if err := tx.Create(&row).Error; err != nil {
		return err
	}
	return nil
}

// createWithStaffNo 在事务内创建账号并分配员工编号，撞索引时换号重试。
//
// 调用方必须传事务句柄：编号占位与账号必须同生共死，否则会出现「号占了、
// 人没建成」的黑洞。Create 失败后 GORM 可能已经把自增主键回填到结构体，
// 重试前要清零，否则第二次失败的原因是主键冲突而不是编号冲突。
//
// 账号合并规则：调用方没给 username 时用编号顶上（后台建员工不再填账号）；
// 给了 username 就照用（兼容微信账号这类 username 是 openid 的账号）。
func createWithStaffNo(tx *gorm.DB, user *adminModels.SysUser) error {
	baseUsername := strings.TrimSpace(user.Username)
	var lastErr error
	for i := 0; i < staffNoRetry; i++ {
		no, err := nextStaffNo(tx)
		if err != nil {
			return err
		}
		if baseUsername == "" {
			user.Username = no
		} else {
			user.Username = baseUsername
		}
		user.StaffNo = no
		user.UserId = 0

		// 先占位再建号：号没占住就不该建号，否则两个事务可能拿到同一个号。
		if err := reserveStaffNo(tx, no, 0, staffNoLedgerAssign); err != nil {
			lastErr = err
			if !isDuplicateKey(err) {
				return err
			}
			continue
		}
		// 空手机号必须落 NULL，不能落空字符串。
		//
		// uk_sys_user_phone 是 (phone, deleted_at) 的唯一索引，MySQL 唯一索引
		// 允许多个 NULL，但把 '' 当成一个确定值 —— 第二个不填手机号的账号就会
		// 撞上「Duplicate entry」，报错信息里连是哪个字段都不说。微信注册的
		// 账号手机号恒为空，这个问题在第二个微信用户出现时才暴露。
		create := tx
		if strings.TrimSpace(user.Phone) == "" {
			create = tx.Omit("phone")
		}
		if err := create.Create(user).Error; err != nil {
			lastErr = err
			if !isDuplicateKey(err) {
				return err
			}
			continue
		}
		// 主键回填后再把台账行指向真正的账号，便于事后审计「这个号发给了谁」。
		if err := tx.Model(&bizModels.BizStaffNoLedger{}).
			Where("staff_no = ?", no).
			Update("user_id", user.UserId).Error; err != nil {
			return fmt.Errorf("bind staff no %s to user %d: %w", no, user.UserId, err)
		}
		return nil
	}
	return lastErr
}

// ensureStaffNo 给没有编号的老账号补一个。审核通过时兜底调用：
// 迁移已经回填过，但迁移之后新增的账号如果绕过 createWithStaffNo
// （比如手工 SQL 建号），这里能补上而不是让列表出现空白编号。
func ensureStaffNo(tx *gorm.DB, userId int) error {
	var current string
	if err := tx.Raw("SELECT COALESCE(staff_no, '') FROM sys_user WHERE user_id = ?", userId).
		Scan(&current).Error; err != nil {
		return fmt.Errorf("query staff_no of %d: %w", userId, err)
	}
	if strings.TrimSpace(current) != "" {
		return nil
	}
	no, err := nextStaffNo(tx)
	if err != nil {
		return err
	}
	if err := reserveStaffNo(tx, no, userId, staffNoLedgerAssign); err != nil {
		return err
	}
	if err := tx.Exec("UPDATE sys_user SET staff_no = ? WHERE user_id = ?", no, userId).Error; err != nil {
		return fmt.Errorf("assign staff_no to %d: %w", userId, err)
	}
	return nil
}

// assertStaffNoAvailable 改号前的占用检查，三处都要查：
//  1. 台账（发出过的号，含已被改走的旧号）；
//  2. sys_user.staff_no（活跃与软删都算，唯一索引不看软删状态）；
//  3. sys_user.username（老账号可能 username 是编号但 staff_no 不同）。
func assertStaffNoAvailable(tx *gorm.DB, no string, excludeUserId int) error {
	var n int64
	if err := tx.Model(&bizModels.BizStaffNoLedger{}).
		Where("staff_no = ?", no).Count(&n).Error; err != nil {
		return err
	}
	if n > 0 {
		return bizErr(StaffRuleCode, "员工编号已发放过，不能再用："+no)
	}
	if err := tx.Model(&adminModels.SysUser{}).Unscoped().
		Where("staff_no = ? AND user_id <> ?", no, excludeUserId).Count(&n).Error; err != nil {
		return err
	}
	if n > 0 {
		return bizErr(StaffRuleCode, "员工编号已被使用："+no)
	}
	if err := tx.Model(&adminModels.SysUser{}).Unscoped().
		Where("username = ? AND user_id <> ?", no, excludeUserId).Count(&n).Error; err != nil {
		return err
	}
	if n > 0 {
		return bizErr(StaffRuleCode, "该编号已被其他账号用作登录账号："+no)
	}
	return nil
}

// isDuplicateKey 判断是不是唯一索引冲突。
//
// 不走 mysql.MySQLError 类型断言：这个判断只用于「重试一次」这种宽松场景，
// 字符串匹配对驱动版本差异不敏感，误判的代价也只是多重试两次。
func isDuplicateKey(err error) bool {
	return err != nil && strings.Contains(err.Error(), "Duplicate entry")
}
