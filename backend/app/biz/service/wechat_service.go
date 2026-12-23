package service

import (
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
	"gorm.io/gorm"

	"github.com/go-admin-team/go-admin-core/v2/logger"

	adminModels "go-admin/app/admin/models"
	adminService "go-admin/app/admin/service"
	"go-admin/config"
)

// 微信登录相关业务码。小程序端按前缀取中文文案（utils/errors.js）。
const (
	CodeWxNotConfigured = "WX_NOT_CONFIGURED"
	CodeWxAuthFailed    = "WX_AUTH_FAILED"
	CodeWxRegisterRule  = "WX_REGISTER_RULE"
	CodeWxDisabled      = "WX_ACCOUNT_DISABLED"
	CodeWxDeleted       = "WX_ACCOUNT_DELETED"
)

// 审核状态常量与 staff_service.go 共用（同包），这里不重复定义。

// WeChatService 小程序微信登录与自助注册。
//
// 两个设计约束值得说明：
//  1. AppSecret 只在服务端使用。小程序端只提交 wx.login 拿到的 code，
//     openid 由本服务换取后落库，前端始终拿不到可用于伪造身份的凭据。
//  2. 首次登录（还没有账号）不建号：只签发带 wxopenid 的待补资料令牌，账号在
//     首次提交姓名+手机号（/app/staff/profile）时才创建，避免后台出现空档案。
type WeChatService struct {
	db *gorm.DB
}

func NewWeChatService(db *gorm.DB) *WeChatService { return &WeChatService{db: db} }

// WxSession 是 code2session 的成功结果，SessionKey 目前不落库也不需要。
type WxSession struct {
	OpenId  string
	UnionId string
}

// WxLoginResult 登录/注册结果。
//
// NeedProfile=true 表示这个微信还没有账号、还在「待补资料」阶段：
// 首次微信登录不建号，等首次提交姓名+手机号（/app/staff/profile）时才创建，
// 避免后台出现姓名、手机号都为空的档案。此时 PendingOpenid/PendingUnionid
// 携带微信身份，供后续签发待补资料令牌与建号使用。
//
// RoleKey / RoleName / StationNames 是小程序分流依据：回收员进工作台，
// 站长与管理员进管理台。StationNames 只有站长（station_chief）有值，
// 因为他的数据范围是自己直绑的几个站点。
type WxLoginResult struct {
	NeedProfile    bool
	PendingOpenid  string
	PendingUnionid string
	UserId         int
	Username       string
	NickName       string
	WxNickName     string
	Phone          string
	StaffNo        string
	AuditStatus    int
	AuditRemark    string
	RoleKey        string
	RoleName       string
	StationNames   []string
	// WxBound 当前账号是否已绑定微信（小程序个人中心展示绑定入口用）。
	WxBound bool
}

type wxSessionResp struct {
	OpenId  string `json:"openid"`
	UnionId string `json:"unionid"`
	ErrCode int    `json:"errcode"`
	ErrMsg  string `json:"errmsg"`
}

// Login 微信登录。已注册直接返回账号信息（由 api 层签发 JWT），
// 未注册返回待补资料身份（NeedProfile + PendingOpenid），由 /profile 建号。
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
		ri, rerr := s.roleOf(user.UserId)
		if rerr != nil {
			return nil, rerr
		}
		// 管理角色与回收员共用小程序账号体系（可在管理台/工作台之间切换视图），
		// 所以绑定微信后的管理账号也可以走微信登录；其他角色不允许登录小程序。
		if !isMiniProgramRole(ri.RoleKey) {
			return nil, bizErr(CodeWxAuthFailed, "当前账号角色不能登录小程序，请联系管理员")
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
			WxBound:     strings.TrimSpace(user.WxOpenid) != "",
		}, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	// 这个微信还没有活跃账号：先不建号，返回「待补资料」。
	//
	// 首次登录时姓名、手机号都还没有，若此时就插 sys_user，后台会多出一条
	// 两项必填都为「未填写」的空档案（申请人在补资料页退出就永远留在那）。
	// 账号推迟到 /app/staff/profile 首次提交姓名+手机号时由 RegisterPending
	// 创建；这里只带回微信身份，由 api 层签发一个待补资料令牌。
	//
	// 曾经注册过、后来被管理员删除的微信，同样走这条待补资料路径：
	// 唯一索引是 (wx_openid, deleted_at)，软删行不再占用 openid，新号仍是
	// 「待审核」，管理员重新审核才放行。老账号的历史回收记录继续挂在老
	// user_id 上，不会被新号顶替。
	return &WxLoginResult{
		NeedProfile:    true,
		PendingOpenid:  sess.OpenId,
		PendingUnionid: sess.UnionId,
	}, nil
}

