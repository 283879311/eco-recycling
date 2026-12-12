package apis

import (
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-admin-team/go-admin-core/v2/sdk/api"
	"go-admin/app/biz/service"
)

type DictApi struct {
	api.Api
}

// GoodsCategory 品类字典（3.7）：读 sys_dict_data where dict_type='goods_category'
func (e DictApi) GoodsCategory(c *gin.Context) {
	err := e.MakeContext(c).MakeOrm().Errors
	if err != nil {
		fail(&e.Api, 500, err.Error())
		return
	}
	type item struct {
		DictCode  int64  `json:"dictCode"`
		DictLabel string `json:"dictLabel"`
		DictValue string `json:"dictValue"`
	}
	var list []item
	err = e.Orm.Table("sys_dict_data").
		Select("dict_code, dict_label, dict_value").
		Where("dict_type = ? AND deleted_at = 0", "goods_category").
		Order("dict_sort ASC").Scan(&list).Error
	if err != nil {
		e.Error(500, err, err.Error())
		return
	}
	ok(&e.Api, list, "查询成功")
}

// CheckRecords 我的打卡记录（3.8）
func (e DictApi) CheckRecords(c *gin.Context) {
	var req struct {
		Page     int    `form:"page"`
		PageSize int    `form:"pageSize"`
		Type     string `form:"type"`
	}
	err := e.MakeContext(c).MakeOrm().Bind(&req, binding.Query).Errors
	if err != nil {
		e.Error(400, err, err.Error())
		return
	}
	driverId := getDriverId(c)
	if driverId == 0 {
		fail(&e.Api, 401, "司机身份无效")
		return
	}
	loads, settles, err := service.NewOrderService(e.Orm).CheckRecords(driverId, req.Type, req.Page, req.PageSize)
	if err != nil {
		e.Error(500, err, err.Error())
		return
	}
	ok(&e.Api, gin.H{"loadRecords": loads, "settleRecords": settles}, "查询成功")
}
