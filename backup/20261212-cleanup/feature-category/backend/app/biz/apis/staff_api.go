package apis

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-admin-team/go-admin-core/v2/sdk/api"

	"go-admin/app/biz/dto"
	"go-admin/app/biz/service"
	"go-admin/common/actions"
)

// AdminStaffApi 站点设置 · 站点员工维护。
//
// 人员是 sys_user 的受限视图，跨了「用户 + 角色 + 作业单」三张表，
// 超出单表 CRUD，因此不使用泛型 actions，改为显式 Api + Service。
//
// 路径参数统一用 strconv 解析，不走 dto.ObjectById：这里的 Update 同时要读
// JSON body，若再用 ObjectById 绑定一次会与 body 读取抢同一个 reader。
type AdminStaffApi struct {
	api.Api
}

// GetPage 站点员工列表
// @Summary 站点员工列表
// @Tags 大件垃圾清运-站点设置
// @Param username query string false "登录账号"
// @Param nickName query string false "姓名"
// @Param phone query string false "手机号"
// @Param status query string false "状态 2正常 1停用"
// @Success 200 {object} response.Response
// @Router /api/v1/biz-staff [get]
// @Security Bearer
func (e AdminStaffApi) GetPage(c *gin.Context) {
	s := service.BizStaff{}
	req := dto.BizStaffSearch{}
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

	list, count, err := s.GetPage(&req, actions.GetPermissionFromContext(c))
	if err != nil {
		writeError(&e.Api, err)
		return
	}
	e.PageOK(list, int(count), req.GetPageIndex(), req.GetPageSize(), "查询成功")
}

// Get 司机详情
// @Summary 站点员工详情
// @Tags 大件垃圾清运-站点设置
// @Param id path int true "用户ID"
// @Success 200 {object} response.Response
// @Router /api/v1/biz-staff/{id} [get]
// @Security Bearer
func (e AdminStaffApi) Get(c *gin.Context) {
	s := service.BizStaff{}
	err := e.MakeContext(c).MakeOrm().MakeService(&s.Service).Errors
	if err != nil {
		e.Logger.Error(err)
		e.Error(500, err, err.Error())
		return
	}

	id, ok := parsePathId(c)
	if !ok {
		return
	}
	item, err := s.Get(id, actions.GetPermissionFromContext(c))
	if err != nil {
		writeError(&e.Api, err)
		return
	}
	e.OK(item, "查询成功")
}

// Insert 新增司机
// @Summary 新增站点员工
// @Description 账号与初始密码必填；密码落库前走 bcrypt，角色自动设为站点员工
// @Tags 大件垃圾清运-站点设置
// @Accept application/json
// @Success 200 {object} response.Response
// @Router /api/v1/biz-staff [post]
// @Security Bearer
func (e AdminStaffApi) Insert(c *gin.Context) {
	s := service.BizStaff{}
	req := dto.BizStaffControl{}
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

	item, err := s.Insert(&req)
	if err != nil {
		writeError(&e.Api, err)
		return
	}
	e.OK(item, "创建成功")
}

// Update 修改司机
// @Summary 修改站点员工
// @Description 登录账号与角色不可改；password 留空表示不修改密码
// @Tags 大件垃圾清运-站点设置
// @Param id path int true "用户ID"
// @Accept application/json
// @Success 200 {object} response.Response
// @Router /api/v1/biz-staff/{id} [put]
// @Security Bearer
func (e AdminStaffApi) Update(c *gin.Context) {
	s := service.BizStaff{}
	body := dto.BizStaffControl{}
	err := e.MakeContext(c).
		MakeOrm().
		Bind(&body, binding.JSON).
		MakeService(&s.Service).
		Errors
	if err != nil {
		e.Logger.Error(err)
		e.Error(500, err, err.Error())
		return
	}

	id, ok := parsePathId(c)
	if !ok {
		return
	}
	if err := s.Update(id, &body, actions.GetPermissionFromContext(c)); err != nil {
		writeError(&e.Api, err)
		return
	}
	e.OK(nil, "更新成功")
}

// Remove 删除站点员工
// @Summary 删除站点员工
// @Description 员工仍有未完成作业单（待装车/作业中）时拒绝删除，需改为停用
// @Tags 大件垃圾清运-站点设置
// @Param id path int true "用户ID"
// @Success 200 {object} response.Response
// @Router /api/v1/biz-staff/{id} [delete]
// @Security Bearer
func (e AdminStaffApi) Remove(c *gin.Context) {
	s := service.BizStaff{}
	err := e.MakeContext(c).MakeOrm().MakeService(&s.Service).Errors
	if err != nil {
		e.Logger.Error(err)
		e.Error(500, err, err.Error())
		return
	}

	id, ok := parsePathId(c)
	if !ok {
		return
	}
	if err := s.Remove(id, actions.GetPermissionFromContext(c)); err != nil {
		writeError(&e.Api, err)
		return
	}
	e.OK(nil, "删除成功")
}

// RemoveBatch 批量删除员工
// @Summary 批量删除员工
// @Description 选中的员工中任一个有未完成作业单时整批拒绝，需改为停用
// @Tags 大件垃圾清运-站点设置
// @Accept application/json
// @Success 200 {object} response.Response
// @Router /api/v1/biz-staff [delete]
// @Security Bearer
func (e AdminStaffApi) RemoveBatch(c *gin.Context) {
	s := service.BizStaff{}
	body := dto.BizStaffByIds{}
	err := e.MakeContext(c).
		MakeOrm().
		Bind(&body, binding.JSON).
		MakeService(&s.Service).
		Errors
	if err != nil {
		e.Logger.Error(err)
		e.Error(500, err, err.Error())
		return
	}

	if err := s.RemoveBatch(body.Ids, actions.GetPermissionFromContext(c)); err != nil {
		writeError(&e.Api, err)
		return
	}
	e.OK(nil, "删除成功")
}

// UpdateStatus 切换员工状态
// @Summary 员工状态切换
// @Description 2正常 1停用；停用后该账号无法再登录司机端
// @Tags 大件垃圾清运-站点设置
// @Param id path int true "用户ID"
// @Accept application/json
// @Success 200 {object} response.Response
// @Router /api/v1/biz-staff/{id}/status [put]
// @Security Bearer
func (e AdminStaffApi) UpdateStatus(c *gin.Context) {
	s := service.BizStaff{}
	body := dto.BizStaffStatus{}
	err := e.MakeContext(c).
		MakeOrm().
		Bind(&body, binding.JSON).
		MakeService(&s.Service).
		Errors
	if err != nil {
		e.Logger.Error(err)
		e.Error(500, err, err.Error())
		return
	}

	id, ok := parsePathId(c)
	if !ok {
		return
	}
	if err := s.UpdateStatus(id, body.Status, actions.GetPermissionFromContext(c)); err != nil {
		writeError(&e.Api, err)
		return
	}
	e.OK(nil, "更新成功")
}

// parsePathId 解析 /:id。解析失败时直接写响应并返回 false，调用方立即返回。
func parsePathId(c *gin.Context) (int, bool) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(200, gin.H{"code": 400, "msg": "参数错误：id 必须是正整数", "data": nil})
		return 0, false
	}
	return id, true
}
