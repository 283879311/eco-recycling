package models

import (
	"go-admin/common/models"
)

// BizStaffStation 站点员工与站点的归属关系。
//
// 一个员工可以属于多个站点（回收站、分拣站等），因此用关联表而不是
// sys_user 上的单个站点列。station_id 指向 biz_community.id。
type BizStaffStation struct {
	models.Model

	UserId    int  `json:"userId" gorm:"type:bigint;not null;comment:员工用户ID sys_user.user_id"`
	StationId int  `json:"stationId" gorm:"type:bigint;not null;comment:站点ID biz_community.id"`
	Status    *int `json:"status" gorm:"type:tinyint;not null;default:1;comment:1启用 0停用"`

	models.ControlBy
	models.ModelTime
}

func (BizStaffStation) TableName() string {
	return "biz_staff_station"
}

func (e *BizStaffStation) GetId() interface{} {
	return e.Id
}
