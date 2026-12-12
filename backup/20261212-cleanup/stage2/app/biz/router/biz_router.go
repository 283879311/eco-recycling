package router

import (
	"github.com/gin-gonic/gin"
	"github.com/go-admin-team/go-admin-core/v2/sdk"

	"go-admin/app/biz/apis"
	"go-admin/common/actions"
	"go-admin/common/middleware"
)

// InitBizRouter 后台端业务路由。
// 与 admin 模块共用 /api/v1 前缀、JWT 与 Casbin，通过 AppRouters 自注册，
// 不修改中心路由文件；必须在 runStartupHooks 之前完成注册。
func InitBizRouter() {
	h := sdk.Runtime.GetEngine()
	r, ok := h.(*gin.Engine)
	if !ok || r == nil {
		panic("gin engine not ready for biz router")
	}

	auth := middleware.GetAuthMiddleware()

	// 作业单：台账 / 录单 / 补录 / 回溯
	order := r.Group("/api/v1/biz-order").
		Use(auth.MiddlewareFunc()).
		Use(middleware.AuthCheckRole()).
		Use(actions.PermissionAction())
	{
		api := apis.AdminOrderApi{}
		order.GET("", api.GetPage)
		order.GET("/driver-options", api.DriverOptions)
		order.GET("/:id", api.Get)
		order.GET("/:id/trace", api.Trace)
		order.POST("", api.Insert)
		order.POST("/load-record", api.LoadRecord)
		order.POST("/settle-record", api.SettleRecord)
	}

	// 统计
	stat := r.Group("/api/v1/biz-stat").
		Use(auth.MiddlewareFunc()).
		Use(middleware.AuthCheckRole()).
		Use(actions.PermissionAction())
	{
		api := apis.AdminStatApi{}
		stat.GET("/summary", api.Summary)
	}
}
