package models

import (
	"go-admin/common/models"
)

// BizCommunity 小区 / 站点档案。
//
// 后台「站点设置」维护，录单选小区时据此回填 plan_address / plan_lng / plan_lat，
// 避免司机与调度每次手输地址。坐标统一 GCJ-02，与打卡记录同一坐标系。
//
// 内嵌 ControlBy 与 ModelTime：数据权限按 create_by 过滤，时间戳由框架维护。
type BizCommunity struct {
	models.Model

	Name         string   `json:"name" gorm:"size:128;not null;comment:小区/站点名称"`
	// 以下字段对应后台「站点管理」列表截图：类型 / 编号 / 积分 / 区域 / 地址。
	// type 枚举对齐官方接口文档（分拣站列表 / 小区列表 / 根据经纬度获取分拣站
	// 三处一致）：{2:分拣站; 3:回收站}。1 是本系统自有的流动回收站，
	// 文档没有定义，保留以覆盖「移动回收车」这类场景。
	Type         int      `json:"type" gorm:"type:tinyint;not null;default:1;comment:1流动回收站 2分拣站 3回收站"`
	Code         string   `json:"code" gorm:"size:64;comment:站点编号"`
	// Points 用指针：GORM Updates(struct) 会跳过 Go 零值，积分归零必须能写进库。
	Points       *int     `json:"points" gorm:"default:0;comment:积分"`
	ProvinceId   string   `json:"provinceId" gorm:"size:32;comment:省份ID"`
	CityId       string   `json:"cityId" gorm:"size:32;comment:城市ID"`
	CountyId     string   `json:"countyId" gorm:"size:32;comment:区县ID"`
	TownId       string   `json:"townId" gorm:"size:32;comment:乡镇ID"`
	ProvinceName string   `json:"provinceName" gorm:"size:128;comment:省份名"`
	CityName     string   `json:"cityName" gorm:"size:128;comment:城市名"`
	CountyName   string   `json:"countyName" gorm:"size:128;comment:区县名"`
	TownName     string   `json:"townName" gorm:"size:128;comment:乡镇名"`
	Region       string   `json:"region" gorm:"size:512;comment:区域全称"`
	District     string   `json:"district" gorm:"size:128;comment:区县"`
	Address      string   `json:"address" gorm:"size:512;comment:详细地址"`
	Lng          *float64 `json:"lng" gorm:"type:decimal(10,7);comment:经度 GCJ-02"`
	Lat          *float64 `json:"lat" gorm:"type:decimal(10,7);comment:纬度 GCJ-02"`
	ContactName  string   `json:"contactName" gorm:"size:64;comment:联系人"`
	ContactPhone string   `json:"contactPhone" gorm:"size:32;comment:联系电话"`
	// Status 用指针：0（停用）是 Go 零值，若写成 int，GORM 的 Updates(struct) 会
	// 把它当成"未提供"而跳过，"停用"这个动作就永远写不进库。
	Status       *int     `json:"status" gorm:"not null;default:1;comment:1启用 0停用"`
	Remark       string   `json:"remark" gorm:"size:500;comment:备注"`

	models.ControlBy
	models.ModelTime
}

func (BizCommunity) TableName() string {
	return "biz_community"
}

func (e *BizCommunity) GetId() interface{} {
	return e.Id
}
