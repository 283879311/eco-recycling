package apis

import (
	"errors"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-admin-team/go-admin-core/v2/jwtauth/user"
	"github.com/go-admin-team/go-admin-core/v2/sdk/api"

	"go-admin/app/biz/dto"
	"go-admin/app/biz/service"
	"go-admin/common/actions"
)

// writeError 把业务错误映射为框架统一响应（HTTP 200 + body.code）。
// ORDER_STATUS_INVALID 用 body.code=409，与回收人员端契约保持一致。
func writeError(e *api.Api, err error) {
	var be *service.BizError
	if errors.As(err, &be) {
		code := 400
		switch be.Code {
		case service.CodeOrderStatusInvalid:
			code = 409
		case service.CodeOrderOutOfScope:
			// 越权访问别的站点的单据，语义上是「无权」，不是参数错。
			code = 403
		}
		e.Error(code, err, be.Msg)
		return
	}
	if errors.Is(err, service.ErrNotFound) {
		e.Error(404, err, "回收单不存在")
		return
	}
	e.Error(500, err, err.Error())
}

// AdminOrderApi 后台回收单接口（录单 / 台账 / 回溯）
type AdminOrderApi struct {
	api.Api
}

// StaffOptions 回收人员远程搜索（录单共用）
// @Summary 回收人员远程搜索
// @Tags 大件垃圾清运-回收单
// @Param keyword query string false "账号或姓名关键字"
// @Router /api/v1/biz-order/staff-options [get]
// @Security Bearer
func (e AdminOrderApi) StaffOptions(c *gin.Context) {
	s := service.AdminService{}
	req := dto.StaffOptionReq{}
	err := e.MakeContext(c).MakeOrm().Bind(&req, binding.Query).MakeService(&s.Service).Errors
	if err != nil {
		e.Error(500, err, err.Error())
		return
	}
	list, err := s.StaffOptions(&req)
	if err != nil {
		writeError(&e.Api, err)
		return
	}
	e.OK(list, "查询成功")
}

// RetiredStaffOptions 旧回收人员下拉路径的下线兜底。
// driver -> staff 改名后该路径已下线，但路由表里仍显式登记：否则请求会落进
// /:id 被当成回收单 ID 解析，返回 500 掩盖真实的服务异常。
// @Summary 已下线接口（回收人员下拉旧路径）
// @Tags 大件垃圾清运-回收单
// @Router /api/v1/biz-order/driver-options [get]
// @Security Bearer
func (e AdminOrderApi) RetiredStaffOptions(c *gin.Context) {
	e.MakeContext(c)
	e.Error(404, nil, "接口已下线，请改用 /api/v1/biz-order/staff-options")
}

// GetPage 台账列表
// @Summary 回收单列表
// @Description 趟次维度台账，含点位数与回场总重
// @Tags 大件垃圾清运-回收单
// @Param orderNo query string false "回收单号"
// @Param staffId query int false "回收人员ID"
// @Param status query int false "状态"
// @Param source query int false "来源"
// @Success 200 {object} response.Response
// @Router /api/v1/biz-order [get]
// @Security Bearer
func (e AdminOrderApi) GetPage(c *gin.Context) {
	s := service.AdminService{}
	req := dto.AdminOrderPageReq{}
	err := e.MakeContext(c).MakeOrm().Bind(&req, binding.Form).MakeService(&s.Service).Errors
	if err != nil {
		e.Logger.Error(err)
		e.Error(500, err, err.Error())
		return
	}
	list, count, err := s.ListOrders(&req, operatorFrom(c), actions.GetPermissionFromContext(c))
	if err != nil {
		writeError(&e.Api, err)
		return
	}
	e.PageOK(list, int(count), req.GetPageIndex(), req.GetPageSize(), "查询成功")
}

// Get 回收单详情（含点位、货物、回场记录与时间线）
// @Summary 回收单详情
// @Tags 大件垃圾清运-回收单
// @Param id path int true "回收单ID"
// @Success 200 {object} response.Response
// @Router /api/v1/biz-order/{id} [get]
// @Security Bearer
func (e AdminOrderApi) Get(c *gin.Context) {
	s := service.AdminService{}
	req := dto.OrderDetailReq{}
	err := e.MakeContext(c).MakeOrm().Bind(&req, nil).MakeService(&s.Service).Errors
	if err != nil {
		// 路径参数不是数字（例如请求了已下线/拼错的静态路径）属请求错误，
		// 报 500 会把客户端问题伪装成服务端故障。
		e.Error(400, err, "回收单 ID 必须为数字")
		return
	}
	resp, err := s.Trace(req.OrderId, operatorFrom(c))
	if err != nil {
		writeError(&e.Api, err)
		return
	}
	e.OK(resp, "查询成功")
}

