package models

import (
	"go-admin/common/models"
)

// BizRegion 省 / 市 / 区县 / 乡镇四级区域字典。
//
// 「站点管理」的四级联动筛选与录入下拉都读这张表。区域数据由后台手工维护，
// 不依赖外部 address 接口；level 取值 1省 2市 3区县 4乡镇。
type BizRegion struct {
	models.Model

	ParentId int    `json:"parentId" gorm:"type:bigint;default:0;comment:父级ID；省级为0"`
	Level    int    `json:"level" gorm:"type:tinyint;not null;comment:1省 2市 3区县 4乡镇"`
	Name     string `json:"name" gorm:"size:128;not null;comment:区域名称"`
	Sort     int    `json:"sort" gorm:"default:0;comment:同级排序"`
	Status   *int   `json:"status" gorm:"type:tinyint;not null;default:1;comment:1启用 0停用"`

	models.ControlBy
	models.ModelTime
}

func (BizRegion) TableName() string {
	return "biz_region"
}

func (e *BizRegion) GetId() interface{} {
	return e.Id
}
