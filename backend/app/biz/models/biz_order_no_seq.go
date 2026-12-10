package models

// BizOrderNoSeq 回收单号按小时独立序号。
// 与 biz_order 解耦：删除回收单不影响序号分配，因此单号永不复用。
// 主键 hour_key = yyyyMMddHH，每小时从 1 起；刻意不设自增列，
// 避免干扰 genOrderNo 的原子 upsert 序号分配。
type BizOrderNoSeq struct {
	HourKey string `json:"hourKey" gorm:"column:hour_key;type:varchar(10);primaryKey"`
	NextSeq int64  `json:"nextSeq" gorm:"column:next_seq;type:bigint;not null;default:0"`
}

func (BizOrderNoSeq) TableName() string { return "biz_order_no_seq" }
