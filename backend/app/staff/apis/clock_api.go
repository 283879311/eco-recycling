package apis

import (
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-admin-team/go-admin-core/v2/sdk/api"
	"go-admin/app/biz/dto"
	"go-admin/app/biz/service"
)

type ClockApi struct {
	api.Api
}

// Load 装车打卡（3.5）
func (e ClockApi) Load(c *gin.Context) {
	err := e.MakeContext(c).MakeOrm().Errors
	if err != nil {
		fail(&e.Api, 500, err.Error())
		return
	}
	driverId := getStaffId(c)
	if driverId == 0 {
		fail(&e.Api, 401, "回收人员身份无效")
		return
	}
	var req dto.LoadReq
	if err := e.Bind(&req, binding.JSON).Errors; err != nil {
		e.Error(400, err, err.Error())
		return
	}
	resp, err := service.NewClockService(e.Orm).Load(driverId, &req)
	if err != nil {
		handleBizErr(&e.Api, err)
		return
	}
	// 供幂等中间件缓存结果（重放时返回同一 data）
	c.Set("idemResult", resp)
	ok(&e.Api, resp, "装车记录成功")
}

// Settle 回场结算（3.6）
func (e ClockApi) Settle(c *gin.Context) {
	var req dto.SettleReq
	err := e.MakeContext(c).MakeOrm().Bind(&req, binding.JSON).Errors
	if err != nil {
		e.Error(400, err, err.Error())
		return
	}
	driverId := getStaffId(c)
	if driverId == 0 {
		fail(&e.Api, 401, "回收人员身份无效")
		return
	}
	var uriReq dto.OrderDetailReq
	if err := e.Bind(&uriReq, nil).Errors; err != nil {
		e.Error(400, err, err.Error())
		return
	}
	resp, err := service.NewClockService(e.Orm).Settle(driverId, uriReq.OrderId, &req)
	if err != nil {
		handleBizErr(&e.Api, err)
		return
	}
	c.Set("idemResult", resp)
	ok(&e.Api, resp, "回场结算成功")
}
