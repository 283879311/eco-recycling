package apis

import (
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-admin-team/go-admin-core/v2/sdk/api"

	"go-admin/app/biz/dto"
	"go-admin/app/biz/service"
	otherapis "go-admin/app/other/apis"
)

// AdminVehicleApi 后台车辆档案管理（只增不改：查看、启用/停用、删除未被引用的车辆、上传照片）。
type AdminVehicleApi struct {
	api.Api
}

// List 车辆列表（分页，含停用车辆）。
func (e AdminVehicleApi) List(c *gin.Context) {
	var req dto.VehicleSearchReq
	if err := e.MakeContext(c).MakeOrm().Bind(&req, binding.Query).Errors; err != nil {
		e.Error(400, err, err.Error())
		return
	}
	list, total, err := service.NewVehicleService(e.Orm).List(&req)
	if err != nil {
		e.Error(500, err, err.Error())
		return
	}
	e.PageOK(list, int(total), req.GetPageIndex(), req.GetPageSize(), "查询成功")
}

// Options 启用中的车辆选项（录单等场景下拉）。
func (e AdminVehicleApi) Options(c *gin.Context) {
	if err := e.MakeContext(c).MakeOrm().Errors; err != nil {
		e.Error(500, err, err.Error())
		return
	}
	list, err := service.NewVehicleService(e.Orm).Options()
	if err != nil {
		e.Error(500, err, err.Error())
		return
	}
	e.OK(list, "查询成功")
}

// Insert 新增车辆（后台录单「+ 新增车辆」使用）。车牌唯一，新增后不可改。
func (e AdminVehicleApi) Insert(c *gin.Context) {
	var req dto.VehicleCreateReq
	if err := e.MakeContext(c).MakeOrm().Bind(&req, binding.JSON).Errors; err != nil {
		e.Error(400, err, err.Error())
		return
	}
	item, err := service.NewVehicleService(e.Orm).CreateVehicle(&req, requestOperator(c).UserId)
	if err != nil {
		writeError(&e.Api, err)
		return
	}
	e.OK(item, "新增成功")
}

// UpdateStatus 启用/停用车辆。
func (e AdminVehicleApi) UpdateStatus(c *gin.Context) {
	id, valid := parsePathId(c)
	if !valid {
		return
	}
	var req dto.VehicleStatusReq
	if err := e.MakeContext(c).MakeOrm().Bind(&req, binding.JSON).Errors; err != nil {
		e.Error(400, err, err.Error())
		return
	}
	if req.Status == nil {
		e.Error(400, nil, "请选择要变更的车辆状态")
		return
	}
	if err := service.NewVehicleService(e.Orm).UpdateStatus(id, *req.Status, requestOperator(c).UserId); err != nil {
		writeError(&e.Api, err)
		return
	}
	e.OK(nil, "更新成功")
}

// Delete 删除车辆（被回收单引用时拒绝）。
func (e AdminVehicleApi) Delete(c *gin.Context) {
	id, valid := parsePathId(c)
	if !valid {
		return
	}
	if err := e.MakeContext(c).MakeOrm().Errors; err != nil {
		e.Error(500, err, err.Error())
		return
	}
	if err := service.NewVehicleService(e.Orm).DeleteVehicle(id, requestOperator(c).UserId); err != nil {
		writeError(&e.Api, err)
		return
	}
	e.OK(nil, "删除成功")
}

// Upload 车辆照片上传：后端硬校验 ≤500KB、最多 2 张，再复用通用文件保存。
func (e AdminVehicleApi) Upload(c *gin.Context) {
	if err := e.MakeContext(c).MakeOrm().Errors; err != nil {
		e.Error(500, err, err.Error())
		return
	}
	form, err := c.MultipartForm()
	if err != nil {
		e.Error(400, nil, "图片不能为空")
		return
	}
	if err := service.ValidateVehicleUploadFiles(form.File["file"]); err != nil {
		writeError(&e.Api, err)
		return
	}
	f := otherapis.File{}
	f.UploadFile(c)
}
