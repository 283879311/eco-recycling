package router

import (
	"github.com/gin-gonic/gin"
	"github.com/go-admin-team/go-admin-core/v2/sdk"

	"go-admin/app/biz/apis"
	"go-admin/app/biz/dto"
	"go-admin/app/biz/models"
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

	// 回收单：台账 / 录单 / 回溯
	order := r.Group("/api/v1/biz-order").
		Use(auth.MiddlewareFunc()).
		Use(middleware.AuthCheckRole()).
		Use(actions.PermissionAction())
	{
		api := apis.AdminOrderApi{}
		order.GET("", api.GetPage)
		order.GET("/staff-options", api.StaffOptions)
		// 旧路径 driver-options 已下线，但要显式登记且必须排在 /:id 之前：
		// 否则会落进 /:id 被当成 ID 解析，500 掩盖真实的服务异常。
		order.GET("/driver-options", api.RetiredStaffOptions)
		order.GET("/:id", api.Get)
		order.GET("/:id/trace", api.Trace)
		order.POST("", api.Insert)
		order.PUT("/:id/status", api.UpdateStatus)
		order.PUT("/:id/settle", api.Settle)
		order.PUT("/:id", api.Update)
		order.DELETE("", api.Delete)
	}

	// 统计
	stat := r.Group("/api/v1/biz-stat").
		Use(auth.MiddlewareFunc()).
		Use(middleware.AuthCheckRole()).
		Use(actions.PermissionAction())
	{
		api := apis.AdminStatApi{}
		stat.GET("/summary", api.Summary)
		stat.GET("/dashboard", api.Dashboard)
	}

	// 站点设置 · 小区：单表 CRUD，按 AGENTS.md 用通用 Action，无 apis/service 样板。
	// /options 是录单联动用的下拉，/nearby 是按经纬度查附近站点，两个都是专用 handler，
	// 故登记在 /:id 之前。
	communityApi := apis.AdminCommunityApi{}
	community := r.Group("/api/v1/biz-community").
		Use(auth.MiddlewareFunc()).
		Use(middleware.AuthCheckRole()).
		Use(actions.PermissionAction())
	{
		community.GET("/options", communityApi.Options)
		community.GET("/nearby", communityApi.Nearby)
		// 地图选点：geo-config 下发浏览器端 tk，geo-search 搜地点，
		// geo-reverse 把地图上点的坐标反查成地址。都必须在 /:id 之前注册。
		community.GET("/geo-config", communityApi.GeoConfig)
		community.GET("/geo-search", communityApi.GeoSearch)
		community.GET("/geo-reverse", communityApi.GeoReverse)
		// 列表用专用 handler 而不是 actions.Index：回收站长只该看到自己
		// 直绑的站点，通用 action 没有注入角色范围的口子。
		community.GET("", communityApi.GetPage)
		community.GET("/:id", actions.View[models.BizCommunity, dto.BizCommunityById]())
		community.POST("", actions.Create[models.BizCommunity, dto.BizCommunityControl]())
		community.PUT("/:id", actions.Update[models.BizCommunity, dto.BizCommunityControl]())
		community.DELETE("", actions.Delete[models.BizCommunity, dto.BizCommunityById]())
	}

	// 站点管理 · 区域下拉：省 / 市 / 区县 / 乡镇四级联动，数据来自本地 biz_region。
	regionApi := apis.AdminRegionApi{}
	region := r.Group("/api/v1/biz-region").
		Use(auth.MiddlewareFunc()).
		Use(middleware.AuthCheckRole()).
		Use(actions.PermissionAction())
	{
		region.GET("/options", regionApi.Options)
	}

	// 站点设置 · 回收人员：sys_user 的受限视图，跨用户/角色/回收单三表，自写 Api + Service。
	staffApi := apis.AdminStaffApi{}
	staff := r.Group("/api/v1/biz-staff").
		Use(auth.MiddlewareFunc()).
		Use(middleware.AuthCheckRole()).
		Use(actions.PermissionAction())
	{
		staff.GET("", staffApi.GetPage)
		// 必须排在 /:id 之前：gin 按注册顺序匹配，否则 role-options 会被当成 id。
		staff.GET("/role-options", staffApi.RoleOptions)
		staff.GET("/:id", staffApi.Get)
		staff.POST("", staffApi.Insert)
		staff.PUT("/:id", staffApi.Update)
		staff.PUT("/:id/status", staffApi.UpdateStatus)
		// 审核微信自助注册的回收员。单独一个动作而不是复用 PUT /:id：
		// 审核必须带归属站点、必须留痕（audit_by/audit_at），且驳回要有原因，
		// 和「编辑员工资料」是两件不同的事，混在一起会让通用编辑随时能改审核状态。
		staff.PUT("/:id/audit", staffApi.Audit)
		// 微信绑定：出码给员工扫、解绑、查状态。
		// 出码而不是让后台直接填 openid——openid 只有小程序的 wx.login 能换到，
		// 管理员手里没有；绑定码 15 分钟一次有效，由员工本人扫码完成。
		staff.POST("/:id/bind-qrcode", staffApi.CreateBindQR)
		staff.POST("/:id/unbind-wechat", staffApi.UnbindWechat)
		staff.GET("/:id/wx-bind-status", staffApi.WxBindStatus)
		staff.DELETE("", staffApi.RemoveBatch)
		staff.DELETE("/:id", staffApi.Remove)
	}

	// 车辆档案：只增不改（不提供 PUT :id 编辑），仅查看/启停/删除未被引用的车辆 + 车辆照片上传。
	vehicleApi := apis.AdminVehicleApi{}
	vehicle := r.Group("/api/v1/biz-vehicle").
		Use(auth.MiddlewareFunc()).
		Use(middleware.AuthCheckRole()).
		Use(actions.PermissionAction())
	{
		vehicle.GET("", vehicleApi.List)
		// 静态路径放在 /:id 之前
		vehicle.GET("/options", vehicleApi.Options)
		vehicle.POST("", vehicleApi.Insert)
		vehicle.POST("/upload", vehicleApi.Upload)
		vehicle.PUT("/:id/status", vehicleApi.UpdateStatus)
		vehicle.DELETE("/:id", vehicleApi.Delete)
	}

	// 货物分类设置 · 分类树：层级由父节点推导、删除要看子节点、列表要按父归组，
	// 超出单表 CRUD，因此自写 Api + Service 而不走 common/actions 泛型。
	// 分类是全局配置，不按创建人隔离，所以不挂数据权限过滤。
	goodsCategoryApi := apis.AdminGoodsCategoryApi{}
	goodsCategory := r.Group("/api/v1/biz-goods-category").
		Use(auth.MiddlewareFunc()).
		Use(middleware.AuthCheckRole()).
		Use(actions.PermissionAction())
	{
		goodsCategory.GET("/tree", goodsCategoryApi.Tree)
		goodsCategory.POST("", goodsCategoryApi.Insert)
		goodsCategory.PUT("/:id", goodsCategoryApi.Update)
		goodsCategory.DELETE("", goodsCategoryApi.Remove)
	}

	// 货物分类设置 · 服务类型：运营自己维护的一组名字，可增删改。
	goodsServiceType := r.Group("/api/v1/biz-goods-service-type").
		Use(auth.MiddlewareFunc()).
		Use(middleware.AuthCheckRole()).
		Use(actions.PermissionAction())
	{
		goodsServiceType.GET("", goodsCategoryApi.ServiceTypeList)
		goodsServiceType.POST("", goodsCategoryApi.ServiceTypeInsert)
		goodsServiceType.PUT("/:id", goodsCategoryApi.ServiceTypeUpdate)
		goodsServiceType.DELETE("/:id", goodsCategoryApi.ServiceTypeRemove)
	}
}
