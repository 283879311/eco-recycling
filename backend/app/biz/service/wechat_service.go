package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	mysqlClient "github.com/go-sql-driver/mysql"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"github.com/go-admin-team/go-admin-core/v2/logger"

	adminModels "go-admin/app/admin/models"
	adminService "go-admin/app/admin/service"
	"go-admin/common/middleware"
	"go-admin/config"
)

// 微信登录相关业务码。小程序端按前缀取中文文案（utils/errors.js）。
const (
	CodeWxNotConfigured = "WX_NOT_CONFIGURED"
	CodeWxAuthFailed    = "WX_AUTH_FAILED"
	CodeWxRegisterRule  = "WX_REGISTER_RULE"
	CodeWxDisabled      = "WX_ACCOUNT_DISABLED"
	CodeWxDeleted       = "WX_ACCOUNT_DELETED"
	// CodeWxManaged 该微信已绑定管理账号（站长/站点管理员/系统管理员）。
	//
	// 管理账号必须用账号密码登录小程序：微信一键登录在「查不到 openid」时会
	// 当场建一个待审核的回收员号，管理员误点一次就会多出一个影子账号，
	// 还会白占一个员工编号（编号永不回收）。所以这里直接拒绝，并提示改用密码登录。
	CodeWxManaged = "WX_ACCOUNT_MANAGED"
)

// 审核状态常量与 staff_service.go 共用（同包），这里不重复定义。

const (
	// wxRegisterTTL 一次性注册凭证有效期。够用户填个昵称，又不会让
	// 「登录了但没注册」的会话长期挂在 Redis 里。
	wxRegisterTTL = 10 * time.Minute
	// wxRegisterKey 注册凭证在 Redis 中的 key 片段，完整 key 还要带环境前缀。
	wxRegisterKey = "wxreg:"
)

// WeChatService 小程序微信登录与自助注册。
//
// 两个设计约束值得说明：
//  1. AppSecret 只在服务端使用。小程序端只提交 wx.login 拿到的 code，
//     openid 由本服务换取后落库，前端始终拿不到可用于伪造身份的凭据。
//  2. wx.login 的 code 是一次性的：未注册时不能要求前端「再登录一次」去注册，
//     否则第二次 code2session 会拿到 40163（code been used）。所以这里把 openid
//     暂存进 Redis，下发一个短期的 registerToken，注册时凭它取回 openid。
type WeChatService struct {
	db *gorm.DB
}

func NewWeChatService(db *gorm.DB) *WeChatService { return &WeChatService{db: db} }

// WxSession 是 code2session 的成功结果，SessionKey 目前不落库也不需要。
type WxSession struct {
	OpenId  string
	UnionId string
}

// WxLoginResult 登录/注册结果。NeedProfile 是旧版两步注册流程的遗留字段：
// 现在首次登录直接建号，它恒为 false，保留只是为了不破坏已发布的旧客户端。
//
// RoleKey / RoleName / StationNames 是小程序分流依据：回收员进工作台，
// 站长与管理员进管理台。StationNames 只有站长（station_chief）有值，
// 因为他的数据范围是自己直绑的几个站点。
type WxLoginResult struct {
	NeedProfile   bool
	RegisterToken string
	UserId        int
	Username      string
	NickName      string
	WxNickName    string
	Phone         string
	StaffNo       string
	AuditStatus   int
	AuditRemark   string
	RoleKey       string
	RoleName      string
	StationNames  []string
}

type wxSessionResp struct {
	OpenId  string `json:"openid"`
	UnionId string `json:"unionid"`
	ErrCode int    `json:"errcode"`
	ErrMsg  string `json:"errmsg"`
}

