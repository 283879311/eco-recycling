package middleware

import (
	"time"

	jwt "github.com/go-admin-team/go-admin-core/v2/jwtauth"
	"github.com/go-admin-team/go-admin-core/v2/sdk/config"
	"go-admin/common/middleware/handler"
	ext "go-admin/config"
)

// staffAuthMiddleware 回收人员端独立 JWT 实例（进程内单例），与后台 admin 完全隔离。
// 独立密钥 + 独立 payload/authenticator，admin token 拿到 /app/staff/* 会被拒。
var staffAuthMiddleware *jwt.GinJWTMiddleware

// StaffAuthInit 构建回收人员端 JWT 中间件。在应用启动、路由注册之前调用一次。
func StaffAuthInit() (*jwt.GinJWTMiddleware, error) {
	secret := ext.ExtConfig.Driver.JWT.Secret
	if secret == "" {
		secret = "gaclean-driver-dev-secret-2026-change-in-prod"
	}
	timeout := time.Duration(ext.ExtConfig.Driver.JWT.Timeout) * time.Second
	if timeout == 0 {
		if config.ApplicationConfig.Mode == "dev" {
			timeout = 7 * 24 * time.Hour
		} else {
			timeout = 24 * time.Hour
		}
	}
	mw, err := jwt.New(&jwt.GinJWTMiddleware{
		Realm:           "gaclean-staff",
		Key:             []byte(secret),
		Timeout:         timeout,
		MaxRefresh:      time.Hour,
		PayloadFunc:     handler.StaffPayloadFunc,
		IdentityHandler: handler.StaffIdentityHandler,
		Authenticator:   handler.StaffAuthenticator,
		Authorizator:    handler.StaffAuthorizator,
		Unauthorized:    handler.StaffUnauthorized,
		TokenLookup:     "header: Authorization, query: token",
		TokenHeadName:   "Bearer",
		TimeFunc:        time.Now,
	})
	if err != nil {
		return nil, err
	}
	staffAuthMiddleware = mw
	return mw, nil
}

// GetStaffAuthMiddleware 获取回收人员端 JWT 实例（懒初始化，不依赖启动顺序）。
func GetStaffAuthMiddleware() *jwt.GinJWTMiddleware {
	if staffAuthMiddleware == nil {
		if _, err := StaffAuthInit(); err != nil {
			panic("staff JWT middleware init failed: " + err.Error())
		}
	}
	return staffAuthMiddleware
}
