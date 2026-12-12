package apis

import (
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-admin-team/go-admin-core/v2/sdk/api"

	"go-admin/app/biz/service"
	"go-admin/common/middleware"
)

// LocationApi 定位辅助（司机端）。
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
// 入参用 GET + query 与本项目其它司机端只读接口保持一致（官方文档那套 POST + body
// 是给第三方对接用的，这边不跟）。
//
// @Summary 逆地址解析
// @Description 把 GCJ-02 坐标解析成文字地址；未配置 tk 或上游失败时返回空地址，不阻断打卡
// @Tags 大件垃圾清运-司机端
// @Success 200 {object} response.Response
// @Router /app/driver/location/reverse [get]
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

	addr, err := service.NewGeocodeService(middleware.GetDriverRedis()).
		Reverse(getDriverId(c), req.Lng, req.Lat)
	if err != nil {
		// 限流要明确告诉司机，不能静默降级——否则他会以为定位功能坏了，继续连点
		if errors.Is(err, service.ErrGeoRateLimited) {
			fail(&e.Api, 429, err.Error())
			return
		}
		fail(&e.Api, 500, err.Error())
		return
	}
	ok(&e.Api, addr, "查询成功")
}
