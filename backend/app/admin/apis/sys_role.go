package apis

import (
	"errors"
	"fmt"
	"go-admin/common/global"
	"net/http"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-admin-team/go-admin-core/v2/sdk"
	"go-admin/app/admin/models"

	"github.com/gin-gonic/gin"
	"github.com/go-admin-team/go-admin-core/v2/jwtauth/user"
	_ "github.com/go-admin-team/go-admin-core/v2/response"
	"github.com/go-admin-team/go-admin-core/v2/sdk/api"

	"go-admin/app/admin/service"
	"go-admin/app/admin/service/dto"
)

type SysRole struct {
	api.Api
}

// GetPage
// @Summary 角色列表数据
// @Description Get JSON
// @Tags 角色/Role
// @Param roleName query string false "roleName"
// @Param status query string false "status"
// @Param roleKey query string false "roleKey"
// @Param pageSize query int false "页条数"
// @Param pageIndex query int false "页码"
// @Success 200 {object} response.Response "{"code": 200, "data": [...]}"
// @Router /api/v1/role [get]
// @Security Bearer
func (e SysRole) GetPage(c *gin.Context) {
	s := service.SysRole{}
	req := dto.SysRoleGetPageReq{}
	err := e.MakeContext(c).
		MakeOrm().
		Bind(&req, binding.Form).
		MakeService(&s.Service).
		Errors
	if err != nil {
		e.Logger.Error(err)
		e.Error(500, err, err.Error())
		return
	}

	list := make([]models.SysRole, 0)
	var count int64

	err = s.GetPage(&req, &list, &count)
	if err != nil {
		e.Error(500, err, "查询失败")
		return
	}

	e.PageOK(list, int(count), req.GetPageIndex(), req.GetPageSize(), "查询成功")
}

// Get
// @Summary 获取Role数据
// @Description 获取JSON
// @Tags 角色/Role
// @Param roleId path string false "roleId"
// @Success 200 {object} response.Response "{"code": 200, "data": [...]}"
// @Router /api/v1/role/{id} [get]
// @Security Bearer
func (e SysRole) Get(c *gin.Context) {
	s := service.SysRole{}
	req := dto.SysRoleGetReq{}
	err := e.MakeContext(c).
		MakeOrm().
		Bind(&req, nil).
		MakeService(&s.Service).
		Errors
	if err != nil {
		e.Logger.Error(err)
		e.Error(500, err, fmt.Sprintf(" %s ", err.Error()))
		return
	}

	var object models.SysRole

	err = s.Get(&req, &object)
	if err != nil {
		e.Error(http.StatusUnprocessableEntity, err, "查询失败")
		return
	}

	e.OK(object, "查询成功")
}

// Insert
// @Summary 创建角色
// @Description 获取JSON
// @Tags 角色/Role
// @Accept  application/json
// @Product application/json
// @Param data body dto.SysRoleInsertReq true "data"
// @Success 200 {object} response.Response "{"code": 200, "data": [...]}"
// @Router /api/v1/role [post]
// @Security Bearer
func (e SysRole) Insert(c *gin.Context) {
	s := service.SysRole{}
	req := dto.SysRoleInsertReq{}
	err := e.MakeContext(c).
		MakeOrm().
		Bind(&req, binding.JSON).
		MakeService(&s.Service).
		Errors
	if err != nil {
		e.Logger.Error(err)
		e.Error(500, err, err.Error())
		return
	}

	// 设置创建人
	req.CreateBy = user.GetUserId(c)
	if req.Status == "" {
		req.Status = "2"
	}
	// 数据范围的校验在 vd（$ 只允许 1..5）：api.Bind 无条件跑 vd，空串和非法值
	// 在这里之前就被拒了，所以这里不再重复判断——重复的判断永远不会执行，
	// 只会让人误以为有两道防线。编辑方向见 Update，那里用的是显式校验。
	// 员工属性两个开关属于写入口约束，必须在落库前拦掉：脏数据一旦写进去，
	// 员工管理的角色下拉会把 admin 之类的系统角色也列出来。
	if msg := validateRoleStaffFlags(req.RoleKey, req.Admin, req.IsStaff, req.NeedStation); msg != "" {
		e.Error(http.StatusBadRequest, fmt.Errorf("%s", msg), msg)
		return
	}
	cb := sdk.Runtime.GetCasbinByTenant(c.Request.Host)
	err = s.Insert(&req, cb)
	if err != nil {
		e.Logger.Error(err)
		e.Error(500, err, "创建失败,"+err.Error())
		return
	}
	_, err = global.LoadPolicy(c)
	if err != nil {
		e.Logger.Error(err)
		e.Error(500, err, "创建失败,"+err.Error())
		return
	}
	e.OK(req.GetId(), "创建成功")
}

