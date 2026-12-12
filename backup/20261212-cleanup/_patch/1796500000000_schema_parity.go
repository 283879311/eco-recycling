package version_local

import (
	"fmt"
	"runtime"

	"gorm.io/gorm"

	adminmodels "go-admin/app/admin/models"
	"go-admin/cmd/migrate/migration"
	common "go-admin/common/models"
)

// 干净库补齐 sys_user 的两列和两处索引形态。
//
// 这些东西在本项目里都是对生产库手工 ALTER 加的：sys_user 由 1599190683659 的
// AutoMigrate 创建，而那份模型（cmd/migrate/migration/models）没有 user_type /
// wx_nick_name 字段，db.sql 里也没有对应的 ALTER。于是新环境跑完 migrate 后，
// 只要读写 sys_user 就会 Error 1054 Unknown column 'user_type'。
//
// 全部操作幂等：生产库早已是目标形态，重复执行是 no-op，只补一条完成记录。
func init() {
	_, fileName, _, _ := runtime.Caller(0)
	migration.Migrate.SetVersion(migration.GetFilename(fileName), _1796500000000SchemaParity)
}

func _1796500000000SchemaParity(db *gorm.DB, version string) error {
	return db.Transaction(func(tx *gorm.DB) error {
		m := tx.Migrator()
		for _, column := range []string{"UserType", "WxNickName"} {
			if !m.HasColumn(&adminmodels.SysUser{}, column) {
				if err := m.AddColumn(&adminmodels.SysUser{}, column); err != nil {
					return fmt.Errorf("add sys_user.%s: %w", column, err)
				}
			}
		}

		// 后台按区县/乡镇筛站点的两个索引，生产是手工加的。
		for _, idx := range []struct{ name, ddl string }{
			{"idx_county", "ALTER TABLE biz_community ADD INDEX idx_county (county_id, status, deleted_at)"},
			{"idx_town", "ALTER TABLE biz_community ADD INDEX idx_town (town_id, status, deleted_at)"},
		} {
			exists, err := indexExists(tx, "biz_community", idx.name)
			if err != nil {
				return err
			}
			if !exists {
				if err := tx.Exec(idx.ddl).Error; err != nil {
					return fmt.Errorf("add index %s: %w", idx.name, err)
				}
			}
		}

		// wx_openid 的唯一键要带 deleted_at：软删的账号不该永久占用一个微信号，
		// 否则同一个人注销后换号注册会被唯一键挡住。
		var cols string
		if err := tx.Raw(
			"SELECT IFNULL(GROUP_CONCAT(column_name ORDER BY seq_in_index), '') " +
				"FROM information_schema.statistics " +
				"WHERE table_schema = DATABASE() AND table_name = 'sys_user' " +
				"AND index_name = 'uk_sys_user_wx_openid'",
		).Scan(&cols).Error; err != nil {
			return err
		}
		if cols != "" && cols != "wx_openid,deleted_at" {
			if err := tx.Exec("ALTER TABLE sys_user DROP INDEX uk_sys_user_wx_openid").Error; err != nil {
				return fmt.Errorf("drop uk_sys_user_wx_openid: %w", err)
			}
			if err := tx.Exec("ALTER TABLE sys_user ADD UNIQUE KEY uk_sys_user_wx_openid (wx_openid, deleted_at)").Error; err != nil {
				return fmt.Errorf("recreate uk_sys_user_wx_openid: %w", err)
			}
		}

		return tx.Create(&common.Migration{Version: version}).Error
	})
}

func indexExists(tx *gorm.DB, table, index string) (bool, error) {
	var n int64
	err := tx.Raw(
		"SELECT COUNT(*) FROM information_schema.statistics " +
			"WHERE table_schema = DATABASE() AND table_name = ? AND index_name = ?",
		table, index,
	).Scan(&n).Error
	return n > 0, err
}
