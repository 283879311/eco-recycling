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
	OrderId    *int64      `json:"orderId"`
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
	TotalWeight decimal.Decimal `json:"totalWeight"`
	ClientTime  *time.Time      `json:"clientTime"`
	Remark      *string         `json:"remark"`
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
