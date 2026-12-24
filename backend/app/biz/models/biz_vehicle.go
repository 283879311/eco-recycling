package models

import (
	"github.com/shopspring/decimal"
	"go-admin/common/models"
)

// 车辆状态
const (
	VehicleStatusDisabled = 0 // 停用
	VehicleStatusEnabled  = 1 // 启用
)

// BizVehicle 车辆档案。
//
// 全公司全站共享，不绑定人也不绑定站点；只增不改：新增后车牌、自重、照片
// 不可修改，只能停用/启用，或删除未被回收单引用的车辆。历史回收单靠
// biz_order / biz_order_settle_record 的快照字段还原，不受车辆停用/删除影响。
type BizVehicle struct {
	models.Model

	PlateNo    string          `json:"plateNo" gorm:"column:plate_no;type:varchar(32);not null;comment:车牌号"`
	TareWeight decimal.Decimal `json:"tareWeight" gorm:"column:tare_weight;type:decimal(12,3);not null;comment:车辆自重(kg)"`
	Photos     StringList      `json:"photos" gorm:"column:photos;type:json;comment:车辆照片(最多2张)"`
	Status     int             `json:"status" gorm:"column:status;type:tinyint;not null;default:1;comment:1启用 0停用"`
	Remark     string          `json:"remark" gorm:"column:remark;type:varchar(255);not null;default:'';comment:备注"`

	models.ControlBy
	models.ModelTime
}

func (BizVehicle) TableName() string { return "biz_vehicle" }

func (e *BizVehicle) GetId() interface{} { return e.Id }
