package apis

import (
	"errors"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-admin-team/go-admin-core/v2/sdk/api"

	"go-admin/app/biz/service"
	"go-admin/common/middleware"
)

// LocationApi 定位辅助（回收人员端）。
//
// 只做「坐标 → 文字地址」一件事。地图服务的 tk 只存在服务端配置里，
// 小程序不需要、也不应该持有任何密钥——包体可被反编译，密钥进包即公开。
//
// 逆编码是「锦上添花」不是前置条件：没配 tk、上游超时、配额用尽，都返回空地址
// 让前端退回显示坐标，打卡照常可以提交（坐标才是业务必需的那一份数据）。
type LocationApi struct {
	api.Api
}

// Reverse 逆地理编码（GCJ-02 坐标 → 文字地址）
//
// 入参用 GET + query 与本项目其它回收人员端只读接口保持一致（官方文档那套 POST + body
// 是给第三方对接用的，这边不跟）。
//
// @Summary 逆地址解析
// @Description 把 GCJ-02 坐标解析成文字地址；未配置 tk 或上游失败时返回空地址，不阻断打卡
// @Tags 大件垃圾清运-回收人员端
// @Success 200 {object} response.Response
// @Router /app/staff/location/reverse [get]
// @Security Bearer
func (e LocationApi) Reverse(c *gin.Context) {
	err := e.MakeContext(c).MakeOrm().Errors
	if err != nil {
		fail(&e.Api, 500, err.Error())
		return
	}

	var req struct {
		Lng float64 `form:"lng"`
		Lat float64 `form:"lat"`
	}
	if err := e.Bind(&req, binding.Query).Errors; err != nil {
		e.Error(400, err, err.Error())
		return
	}

	addr, err := service.NewGeocodeService(middleware.GetStaffRedis()).
		Reverse(getStaffId(c), req.Lng, req.Lat)
	if err != nil {
		// 限流要明确告诉回收人员，不能静默降级——否则他会以为定位功能坏了，继续连点
		if errors.Is(err, service.ErrGeoRateLimited) {
			fail(&e.Api, 429, err.Error())
			return
		}
		fail(&e.Api, 500, err.Error())
		return
	}
	ok(&e.Api, addr, "查询成功")
}

// Nearby 周边地址候选（回收人员端「选择附近地址」）
//
// 逆编码只会给出「最近的那一个点位」，坐标一偏就落到隔壁停车场——实测坐标偏
// 500m 就会换到别的小区。而回收人员本人一眼能认出自己在哪，所以把周边候选列出来
// 让他点，比让算法猜可靠得多。
//
// 不传 keyword 时后端并发搜「小区」+「停车场」（回收人员装货点大多落在这两类），
// 合并去重后严格按距离升序返回，不做类型分组。传了 keyword 就只搜该词。
//
// @Summary 周边地址候选
// @Description 以 GCJ-02 坐标为中心返回附近地点，按距离升序混排，供回收人员纠正定位
// @Success 200 {object} response.Response
// @Router /app/staff/location/nearby [get]
// @Security Bearer
func (e LocationApi) Nearby(c *gin.Context) {
	err := e.MakeContext(c).MakeOrm().Errors
	if err != nil {
		fail(&e.Api, 500, err.Error())
		return
	}

	var req struct {
		Lng     float64 `form:"lng"`
		Lat     float64 `form:"lat"`
		Radius  int     `form:"radius"`
		Keyword string  `form:"keyword"`
	}
	if err := e.Bind(&req, binding.Query).Errors; err != nil {
		e.Error(400, err, err.Error())
		return
	}
	if req.Lng == 0 || req.Lat == 0 {
		e.Error(400, nil, "经纬度不能为空")
		return
	}

	// 关键词：用户输入了就用他的，没输入走默认组合
	keywords := []string{service.GeoNearbyKeywordDefault, "停车场"}
	if kw := strings.TrimSpace(req.Keyword); kw != "" {
		keywords = []string{kw}
	}

	list, err := service.NewGeocodeService(middleware.GetStaffRedis()).
		SearchNearby(getStaffId(c), req.Lng, req.Lat, req.Radius, 20, keywords)
	if err != nil {
		if errors.Is(err, service.ErrGeoRateLimited) {
			fail(&e.Api, 429, err.Error())
			return
		}
		fail(&e.Api, 500, err.Error())
		return
	}
	ok(&e.Api, list, "查询成功")
}
