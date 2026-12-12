package apis

import (
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-admin-team/go-admin-core/v2/sdk/api"

	"go-admin/app/biz/dto"
	"go-admin/app/biz/service"
	"go-admin/common/actions"
)

// ManagerApi 小程序管理视图（回收站长 / 站点管理员 / 系统管理员）：只读。
//
// 与 OrderApi 的区别：OrderApi 是回收员视角，强制按 staffId 过滤自己的单；
// 这里按角色圈站点范围——站长是自己直绑站点，另两种角色是全部。
// 写操作（打卡 / 回场结算）不在这套接口里，站长要走工作台才能干活。
type ManagerApi struct {
	api.Api
}

// Dashboard 管理台看板：卡片 + 7/30 日趋势 + 品类占比 + 人员排行 + 最近单。
func (e ManagerApi) Dashboard(c *gin.Context) {
	var req dto.StaffDashboardReq
	if err := e.MakeContext(c).MakeOrm().Bind(&req, binding.Query).Errors; err != nil {
		e.Error(400, err, err.Error())
		return
	}
	op := getStaffOperator(c)
	if !isManagerRole(op.RoleKey) {
		fail(&e.Api, 403, "当前账号没有管理视图权限")
		return
	}

	s := service.StaffDashboardService{}
	if err := e.MakeService(&s.Service).Errors; err != nil {
		e.Error(500, err, err.Error())
		return
	}
	res, err := s.Dashboard(&req, op)
	if err != nil {
		e.Logger.Error(err)
		e.Error(500, err, err.Error())
		return
	}
	ok(&e.Api, res, "ok")
}

// Orders 回收单列表（管理视图，只读）。
func (e ManagerApi) Orders(c *gin.Context) {
	var req dto.AdminOrderPageReq
	if err := e.MakeContext(c).MakeOrm().Bind(&req, binding.Query).Errors; err != nil {
		e.Error(400, err, err.Error())
		return
	}
	op := getStaffOperator(c)
	if !isManagerRole(op.RoleKey) {
		fail(&e.Api, 403, "当前账号没有管理视图权限")
		return
	}

	s := service.AdminService{}
	if err := e.MakeService(&s.Service).Errors; err != nil {
		e.Error(500, err, err.Error())
		return
	}
	// 数据权限传「全部」：真正的范围由 applyOrderScope 按 op.RoleKey 落，
	// 这里再叠一层 sys_role.data_scope 只会把站长的列表又砍成自己的单。
	list, count, err := s.ListOrders(&req, op, &actions.DataPermission{DataScope: actions.DataScopeAll})
	if err != nil {
		handleBizErr(&e.Api, err)
		return
	}
	pageOK(&e.Api, list, int(count), req.GetPageIndex(), req.GetPageSize(), "查询成功")
}

// OrderDetail 单条回收单的明细（只读）。越权单返回 403。
func (e ManagerApi) OrderDetail(c *gin.Context) {
	var req dto.OrderDetailReq
	if err := e.MakeContext(c).MakeOrm().Bind(&req, nil).Errors; err != nil {
		e.Error(400, err, err.Error())
		return
	}
	op := getStaffOperator(c)
	if !isManagerRole(op.RoleKey) {
		fail(&e.Api, 403, "当前账号没有管理视图权限")
		return
	}

	s := service.AdminService{}
	if err := e.MakeService(&s.Service).Errors; err != nil {
		e.Error(500, err, err.Error())
		return
	}
	resp, err := s.Trace(req.OrderId, op)
	if err != nil {
		handleBizErr(&e.Api, err)
		return
	}
	// 管理视图专用：生成天地图静态示意图。失败返回空串，不影响明细返回。
	// 后台 web 走 /api/v1/biz-order/:id/trace，不经这里，不会多一次外部调用。
	resp.StaticMap = service.BuildStaticMap(resp.Order, resp.Loads, resp.Settle)
	ok(&e.Api, resp, "查询成功")
}
