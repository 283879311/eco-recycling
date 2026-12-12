package router

import (
	"github.com/gin-gonic/gin"
	"github.com/go-admin-team/go-admin-core/v2/sdk"
	"go-admin/app/driver/apis"
	"go-admin/common/middleware"
)

// InitDriverRouter 把司机端路由挂到 gin.Engine 的 /app/driver 组（独立入口，不走 admin 的 /api/v1 与 Casbin）。
func InitDriverRouter() {
	h := sdk.Runtime.GetEngine()
	r, ok := h.(*gin.Engine)
	if !ok || r == nil {
		panic("gin engine not ready for driver router")
	}
	mw := middleware.GetDriverAuthMiddleware()

	// 登录：免 JWT，走 DriverAuthenticator
	app := r.Group("/app/driver")
	{
		auth := apis.AuthApi{}
		app.POST("/login", auth.Login)
	}

	// 业务接口：挂司机 JWT
	g := r.Group("/app/driver").Use(mw.MiddlewareFunc())
	{
		order := apis.OrderApi{}
		g.GET("/orders", order.List)
		g.GET("/orders/:id", order.Detail)

		dict := apis.DictApi{}
		g.GET("/dict/goods-category", dict.GoodsCategory)
		g.GET("/check-records", dict.CheckRecords)

		// 站点只读：按定位查附近站点，打卡时确认所在站点
		station := apis.StationApi{}
		g.GET("/stations/nearby", station.Nearby)

		upload := apis.UploadApi{}
		g.POST("/upload", upload.Upload)

		// 打卡接口：额外挂 Redis 幂等
		clock := apis.ClockApi{}
		idem := middleware.Idempotent(middleware.GetDriverRedis(), middleware.DriverKeyPrefix())
		g.POST("/load", idem, clock.Load)
		g.POST("/orders/:id/settle", idem, clock.Settle)
	}
}