// PendingMe 待补资料阶段的 /me 兜底。
//
// 还没有账号时返回一份空资料（审核状态固定为待审核），让小程序补资料页
// 能正常渲染、留在本页填写姓名+手机号；账号已经建出来（并发布过资料）时
// 直接走正常 Me 返回真实资料（此时正常链路的 StaffIdentityHandler 已经能
// 按 wxopenid 解析出用户，这里是并发/边界情况下的兜底）。
func (s *WeChatService) PendingMe(openid string) (*WxLoginResult, error) {
	openid = strings.TrimSpace(openid)
	if openid == "" {
		return nil, bizErr(CodeWxRegisterRule, "微信身份已失效，请重新登录")
	}
	var user adminModels.SysUser
	err := s.db.Select("user_id").
		Where("wx_openid = ? AND deleted_at = 0", openid).First(&user).Error
	if err == nil && user.UserId != 0 {
		return s.Me(int64(user.UserId))
	}
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	return &WxLoginResult{
		NeedProfile:   true,
		PendingOpenid: openid,
		AuditStatus:   AuditPending,
		RoleKey:       RecyclerRoleKey,
		RoleName:      "回收员",
	}, nil
}

// RegisterPending 在待补资料阶段首次提交资料时创建待审核的回收员账号。
//
// 姓名、手机号都是必填：后台没有这两项就无法审核/联系/认人，所以缺任意一项
// 直接报错、不建号。姓名在首次提交后归后台维护，手机号校验格式与唯一性，
// 规则与 UpdateProfile 共用同一套归一化/占用判断。
func (s *WeChatService) RegisterPending(openid, unionid string, in UpdateProfileInput) (*WxLoginResult, error) {
	openid = strings.TrimSpace(openid)
	if openid == "" {
		return nil, bizErr(CodeWxRegisterRule, "微信身份已失效，请重新登录")
	}
	if in.RealName == nil {
		return nil, bizErr(CodeWxRegisterRule, "请填写姓名")
	}
	name, err := normalizeRealName(*in.RealName)
	if err != nil {
		return nil, err
	}
	if name == "" {
		return nil, bizErr(CodeWxRegisterRule, "请填写姓名")
	}
	if in.Phone == nil {
		return nil, bizErr(CodeWxRegisterRule, "请填写手机号")
	}
	phone, err := normalizePhone(*in.Phone)
	if err != nil {
		return nil, err
	}
	if phone == "" {
		return nil, bizErr(CodeWxRegisterRule, "请填写手机号")
	}
	owner, err := phoneOwner(s.db, phone, 0)
	if err != nil {
		return nil, err
	}
	if owner != nil {
		return nil, bizErr(CodeWxRegisterRule, phoneInUseMessage(owner))
	}
	wxNickName := ""
	if in.WxNickName != nil {
		wxNickName, err = normalizeWxNickName(*in.WxNickName)
		if err != nil {
			return nil, err
		}
	}

	// 幂等：同一 openid 已有活跃账号（并发/重复提交）时直接返回该账号。
	var existing adminModels.SysUser
	if err := s.db.Where("wx_openid = ? AND deleted_at = 0", openid).First(&existing).Error; err == nil {
		return s.Me(int64(existing.UserId))
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	user := adminModels.SysUser{
		Username: "wx_" + openid,
		// 微信用户没有密码。这里落一个随机串满足非空约束：它不可猜，
		// 也就无法用账号密码方式登录（除非管理员在后台给他设一个）。
		Password:   randomPassword(),
		NickName:   name,
		Phone:      phone,
		WxNickName: wxNickName,
		WxOpenid:   openid,
		WxUnionid:  unionid,
		// 微信自助注册只可能是公司员工，不可能注册出系统用户。
		UserType:    adminModels.UserTypeCompany,
		Status:      "2",
		AuditStatus: AuditPending,
	}
	// 三件事必须在同一个事务里：建号、分配员工编号、把 audit_status 显式写成 0。
	// 最后一步不能省——模型上该字段带 default:1，GORM 会把「有 SQL 默认值」的
	// 零值字段整个从 INSERT 列表里剔除（callbacks/create.go 对 HasDefaultValue 的
	// 判断，Select 也强制不进去），不补这一刀新账号落库就是「已通过」。
	if err := s.db.Transaction(func(tx *gorm.DB) error {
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
		// 并发下同一 openid 被抢先建号：回查一次，查到就按成功返回。
		var again adminModels.SysUser
		if e2 := s.db.Where("wx_openid = ? AND deleted_at = 0", openid).First(&again).Error; e2 == nil {
			return s.Me(int64(again.UserId))
		}
		// 并发下两个账号抢同一个手机号：唯一索引以 1062 拒绝，翻译成人话。
		var mysqlErr *mysqlClient.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			return nil, bizErr(CodeWxRegisterRule, "该手机号已被其他账号使用，请更换")
		}
		return nil, err
	}
	return s.Me(int64(user.UserId))
}

// BindWechat 当前登录账号自助绑定微信。
//
// 管理账号与后台创建的员工账号先用账号密码登录小程序，再把当前微信绑到本
// 账号；绑定后即可用微信一键登录本账号（管理账号不再需要担心误点微信登录
// 建出回收员影子号）。openid 只能由 wx.login 的 code 换取，服务端不接受
// 客户端直传 openid。
func (s *WeChatService) BindWechat(userId int64, code string) (*WxLoginResult, error) {
	code = strings.TrimSpace(code)
	if code == "" {
		return nil, bizErr(CodeWxAuthFailed, "缺少微信登录凭证 code")
	}
	sess, err := s.code2Session(code)
	if err != nil {
		return nil, err
	}
	var user adminModels.SysUser
	if err := s.db.Select("user_id, wx_openid, wx_unionid").
		Where("user_id = ? AND deleted_at = 0", userId).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, bizErr(CodeWxDeleted, "账号不存在或已被删除")
		}
		return nil, err
	}
	cur := strings.TrimSpace(user.WxOpenid)
	if cur == sess.OpenId {
		return s.Me(userId)
	}
	if cur != "" {
		return nil, bizErr(CodeWxBindRule, "当前账号已绑定其他微信，请先在后台解绑后再换绑")
	}

	// 同一个微信是否已经绑在别的活跃账号上。
	var owner adminModels.SysUser
	err = s.db.Select("user_id, staff_no, audit_status").
		Where("wx_openid = ? AND deleted_at = 0", sess.OpenId).First(&owner).Error
	switch {
	case err == nil && owner.UserId != user.UserId:
		if owner.AuditStatus == AuditPending {
			return nil, bizErr(CodeWxBindRule,
				"该微信已注册过待审核账号（编号 "+strings.TrimSpace(owner.StaffNo)+"），请先删除该待审核账号后再绑定")
		}
		return nil, bizErr(CodeWxBindRule, "该微信已绑定其他账号，请先在原账号解绑后再试")
	case err != nil && !errors.Is(err, gorm.ErrRecordNotFound):
		return nil, err
	}

	updates := map[string]interface{}{"wx_openid": sess.OpenId}
	if sess.UnionId != "" {
		updates["wx_unionid"] = sess.UnionId
	}
	if err := s.db.Model(&adminModels.SysUser{}).
		Where("user_id = ? AND deleted_at = 0", userId).
		Updates(updates).Error; err != nil {
		var mysqlErr *mysqlClient.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			return nil, bizErr(CodeWxBindRule, "该微信已被其他账号绑定，请刷新后重试")
		}
		return nil, err
	}
	return s.Me(userId)
}

// isMiniProgramRole 允许登录小程序的角色：回收员与三类管理角色（同账号视图切换）。
// 与 StaffAuthenticator 的登录白名单保持一致。
func isMiniProgramRole(roleKey string) bool {
	switch roleKey {
	case "recycler", "station_chief", "station_admin", "admin":
		return true
	}
	return false
}

// Me 查询自身资料与审核状态。待审核账号唯一能调的业务接口。
//
// 响应里带 staff_no：待审核的账号没有姓名，小程序审核页只有把编号显示给
// 本人，他才能告诉管理员「我是 YG007」，否则后台面对一堆无名的待审核申请
// 无法确认该通过哪一个。
func (s *WeChatService) Me(userId int64) (*WxLoginResult, error) {
	var user adminModels.SysUser
	err := s.db.Select("user_id, username, nick_name, wx_nick_name, phone, staff_no, status, audit_status, audit_remark, wx_openid").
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
		WxBound:     strings.TrimSpace(user.WxOpenid) != "",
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
