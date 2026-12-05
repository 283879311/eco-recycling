package apis

import (
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-admin-team/go-admin-core/v2/sdk/api"

	"go-admin/app/biz/dto"
	"go-admin/app/biz/service"
)

// AdminRegionApi 站点管理 · 四级区域下拉。
type AdminRegionApi struct {
	api.Api
}

// Options 区域下拉
// @Summary 省市区县乡镇下拉
// @Description level=1&parentId=0 取省份；子级传 level 与上级 parentId
// @Tags 大件垃圾清运-站点设置
// @Param level query int false "1省 2市 3区县 4乡镇"
// @Param parentId query int false "父级ID"
// @Success 200 {object} response.Response
// @Router /api/v1/biz-region/options [get]
// @Security Bearer
func (e AdminRegionApi) Options(c *gin.Context) {
	s := service.BizRegion{}
	req := dto.BizRegionSearch{}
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

	list := make([]dto.BizRegionOption, 0)
	if err := s.Options(&req, &list); err != nil {
		e.Logger.Error(err)
		e.Error(500, err, err.Error())
		return
	}
	e.OK(list, "查询成功")
}