// Update 修改用户角色
// @Summary 修改用户角色
// @Description 获取JSON
// @Tags 角色/Role
// @Accept  application/json
// @Product application/json
// @Param data body dto.SysRoleUpdateReq true "body"
// @Success 200 {object} response.Response "{"code": 200, "data": [...]}"
// @Router /api/v1/role/{id} [put]
// @Security Bearer
func (e SysRole) Update(c *gin.Context) {
	s := service.SysRole{}
	req := dto.SysRoleUpdateReq{}
	err := e.MakeContext(c).
		MakeOrm().
		Bind(&req, nil, binding.JSON).
		MakeService(&s.Service).
		Errors
	if err != nil {
		e.Logger.Error(err)
		e.Error(500, err, err.Error())
		return
	}
	cb := sdk.Runtime.GetCasbinByTenant(c.Request.Host)

	req.SetUpdateBy(user.GetUserId(c))

	// roleKey 为空时用库里的值兜底。两个原因：一是 Generate 会无条件覆盖
	// role_key，漏传就会把它清空；二是下面判断「是不是系统管理员角色」时
	// 需要真实的 role_key，否则 admin 能被改成员工角色。
	if req.RoleKey == "" {
		var cur models.SysRole
		if qerr := e.Orm.First(&cur, req.RoleId).Error; qerr == nil {
			req.RoleKey = cur.RoleKey
		}
	}
	if msg := validateRoleStaffFlags(req.RoleKey, req.Admin, req.IsStaff, req.NeedStation); msg != "" {
		e.Error(http.StatusBadRequest, fmt.Errorf("%s", msg), msg)
		return
	}

	// dataScope 是权限边界：nil（字段没提交 / 传了 null）表示保留库里原值，
	// 非 nil 就必须是 1..5。空串在这里被 400 掉，绝不兜底成 "1"。
	if req.DataScope != nil {
		if verr := dto.ValidateDataScopeValue(*req.DataScope); verr != nil {
			e.Error(http.StatusBadRequest, verr, verr.Error())
			return
		}
	}
	err = s.Update(&req, cb)
	if err != nil {
		e.Logger.Error(err)
		// 停用被拒必须回给前端：不回就等于点了保存什么也没发生，
		// 页面还显示成功，现场只会以为「改不动」。
		var inUse *service.RoleInUseError
		if errors.As(err, &inUse) {
			e.Error(400, err, inUse.Error())
			return
		}
		e.Error(500, err, "更新失败,"+err.Error())
		return
	}

	_, err = global.LoadPolicy(c)
	if err != nil {
		e.Logger.Error(err)
		e.Error(500, err, "更新失败,"+err.Error())
		return
	}

	e.OK(req.GetId(), "更新成功")
}

// Delete
// @Summary 删除用户角色
// @Description 删除数据
// @Tags 角色/Role
// @Param data body dto.SysRoleDeleteReq true "body"
// @Success 200 {object} response.Response "{"code": 200, "data": [...]}"
// @Router /api/v1/role [delete]
// @Security Bearer
func (e SysRole) Delete(c *gin.Context) {
	s := new(service.SysRole)
	req := dto.SysRoleDeleteReq{}
	err := e.MakeContext(c).
		MakeOrm().
		Bind(&req, binding.JSON).
		MakeService(&s.Service).
		Errors
	if err != nil {
		e.Logger.Error(err)
		e.Error(500, err, fmt.Sprintf("删除角色 %v 失败，\r\n失败信息 %s", req.Ids, err.Error()))
		return
	}

	cb := sdk.Runtime.GetCasbinByTenant(c.Request.Host)
	err = s.Remove(&req, cb)
	if err != nil {
		e.Logger.Error(err)
		// 角色仍被员工引用属于业务规则不满足，返回 400 让前端原样提示；
		// 500 会被当成服务端故障，管理员只会反复重试。
		var inUse *service.RoleInUseError
		if errors.As(err, &inUse) {
			e.Error(400, err, inUse.Error())
			return
		}
		e.Error(500, err, "")
		return
	}

	e.OK(req.GetId(), fmt.Sprintf("删除角色角色 %v 状态成功！", req.GetId()))
}

