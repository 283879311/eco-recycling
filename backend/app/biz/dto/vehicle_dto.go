package dto

import (
	"time"

	"github.com/shopspring/decimal"

	"go-admin/common/dto"
)

// VehicleCreateReq 新增车辆请求体（后台与小程序共用）。
type VehicleCreateReq struct {
	PlateNo    string          `json:"plateNo" binding:"required" comment:"车牌号"`
	TareWeight decimal.Decimal `json:"tareWeight" comment:"车辆自重(kg)"`
	Photos     []string        `json:"photos" comment:"车辆照片（最多 2 张）"`
	Remark     string          `json:"remark" comment:"备注"`
}

// VehicleStatusReq 启停车辆请求体。
type VehicleStatusReq struct {
	Status *int `json:"status" binding:"required" comment:"1启用 0停用"`
}

// VehicleSearchReq 后台车辆列表查询条件。
type VehicleSearchReq struct {
	dto.Pagination `search:"-"`
	PlateNo        string `form:"plateNo" comment:"车牌号关键字"`
	Status         *int   `form:"status" comment:"1启用 0停用"`
}

func (m *VehicleSearchReq) GetNeedSearch() interface{} { return *m }

// VehicleItem 后台车辆列表/新增返回项。
type VehicleItem struct {
	Id         int             `json:"id"`
	PlateNo    string          `json:"plateNo"`
	TareWeight decimal.Decimal `json:"tareWeight"`
	Photos     []string        `json:"photos"`
	Status     int             `json:"status"`
	Remark     string          `json:"remark"`
	CreatedAt  time.Time       `json:"createdAt"`
	UpdatedAt  time.Time       `json:"updatedAt"`
}

// VehicleOption 车辆下拉选项（后台录单 / 小程序选车）。
type VehicleOption struct {
	Id         int             `json:"id"`
	PlateNo    string          `json:"plateNo"`
	TareWeight decimal.Decimal `json:"tareWeight"`
	Photos     []string        `json:"photos"`
}
