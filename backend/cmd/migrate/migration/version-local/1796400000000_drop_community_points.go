package version_local

import (
	"runtime"

	"gorm.io/gorm"

	"go-admin/cmd/migrate/migration"
	common "go-admin/common/models"
)

// biz_community.points 下线。
//
// 背景：站点「积分」是早期对齐官方接口文档时预留的字段，从未参与计费、统计或
// 抵扣；后台表单自 2026-12-02 起就不再提交它，2026-12-10 连同列表列、DTO 字段
// 一并删除，库里的列同步 DROP，避免「界面没有、库里还挂着一列」。
//
// 删前已确认全表 30 条站点 points 均为 0，无数据损失；表结构与数据备份见
// /home/hp/_backup_community_points_20261210/。
//
// 幂等：先查 information_schema，列不存在（改过或新库按新代码建表）直接跳过。
func init() {
	_, fileName, _, _ := runtime.Caller(0)
	migration.Migrate.SetVersion(migration.GetFilename(fileName), _1796400000000DropCommunityPoints)
}

func _1796400000000DropCommunityPoints(db *gorm.DB, version string) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if err := dropCommunityPointsColumn(tx); err != nil {
			return err
		}
		return tx.Create(&common.Migration{Version: version}).Error
	})
}

func dropCommunityPointsColumn(tx *gorm.DB) error {
	var n int64
	if err := tx.Raw(
		"SELECT COUNT(*) FROM information_schema.columns " +
			"WHERE table_schema = DATABASE() AND table_name = 'biz_community' AND column_name = 'points'",
	).Scan(&n).Error; err != nil {
		return err
	}
	if n == 0 {
		return nil
	}
	return tx.Exec("ALTER TABLE biz_community DROP COLUMN points").Error
}
