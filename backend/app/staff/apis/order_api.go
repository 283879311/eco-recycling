package apis

import (
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-admin-team/go-admin-core/v2/sdk/api"
	"go-admin/app/biz/dto"
	"go-admin/app/biz/service"
)

type OrderApi struct {
	api.Api
}

// List 作业单列表（3.2）
func (e OrderApi) List(c *gin.Context) {
	var req dto.OrderListReq
	err := e.MakeContext(c).MakeOrm().Bind(&req, binding.Query).Errors
	if err != nil {
		e.Error(400, err, err.Error())
		return
	}
	driverId := getStaffId(c)
	if driverId == 0 {
		fail(&e.Api, 401, "回收人员身份无效")
		return
	}
	page, size := req.Page, req.PageSize
	if page <= 0 {
		page = 1
	}
	if size <= 0 {
		size = 20
	}
	if size > 100 {
		size = 100
	}
	req.Page, req.PageSize = page, size
	list, total, err := service.NewOrderService(e.Orm).ListByDriver(driverId, req)
	if err != nil {
		e.Error(500, err, err.Error())
		return
	}
	pageOK(&e.Api, list, int(total), page, size, "查询成功")
}

// Detail 作业单详情（3.3）
func (e OrderApi) Detail(c *gin.Context) {
	var req dto.OrderDetailReq
	err := e.MakeContext(c).MakeOrm().Bind(&req, nil).Errors
	if err != nil {
		e.Error(400, err, err.Error())
		return
	}
	driverId := getStaffId(c)
	if driverId == 0 {
		fail(&e.Api, 401, "回收人员身份无效")
		return
	}
	order, loads, settle, err := service.NewOrderService(e.Orm).GetDetail(driverId, req.OrderId)
	if err != nil {
		if err == service.ErrNotFound {
			fail(&e.Api, 404, "作业单不存在")
		} else {
			e.Error(500, err, err.Error())
		}
		return
	}
	ok(&e.Api, gin.H{"order": order, "loadRecords": loads, "settleRecord": settle}, "查询成功")
}
