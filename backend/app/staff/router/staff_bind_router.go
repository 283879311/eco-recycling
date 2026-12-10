package router

import (
	"github.com/gin-gonic/gin"
	"github.com/go-admin-team/go-admin-core/v2/sdk"

	bizApis "go-admin/app/biz/apis"
)

// InitStaffBindRouter 注册 staff 端扫码绑定路由。
//
// 独立挂在 /app/staff 下、且不加 JWT 中间件：员工扫码时微信还没绑上，
// 手里不可能有登录态。授权依据是后台生成的一次性绑定码（15 分钟、一次有效），
// 而不是身份 token。
//
// 单独一个文件注册、与 /app/staff/* 的业务路由拆开维护：这组接口免 JWT，
// 鉴权口径和业务接口完全不同，混在一起容易误加中间件。
func InitStaffBindRouter() {
	h := sdk.Runtime.GetEngine()
	r, ok := h.(*gin.Engine)
	if !ok || r == nil {
		panic("gin engine not ready for staff bind router")
	}

	bind := bizApis.StaffBindApi{}
	g := r.Group("/app/staff")
	{
		g.GET("/bind-qr-info", bind.QRInfo)
		g.POST("/bind-wechat-by-qr", bind.BindByQR)
	}
}
