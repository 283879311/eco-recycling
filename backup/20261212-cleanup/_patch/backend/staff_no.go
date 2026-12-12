package service

import (
	"fmt"
	"strings"

	"gorm.io/gorm"

	adminModels "go-admin/app/admin/models"
)

// 员工编号：YG + 三位序号（YG001）。超过 999 自然扩位，不做定长截断。
//
// 编号是员工的业务标识，与 user_id 并存：user_id 是主键，删号会跳号，
// 对外（后台列表、小程序提示、口头沟通）需要一个稳定且好念的号码。
const staffNoPrefix = "YG"

// staffNoRetry 撞唯一索引后的重试次数。
//
// 取号是「读最大值 + 1」，两条并发请求会拿到同一个号，第二条必然撞索引。
// 正常业务里并发创建员工几乎不存在，重试三次足够兜住极端情况。
const staffNoRetry = 3

func formatStaffNo(seq int) string {
	return fmt.Sprintf("%s%03d", staffNoPrefix, seq)
}

// nextStaffNo 取下一个可用编号。
//
// 用 MAX 而不是 COUNT：删过人之后 COUNT 会回退，发出去的号就会重复；
// MAX 只向前走，符合「编号不复用」的约定。
func nextStaffNo(tx *gorm.DB) (string, error) {
	var maxSeq int
	if err := tx.Raw(
		"SELECT COALESCE(MAX(CAST(SUBSTRING(staff_no, 3) AS UNSIGNED)), 0) FROM sys_user WHERE staff_no LIKE ?",
		staffNoPrefix+"%",
	).Scan(&maxSeq).Error; err != nil {
		return "", fmt.Errorf("query next staff no: %w", err)
	}
	return formatStaffNo(maxSeq + 1), nil
}

// createWithStaffNo 在事务内创建账号并分配员工编号，撞索引时换号重试。
//
// 调用方必须传事务句柄：编号与账号必须同生共死，否则会出现「号占了、
// 人没建成」的黑洞。Create 失败后 GORM 可能已经把自增主键回填到结构体，
// 重试前要清零，否则第二次失败的原因是主键冲突而不是编号冲突。
func createWithStaffNo(tx *gorm.DB, user *adminModels.SysUser) error {
	var lastErr error
	for i := 0; i < staffNoRetry; i++ {
		no, err := nextStaffNo(tx)
		if err != nil {
			return err
		}
		user.StaffNo = no
		user.UserId = 0
		if err := tx.Create(user).Error; err == nil {
			return nil
		} else {
			lastErr = err
			if !isDuplicateKey(err) {
				return err
			}
		}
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
	if err := tx.Exec("UPDATE sys_user SET staff_no = ? WHERE user_id = ?", no, userId).Error; err != nil {
		return fmt.Errorf("assign staff_no to %d: %w", userId, err)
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
