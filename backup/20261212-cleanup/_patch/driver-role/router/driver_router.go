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

	// 登录：免 JWT。账号密码与微信两条通路并存（小程序端只暴露微信）。
	app := r.Group("/app/driver")
	{
		auth := apis.AuthApi{}
		app.POST("/login", auth.Login)

		wx := apis.WeChatApi{}
		app.POST("/wx-login", wx.Login)
		app.POST("/wx-register", wx.Register)
	}

	// 只校验 JWT、不校验审核状态：待审核 / 已驳回的回收员要能看到自己卡在哪一步。
	onlyJWT := r.Group("/app/driver").Use(mw.MiddlewareFunc())
	{
		onlyJWT.GET("/me", apis.WeChatApi{}.Me)
		// 昵称保存也放在只验 JWT 的组：待审核的司机先把自己叫啥填上，
		// 管理员在审核列表里才认得出人，不必等审核通过。
		onlyJWT.POST("/profile", apis.WeChatApi{}.UpdateProfile)
	}

	// 业务接口：司机 JWT + 审核放行。审核未通过时这里直接返回 403，
	// 不依赖小程序端是否藏了按钮。
	g := r.Group("/app/driver", mw.MiddlewareFunc(), middleware.RequireApproved())
	{
		order := apis.OrderApi{}
		g.GET("/orders", order.List)
		g.GET("/orders/:id", order.Detail)

		// 管理视图（站长 / 站点管理员 / 系统管理员）：只读看数 + 单据下钻。
		// 与上面的 /orders 分开是因为范围口径不同——这里按站点圈，不按 driverId。
		mg := apis.ManagerApi{}
		g.GET("/dashboard", mg.Dashboard)
		g.GET("/manage/orders", mg.Orders)
		g.GET("/manage/orders/:id", mg.OrderDetail)

		dict := apis.DictApi{}
		g.GET("/dict/goods-category", dict.GoodsCategory)
		g.GET("/check-records", dict.CheckRecords)

		// 逆地理编码：坐标 → 文字地址。放在服务端是为了让天地图的 tk 不进小程序包，
		// 顺带在这里做坐标网格缓存与按司机限流。
		loc := apis.LocationApi{}
		g.GET("/location/reverse", loc.Reverse)
		// 周边地址候选：司机发现定位地址不对时，从附近地点里挑正确的那个。
		// 逆编码只给一个最近点位，坐标一偏就落到隔壁停车场，必须留一条人工纠正的路。
		g.GET("/location/nearby", loc.Nearby)

		// 站点只读：按定位查附近站点，打卡时确认所在站点
		station := apis.StationApi{}
		g.GET("/stations/nearby", station.Nearby)
		// 站点列表：回场结算选分拣站（按类型查全量，不受 5km 半径限制）
		g.GET("/stations", station.List)

		// 现场作业接口：多挂一道角色闸，站点管理员/系统管理员只能看不能干。
		field := g.Group("").Use(middleware.RequireFieldWorker())

		upload := apis.UploadApi{}
		field.POST("/upload", upload.Upload)

		// 打卡接口：额外挂 Redis 幂等
		clock := apis.ClockApi{}
		idem := middleware.Idempotent(middleware.GetDriverRedis(), middleware.DriverKeyPrefix())
		field.POST("/load", idem, clock.Load)
		field.POST("/orders/:id/settle", idem, clock.Settle)
	}
}
