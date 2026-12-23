package handler

import (
	"errors"
	"strings"

	"github.com/gin-gonic/gin"
	jwt "github.com/go-admin-team/go-admin-core/v2/jwtauth"
	"github.com/go-admin-team/go-admin-core/v2/response"
	"github.com/go-admin-team/go-admin-core/v2/sdk/pkg"
	"gorm.io/gorm"
)

// StaffUser 小程序登录用户（复用 sys_user，按 role_key 过滤）。
//
// 2026-12 起小程序不再只有回收员：站长、站点管理员、系统管理员也能登录，
// 但只用来「看数」，不参与打卡。RoleKey 既是分流依据，也是数据范围的依据，
// 所以必须随 token 一起下发，不能每次请求回查。
type StaffUser struct {
	UserId   int64  `gorm:"column:user_id"`
	Username string `gorm:"column:username"`
	Password string `gorm:"column:password"`
	RoleId   int64  `gorm:"column:role_id"`
	RoleKey  string `gorm:"column:role_key"`
	Status   string `gorm:"column:status"`
	// WxOpenid / WxUnionid 只在「首次微信登录、尚未建号」的待补资料令牌里非空。
	// 账号推迟到提交姓名+手机号后才创建，避免后台出现空档案；待补资料期间
	// 靠这两个 claim 认人（token 已签名，不能伪造）。
	WxOpenid  string `gorm:"-"`
	WxUnionid string `gorm:"-"`
}

func (StaffUser) TableName() string { return "sys_user" }

// staffLoginRoleKeys 允许登录小程序的角色。
//
// 白名单而不是黑名单：sys_role 里还有 station_chief / station_admin / admin 之外的
// 自定义角色，将来加角色时默认登不进来，比默认全放开安全。
var staffLoginRoleKeys = []string{"recycler", "station_chief", "station_admin", "admin"}

// StaffLogin 回收人员登录请求体（无验证码）。
//
// 三种登录标识任一即可登录：内部账号（username）、手机号（phone）、
// 员工编号（YG001）。微信 openid 走 /app/staff/wx-login，不走这里。
//
// Username 与 Identifier 二选一：老客户端只传 username（值本身也可以是手机号
// 或员工编号），新客户端传 identifier 语义更清楚。两个都传时以 identifier 为准。
type StaffLogin struct {
	Username   string `json:"username"`
	Identifier string `json:"identifier"`
	Password   string `json:"password" binding:"required"`
}

// StaffPayloadFunc 只放小程序身份相关 claim，隔离后台 role/datascope。
//
// rolekey 是新增的：小程序要按角色渲染两套首页，服务端也要按角色圈数据范围。
// 它与后台 Casbin 用的 rolekey 同名同义，但这里是回收人员端独立 JWT，后台改角色
// 后需要重新登录才更新——所以下游一律以「范围函数 + 越权校验」为准，不把
// token 里的角色当唯一真相。
func StaffPayloadFunc(data interface{}) jwt.MapClaims {
	if v, ok := data.(map[string]interface{}); ok {
		u, _ := v["user"].(StaffUser)
		claims := jwt.MapClaims{
			jwt.IdentityKey: int64(u.UserId),
			jwt.NiceKey:     u.Username,
			"staffId":       int64(u.UserId),
			"rolekey":       u.RoleKey,
		}
		if u.WxOpenid != "" {
			claims["wxopenid"] = u.WxOpenid
		}
		if u.WxUnionid != "" {
			claims["wxunionid"] = u.WxUnionid
		}
		return claims
	}
	return jwt.MapClaims{}
}

// StaffIdentityHandler 从 claim 还原回收人员上下文。
//
// 待补资料令牌（staffId=0 + wxopenid）在账号建出来后要自动升级成正式身份：
// 小程序在首次登录拿到的是这个令牌，补完资料、审核通过后仍会继续用它，
// 不会重新登录换 token。这里按 wxopenid 回查 sys_user，查到就把 claims 里的
// staffId / identity / rolekey 原地改成真实账号的值，下游 getStaffId、
// RequireApproved、幂等中间件读到的都自动是真实身份。
func StaffIdentityHandler(c *gin.Context) interface{} {
	claims := jwt.ExtractClaims(c)
	if staffClaimInt64(claims["staffId"]) == 0 {
		if openid, _ := claims["wxopenid"].(string); openid != "" {
			if db, err := pkg.GetOrm(c); err == nil && db != nil {
				var row struct {
					UserId   int64  `gorm:"column:user_id"`
					Username string `gorm:"column:username"`
					RoleKey  string `gorm:"column:role_key"`
				}
				err := db.Table("sys_user u").
					Select("u.user_id, u.username, r.role_key").
					Joins("JOIN sys_role r ON r.role_id = u.role_id AND r.deleted_at = 0").
					Where("u.wx_openid = ? AND u.deleted_at = 0", openid).
					Take(&row).Error
				if err == nil && row.UserId != 0 {
					claims["staffId"] = row.UserId
					claims[jwt.IdentityKey] = row.UserId
					if row.Username != "" {
						claims[jwt.NiceKey] = row.Username
					}
					if row.RoleKey != "" {
						claims["rolekey"] = row.RoleKey
					}
					c.Set(jwt.JwtPayloadKey, claims)
				}
			}
		}
	}
	return map[string]interface{}{
		"staffId":  claims["staffId"],
		"username": claims["nice"],
		"rolekey":  claims["rolekey"],
	}
}

