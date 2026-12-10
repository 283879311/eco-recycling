package apis

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-admin-team/go-admin-core/v2/sdk/api"

	"go-admin/app/biz/dto"
	"go-admin/app/biz/service"
	"go-admin/common/actions"
	"go-admin/config"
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
	if err := s.Options(&list, operatorFrom(c)); err != nil {
		e.Logger.Error(err)
		e.Error(500, err, err.Error())
		return
	}
	e.OK(list, "查询成功")
}

// GetPage 站点档案列表
// @Summary 小区列表
// @Description 回收站长只看自己直绑的站点；admin / station_admin 看全部
// @Tags 大件垃圾清运-站点设置
// @Success 200 {object} response.Response
// @Router /api/v1/biz-community [get]
// @Security Bearer
func (e AdminCommunityApi) GetPage(c *gin.Context) {
	s := service.BizCommunityService{}
	req := dto.BizCommunitySearch{}
	err := e.MakeContext(c).MakeOrm().Bind(&req, binding.Form).MakeService(&s.Service).Errors
	if err != nil {
		e.Logger.Error(err)
		e.Error(500, err, err.Error())
		return
	}
	list, count, err := s.List(&req, operatorFrom(c), actions.GetPermissionFromContext(c))
	if err != nil {
		e.Error(500, err, err.Error())
		return
	}
	e.PageOK(list, int(count), req.GetPageIndex(), req.GetPageSize(), "查询成功")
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
	// 附近站点给的是距离排序结果，没法在 SQL 里追加站点范围，这里二次过滤：
	// 站长录单时不该看到、更不该能选到别的站点。
	mines, err := s.MineStationIds(operatorFrom(c))
	if err != nil {
		e.Logger.Error(err)
		e.Error(500, err, err.Error())
		return
	}
	if mines != nil {
		kept := make([]dto.NearbyStation, 0, len(list))
		for _, item := range list {
			if id, convErr := strconv.ParseInt(item.Id, 10, 64); convErr == nil && mines[id] {
				kept = append(kept, item)
			}
		}
		list = kept
	}
	e.OK(list, "查询成功")
}

// GeoConfig 后台「地图选点」所需的公开配置。
//
// 下发的 BrowserKey 是浏览器端 tk，本来就只对前端生效（服务端调它反而报
// 301012），所以暴露出去不构成泄密；真正保密的 Web 服务端 tk 不出这个接口。
// 走接口下发而不是写死在前端构建产物里，是为了换 key 不用重新构建前端。
// @Summary 地图选点配置
// @Tags 大件垃圾清运-站点设置
// @Success 200 {object} response.Response
// @Router /api/v1/biz-community/geo-config [get]
// @Security Bearer
func (e AdminCommunityApi) GeoConfig(c *gin.Context) {
	if err := e.MakeContext(c).Errors; err != nil {
		e.Logger.Error(err)
		e.Error(500, err, err.Error())
		return
	}
	tk := strings.TrimSpace(config.ExtConfig.Tianditu.BrowserKey)
	e.OK(gin.H{
		"tk":      tk,
		"enabled": tk != "",
		// 未定位时的兜底中心：上海市中心（当前区域字典只导入了上海）
		"center": gin.H{"lng": 121.473701, "lat": 31.230416},
	}, "查询成功")
}

// GeoSearch 按关键词搜地点，供地图选点挑坐标。
//
// 返回的坐标是天地图坐标系（WGS84），前端入库前自行转 GCJ-02。
// @Summary 地名搜索
// @Tags 大件垃圾清运-站点设置
// @Param keyword query string true "关键词（建议带上区县/乡镇）"
// @Param bound query string false "搜索范围 minLng,minLat,maxLng,maxLat"
// @Success 200 {object} response.Response
// @Router /api/v1/biz-community/geo-search [get]
// @Security Bearer
func (e AdminCommunityApi) GeoSearch(c *gin.Context) {
	if err := e.MakeContext(c).Errors; err != nil {
		e.Logger.Error(err)
		e.Error(500, err, err.Error())
		return
	}
	keyword := strings.TrimSpace(c.Query("keyword"))
	if keyword == "" {
		e.OK([]service.GeoPlace{}, "查询成功")
		return
	}
	s := service.NewGeocodeService(nil)
	places, err := s.Search(keyword, strings.TrimSpace(c.Query("bound")), 10)
	if err != nil {
		e.Logger.Error(err)
		// 搜索是辅助功能，失败也不让表单卡住，返回空列表由前端提示
		e.OK([]service.GeoPlace{}, "未找到匹配地点")
		return
	}
	e.OK(places, "查询成功")
}

// GeoReverse 坐标反查地址（入参为天地图坐标系 WGS84）。
//
// 与回收人员端 /app/staff/location/reverse 的区别：那个收 GCJ-02（微信定位口径），
// 这里收 WGS84（地图点选口径），不在这里转换，避免二次转换叠加误差。
// @Summary 坐标反查地址
// @Tags 大件垃圾清运-站点设置
// @Param lng query number true "经度（WGS84）"
// @Param lat query number true "纬度（WGS84）"
// @Success 200 {object} response.Response
// @Router /api/v1/biz-community/geo-reverse [get]
// @Security Bearer
func (e AdminCommunityApi) GeoReverse(c *gin.Context) {
	if err := e.MakeContext(c).Errors; err != nil {
		e.Logger.Error(err)
		e.Error(500, err, err.Error())
		return
	}
	lng, err1 := strconv.ParseFloat(c.Query("lng"), 64)
	lat, err2 := strconv.ParseFloat(c.Query("lat"), 64)
	if err1 != nil || err2 != nil {
		e.Error(400, nil, "经纬度格式不正确")
		return
	}
	s := service.NewGeocodeService(nil)
	addr, err := s.ReverseWGS84(lng, lat)
	if err != nil {
		e.Error(500, err, err.Error())
		return
	}
	e.OK(addr, "查询成功")
}
