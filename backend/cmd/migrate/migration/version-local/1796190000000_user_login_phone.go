package version_local

import (
	"fmt"
	"runtime"

	"gorm.io/gorm"

	"go-admin/cmd/migrate/migration"
	common "go-admin/common/models"
)

// 用户三种登录标识的收口：微信 openid / 内部账号 / 手机号，任一即可登录。
//
// 前两者早已有唯一索引，手机号没有——不唯一就不能作为登录标识：
// 同一个手机号可能查出两个账号，登录结果取决于查询顺序，属于安全问题。
//
// 三处改动：
//  1. 空串规范成 NULL。MySQL 唯一索引允许多个 NULL，但不允许多个空串，
//     driver01 这类没填手机号的账号如果不处理，第二个不填手机号的账号就写不进去。
//  2. phone 由 varchar(11) 扩到 varchar(20)，给带区号的写法留余量。
//  3. 建 (phone, deleted_at) 复合唯一索引，与 username 的索引形态保持一致：
//     软删的账号不永久占用某个手机号，号码可以回收给新人。
func init() {
	_, fileName, _, _ := runtime.Caller(0)
	migration.Migrate.SetVersion(migration.GetFilename(fileName), _1796190000000UserLoginPhone)
}

const loginPhoneIndex = "uk_sys_user_phone"

func _1796190000000UserLoginPhone(db *gorm.DB, version string) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("UPDATE sys_user SET phone = NULL WHERE phone = ''").Error; err != nil {
			return fmt.Errorf("normalize empty phone: %w", err)
		}

		if err := tx.Exec(
			"ALTER TABLE sys_user MODIFY COLUMN phone varchar(20) NULL COMMENT '手机号（登录标识之一）'",
		).Error; err != nil {
			return fmt.Errorf("alter phone column: %w", err)
		}

		// 重复执行时索引已在，跳过建索引。迁移重跑是常态（换库、回滚重建）。
		exists, err := loginPhoneIndexExists(tx)
		if err != nil {
			return err
		}
		if !exists {
			if err := tx.Exec(
				"ALTER TABLE sys_user ADD UNIQUE KEY " + loginPhoneIndex + " (phone, deleted_at)",
			).Error; err != nil {
				return fmt.Errorf("add phone unique index: %w", err)
			}
		}

		// 记录必须由迁移自己写：框架的 apply 循环只查 sys_migration 决定是否
		// 执行，不代写记录。少了这句，本条会一直停在 pending，每次 migrate
		// 都重跑一遍。
		return tx.Create(&common.Migration{Version: version}).Error
	})
}

// loginPhoneIndexExists 查 information_schema 判断索引是否已存在。
func loginPhoneIndexExists(tx *gorm.DB) (bool, error) {
	var cnt int64
	err := tx.Raw(
		"SELECT COUNT(*) FROM information_schema.statistics "+
			"WHERE table_schema = DATABASE() AND table_name = 'sys_user' AND index_name = ?",
		loginPhoneIndex,
	).Scan(&cnt).Error
	if err != nil {
		return false, fmt.Errorf("check index %s: %w", loginPhoneIndex, err)
	}
	return cnt > 0, nil
}
