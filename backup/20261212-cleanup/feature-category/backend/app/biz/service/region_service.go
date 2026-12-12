package service

import (
	coreService "github.com/go-admin-team/go-admin-core/v2/sdk/service"

	"go-admin/app/biz/dto"
	"go-admin/app/biz/models"
)

// BizRegion 区域字典查询。只提供启用区域的下拉，不做增删改——
// 区域由后台按 SQL / 数据库工具维护，避免给站点页再塞一套维护界面。
type BizRegion struct {
	coreService.Service
}

// Options 按 level + parentId 取启用区域，按 sort、id 排序。
// 使用 Model(&BizRegion{}) 以启用软删插件，已删区域不会出现。
func (e *BizRegion) Options(req *dto.BizRegionSearch, list *[]dto.BizRegionOption) error {
	db := e.Orm.Model(&models.BizRegion{}).Where("status = ?", 1)
	if req.Level != nil {
		db = db.Where("level = ?", *req.Level)
	}
	if req.ParentId != nil {
		db = db.Where("parent_id = ?", *req.ParentId)
	}
	return db.Select("id, parent_id, level, name").
		Order("sort ASC, id ASC").
		Find(list).Error
}