// Login 微信登录。已注册直接返回账号信息（由 api 层签发 JWT），
// 未注册返回一次性注册凭证。
func (s *WeChatService) Login(code string) (*WxLoginResult, error) {
	code = strings.TrimSpace(code)
	if code == "" {
		return nil, bizErr(CodeWxAuthFailed, "缺少微信登录凭证 code")
	}

	sess, err := s.code2Session(code)
	if err != nil {
		return nil, err
	}

	var user adminModels.SysUser
	err = s.db.Where("wx_openid = ? AND deleted_at = 0", sess.OpenId).First(&user).Error
	if err == nil {
		if user.Status != "2" {
			return nil, bizErr(CodeWxDisabled, "账号已停用，请联系管理员")
		}
		// 管理账号不允许走微信登录：小程序只有回收员这套工作台与服务端写接口绑定，
		// 管理员登录后也没有可做的事；更重要的是不能让他误触发「建号」分支。
		// 这里只判角色，不改任何数据。
		ri, rerr := s.roleOf(user.UserId)
		if rerr != nil {
			return nil, rerr
		}
		if ri.RoleKey != RecyclerRoleKey {
			return nil, bizErr(CodeWxManaged, "该微信绑定的是管理账号，请使用账号或手机号登录")
		}
		// unionid 只在满足条件（如绑定开放平台）时返回，能补就补，失败不影响登录。
		if sess.UnionId != "" && user.WxUnionid == "" {
			_ = s.db.Model(&adminModels.SysUser{}).Where("user_id = ?", user.UserId).
				Update("wx_unionid", sess.UnionId).Error
		}
		return &WxLoginResult{
			UserId:      user.UserId,
			Username:    user.Username,
			NickName:    user.NickName,
			WxNickName:  user.WxNickName,
			Phone:       user.Phone,
			StaffNo:     user.StaffNo,
			AuditStatus: user.AuditStatus,
			AuditRemark: user.AuditRemark,
			RoleKey:     ri.RoleKey,
			RoleName:    ri.RoleName,
		}, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	// 这个微信还没有活跃账号：直接建号，注册即进入「待审核」。
	//
	// 曾经注册过、后来被管理员删除的微信，这里同样走建新号，不拦。原来的做法
	// 是发现软删记录就报「请联系管理员恢复」，但后台没有恢复入口，等于把这个
	// 微信永久拉黑 —— 而一个从没注册过的微信反而能自由注册，逻辑上说不过去。
	// 现在唯一索引是 (wx_openid, deleted_at)，软删行不再占用 openid；新号仍是
	// 「待审核」，管理员重新审核才放行，所以删除动作依然有效。老账号的历史回收
	// 记录继续挂在老 user_id 上，不会被新号顶替。
	//
	// 不再走「先下发 registerToken、再让用户填昵称和手机号」那两步：微信一键
	// 登录的全部意义就是不用填东西，多一个表单等于把门槛放回原点。姓名留空，
	// 靠系统分配的员工编号（YG007）指认——小程序审核页会把编号显示给本人，
	// 管理员在后台按编号审核。
	created, err := s.createPendingAccount(sess)
	if err != nil {
		return nil, err
	}
	// 新建账号固定是回收员，这里回查一次只是为了拿到角色中文名给前端展示；
	// 查不到也不影响登录，RoleKey 按回收员兜底。
	ri, _ := s.roleOf(created.UserId)
	if ri.RoleKey == "" {
		ri.RoleKey = RecyclerRoleKey
	}
	return &WxLoginResult{
		UserId:      created.UserId,
		Username:    created.Username,
		NickName:    created.NickName,
		WxNickName:  created.WxNickName,
		Phone:       created.Phone,
		StaffNo:     created.StaffNo,
		AuditStatus: AuditPending,
		RoleKey:     ri.RoleKey,
		RoleName:    ri.RoleName,
	}, nil
}

// createPendingAccount 为首次登录的微信建一个待审核的回收员账号。
//
// 三件事必须在同一个事务里：建号、分配员工编号、把 audit_status 显式写成 0。
// 最后一步不能省——模型上该字段带 default:1，GORM 会把「有 SQL 默认值」的
// 零值字段整个从 INSERT 列表里剔除（callbacks/create.go 对 HasDefaultValue 的
// 判断，Select 也强制不进去），不补这一刀新账号落库就是「已通过」。
func (s *WeChatService) createPendingAccount(sess *WxSession) (*adminModels.SysUser, error) {
	user := adminModels.SysUser{
		Username: "wx_" + sess.OpenId,
		// 微信用户没有密码。这里落一个随机串满足非空约束：它不可猜，
		// 也就无法用账号密码方式登录（除非管理员在后台给他设一个）。
		Password:  randomPassword(),
		NickName:  "",
		Phone:     "",
		WxOpenid:  sess.OpenId,
		WxUnionid: sess.UnionId,
		// 微信自助注册只可能是公司员工，不可能注册出系统用户。
		UserType:    adminModels.UserTypeCompany,
		Status:      "2",
		AuditStatus: AuditPending,
	}
	if err := s.db.Transaction(func(tx *gorm.DB) error {
		// 先锁角色行再建号：事务的第一条锁定读必须是这把锁。它之前的
		// SELECT role_id 只是把 role_key 解析成主键，不参与任何有效性判断；
		// 真正的判断都在加锁之后，用的也是锁拿到的行，不是那次查询的结果。
		roleId, rerr := s.lockRecyclerRole(tx)
		if rerr != nil {
			return rerr
		}
		user.RoleId = roleId
		if err := createWithStaffNo(tx, &user); err != nil {
			return err
		}
		return tx.Model(&adminModels.SysUser{}).
			Where("user_id = ?", user.UserId).
			Update("audit_status", AuditPending).Error
	}); err != nil {
		// 并发点击或重放：同一 openid 被抢先建号会撞唯一索引。回查一次，
		// 查到就按已注册返回，别让用户对着「注册失败」发呆。
		var again adminModels.SysUser
		if e2 := s.db.Where("wx_openid = ? AND deleted_at = 0", sess.OpenId).First(&again).Error; e2 == nil {
			return &again, nil
		}
		return nil, err
	}
	user.AuditStatus = AuditPending
	return &user, nil
}

// Register 微信自助注册（旧版两步流程，保留兼容）。
//
// 当前小程序端已经不走这里了：wx-login 发现未注册会直接建号，用户不需要
// 填任何资料。这个接口留着是因为已发布过的旧版小程序可能还在调用它，
// 删掉会让那批客户端报「接口不存在」。新逻辑改动时两边要保持一致。
func (s *WeChatService) Register(registerToken, nickName, phone string) (*WxLoginResult, error) {
	nickName = strings.TrimSpace(nickName)
	if nickName == "" {
		return nil, bizErr(CodeWxRegisterRule, "请填写微信昵称")
	}
	if utf8.RuneCountInString(nickName) > 32 {
		return nil, bizErr(CodeWxRegisterRule, "昵称不能超过 32 个字")
	}

	// 手机号选填。填了就必须是合法且未被占用的号：它是三种登录标识之一，
	// 允许重复会让「手机号登录」查出两个账号，登录结果取决于查询顺序。
	phone, err := normalizeWxPhone(phone)
	if err != nil {
		return nil, err
	}
	if phone != "" {
		var occupied int64
		if err := s.db.Model(&adminModels.SysUser{}).
			Where("phone = ? AND deleted_at = 0", phone).Count(&occupied).Error; err != nil {
			return nil, err
		}
		if occupied > 0 {
			return nil, bizErr(CodeWxRegisterRule, "该手机号已被其他账号使用，请更换或留空")
		}
	}

	openid, err := s.takeRegisterToken(registerToken)
	if err != nil {
		return nil, err
	}

	// 幂等：同一 openid 可能被并发的两次点击抢先注册，第二次直接当成功返回，
	// 而不是让用户看到「账号已存在」却不知道该怎么继续。
	var existing adminModels.SysUser
	if err := s.db.Where("wx_openid = ? AND deleted_at = 0", openid).First(&existing).Error; err == nil {
		return &WxLoginResult{
			UserId:      existing.UserId,
			Username:    existing.Username,
			NickName:    existing.NickName,
			StaffNo:     existing.StaffNo,
			AuditStatus: existing.AuditStatus,
			AuditRemark: existing.AuditRemark,
		}, nil
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	user := adminModels.SysUser{
		Username: "wx_" + openid,
		// 微信用户没有密码。这里落一个随机串，满足非空约束；它不可能被猜到，
		// 也就无法用账号密码方式登录（除非管理员在后台给他设一个密码）。
		Password: randomPassword(),
		NickName: nickName,
		Phone:    phone,
		// 微信自助注册只可能是公司员工，不可能注册出系统用户。
		UserType:    adminModels.UserTypeCompany,
		Status:      "2",
		AuditStatus: AuditPending,
		WxOpenid:    openid,
	}
	// 不能只靠 Create 落 audit_status=0：模型上该字段带 default:1，
	// GORM 会把「有 SQL 默认值的字段」整个从 INSERT 列表里剔除
	// （callbacks/create.go 里对 HasDefaultValue 的判断，Select 也强制不进去），
	// 结果新账号拿到默认值 1，注册即通过审核。这里插完再显式改回待审核，
	// 两笔写在同一事务里，不存在「已通过」的中间态被读到。
	if err := s.db.Transaction(func(tx *gorm.DB) error {
		// 先锁角色行再建号：事务的第一条锁定读必须是这把锁。它之前的
		// SELECT role_id 只是把 role_key 解析成主键，不参与任何有效性判断；
		// 真正的判断都在加锁之后，用的也是锁拿到的行，不是那次查询的结果。
		roleId, rerr := s.lockRecyclerRole(tx)
		if rerr != nil {
			return rerr
		}
		user.RoleId = roleId
		if err := createWithStaffNo(tx, &user); err != nil {
			return err
		}
		return tx.Model(&adminModels.SysUser{}).
			Where("user_id = ?", user.UserId).
			Update("audit_status", AuditPending).Error
	}); err != nil {
		// 并发下撞唯一索引：回查一次，能查到就按成功处理。
		var again adminModels.SysUser
		if e2 := s.db.Where("wx_openid = ? AND deleted_at = 0", openid).First(&again).Error; e2 == nil {
			return &WxLoginResult{UserId: again.UserId, Username: again.Username,
				NickName: again.NickName, StaffNo: again.StaffNo, AuditStatus: again.AuditStatus}, nil
		}
		return nil, err
	}

	return &WxLoginResult{
		UserId:      user.UserId,
		Username:    user.Username,
		NickName:    user.NickName,
		StaffNo:     user.StaffNo,
		AuditStatus: AuditPending,
	}, nil
}

// Me 查询自身资料与审核状态。待审核账号唯一能调的业务接口。
//
// 响应里带 staff_no：待审核的账号没有姓名，小程序审核页只有把编号显示给
// 本人，他才能告诉管理员「我是 YG007」，否则后台面对一堆无名的待审核申请
// 无法确认该通过哪一个。
func (s *WeChatService) Me(userId int64) (*WxLoginResult, error) {
	var user adminModels.SysUser
	err := s.db.Select("user_id, username, nick_name, wx_nick_name, phone, staff_no, status, audit_status, audit_remark").
		Where("user_id = ? AND deleted_at = 0", userId).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, bizErr(CodeWxDeleted, "账号不存在或已被删除")
		}
		return nil, err
	}

	// 角色是分流依据，必须每次登录后取最新的：后台把回收员提成站长之后，
	// 用户重新打开小程序（触发 /me）就该进管理台，不必等 token 过期。
	ri, err := s.roleOf(user.UserId)
	if err != nil {
		return nil, err
	}

	res := &WxLoginResult{
		UserId:      user.UserId,
		Username:    user.Username,
		NickName:    user.NickName,
		WxNickName:  user.WxNickName,
		Phone:       user.Phone,
		StaffNo:     user.StaffNo,
		AuditStatus: user.AuditStatus,
		AuditRemark: user.AuditRemark,
		RoleKey:     ri.RoleKey,
		RoleName:    ri.RoleName,
	}
	// 只有站长的数据范围与具体站点绑定；站点管理员与系统管理员是全部站点，
	// 不必把几十个站点名塞进 /me。
	if ri.RoleKey == "station_chief" {
		res.StationNames = s.stationNames(user.UserId)
	}
	return res, nil
}

