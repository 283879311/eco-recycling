package apis

import (
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-admin-team/go-admin-core/v2/sdk/api"

	"go-admin/app/biz/dto"
	"go-admin/app/biz/service"
)

// StationApi 站点只读查询（回收人员端）。
//
// 回收人员端只查不写：站点档案由后台维护，回收人员端按定位取「附近的站点」用于打卡时确认
// 所在站点，因此这里不暴露任何增删改。
type StationApi struct {
	api.Api
}

// Nearby 附近站点（按经纬度）
//
// 对齐官方接口文档 /address/get_station_by_latlng：
//   - 入参 latitude / longitude / distance，三者在文档里都是 String，distance 可选、
//     缺省 5000（米）；
//   - 出参 data 为 [{id, name, type, distance}]，四个字段都是字符串，distance 单位米。
//
// 与文档的差异只有一处：文档的接口一律 POST 且参数走 body，本项目按 REST 约定改成
// GET + query（字段名与出参结构完全一致），回收人员端 request.js 直接透传 query 即可。
//
// @Summary 附近站点
// @Description 按经纬度查附近启用中的站点，按距离升序
// @Tags 大件垃圾清运-回收人员端
// @Success 200 {object} response.Response
// @Router /app/staff/stations/nearby [get]
// @Security Bearer
func (e StationApi) Nearby(c *gin.Context) {
	err := e.MakeContext(c).MakeOrm().Errors
	if err != nil {
		fail(&e.Api, 500, err.Error())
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

	list, err := service.NewBizCommunityService(e.Orm).NearbyStations(lat, lng, distance, 0)
	if err != nil {
		fail(&e.Api, 500, err.Error())
		return
	}
	ok(&e.Api, list, "查询成功")
}

// List 站点列表（按类型，全量）
//
// 与 Nearby 的分工：Nearby 只查指定半径内的候选，用于装车时的「附近站点」；
// 回场结算要选分拣站，回收人员可能离得很远、或站点没录坐标，按半径会查不到，
// 所以这里按类型查全量。传 latitude/longitude 时回填距离并按距离升序。
//
// @Summary 站点列表
// @Description 按类型查启用中的站点，坐标选填用于回填距离
// @Tags 大件垃圾清运-回收人员端
// @Success 200 {object} response.Response
// @Router /app/staff/stations [get]
// @Security Bearer
func (e StationApi) List(c *gin.Context) {
	err := e.MakeContext(c).MakeOrm().Errors
	if err != nil {
		fail(&e.Api, 500, err.Error())
		return
	}
	var req dto.StationListReq
	if err := e.Bind(&req, binding.Query).Errors; err != nil {
		e.Error(400, err, err.Error())
		return
	}
	list, err := service.NewBizCommunityService(e.Orm).ListForStaff(&req)
	if err != nil {
		fail(&e.Api, 500, err.Error())
		return
	}
	ok(&e.Api, list, "查询成功")
}
