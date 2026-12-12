package service

import (
	"gorm.io/gorm"
)

// Item 文档出参条目：id / name 全为字符串（文档明确 id 是 string）。
type Item struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// 文档业务码：参数错误（上级不存在 / 层级不符 / 入参非法）。
const CodeParam = 902

// RegionChildren 查询启用中的某级区域列表，按 sort、id 升序。
//
// 数据源是后台手工维护的 biz_region 四级字典（level：1省 2市 3区县 4乡镇），
// 只读不写；显式过滤 deleted_at = 0（Table+Scan 不触发 gorm 软删条件）。
func RegionChildren(db *gorm.DB, level, parentId int) ([]Item, error) {
	items := make([]Item, 0)
	q := db.Table("biz_region").
		Select("id, name").
		Where("level = ? AND status = 1 AND deleted_at = 0", level)
	if level > 1 {
		q = q.Where("parent_id = ?", parentId)
	}
	err := q.Order("sort ASC, id ASC").Scan(&items).Error
	return items, err
}

// CheckParent 校验上级区域存在、启用且层级正确（防串级：例如给 get_county 传省级 ID）。
// 返回 0 表示通过；否则为文档业务码（当前仅 902 参数错误）。
func CheckParent(db *gorm.DB, wantLevel, parentId int) int {
	var cnt int64
	db.Table("biz_region").
		Where("id = ? AND level = ? AND status = 1 AND deleted_at = 0", parentId, wantLevel).
		Count(&cnt)
	if cnt == 0 {
		return CodeParam
	}
	return 0
}