// roleInfo 角色标识与中文名。
type roleInfo struct {
	RoleKey  string `gorm:"column:role_key"`
	RoleName string `gorm:"column:role_name"`
}

// roleOf 查账号当前角色。查不到（角色被删、账号被删）返回空结构，不报错。
func (s *WeChatService) roleOf(userId int) (roleInfo, error) {
	var ri roleInfo
	err := s.db.Table("sys_user u").
		Select("r.role_key, r.role_name").
		Joins("JOIN sys_role r ON r.role_id = u.role_id AND r.deleted_at = 0").
		Where("u.user_id = ? AND u.deleted_at = 0", userId).
		Scan(&ri).Error
	return ri, err
}

// stationNames 站长直绑站点名（biz_staff_station）。只用于展示范围说明，
// 查失败返回空切片，不影响登录与看板。
func (s *WeChatService) stationNames(userId int) []string {
	rows := make([]struct {
		Name string `gorm:"column:name"`
	}, 0)
	if err := s.db.Table("biz_staff_station ss").
		Select("bc.name").
		Joins("JOIN biz_community bc ON bc.id = ss.station_id AND bc.deleted_at = 0").
		Where("ss.user_id = ? AND ss.deleted_at = 0 AND ss.status = 1", userId).
		Order("bc.name ASC").
		Limit(50).
		Scan(&rows).Error; err != nil {
		return []string{}
	}
	names := make([]string, 0, len(rows))
	for _, r := range rows {
		names = append(names, r.Name)
	}
	return names
}

