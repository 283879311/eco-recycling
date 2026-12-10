package version_local

import (
	"runtime"

	"gorm.io/gorm"

	"go-admin/cmd/migrate/migration"
	common "go-admin/common/models"
)

// biz_order.driver_id → staff_id 收尾改名。
//
// 背景：小程序端前缀已统一为 /app/staff，旧前缀 /app/driver 于 2026-12-10 下线，
// 代码里的 driverId/DTO 兼容字段一并删除，库里最后一处旧命名（列名与索引名）
// 同步改为 staff，避免「字段叫 staffId、列叫 driver_id」长期不一致。
//
// 幂等：先查 information_schema，staff_id 已存在则整段跳过；driver_id 不存在
// （全新库按新代码建表）也不做任何事。
func init() {
	_, fileName, _, _ := runtime.Caller(0)
	migration.Migrate.SetVersion(migration.GetFilename(fileName), _1796300000000RenameStaffId)
}

func _1796300000000RenameStaffId(db *gorm.DB, version string) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if err := renameStaffColumn(tx); err != nil {
			return err
		}
		return tx.Create(&common.Migration{Version: version}).Error
	})
}

func renameStaffColumn(tx *gorm.DB) error {
	var n int64

	// 已经是 staff_id：说明改过或新库，直接返回。
	if err := tx.Raw(
		"SELECT COUNT(*) FROM information_schema.columns " +
			"WHERE table_schema = DATABASE() AND table_name = 'biz_order' AND column_name = 'staff_id'",
	).Scan(&n).Error; err != nil {
		return err
	}
	if n > 0 {
		return nil
	}

	// 没有 driver_id 也没有 staff_id：表结构不是本项目当前形态，交给人工核对。
	if err := tx.Raw(
		"SELECT COUNT(*) FROM information_schema.columns " +
			"WHERE table_schema = DATABASE() AND table_name = 'biz_order' AND column_name = 'driver_id'",
	).Scan(&n).Error; err != nil {
		return err
	}
	if n == 0 {
		return nil
	}

	// RENAME COLUMN 会保留索引定义（索引跟着列改），随后只改索引名。
	if err := tx.Exec("ALTER TABLE biz_order RENAME COLUMN driver_id TO staff_id").Error; err != nil {
		return err
	}
	if err := tx.Exec(
		"ALTER TABLE biz_order MODIFY COLUMN staff_id BIGINT NOT NULL COMMENT '回收人员用户ID（sys_user.user_id）'",
	).Error; err != nil {
		return err
	}

	var idx int64
	if err := tx.Raw(
		"SELECT COUNT(*) FROM information_schema.statistics " +
			"WHERE table_schema = DATABASE() AND table_name = 'biz_order' AND index_name = 'idx_driver_status'",
	).Scan(&idx).Error; err != nil {
		return err
	}
	if idx > 0 {
		if err := tx.Exec("ALTER TABLE biz_order RENAME INDEX idx_driver_status TO idx_staff_status").Error; err != nil {
			return err
		}
	}
	return nil
}
