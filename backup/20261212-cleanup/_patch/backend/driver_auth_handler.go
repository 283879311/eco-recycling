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

// DriverUser 回收员登录用户（复用 sys_user，按 role_key='recycler' 过滤）
type DriverUser struct {
	UserId   int64  `gorm:"column:user_id"`
	Username string `gorm:"column:username"`
	Password string `gorm:"column:password"`
	RoleId   int64  `gorm:"column:role_id"`
	Status   string `gorm:"column:status"`
}

func (DriverUser) TableName() string { return "sys_user" }

// DriverLogin 司机登录请求体（无验证码）。
//
// 三种登录标识任一即可登录：内部账号（username）、手机号（phone）、
// 员工编号（YG001）。微信 openid 走 /app/driver/wx-login，不走这里。
//
// Username 与 Identifier 二选一：老客户端只传 username（值本身也可以是手机号
// 或员工编号），新客户端传 identifier 语义更清楚。两个都传时以 identifier 为准。
type DriverLogin struct {
	Username   string `json:"username"`
	Identifier string `json:"identifier"`
	Password   string `json:"password" binding:"required"`
}

// DriverPayloadFunc 只放回收员身份相关 claim，隔离后台 role/datascope
func DriverPayloadFunc(data interface{}) jwt.MapClaims {
	if v, ok := data.(map[string]interface{}); ok {
		u, _ := v["user"].(DriverUser)
		return jwt.MapClaims{
			jwt.IdentityKey: int64(u.UserId),
			jwt.NiceKey:     u.Username,
			"driverId":      int64(u.UserId),
		}
	}
	return jwt.MapClaims{}
}

// DriverIdentityHandler 从 claim 还原司机上下文
func DriverIdentityHandler(c *gin.Context) interface{} {
	claims := jwt.ExtractClaims(c)
	return map[string]interface{}{
		"driverId": claims["driverId"],
		"username": claims["nice"],
	}
}

// DriverAuthenticator 校验 sys_user（status='2'）+ join sys_role（role_key='recycler'）
func DriverAuthenticator(c *gin.Context) (interface{}, error) {
	db, err := pkg.GetOrm(c)
	if err != nil {
		return nil, jwt.ErrFailedAuthentication
	}
	var login DriverLogin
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

	u, err := getDriverUser(db, identifier)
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

// getDriverUser 按「内部账号」「手机号」「员工编号」查回收员账号。
//
// 顺序不能反：先精确匹配 username，查不到再按 phone，最后才试员工编号。
// 用户名允许是纯数字（理论上可以叫 13800138000），先查手机号会把这类账号
// 劫持到同号码的另一台手机上。
//
// 员工编号放最后且大小写不敏感：员工口头/手写更习惯敲 yg001，
// 而编号是三位数字定长、不会与其他两种标识混淆。
func getDriverUser(db *gorm.DB, identifier string) (DriverUser, error) {
	base := func() *gorm.DB {
		return db.Table("sys_user u").
			Select("u.user_id, u.username, u.password, u.role_id, u.status").
			Joins("JOIN sys_role r ON r.role_id = u.role_id AND r.role_key = 'recycler' AND r.deleted_at = 0").
			Where("u.status = '2' AND u.deleted_at = 0")
	}

	var u DriverUser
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

// DriverAuthorizator 不走 Casbin，身份解析成功即放行
func DriverAuthorizator(data interface{}, c *gin.Context) bool {
	_, ok := data.(map[string]interface{})
	return ok
}

// DriverUnauthorized 统一 401 响应体（HTTP 200 + body code，与框架默认一致）
func DriverUnauthorized(c *gin.Context, code int, message string) {
	response.Error(c, 401, nil, "回收员登录已失效，请重新登录")
}
