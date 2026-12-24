package dto

import (
	"time"

	"github.com/shopspring/decimal"
)

// GoodsItem 货物清单项（装车必填，品名必填、品类可选、无重量）
type GoodsItem struct {
	GoodsName  string `json:"goodsName"`
	CategoryId *int64 `json:"categoryId"`
}

// LoadReq 装车打卡请求（3.5）
type LoadReq struct {
	OrderId *int64 `json:"orderId"`
	// VehicleId 本次装车使用的车辆（新单必选；已有车辆的快照单可不传，传了必须与订单一致）
	VehicleId  *int64      `json:"vehicleId"`
	Photos     []string    `json:"photos"`
	Lng        *float64    `json:"lng"`
	Lat        *float64    `json:"lat"`
	Accuracy   *float32    `json:"accuracy"`
	Address    *string     `json:"address"`
	District   *string     `json:"district"`
	Adcode     *string     `json:"adcode"`
	GoodsList  []GoodsItem `json:"goodsList"`
	ClientTime *time.Time  `json:"clientTime"`
	Remark     *string     `json:"remark"`
	// StationId 打卡时选中的附近站点（回收人员端按定位查「附近站点」后选中）。
	// 站点名由后端按 id 回查 biz_community 写入，客户端不用传。
	StationId *int64 `json:"stationId"`
}

// SettleReq 回场结算请求（3.6）
type SettleReq struct {
	Photos      []string        `json:"photos"`
	Lng         *float64        `json:"lng"`
	Lat         *float64        `json:"lat"`
	Accuracy    *float32        `json:"accuracy"`
	Address     *string         `json:"address"`
	District    *string         `json:"district"`
	Adcode      *string         `json:"adcode"`
	GrossWeight decimal.Decimal `json:"grossWeight"` // 总毛重；净重由后端按车辆自重计算
	ClientTime  *time.Time      `json:"clientTime"`
	Remark      *string         `json:"remark"`
	// StationId 回场分拣站（选填）。
	// 回收人员回到分拣站时可选中，站点名由后端按 id 回查写入；若回收人员未回到分拣站
	// 则不传，回收单结算后仍会置为已完成，分拣站留空等后台补录。
	StationId *int64 `json:"stationId"`
}

// LoadResp 装车打卡响应
type LoadResp struct {
	OrderId  int64 `json:"orderId"`
	PointSeq int   `json:"pointSeq"`
	Status   int   `json:"status"`
}

// SettleResp 回场结算响应
type SettleResp struct {
	OrderId int64 `json:"orderId"`
	Status  int   `json:"status"`
}