// UpdateProfileInput 回收人员自助补资料。三个字段都用指针区分两种意图：
// nil = 本次不提交这一项；非 nil（含 ""）= 按提交值处理。
type UpdateProfileInput struct {
	RealName   *string
	Phone      *string
	WxNickName *string
}

// UpdateProfile 回收人员自助补资料：姓名、手机号、用户昵称。
//
// 三者定位不同，规则也不同：
//   - 姓名（nick_name）是审核与选取员工的正式字段，只允许「从空到有」补一次；
//     一旦有值就归后台维护，回收人员再提交不同的值一律拒绝——否则管理员按姓名
//     认人会串号。
//   - 手机号是登录标识之一，允许自助修改，但必须格式合法且唯一。
//   - 用户昵称（wx_nick_name）纯展示，可为空、可随时改。
//
// 免审核校验（路由只验 JWT）：待审核的回收人员也得先把自己填清楚，
// 管理员在审核列表里才认得出人。
func (s *WeChatService) UpdateProfile(userId int64, in UpdateProfileInput) (*WxLoginResult, error) {
	updates := map[string]interface{}{}

	if in.RealName != nil {
		name, err := normalizeRealName(*in.RealName)
		if err != nil {
			return nil, err
		}
		if name == "" {
			return nil, bizErr(CodeWxRegisterRule, "请填写姓名")
		}
		var cur adminModels.SysUser
		if err := s.db.Select("user_id, nick_name").
			Where("user_id = ? AND deleted_at = 0", userId).First(&cur).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, bizErr(CodeWxDeleted, "账号不存在或已被删除")
			}
			return nil, err
		}
		if existing := strings.TrimSpace(cur.NickName); existing != "" && existing != name {
			return nil, bizErr(CodeWxRegisterRule, "姓名已登记，如需修改请联系管理员")
		}
		updates["nick_name"] = name
	}

	if in.Phone != nil {
		phone, err := normalizePhone(*in.Phone)
		if err != nil {
			return nil, err
		}
		if phone == "" {
			return nil, bizErr(CodeWxRegisterRule, "请填写手机号")
		}
		owner, err := phoneOwner(s.db, phone, int(userId))
		if err != nil {
			return nil, err
		}
		if owner != nil {
			return nil, bizErr(CodeWxRegisterRule, phoneInUseMessage(owner))
		}
		updates["phone"] = phone
	}

	if in.WxNickName != nil {
		name, err := normalizeWxNickName(*in.WxNickName)
		if err != nil {
			return nil, err
		}
		updates["wx_nick_name"] = name
	}

	// 三项都没提交：当成「读一次资料」，不产生写操作，也不报错。
	if len(updates) == 0 {
		return s.Me(userId)
	}

	if err := s.db.Model(&adminModels.SysUser{}).
		Where("user_id = ? AND deleted_at = 0", userId).
		Updates(updates).Error; err != nil {
		// 并发下两个账号可能同时抢同一个手机号：预检查挡不住那一瞬，
		// 唯一索引会以 1062 拒绝。翻译成人话，别把 SQL 错误透给回收人员。
		var mysqlErr *mysqlClient.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			return nil, bizErr(CodeWxRegisterRule, "该手机号已被其他账号使用，请更换")
		}
		return nil, err
	}

	// 不用 RowsAffected 判断账号是否存在：MySQL 的 UPDATE 返回的是「实际改变的
	// 行数」，回收人员把同样的值再存一次就是 0，会被误判成「账号不存在或已被删除」。
	// 存在性交给 Me 判断，查不到它会返回 WX_ACCOUNT_DELETED。
	return s.Me(userId)
}

