package models

import (
	"go-admin/common/models"
)

// 货物分类的计算方式，对齐官方接口文档 /category/lists 出参的 type 字段：
// {1:积分/kg; 2:积分/次; 3:金额/kg; 4:金额/次}。
const (
	// GoodsCalcTypePointsPerKg 积分每公斤
	GoodsCalcTypePointsPerKg = 1
	// GoodsCalcTypePointsPerTime 积分每次
	GoodsCalcTypePointsPerTime = 2
	// GoodsCalcTypeMoneyPerKg 金额每公斤
	GoodsCalcTypeMoneyPerKg = 3
	// GoodsCalcTypeMoneyPerTime 金额每次
	GoodsCalcTypeMoneyPerTime = 4
)

// 是否允许修改价格或积分，对齐官方接口文档的 is_modify 字段：
// {1:允许修改; 2:不许修改}。
const (
	// GoodsIsModifyAllow 允许修改价格或积分
	GoodsIsModifyAllow = 1
	// GoodsIsModifyDeny 不许修改价格或积分
	GoodsIsModifyDeny = 2
)

// BizGoodsServiceType 货物分类的服务类型。
//
// 服务类型不是写死的枚举：运营自己增删改，所以单独一张表，分类行引用它的 id。
// 删类型前必须确认没有分类还在引用，否则分类上的类型就悬空了。
type BizGoodsServiceType struct {
	models.Model

	Name string `json:"name" gorm:"size:64;not null;comment:服务类型名称"`
	Sort int    `json:"sort" gorm:"default:0;comment:排序"`
	// Status 用指针：0（停用）是 Go 零值，若写成 int，GORM 的 Updates(struct) 会
	// 把它当成"未提供"而跳过，"停用"这个动作就永远写不进库。
	Status *int `json:"status" gorm:"not null;default:1;comment:1启用 0停用"`

	models.ControlBy
	models.ModelTime
}

func (BizGoodsServiceType) TableName() string {
	return "biz_goods_service_type"
}

func (e *BizGoodsServiceType) GetId() interface{} {
	return e.Id
}

// BizGoodsCategory 货物分类（树形）。
//
// 字段与官方接口文档 /category/lists 的出参一一对应：pid / lev / name / image /
// jifen / price / type（计算方式）/ is_modify（是否允许修改）。
//
// 本表是全局的，不按站点区分：官方接口要传分拣站 ID，本系统由后台统一维护
// 一套分类树，各分拣站共用。
type BizGoodsCategory struct {
	models.Model

	// Pid 父分类 id，0 表示顶级分类。
	Pid int `json:"pid" gorm:"not null;default:0;index;comment:父分类ID，0为顶级"`
	// Lev 层级，顶级为 1。写库时由服务端按父节点推导，不采信客户端传值。
	Lev int `json:"lev" gorm:"not null;default:1;comment:层级，顶级为1"`
	// Name 分类名，如「纸类」「黄纸板」。
	Name string `json:"name" gorm:"size:128;not null;index;comment:分类名"`
	// Image 分类图 URL，官方出参里的 image 字段。
	Image *string `json:"image" gorm:"size:512;comment:分类图URL"`
	// ServiceTypeId 服务类型，指向 biz_goods_service_type.id；空表示未归类。
	ServiceTypeId *int `json:"serviceTypeId" gorm:"index;comment:服务类型ID"`
	// Type 计算方式，取值见上方 GoodsCalcType* 常量。
	Type int `json:"type" gorm:"type:tinyint;not null;default:3;comment:计算方式 1积分/kg 2积分/次 3金额/kg 4金额/次"`
	// Jifen 积分、Price 价格，官方出参里的 jifen / price。
	Jifen float64 `json:"jifen" gorm:"type:decimal(12,2);not null;default:0;comment:积分"`
	Price float64 `json:"price" gorm:"type:decimal(12,2);not null;default:0;comment:价格"`
	// IsModify 是否允许修改价格或积分，取值见上方 GoodsIsModify* 常量。
	IsModify int `json:"isModify" gorm:"type:tinyint;not null;default:1;comment:是否允许修改价格或积分 1允许 2不许"`
	// Status 用指针：0（停用）是 Go 零值，写成 int 会被 GORM 当成未提供而跳过。
	Status *int `json:"status" gorm:"not null;default:1;comment:1启用 0停用"`
	// Sort 同级排序，小的在前。
	Sort   int     `json:"sort" gorm:"default:0;comment:排序"`
	Remark *string `json:"remark" gorm:"size:500;comment:备注"`

	models.ControlBy
	models.ModelTime
}

func (BizGoodsCategory) TableName() string {
	return "biz_goods_category"
}

func (e *BizGoodsCategory) GetId() interface{} {
	return e.Id
}
