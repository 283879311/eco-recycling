package models

import (
	"time"

	"go-admin/common/models"
)

// 回收单状态（一趟车一张单）
const (
	OrderStatusPending   = 10 // 待装车
	OrderStatusActive    = 20 // 回收中
	OrderStatusSettled   = 30 // 已回场
	OrderStatusCancelled = 90 // 已取消
)

// 回收单来源
const (
	SourceProperty    = 1 // 物业
	SourceStreet      = 2 // 街道
	SourceCompanyPlan = 3 // 公司清运计划
	SourceSelfBuilt   = 4 // 回收人员自建（无单打卡）
)

// 数据来源
const (
	DataSourceStaff = 2 // 回收人员端上报（DDL 默认）
	DataSourceAdmin = 1 // 后台补录
)

// BizOrder 回收单（趟）。
// 内嵌 Model / ControlBy / ModelTime 是框架契约：
// - ControlBy 提供 create_by，数据权限按它过滤；
// - ModelTime 的 DeletedAt 是 soft_delete.DeletedAt（活行 0，非 NULL），与 DDL bigint 一致。
type BizOrder struct {
	models.Model

	OrderNo     string     `json:"orderNo" gorm:"column:order_no;type:varchar(32)"`
	StaffId     int64      `json:"staffId" gorm:"column:staff_id;index:idx_staff_status,priority:1"`
	Status      int        `json:"status" gorm:"column:status;type:tinyint;index:idx_staff_status,priority:2"`
	Source      int        `json:"source" gorm:"column:source;type:tinyint"`
	PlanAddress *string    `json:"planAddress" gorm:"column:plan_address;type:varchar(512)"`
	PlanLng     *float64   `json:"planLng" gorm:"column:plan_lng;type:decimal(10,7)"`
	PlanLat     *float64   `json:"planLat" gorm:"column:plan_lat;type:decimal(10,7)"`
	AppointTime *time.Time `json:"appointTime" gorm:"column:appoint_time"`
	GoodsDesc   *string    `json:"goodsDesc" gorm:"column:goods_desc;type:varchar(1000)"`
	Remark      *string    `json:"remark" gorm:"column:remark;type:varchar(500)"`
	Images      *string    `json:"images" gorm:"column:images;type:varchar(2000)"`
	// TotalWeight 货物净重（= gross_weight - tare_weight_snapshot），新单在结算时写入；
	// 历史单保留原值。
	TotalWeight *float64 `json:"totalWeight" gorm:"column:total_weight;type:decimal(12,3)"`

	// 车辆与重量拆分：新单在录单/装车时必选车辆并写入快照；允许 NULL 以兼容历史数据。
	// 结算时 gross_weight = 录入总毛重，net_weight = gross_weight - tare_weight_snapshot，
	// 且必须 > 0；total_weight 同步为 net_weight。
	VehicleId          *int64   `json:"vehicleId" gorm:"column:vehicle_id;index;comment:车辆ID"`
	PlateNoSnapshot    *string  `json:"plateNoSnapshot" gorm:"column:plate_no_snapshot;type:varchar(32);comment:车牌号快照"`
	TareWeightSnapshot *float64 `json:"tareWeightSnapshot" gorm:"column:tare_weight_snapshot;type:decimal(12,3);comment:车辆自重快照(kg)"`
	GrossWeight        *float64 `json:"grossWeight" gorm:"column:gross_weight;type:decimal(12,3);comment:总毛重(kg)"`
	NetWeight          *float64 `json:"netWeight" gorm:"column:net_weight;type:decimal(12,3);comment:货物净重(kg)"`

	// 区域归属：录单/打卡时按现场站点自动推导，供后台按区县/乡镇筛单、按区域分派回收单。
	// 存 biz_region.id 的字符串形式，与 biz_community.county_id/town_id 同口径。
	ProvinceId *string `json:"provinceId" gorm:"column:province_id;type:varchar(32)"`
	CityId     *string `json:"cityId" gorm:"column:city_id;type:varchar(32)"`
	CountyId   *string `json:"countyId" gorm:"column:county_id;type:varchar(32)"`
	TownId     *string `json:"townId" gorm:"column:town_id;type:varchar(32)"`
	RegionName *string `json:"regionName" gorm:"column:region_name;type:varchar(256)"`

	models.ControlBy
	models.ModelTime
}

func (BizOrder) TableName() string { return "biz_order" }

func (e *BizOrder) GetId() interface{} { return e.Id }

// Active 是否为回收中状态
func (o BizOrder) Active() bool { return o.Status == OrderStatusActive }
