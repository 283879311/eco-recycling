package apis

import (
	"encoding/json"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	jwt "github.com/go-admin-team/go-admin-core/v2/jwtauth"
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

	list, count, err := s.GetPage(&req, actions.GetPermissionFromContext(c), requestOperator(c))
	if err != nil {
		writeError(&e.Api, err)
		return
	}
	e.PageOK(list, int(count), req.GetPageIndex(), req.GetPageSize(), "查询成功")
}

// RoleOptions 员工角色下拉
// @Summary 员工角色下拉
// @Description 只返回「可分配为公司员工且已启用」的角色（sys_role.is_staff=1 AND status=2）
// @Tags 大件垃圾清运-站点设置
// @Success 200 {object} response.Response
// @Router /api/v1/biz-staff/role-options [get]
// @Security Bearer
func (e AdminStaffApi) RoleOptions(c *gin.Context) {
	s := service.BizStaff{}
	err := e.MakeContext(c).MakeOrm().MakeService(&s.Service).Errors
	if err != nil {
		e.Logger.Error(err)
		e.Error(500, err, err.Error())
		return
	}
	list, err := s.RoleOptions()
	if err != nil {
		writeError(&e.Api, err)
		return
	}
	e.OK(list, "查询成功")
}

// Get 回收人员详情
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
	item, err := s.Get(id, actions.GetPermissionFromContext(c), requestOperator(c))
	if err != nil {
		writeError(&e.Api, err)
		return
	}
	e.OK(item, "查询成功")
}

// Insert 新增回收人员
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

	item, err := s.Insert(&req, requestOperator(c))
	if err != nil {
		writeError(&e.Api, err)
		return
	}
	e.OK(item, "创建成功")
}

// Update 修改回收人员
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
	if err := s.Update(id, &body, actions.GetPermissionFromContext(c), requestOperator(c)); err != nil {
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
	if err := s.Remove(id, actions.GetPermissionFromContext(c), requestOperator(c)); err != nil {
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

	if err := s.RemoveBatch(body.Ids, actions.GetPermissionFromContext(c), requestOperator(c)); err != nil {
		writeError(&e.Api, err)
		return
	}
	e.OK(nil, "删除成功")
}

// UpdateStatus 切换员工状态
// @Summary 员工状态切换
// @Description 2正常 1停用；停用后该账号无法再登录回收人员端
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
	if err := s.UpdateStatus(id, body.Status, actions.GetPermissionFromContext(c), requestOperator(c)); err != nil {
		writeError(&e.Api, err)
		return
	}
	e.OK(nil, "更新成功")
}

// Audit 审核微信自助注册的回收员：通过时绑定归属站点，驳回时记录原因。
// 审核不通过/驳回后，该账号仍可登录小程序，但业务接口被审核中间件拦住。
func (e AdminStaffApi) Audit(c *gin.Context) {
	s := service.BizStaff{}
	body := dto.BizStaffAudit{}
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
	if err := s.Audit(id, &body, requestOperator(c), actions.GetPermissionFromContext(c)); err != nil {
		writeError(&e.Api, err)
		return
	}
	if body.Approve {
		e.OK(nil, "已通过审核")
		return
	}
	e.OK(nil, "已驳回")
}

// requestOperator 从后台 JWT 取出本次请求的操作者身份。
//
// 为什么不从 actions.DataPermission 取：settings.yml 的 enabledp 为 false 时，
// PermissionAction 直接塞一个零值 DataPermission 进去，UserId / RoleId 全是 0，
// 结果是所有范围判断都失效。数据权限关掉，不等于「谁都能操作」，所以身份
// 改从 token 里取——鉴权中间件已经按 rolekey 放行过一次，token 里的 rolekey
// 就是本次请求的判定依据。
func requestOperator(c *gin.Context) service.AuditOperator {
	claims := jwt.ExtractClaims(c)
	op := service.AuditOperator{}
	switch v := claims[jwt.IdentityKey].(type) {
	case float64:
		op.UserId = int(v)
	case int64:
		op.UserId = int(v)
	case int:
		op.UserId = v
	case json.Number:
		if n, err := strconv.Atoi(string(v)); err == nil {
			op.UserId = n
		}
	}
	if rk, ok := claims["rolekey"].(string); ok {
		op.RoleKey = rk
	}
	return op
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
