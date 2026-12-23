package apis

import (
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-admin-team/go-admin-core/v2/sdk/api"
	"go-admin/app/biz/dto"
	bizModels "go-admin/app/biz/models"
	"go-admin/app/biz/service"
)

type OrderApi struct {
	api.Api
}

// List 回收单列表（3.2）
//
// 普通回收员按 staff_id 只看自己的单；管理角色切到工作台视图时，
// 「待装车回收单」（status=10）放宽为数据范围内的全量待装车单，供其认领后
// 参与现场回收；进行中趟次（status=20）等其余查询仍只看自己名下。
func (e OrderApi) List(c *gin.Context) {
	var req dto.OrderListReq
	err := e.MakeContext(c).MakeOrm().Bind(&req, binding.Query).Errors
	if err != nil {
		e.Error(400, err, err.Error())
		return
	}
	staffId := getStaffId(c)
	if staffId == 0 {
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
	svc := service.NewOrderService(e.Orm)
	var list []bizModels.BizOrder
	var total int64
	if isManagerRole(staffRoleKey(c)) && req.Status != nil && *req.Status == bizModels.OrderStatusPending {
		list, total, err = svc.ListPendingForManager(getStaffOperator(c), req)
	} else {
		list, total, err = svc.ListByStaff(staffId, req)
	}
	if err != nil {
		e.Error(500, err, err.Error())
		return
	}
	pageOK(&e.Api, list, int(total), page, size, "查询成功")
}

// Claim 认领待装车回收单（管理角色切到工作台后参与现场回收）。
//
// 管理角色在工作台能看到数据范围内的全部待装车单；点选一张时先认领到自己
// 名下，之后的装车打卡、回场结算才通过归属校验。只允许认领待装车（10）的
// 单据，已收运中/已完成/已取消的单不允许改派。
func (e OrderApi) Claim(c *gin.Context) {
	if err := e.MakeContext(c).MakeOrm().Errors; err != nil {
		fail(&e.Api, 500, err.Error())
		return
	}
	staffId := getStaffId(c)
	if staffId == 0 {
		fail(&e.Api, 401, "回收人员身份无效")
		return
	}
	if !isManagerRole(staffRoleKey(c)) {
		fail(&e.Api, 403, "只有管理角色可以认领回收单")
		return
	}
	var uriReq dto.OrderDetailReq
	if err := e.Bind(&uriReq, nil).Errors; err != nil {
		e.Error(400, err, err.Error())
		return
	}
	err := service.NewOrderService(e.Orm).Claim(uriReq.OrderId, staffId, getStaffOperator(c))
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			fail(&e.Api, 404, "回收单不存在")
			return
		}
		handleBizErr(&e.Api, err)
		return
	}
	ok(&e.Api, nil, "认领成功")
}

// Detail 回收单详情（3.3）
func (e OrderApi) Detail(c *gin.Context) {
	var req dto.OrderDetailReq
	err := e.MakeContext(c).MakeOrm().Bind(&req, nil).Errors
	if err != nil {
		e.Error(400, err, err.Error())
		return
	}
	staffId := getStaffId(c)
	if staffId == 0 {
		fail(&e.Api, 401, "回收人员身份无效")
		return
	}
	order, loads, settle, err := service.NewOrderService(e.Orm).GetDetail(staffId, req.OrderId)
	if err != nil {
		if err == service.ErrNotFound {
			fail(&e.Api, 404, "回收单不存在")
		} else {
			e.Error(500, err, err.Error())
		}
		return
	}
	ok(&e.Api, gin.H{"order": order, "loadRecords": loads, "settleRecord": settle}, "查询成功")
}