// normalizeRealName 清洗回收人员填的姓名。
//
// 与昵称同一套规则：按字符数限长（一个汉字算一个，避免 32 个汉字因 UTF-8
// 三字节被判超长），拒绝换行与控制字符——它们会撑坏后台表格的行高。
func normalizeRealName(raw string) (string, error) {
	name := strings.TrimSpace(raw)
	if name == "" {
		return "", nil
	}
	if utf8.RuneCountInString(name) > 32 {
		return "", bizErr(CodeWxRegisterRule, "姓名最长 32 个字符")
	}
	for _, r := range name {
		if unicode.IsControl(r) {
			return "", bizErr(CodeWxRegisterRule, "姓名不能包含换行或控制字符")
		}
	}
	return name, nil
}

// normalizeWxNickName 清洗回收人员填的昵称。
//
// 按「字符数」而不是字节数限长：微信昵称常带 emoji，一个表情占 4 字节，
// 按字节算 8 个表情就被判超长，回收人员会莫名其妙存不进去。
// 换行与控制字符一律拒绝——它们会撑坏后台表格的行高。
func normalizeWxNickName(raw string) (string, error) {
	name := strings.TrimSpace(raw)
	if name == "" {
		return "", nil
	}
	if utf8.RuneCountInString(name) > 32 {
		return "", bizErr(CodeWxRegisterRule, "昵称最长 32 个字符")
	}
	for _, r := range name {
		if unicode.IsControl(r) {
			return "", bizErr(CodeWxRegisterRule, "昵称不能包含换行或控制字符")
		}
	}
	return name, nil
}