// Update2Status 修改用户角色状态
// @Summary 修改用户角色
// @Description 获取JSON
// @Tags 角色/Role
// @Accept  application/json
// @Product application/json
// @Param data body dto.UpdateStatusReq true "body"
// @Success 200 {object} response.Response "{"code": 200, "data": [...]}"
// @Router /api/v1/role-status/{id} [put]
// @Security Bearer
func (e SysRole) Update2Status(c *gin.Context) {
	s := service.SysRole{}
	req := dto.UpdateStatusReq{}
	err := e.MakeContext(c).
		MakeOrm().
		Bind(&req, binding.JSON, nil).
		MakeService(&s.Service).
		Errors
	if err != nil {
		e.Logger.Error(err)
		e.Error(500, err, fmt.Sprintf("更新角色状态失败，失败原因：%s ", err.Error()))
		return
	}
	req.SetUpdateBy(user.GetUserId(c))
	err = s.UpdateStatus(&req)
	if err != nil {
		var inUse *service.RoleInUseError
		if errors.As(err, &inUse) {
			e.Error(400, err, inUse.Error())
			return
		}
		e.Error(500, err, fmt.Sprintf("更新角色状态失败，失败原因：%s ", err.Error()))
		return
	}
	e.OK(req.GetId(), fmt.Sprintf("更新角色 %v 状态成功！", req.GetId()))
}

// Update2DataScope 更新角色数据权限
// @Summary 更新角色数据权限
// @Description 获取JSON
// @Tags 角色/Role
// @Accept  application/json
// @Product application/json
// @Param data body dto.RoleDataScopeReq true "body"
// @Success 200 {object} response.Response "{"code": 200, "data": [...]}"
// @Router /api/v1/role-status/{id} [put]
// @Security Bearer
func (e SysRole) Update2DataScope(c *gin.Context) {
	s := service.SysRole{}
	req := dto.RoleDataScopeReq{}
	err := e.MakeContext(c).
		MakeOrm().
		Bind(&req, binding.JSON, nil).
		MakeService(&s.Service).
		Errors
	if err != nil {
		e.Logger.Error(err)
		e.Error(500, err, err.Error())
		return
	}
	data := &models.SysRole{
		RoleId:    req.RoleId,
		DataScope: req.DataScope,
		DeptIds:   req.DeptIds,
	}
	data.UpdateBy = user.GetUserId(c)
	err = s.UpdateDataScope(&req).Error
	if err != nil {
		e.Error(500, err, fmt.Sprintf("更新角色数据权限失败！错误详情：%s", err.Error()))
		return
	}
	e.OK(nil, "操作成功")
}

// validateRoleStaffFlags 校验角色的「员工属性」两个开关，返回空字符串表示通过。
//
// 这两个开关决定角色能否出现在员工管理的角色下拉里、以及新建员工时是否必须
// 绑站点，属于写入口的数据约束，所以在保存前校验，而不是等脏数据落库后再清洗：
//
//   - 只接受 0/1：前端漏传时是 0，传别的值说明调用方理解错了语义；
//   - 系统管理员（admin 角色或 admin 开关）不能作为员工角色：一旦被标成
//     is_staff=1，员工管理里就能新建管理员账号，等于绕开了用户管理页；
//   - needStation=1 必须 isStaff=1：不参与员工管理的角色谈「必须绑站点」
//     没有意义，两者同时为真是矛盾数据。
func validateRoleStaffFlags(roleKey string, isAdmin bool, isStaff, needStation int) string {
	if isStaff != 0 && isStaff != 1 {
		return "isStaff 只能为 0 或 1"
	}
	if needStation != 0 && needStation != 1 {
		return "needStation 只能为 0 或 1"
	}
	if roleKey == "admin" || isAdmin {
		if isStaff != 0 || needStation != 0 {
			return "系统管理员角色不能作为员工角色，也不能绑定归属站点"
		}
	}
	if needStation == 1 && isStaff != 1 {
		return "要求绑定站点的角色，必须同时标记为「可作为员工角色」"
	}
	return ""
}
