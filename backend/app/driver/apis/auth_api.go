package apis

import (
	"github.com/gin-gonic/gin"
	"github.com/go-admin-team/go-admin-core/v2/sdk/api"
	"go-admin/common/middleware"
)

// AuthApi 司机登录（3.1）——框架 LoginHandler 调用 DriverAuthenticator，
// 校验 sys_user + driver 角色，签发独立 JWT。
type AuthApi struct {
	api.Api
}

// Login 登录：返回 {code:200, data:{token, exp}}（框架 LoginHandler 兼容格式）
func (e AuthApi) Login(c *gin.Context) {
	e.MakeContext(c)
	middleware.GetDriverAuthMiddleware().LoginHandler(c)
}
