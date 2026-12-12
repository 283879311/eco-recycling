package models

import "go-admin/common/models"

// 货物明细归属类型
const (
	RecordTypeLoad   = 1 // 装车点位
	RecordTypeSettle = 2 // 回场（本模型下实际不产生回场明细，保留枚举）
)

// BizRecordGoods 货物明细子表（无 weight 列——回场只记整车总重）
type BizRecordGoods struct {
	models.Model

	RecordType int    `json:"recordType" gorm:"column:record_type;type:tinyint;index"`
	RecordId   int64  `json:"recordId" gorm:"column:record_id;index"`
	GoodsName  string `json:"goodsName" gorm:"column:goods_name;type:varchar(128)"`
	CategoryId *int64 `json:"categoryId" gorm:"column:category_id"`

	models.ControlBy
	models.ModelTime
}

func (BizRecordGoods) TableName() string { return "biz_record_goods" }

func (e *BizRecordGoods) GetId() interface{} { return e.Id }