// code2Session 调用微信接口换取 openid。错误信息按大类翻译成人能看懂的提示，
// 原始 errcode/errmsg 只进日志——把 "invalid code, rid: xxx" 抛给回收人员没有意义。
func (s *WeChatService) code2Session(code string) (*WxSession, error) {
	cfg := config.ExtConfig.WeChat
	if !cfg.Configured() {
		return nil, bizErr(CodeWxNotConfigured,
			"服务端未配置小程序 AppID/AppSecret，微信登录暂不可用")
	}

	q := url.Values{}
	q.Set("appid", cfg.AppID)
	q.Set("secret", cfg.Secret)
	q.Set("js_code", code)
	q.Set("grant_type", "authorization_code")
	endpoint := "https://api.weixin.qq.com/sns/jscode2session?" + q.Encode()

	client := &http.Client{Timeout: 8 * time.Second}
	resp, err := client.Get(endpoint)
	if err != nil {
		return nil, bizErr(CodeWxAuthFailed, "无法连接微信服务器，请检查网络后重试")
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, bizErr(CodeWxAuthFailed, "微信返回数据读取失败，请重试")
	}

	var r wxSessionResp
	if err := json.Unmarshal(body, &r); err != nil {
		return nil, bizErr(CodeWxAuthFailed, "微信返回数据格式异常，请重试")
	}

	if r.ErrCode != 0 || r.OpenId == "" {
		// 微信侧的错误码必须留痕：40029 = code 无效（多为小程序 appid 与后端
		// 配置不一致、或开发者工具跑在游客模式），40163 = code 被重复使用，
		// 40013/40125 = AppID 与 AppSecret 不配对。没有这条日志，线上只能靠猜。
		// 只记 errcode/errmsg 与 appid，js_code 与 secret 绝不进日志。
		logger.Logf(logger.WarnLevel, "wx code2session failed: appid=%s errcode=%d errmsg=%q",
			cfg.AppID, r.ErrCode, r.ErrMsg)
		switch r.ErrCode {
		case 40029, 40163:
			return nil, bizErr(CodeWxAuthFailed, "微信登录凭证已失效，请重新点击登录")
		case 45011:
			return nil, bizErr(CodeWxAuthFailed, "操作过于频繁，请稍后再试")
		case 40013, 40125:
			// AppID/AppSecret 配对错误：这是配置问题，必须让运维一眼看到。
			return nil, bizErr(CodeWxNotConfigured,
				fmt.Sprintf("小程序凭据配置有误（errcode=%d），请联系管理员检查 AppID/AppSecret", r.ErrCode))
		}
		return nil, bizErr(CodeWxAuthFailed,
			fmt.Sprintf("微信登录失败（errcode=%d %s）", r.ErrCode, r.ErrMsg))
	}
	return &WxSession{OpenId: r.OpenId, UnionId: r.UnionId}, nil
}

