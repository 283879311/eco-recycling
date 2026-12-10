package version_local

import (
	"runtime"

	"gorm.io/gorm"

	"go-admin/app/biz/models"
	"go-admin/cmd/migrate/migration"
	common "go-admin/common/models"
)

// 回收单号改为独立序号源：按小时在 biz_order_no_seq 分配 0001 起的序号。
// 序号与 biz_order 解耦，硬删除回收单后序号不回退，单号永不复用。
func init() {
	_, fileName, _, _ := runtime.Caller(0)
	migration.Migrate.SetVersion(migration.GetFilename(fileName), _1796095011518OrderNoSeq)
}

func _1796095011518OrderNoSeq(db *gorm.DB, version string) error {
	// MySQL 的 DDL 会隐式提交，AutoMigrate 不放在事务内。
	if err := db.AutoMigrate(&models.BizOrderNoSeq{}); err != nil {
		return err
	}
	return db.Transaction(func(tx *gorm.DB) error {
		return tx.Create(&common.Migration{Version: version}).Error
	})
}
