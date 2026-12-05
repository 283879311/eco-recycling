package apis

import (
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-admin-team/go-admin-core/v2/jwtauth/user"
	"github.com/go-admin-team/go-admin-core/v2/sdk/api"

	"go-admin/app/biz/dto"
	"go-admin/app/biz/service"
)

// AdminGoodsCategoryApi 货物分类设置（分类树 + 服务类型）。
//
// 分类是树：层级由父节点推导、删除要看子节点、列表要按父归组，
// 这些都超出单表 CRUD，所以不走 common/actions 泛型，改为显式 Api + Service。
//
// 服务类型是运营自己维护的一组名字（可增删改），单独一张表，
// 分类行引用它的 id；删类型前要确认没有分类还在用。
type AdminGoodsCategoryApi struct {
	api.Api
}

// Tree 分类树
// @Summary 货物分类树
// @Description 按 pid 归组的完整分类树；命中筛选的节点会连同其祖先一起返回
// @Tags 大件垃圾清运-货物分类
// @Param name query string false "分类名"
// @Param serviceTypeId query int false "服务类型ID"
// @Param type query int false "计算方式 1积分/kg 2积分/次 3金额/kg 4金额/次"
// @Param status query int false "状态 1启用 0停用"
// @Success 200 {object} response.Response
// @Router /api/v1/biz-goods-category/tree [get]
// @Security Bearer
func (e AdminGoodsCategoryApi) Tree(c *gin.Context) {
	s := service.GoodsCategoryService{}
	req := dto.BizGoodsCategorySearch{}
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

	list, err := s.Tree(req)
	if err != nil {
		writeError(&e.Api, err)
		return
	}
	e.OK(list, "查询成功")
}

// Insert 新增分类
// @Summary 新增货物分类
// @Description 层级由服务端按上级分类推导；上级分类不存在或超出层级上限会被拒绝
// @Tags 大件垃圾清运-货物分类
// @Accept application/json
// @Success 200 {object} response.Response
// @Router /api/v1/biz-goods-category [post]
// @Security Bearer
func (e AdminGoodsCategoryApi) Insert(c *gin.Context) {
	s := service.GoodsCategoryService{}
	req := dto.BizGoodsCategoryControl{}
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

	id, err := s.Create(req, user.GetUserId(c))
	if err != nil {
		writeError(&e.Api, err)
		return
	}
	e.OK(id, "创建成功")
}

// Update 修改分类
// @Summary 修改货物分类
// @Description 换上级时整棵子树的层级一起挪；会导致子分类超出层级上限时会被拒绝
// @Tags 大件垃圾清运-货物分类
// @Param id path int true "分类ID"
// @Accept application/json
// @Success 200 {object} response.Response
// @Router /api/v1/biz-goods-category/{id} [put]
// @Security Bearer
func (e AdminGoodsCategoryApi) Update(c *gin.Context) {
	id, ok := parsePathId(c)
	if !ok {
		return
	}
	s := service.GoodsCategoryService{}
	req := dto.BizGoodsCategoryControl{}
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

	if err := s.Update(id, req, user.GetUserId(c)); err != nil {
		writeError(&e.Api, err)
		return
	}
	e.OK(id, "更新成功")
}

// Remove 删除分类
// @Summary 删除货物分类
// @Description 批量删除；选中项里只要还有子分类，整批拒绝
// @Tags 大件垃圾清运-货物分类
// @Accept application/json
// @Success 200 {object} response.Response
// @Router /api/v1/biz-goods-category [delete]
// @Security Bearer
func (e AdminGoodsCategoryApi) Remove(c *gin.Context) {
	s := service.GoodsCategoryService{}
	req := dto.BizGoodsCategoryById{}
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

	ids := req.Ids
	if len(ids) == 0 && req.Id != 0 {
		ids = append(ids, req.Id)
	}
	if err := s.Remove(ids); err != nil {
		writeError(&e.Api, err)
		return
	}
	e.OK(nil, "删除成功")
}

// ServiceTypeList 服务类型列表
// @Summary 服务类型列表
// @Description 全部服务类型（含停用），供「服务类型管理」弹窗使用
// @Tags 大件垃圾清运-货物分类
// @Success 200 {object} response.Response
// @Router /api/v1/biz-goods-service-type [get]
// @Security Bearer
func (e AdminGoodsCategoryApi) ServiceTypeList(c *gin.Context) {
	s := service.GoodsCategoryService{}
	err := e.MakeContext(c).MakeOrm().MakeService(&s.Service).Errors
	if err != nil {
		e.Logger.Error(err)
		e.Error(500, err, err.Error())
		return
	}

	list, err := s.ServiceTypes()
	if err != nil {
		writeError(&e.Api, err)
		return
	}
	e.OK(list, "查询成功")
}

// ServiceTypeInsert 新增服务类型
// @Summary 新增服务类型
// @Tags 大件垃圾清运-货物分类
// @Accept application/json
// @Success 200 {object} response.Response
// @Router /api/v1/biz-goods-service-type [post]
// @Security Bearer
func (e AdminGoodsCategoryApi) ServiceTypeInsert(c *gin.Context) {
	s := service.GoodsCategoryService{}
	req := dto.BizGoodsServiceTypeControl{}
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

	id, err := s.CreateServiceType(req, user.GetUserId(c))
	if err != nil {
		writeError(&e.Api, err)
		return
	}
	e.OK(id, "创建成功")
}

// ServiceTypeUpdate 修改服务类型
// @Summary 修改服务类型
// @Tags 大件垃圾清运-货物分类
// @Param id path int true "服务类型ID"
// @Accept application/json
// @Success 200 {object} response.Response
// @Router /api/v1/biz-goods-service-type/{id} [put]
// @Security Bearer
func (e AdminGoodsCategoryApi) ServiceTypeUpdate(c *gin.Context) {
	id, ok := parsePathId(c)
	if !ok {
		return
	}
	s := service.GoodsCategoryService{}
	req := dto.BizGoodsServiceTypeControl{}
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

	if err := s.UpdateServiceType(id, req, user.GetUserId(c)); err != nil {
		writeError(&e.Api, err)
		return
	}
	e.OK(id, "更新成功")
}

// ServiceTypeRemove 删除服务类型
// @Summary 删除服务类型
// @Description 还有分类在用这个类型时拒绝删除
// @Tags 大件垃圾清运-货物分类
// @Param id path int true "服务类型ID"
// @Success 200 {object} response.Response
// @Router /api/v1/biz-goods-service-type/{id} [delete]
// @Security Bearer
func (e AdminGoodsCategoryApi) ServiceTypeRemove(c *gin.Context) {
	id, ok := parsePathId(c)
	if !ok {
		return
	}
	s := service.GoodsCategoryService{}
	err := e.MakeContext(c).MakeOrm().MakeService(&s.Service).Errors
	if err != nil {
		e.Logger.Error(err)
		e.Error(500, err, err.Error())
		return
	}

	if err := s.RemoveServiceType(id); err != nil {
		writeError(&e.Api, err)
		return
	}
	e.OK(nil, "删除成功")
}