// lockRecyclerRole 在事务内锁住回收员角色并返回其 id。
//
// 角色缺失直接报错而不是退化成 0，否则注册会静默创建出一个不属于任何角色、
// 登录后什么都做不了的账号。
//
// 与后台建员工共用同一把锁（adminService.LockRoleById，按主键加锁）：微信自动
// 建号也是一条往 sys_user.role_id 写值的路径，不锁就会在「回收员角色刚被删」
// 的瞬间建出指向空角色的账号。
func (s *WeChatService) lockRecyclerRole(tx *gorm.DB) (int, error) {
	const missing = "系统未配置「回收员」角色（role_key=recycler），暂时无法注册"
	var probe adminModels.SysRole
	if err := tx.Select("role_id").Where("role_key = ?", "recycler").Limit(1).Find(&probe).Error; err != nil {
		return 0, err
	}
	if probe.RoleId == 0 {
		return 0, bizErr(CodeWxRegisterRule, missing)
	}
	role, err := adminService.LockRoleById(tx, probe.RoleId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, bizErr(CodeWxRegisterRule, missing)
		}
		return 0, err
	}
	// 锁到手后再判一次，和后台建号的 lockAssignableRole 保持同一套规则：
	// 从「按 key 查到 id」到「按主键锁上」之间，这个角色可能被停用、被取消
	// 员工角色标记，也可能这个 id 已经不是当初那个角色。只看 probe 的话，
	// 微信会建出一个挂在停用角色下的账号——能登录，但鉴权全空。
	if role.RoleKey != "recycler" || role.IsStaff != 1 || role.Status != RoleStatusEnabled {
		return 0, bizErr(CodeWxRegisterRule, missing)
	}
	return role.RoleId, nil
}

func (s *WeChatService) redisKey(token string) string {
	return middleware.StaffKeyPrefix() + wxRegisterKey + token
}

func (s *WeChatService) newRegisterToken(openid string) (string, error) {
	token := uuid.NewString()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := middleware.GetStaffRedis().
		Set(ctx, s.redisKey(token), openid, wxRegisterTTL).Err(); err != nil {
		return "", bizErr(CodeWxAuthFailed, "注册服务暂不可用（缓存不可写），请稍后重试")
	}
	return token, nil
}

// takeRegisterToken 取出并消费注册凭证。取一次就删，避免同一个凭证被重复注册。
func (s *WeChatService) takeRegisterToken(token string) (string, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return "", bizErr(CodeWxRegisterRule, "注册凭证缺失，请重新点击微信登录")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	rdb := middleware.GetStaffRedis()
	key := s.redisKey(token)
	openid, err := rdb.Get(ctx, key).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return "", bizErr(CodeWxRegisterRule, "注册凭证已过期，请重新点击微信登录")
		}
		return "", bizErr(CodeWxAuthFailed, "注册服务暂不可用，请稍后重试")
	}
	if openid == "" {
		return "", bizErr(CodeWxRegisterRule, "注册凭证无效，请重新点击微信登录")
	}
	rdb.Del(ctx, key)
	return openid, nil
}

// randomPassword 生成随机密码占位。微信账号不提供密码登录，
// 但 sys_user.password 非空约束与 bcrypt 钩子都要求有个值。
func randomPassword() string {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		// crypto/rand 失败属于系统级异常，退回时间戳也能保证不可猜，
		// 只是熵低一些——这个值本来就没人会用它登录。
		return fmt.Sprintf("wx-%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b)
}

// normalizeWxPhone 规范化注册时填的手机号。空值合法（微信标识已足够登录），
// 非空则必须是 11 位大陆手机号——它同时是登录标识，不能混进座机或带空格的写法。
func normalizeWxPhone(p string) (string, error) {
	p = strings.TrimSpace(p)
	if p == "" {
		return "", nil
	}
	if len(p) != 11 || p[0] != '1' || p[1] < '3' || p[1] > '9' {
		return "", bizErr(CodeWxRegisterRule, "手机号格式不正确，应为 11 位大陆手机号")
	}
	for i := 0; i < len(p); i++ {
		if p[i] < '0' || p[i] > '9' {
			return "", bizErr(CodeWxRegisterRule, "手机号只能包含数字")
		}
	}
	return p, nil
}
