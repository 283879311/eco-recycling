package models

import (
	"time"

	"github.com/shopspring/decimal"
	"go-admin/common/models"
)

// BizOrderSettleRecord 回场结算记录（一单一条，全系统唯一重量数据）
type BizOrderSettleRecord struct {
	models.Model

	OrderId     int64           `json:"orderId" gorm:"column:order_id;index:uk_settle"`
	Photos      StringList      `json:"photos" gorm:"column:photos;type:json"`
	Lng         *float64        `json:"lng" gorm:"column:lng;type:decimal(10,7)"`
	Lat         *float64        `json:"lat" gorm:"column:lat;type:decimal(10,7)"`
	Accuracy    *float32        `json:"accuracy" gorm:"column:accuracy"`
	Address     *string         `json:"address" gorm:"column:address;type:varchar(512)"`
	District    *string         `json:"district" gorm:"column:district;type:varchar(128)"`
	Adcode      *string         `json:"adcode" gorm:"column:adcode;type:varchar(16)"`
	TotalWeight decimal.Decimal `json:"totalWeight" gorm:"column:total_weight;type:decimal(12,3)"`
	ClientTime  *time.Time      `json:"clientTime" gorm:"column:client_time"`
	ServerTime  time.Time       `json:"serverTime" gorm:"column:server_time;autoCreateTime"`
	DataSource  int             `json:"dataSource" gorm:"column:data_source;type:tinyint;default:2"`
	Remark      *string         `json:"remark" gorm:"column:remark;type:varchar(500)"`
	// StationId / StationName 回场分拣站：后台补录回场时选中的 biz_community（type=2）。
	// 回收人员端打卡不传该字段（走定位 + 地址），因此允许为空；站点名同样由后端回查写入。
	StationId   *int64  `json:"stationId" gorm:"column:station_id"`
	StationName *string `json:"stationName" gorm:"column:station_name;type:varchar(128)"`
	// 车辆与重量拆分：结算时从订单快照落到结算记录，历史记录为空。
	// total_weight 同样写净重（看板/统计按 s.total_weight 汇总）。
	VehicleId   *int64              `json:"vehicleId" gorm:"column:vehicle_id;comment:车辆ID"`
	PlateNo     *string             `json:"plateNo" gorm:"column:plate_no;type:varchar(32);comment:车牌号快照"`
	TareWeight  decimal.NullDecimal `json:"tareWeight" gorm:"column:tare_weight;type:decimal(12,3);comment:车辆自重(kg)"`
	GrossWeight decimal.NullDecimal `json:"grossWeight" gorm:"column:gross_weight;type:decimal(12,3);comment:总毛重(kg)"`
	NetWeight   decimal.NullDecimal `json:"netWeight" gorm:"column:net_weight;type:decimal(12,3);comment:货物净重(kg)"`

	models.ControlBy
	models.ModelTime

	OrderNo   string `json:"orderNo" gorm:"-"`
	StaffName string `json:"staffName" gorm:"-"`
	GoodsDesc string `json:"goodsDesc" gorm:"-"`
}

func (BizOrderSettleRecord) TableName() string { return "biz_order_settle_record" }

func (e *BizOrderSettleRecord) GetId() interface{} { return e.Id }
