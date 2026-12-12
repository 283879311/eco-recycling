package apis

import (
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-admin-team/go-admin-core/v2/sdk/api"

	"go-admin/app/biz/dto"
	"go-admin/app/biz/service"
)

// AdminCommunityApi 站点设置 · 小区。
//
// 增删改查走 common/actions 泛型（见 router），这里只补一个下拉接口：
// 录单页需要「启用中的小区」，字段压到最小，且不该受分页结构影响。
type AdminCommunityApi struct {
	api.Api
}

// Options 启用中的小区下拉
// @Summary 小区下拉
// @Description 录单/录单联动用：只返回 status=1 的小区，按名称排序
// @Tags 大件垃圾清运-站点设置
// @Success 200 {object} response.Response
// @Router /api/v1/biz-community/options [get]
// @Security Bearer
func (e AdminCommunityApi) Options(c *gin.Context) {
	s := service.BizCommunityService{}
	err := e.MakeContext(c).
		MakeOrm().
		MakeService(&s.Service).
		Errors
	if err != nil {
		e.Logger.Error(err)
		e.Error(500, err, err.Error())
		return
	}

	list := make([]dto.BizCommunityOption, 0)
	if err := s.Options(&list); err != nil {
		e.Logger.Error(err)
		e.Error(500, err, err.Error())
		return
	}
	e.OK(list, "查询成功")
}

// Nearby 按经纬度查附近站点
// @Summary 附近站点
// @Description 对齐官方接口文档 /address/get_station_by_latlng：latitude、longitude 必填，distance 可选（单位米，默认 5000）；出参 id/name/type/distance 均为字符串。
// @Tags 大件垃圾清运-站点设置
// @Success 200 {object} response.Response
// @Router /api/v1/biz-community/nearby [get]
// @Security Bearer
func (e AdminCommunityApi) Nearby(c *gin.Context) {
	s := service.BizCommunityService{}
	err := e.MakeContext(c).
		MakeOrm().
		MakeService(&s.Service).
		Errors
	if err != nil {
		e.Logger.Error(err)
		e.Error(500, err, err.Error())
		return
	}

	var req dto.NearbyStationReq
	if err := e.Bind(&req, binding.Query).Errors; err != nil {
		e.Error(400, err, err.Error())
		return
	}
	lat, lng, distance, err := req.Parse()
	if err != nil {
		e.Error(400, nil, err.Error())
		return
	}

	list, err := s.NearbyStations(lat, lng, distance, 0)
	if err != nil {
		e.Logger.Error(err)
		e.Error(500, err, err.Error())
		return
	}
	e.OK(list, "查询成功")
}
