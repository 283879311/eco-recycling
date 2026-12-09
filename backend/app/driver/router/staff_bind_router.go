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
// 与 /app/driver/* 平级而不是并入：新接口按要求统一用 staff 命名，
// 旧路由的整批重命名单独进行，避免一次改动影响线上旧版小程序。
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