// Insert 后台录单
// @Summary 后台录单
// @Tags 大件垃圾清运-回收单
// @Accept application/json
// @Param data body dto.CreateOrderReq true "data"
// @Success 200 {object} response.Response
// @Router /api/v1/biz-order [post]
// @Security Bearer
func (e AdminOrderApi) Insert(c *gin.Context) {
	s := service.AdminService{}
	req := dto.CreateOrderReq{}
	err := e.MakeContext(c).MakeOrm().Bind(&req, binding.JSON).MakeService(&s.Service).Errors
	if err != nil {
		e.Logger.Error(err)
		e.Error(500, err, err.Error())
		return
	}
	order, err := s.CreateOrder(&req, user.GetUserId(c))
	if err != nil {
		writeError(&e.Api, err)
		return
	}
	e.OK(order, "创建成功")
}

// UpdateStatus 回收单列表手动改状态
// @Summary 回收单改状态
// @Tags 大件垃圾清运-回收单
// @Accept application/json
// @Product application/json
// @Param data body dto.UpdateOrderStatusReq true "目标状态"
// @Success 200 {object} response.Response
// @Router /api/v1/biz-order/{id}/status [put]
// @Security Bearer
func (e AdminOrderApi) UpdateStatus(c *gin.Context) {
	s := service.AdminService{}
	req := dto.UpdateOrderStatusReq{}
	err := e.MakeContext(c).MakeOrm().Bind(&req, binding.JSON).MakeService(&s.Service).Errors
	if err != nil {
		e.Logger.Error(err)
		e.Error(500, err, err.Error())
		return
	}
	id, ok := parsePathId(c)
	if !ok {
		return
	}
	if err := s.UpdateOrderStatus(int64(id), req.Status, operatorFrom(c)); err != nil {
		writeError(&e.Api, err)
		return
	}
	e.OK(nil, "更新成功")
}

// Trace 回溯时间线
// @Summary 回收单明细
// @Tags 大件垃圾清运-回收单
// @Param id path int true "回收单ID"
// @Success 200 {object} response.Response
// @Router /api/v1/biz-order/{id}/trace [get]
// @Security Bearer
func (e AdminOrderApi) Trace(c *gin.Context) {
	s := service.AdminService{}
	req := dto.OrderDetailReq{}
	err := e.MakeContext(c).MakeOrm().Bind(&req, nil).MakeService(&s.Service).Errors
	if err != nil {
		e.Logger.Error(err)
		e.Error(500, err, err.Error())
		return
	}
	resp, err := s.Trace(req.OrderId, operatorFrom(c))
	if err != nil {
		writeError(&e.Api, err)
		return
	}
	e.OK(resp, "查询成功")
}

// AdminStatApi 统计接口
type AdminStatApi struct {
	api.Api
}

// Summary 三个统计口径 + 补录时间差审计
// @Summary 清运统计
// @Tags 大件垃圾清运-统计
// @Success 200 {object} response.Response
// @Router /api/v1/biz-stat/summary [get]
// @Security Bearer
func (e AdminStatApi) Summary(c *gin.Context) {
	s := service.AdminService{}
	err := e.MakeContext(c).MakeOrm().MakeService(&s.Service).Errors
	if err != nil {
		e.Logger.Error(err)
		e.Error(500, err, err.Error())
		return
	}
	resp, err := s.Summary()
	if err != nil {
		writeError(&e.Api, err)
		return
	}
	e.OK(resp, "查询成功")
}

