package apis

import (
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-admin-team/go-admin-core/v2/sdk/api"

	"go-admin/app/biz/dto"
	"go-admin/app/biz/service"
	otherapis "go-admin/app/other/apis"
)

// VehicleApi 小程序车辆接口：选车列表、新增车辆、车辆照片上传。
//
// 挂在 RequireApproved 组（不挂 RequireFieldWorker）：所有审核通过的回收员
// 都可以新增车辆，新增成功后可立即用于装卸车。
type VehicleApi struct {
	api.Api
}

// List 启用中的车辆列表（选车用）。
func (e VehicleApi) List(c *gin.Context) {
	if err := e.MakeContext(c).MakeOrm().Errors; err != nil {
		fail(&e.Api, 500, err.Error())
		return
	}
	list, err := service.NewVehicleService(e.Orm).Options()
	if err != nil {
		e.Error(500, err, err.Error())
		return
	}
	ok(&e.Api, list, "查询成功")
}

// Create 新增车辆（车牌唯一，新增后自动成为可选车辆）。
func (e VehicleApi) Create(c *gin.Context) {
	var req dto.VehicleCreateReq
	if err := e.MakeContext(c).MakeOrm().Bind(&req, binding.JSON).Errors; err != nil {
		e.Error(400, err, err.Error())
		return
	}
	staffId := getStaffId(c)
	if staffId == 0 {
		fail(&e.Api, 401, "回收人员身份无效")
		return
	}
	item, err := service.NewVehicleService(e.Orm).CreateVehicle(&req, int(staffId))
	if err != nil {
		handleBizErr(&e.Api, err)
		return
	}
	ok(&e.Api, item, "车辆新增成功")
}

// Upload 车辆照片上传：后端硬校验 ≤500KB、最多 2 张，再复用通用文件保存。
func (e VehicleApi) Upload(c *gin.Context) {
	if err := e.MakeContext(c).MakeOrm().Errors; err != nil {
		fail(&e.Api, 500, err.Error())
		return
	}
	form, err := c.MultipartForm()
	if err != nil {
		fail(&e.Api, 400, "图片不能为空")
		return
	}
	if err := service.ValidateVehicleUploadFiles(form.File["file"]); err != nil {
		handleBizErr(&e.Api, err)
		return
	}
	f := otherapis.File{}
	f.UploadFile(c)
}
