package models

import (
	"time"

	"go-admin/common/models"
)

// 作业单状态（一趟车一张单）
const (
	OrderStatusPending   = 10 // 待装车
	OrderStatusActive    = 20 // 作业中
	OrderStatusSettled   = 30 // 已回场
	OrderStatusCancelled = 90 // 已取消
)

// 作业单来源
const (
	SourceProperty    = 1 // 物业
	SourceStreet      = 2 // 街道
	SourceCompanyPlan = 3 // 公司清运计划
	SourceSelfBuilt   = 4 // 司机自建（无单打卡）
)

// 数据来源
const (
	DataSourceDriver = 2 // 司机端上报（DDL 默认）
	DataSourceAdmin  = 1 // 后台补录
)

// BizOrder 作业单（趟）。
// 内嵌 Model / ControlBy / ModelTime 是框架契约：
// - ControlBy 提供 create_by，数据权限按它过滤；
// - ModelTime 的 DeletedAt 是 soft_delete.DeletedAt（活行 0，非 NULL），与 DDL bigint 一致。
type BizOrder struct {
	models.Model

	OrderNo     string     `json:"orderNo" gorm:"column:order_no;type:varchar(32)"`
	DriverId    int64      `json:"driverId" gorm:"column:driver_id;index:idx_driver_status,priority:1"`
	Status      int        `json:"status" gorm:"column:status;type:tinyint;index:idx_driver_status,priority:2"`
	Source      int        `json:"source" gorm:"column:source;type:tinyint"`
	PlanAddress *string    `json:"planAddress" gorm:"column:plan_address;type:varchar(512)"`
	PlanLng     *float64   `json:"planLng" gorm:"column:plan_lng;type:decimal(10,7)"`
	PlanLat     *float64   `json:"planLat" gorm:"column:plan_lat;type:decimal(10,7)"`
	AppointTime *time.Time `json:"appointTime" gorm:"column:appoint_time"`
	GoodsDesc   *string    `json:"goodsDesc" gorm:"column:goods_desc;type:varchar(1000)"`
	Remark      *string    `json:"remark" gorm:"column:remark;type:varchar(500)"`
	Images      *string    `json:"images" gorm:"column:images;type:varchar(2000)"`
	TotalWeight *float64   `json:"totalWeight" gorm:"column:total_weight;type:decimal(10,2)"`

	models.ControlBy
	models.ModelTime
}

func (BizOrder) TableName() string { return "biz_order" }

func (e *BizOrder) GetId() interface{} { return e.Id }

// Active 是否为作业中状态
func (o BizOrder) Active() bool { return o.Status == OrderStatusActive }
