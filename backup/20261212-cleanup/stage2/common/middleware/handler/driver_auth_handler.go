package handler

import (
	"github.com/gin-gonic/gin"
	jwt "github.com/go-admin-team/go-admin-core/v2/jwtauth"
	"github.com/go-admin-team/go-admin-core/v2/response"
	"github.com/go-admin-team/go-admin-core/v2/sdk/pkg"
	"gorm.io/gorm"
)

// DriverUser 司机登录用户（复用 sys_user，按 role_key='driver' 过滤）
type DriverUser struct {
	UserId   int64  `gorm:"column:user_id"`
	Username string `gorm:"column:username"`
	Password string `gorm:"column:password"`
	RoleId   int64  `gorm:"column:role_id"`
	Status   string `gorm:"column:status"`
}

func (DriverUser) TableName() string { return "sys_user" }

// DriverLogin 司机登录请求体（无验证码）
type DriverLogin struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// DriverPayloadFunc 只放司机身份相关 claim，隔离后台 role/datascope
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

// DriverAuthenticator 校验 sys_user（status='2'）+ join sys_role（role_key='driver'）
func DriverAuthenticator(c *gin.Context) (interface{}, error) {
	db, err := pkg.GetOrm(c)
	if err != nil {
		return nil, jwt.ErrFailedAuthentication
	}
	var login DriverLogin
	if err := c.ShouldBindJSON(&login); err != nil {
		return nil, jwt.ErrMissingLoginValues
	}

	u, err := getDriverUser(db, login.Username)
	if err != nil {
		return nil, jwt.ErrFailedAuthentication
	}
	if _, err := pkg.CompareHashAndPassword(u.Password, login.Password); err != nil {
		return nil, jwt.ErrFailedAuthentication
	}
	return map[string]interface{}{"user": u}, nil
}

func getDriverUser(db *gorm.DB, username string) (DriverUser, error) {
	var u DriverUser
	err := db.Table("sys_user u").
		Select("u.user_id, u.username, u.password, u.role_id, u.status").
		Joins("JOIN sys_role r ON r.role_id = u.role_id AND r.role_key = 'driver' AND r.deleted_at = 0").
		Where("u.username = ? AND u.status = '2' AND u.deleted_at = 0", username).
		First(&u).Error
	return u, err
}

// DriverAuthorizator 不走 Casbin，身份解析成功即放行
func DriverAuthorizator(data interface{}, c *gin.Context) bool {
	_, ok := data.(map[string]interface{})
	return ok
}

// DriverUnauthorized 统一 401 响应体（HTTP 200 + body code，与框架默认一致）
func DriverUnauthorized(c *gin.Context, code int, message string) {
	response.Error(c, 401, nil, "司机登录已失效，请重新登录")
}