// Update 后台编辑回收单
// @Summary 编辑回收单
// @Tags 大件垃圾清运-回收单
// @Accept application/json
// @Param data body dto.UpdateOrderReq true "data"
// @Success 200 {object} response.Response
// @Router /api/v1/biz-order/{id} [put]
// @Security Bearer
func (e AdminOrderApi) Update(c *gin.Context) {
	s := service.AdminService{}
	req := dto.UpdateOrderReq{}
	err := e.MakeContext(c).MakeOrm().Bind(&req, binding.JSON).MakeService(&s.Service).Errors
	if err != nil {
		e.Error(500, err, err.Error())
		return
	}
	id, ok := parsePathId(c)
	if !ok {
		return
	}
	if err := s.UpdateOrder(int64(id), &req, operatorFrom(c), actions.GetPermissionFromContext(c)); err != nil {
		writeError(&e.Api, err)
		return
	}
	e.OK(nil, "更新成功")
}

// Settle 后台回场结算：回到分拣站后补拍图片并录入整车总重，录完回收单即完成。
// @Summary 回收单回场结算
// @Tags 大件垃圾清运-回收单
// @Accept application/json
// @Param data body dto.OrderSettleReq true "分拣站、图片、总重量"
// @Success 200 {object} response.Response
// @Router /api/v1/biz-order/{id}/settle [put]
// @Security Bearer
func (e AdminOrderApi) Settle(c *gin.Context) {
	s := service.AdminService{}
	req := dto.OrderSettleReq{}
	err := e.MakeContext(c).MakeOrm().Bind(&req, binding.JSON).MakeService(&s.Service).Errors
	if err != nil {
		e.Error(500, err, err.Error())
		return
	}
	id, ok := parsePathId(c)
	if !ok {
		return
	}
	if err := s.SettleOrder(int64(id), &req, operatorFrom(c), actions.GetPermissionFromContext(c)); err != nil {
		writeError(&e.Api, err)
		return
	}
	e.OK(nil, "回场结算成功")
}

// Delete 批量硬删除回收单：仅全局管理员（rolekey=admin）可用。
// @Summary 硬删除回收单
// @Tags 大件垃圾清运-回收单
// @Param ids query string true "逗号分隔的回收单ID"
// @Success 200 {object} response.Response
// @Router /api/v1/biz-order [delete]
// @Security Bearer
func (e AdminOrderApi) Delete(c *gin.Context) {
	if user.GetRoleName(c) != "admin" {
		e.Error(403, errors.New("forbidden"), "仅全局管理员可删除回收单")
		return
	}
	req := dto.DeleteOrderReq{}
	s := service.AdminService{}
	err := e.MakeContext(c).MakeOrm().Bind(&req, binding.Form).MakeService(&s.Service).Errors
	if err != nil {
		e.Error(500, err, err.Error())
		return
	}
	ids := parseOrderIds(req.Ids)
	if len(ids) == 0 {
		e.Error(400, errors.New("bad ids"), "请选择要删除的回收单")
		return
	}
	if err := s.HardDeleteOrders(ids, operatorFrom(c)); err != nil {
		writeError(&e.Api, err)
		return
	}
	e.OK(nil, "删除成功")
}

// operatorFrom 汇总操作人上下文，供 Service 写审计日志。
func operatorFrom(c *gin.Context) dto.OperatorInfo {
	return dto.OperatorInfo{
		UserId: user.GetUserId(c), UserName: user.GetUserName(c),
		RoleKey: user.GetRoleName(c), IP: c.ClientIP(), URL: c.Request.URL.Path,
	}
}

// parseOrderIds 把 query 里的 "1,2,3" 解析为正整数主键。
func parseOrderIds(raw string) []int64 {
	out := make([]int64, 0)
	for _, part := range strings.Split(raw, ",") {
		v, err := strconv.ParseInt(strings.TrimSpace(part), 10, 64)
		if err == nil && v > 0 {
			out = append(out, v)
		}
	}
	return out
}

// Dashboard 后台首页真实业务看板
// @Summary 首页业务看板
// @Tags 大件垃圾清运-统计
// @Success 200 {object} response.Response
// @Router /api/v1/biz-stat/dashboard [get]
// @Security Bearer
func (e AdminStatApi) Dashboard(c *gin.Context) {
	s := service.AdminService{}
	err := e.MakeContext(c).MakeOrm().MakeService(&s.Service).Errors
	if err != nil {
		e.Logger.Error(err)
		e.Error(500, err, err.Error())
		return
	}
	resp, err := s.DashboardOverview(operatorFrom(c))
	if err != nil {
		writeError(&e.Api, err)
		return
	}
	e.OK(resp, "查询成功")
}
