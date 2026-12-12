package models

import (
	"database/sql/driver"
	"encoding/json"
	"time"

	"go-admin/common/models"
)

// StringList 存储 JSON 数组字符串到 json 列（照片列表），实现 Scanner/Valuer。
type StringList []string

func (s *StringList) Scan(value interface{}) error {
	if value == nil {
		*s = StringList{}
		return nil
	}
	b, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(b, s)
}

func (s StringList) Value() (driver.Value, error) {
	if len(s) == 0 {
		return "[]", nil
	}
	b, err := json.Marshal(s)
	return string(b), err
}

// BizOrderLoadRecord 装车点位记录（一单多条，每小区一条）
type BizOrderLoadRecord struct {
	models.Model

	OrderId    int64      `json:"orderId" gorm:"column:order_id;index"`
	PointSeq   int        `json:"pointSeq" gorm:"column:point_seq"`
	Photos     StringList `json:"photos" gorm:"column:photos;type:json"`
	Lng        *float64   `json:"lng" gorm:"column:lng;type:decimal(10,7)"`
	Lat        *float64   `json:"lat" gorm:"column:lat;type:decimal(10,7)"`
	Accuracy   *float32   `json:"accuracy" gorm:"column:accuracy"`
	Address    *string    `json:"address" gorm:"column:address;type:varchar(512)"`
	District   *string    `json:"district" gorm:"column:district;type:varchar(128)"`
	Adcode     *string    `json:"adcode" gorm:"column:adcode;type:varchar(16)"`
	ClientTime *time.Time `json:"clientTime" gorm:"column:client_time"`
	ServerTime time.Time  `json:"serverTime" gorm:"column:server_time;autoCreateTime"`
	DataSource int        `json:"dataSource" gorm:"column:data_source;type:tinyint;default:2"`
	Remark     *string    `json:"remark" gorm:"column:remark;type:varchar(500)"`
	// StationId / StationName 打卡时选中的附近站点。
	// 回收人员端按定位拉「附近站点」让回收人员确认所在站点，选中后随打卡记录一起落库；
	// 站点名由后端按 id 回查写入，不采信客户端传值。
	StationId   *int64  `json:"stationId" gorm:"column:station_id"`
	StationName *string `json:"stationName" gorm:"column:station_name;type:varchar(128)"`

	models.ControlBy
	models.ModelTime

	// 非表字段：详情/打卡记录返回时填充的货物清单
	GoodsList []BizRecordGoods `json:"goodsList" gorm:"-"`
	OrderNo   string           `json:"orderNo" gorm:"-"`
	StaffName string           `json:"staffName" gorm:"-"`
	GoodsDesc string           `json:"goodsDesc" gorm:"-"`
	SelfBuilt bool             `json:"selfBuilt" gorm:"-"`
}

func (BizOrderLoadRecord) TableName() string { return "biz_order_load_record" }

func (e *BizOrderLoadRecord) GetId() interface{} { return e.Id }
