package router

import (
	"github.com/gin-gonic/gin"
	"github.com/go-admin-team/go-admin-core/v2/sdk"

	"go-admin/app/address/apis"
	dgmw "go-admin/app/address/middleware"
)

// InitAddressRouter 把 APP 端地址四级接口挂到 gin.Engine 的 /app/address 组。
//
// 与 admin 的 /api/v1、回收人员端的 /app/staff 平级注册；不走 JWT / Casbin，
// 鉴权为文档公共头校验（C-DG-TOKEN = md5(key + C-DG-TIME)）。
func InitAddressRouter() {
	h := sdk.Runtime.GetEngine()
	r, ok := h.(*gin.Engine)
	if !ok || r == nil {
		panic("gin engine not ready for address router")
	}
	a := apis.AddressApi{}
	g := r.Group("/app/address", dgmw.DGToken())
	{
		// 路径严格按文档：/address/get_provinces → /app/address/get_provinces（/app 前缀走现有反代）
		g.POST("/get_provinces", a.Provinces)
		g.POST("/get_cities", a.Cities)
		g.POST("/get_county", a.Counties)
		g.POST("/get_town", a.Towns)
	}
}