// staffClaimInt64 claim 里的数字经 JSON 解析通常是 float64，同进程构造时
// 也可能是 int64/int；统一转成 int64。
func staffClaimInt64(v interface{}) int64 {
	switch x := v.(type) {
	case float64:
		return int64(x)
	case int64:
		return x
	case int:
		return int64(x)
	}
	return 0
}

// StaffAuthenticator 校验 sys_user（status='2'）+ join sys_role（小程序角色白名单）
func StaffAuthenticator(c *gin.Context) (interface{}, error) {
	db, err := pkg.GetOrm(c)
	if err != nil {
		return nil, jwt.ErrFailedAuthentication
	}
	var login StaffLogin
	if err := c.ShouldBindJSON(&login); err != nil {
		return nil, jwt.ErrMissingLoginValues
	}

	identifier := strings.TrimSpace(login.Identifier)
	if identifier == "" {
		identifier = strings.TrimSpace(login.Username)
	}
	if identifier == "" {
		return nil, jwt.ErrMissingLoginValues
	}

	u, err := getStaffUser(db, identifier)
	if err != nil {
		return nil, jwt.ErrFailedAuthentication
	}

	// 微信注册的账号落的是随机密码，任何输入都不可能匹配。
	// 提前拦掉，避免 bcrypt 在空 hash 上报错并把内部细节带出来。
	if strings.TrimSpace(u.Password) == "" {
		return nil, jwt.ErrFailedAuthentication
	}
	if _, err := pkg.CompareHashAndPassword(u.Password, login.Password); err != nil {
		return nil, jwt.ErrFailedAuthentication
	}
	return map[string]interface{}{"user": u}, nil
}

// getStaffUser 按「内部账号」「手机号」「员工编号」查可登录小程序账号。
//
// 顺序不能反：先精确匹配 username，查不到再按 phone，最后才试员工编号。
// 用户名允许是纯数字（理论上可以叫 13800138000），先查手机号会把这类账号
// 劫持到同号码的另一台手机上。
//
// 员工编号放最后且大小写不敏感：员工口头/手写更习惯敲 yg001，
// 而编号是三位数字定长、不会与其他两种标识混淆。
//
// 角色白名单包含回收员、回收站长、站点管理员、系统管理员。站长与管理员走
// 同一条账号密码登录，登录后由 /me 返回的 roleKey 决定进哪套首页。
func getStaffUser(db *gorm.DB, identifier string) (StaffUser, error) {
	base := func() *gorm.DB {
		return db.Table("sys_user u").
			Select("u.user_id, u.username, u.password, u.role_id, r.role_key, u.status").
			Joins("JOIN sys_role r ON r.role_id = u.role_id AND r.deleted_at = 0 AND r.role_key IN ?", staffLoginRoleKeys).
			Where("u.status = '2' AND u.deleted_at = 0")
	}

	var u StaffUser
	err := base().Where("u.username = ?", identifier).First(&u).Error
	if err == nil {
		return u, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return u, err
	}

	err = base().Where("u.phone = ?", identifier).First(&u).Error
	if err == nil {
		return u, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return u, err
	}

	err = base().Where("UPPER(u.staff_no) = ?", strings.ToUpper(identifier)).First(&u).Error
	return u, err
}

// StaffAuthorizator 不走 Casbin，身份解析成功即放行
func StaffAuthorizator(data interface{}, c *gin.Context) bool {
	_, ok := data.(map[string]interface{})
	return ok
}

// StaffUnauthorized 统一 401 响应体（HTTP 200 + body code，与框架默认一致）
func StaffUnauthorized(c *gin.Context, code int, message string) {
	response.Error(c, 401, nil, "登录已失效，请重新登录")
}
