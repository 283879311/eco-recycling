package version_local

import (
	"fmt"
	"runtime"

	"gorm.io/gorm"

	"go-admin/cmd/migrate/migration"
	common "go-admin/common/models"
)

// 员工编号：给「回收员」账号一个稳定的业务标识（YG001）。
//
// 起因是员工姓名改为选填：微信一键登录拿不到昵称，强行要求填写又会让注册
// 门槛变高，所以后台需要一个不依赖姓名就能指认某个人的东西。
//
// 四点取舍：
//  1. 编号存字符串而不是自增整数：业务上要看到 YG007，整数留给 user_id。
//  2. 唯一索引不含 deleted_at：编号不回收。同一个号一旦属于某人，即使账号
//     被删也不该出现在别人名下，否则历史回收单会对错人。
//  3. 只给 recycler 分配，admin 等后台账号保持 NULL（MySQL 唯一索引允许
//     多个 NULL）。
//  4. 回填按 created_at 顺序，与「按注册顺序编号」的约定一致。
func init() {
	_, fileName, _, _ := runtime.Caller(0)
	migration.Migrate.SetVersion(migration.GetFilename(fileName), _1796200000000StaffNo)
}

const staffNoIndex = "uk_sys_user_staff_no"

func _1796200000000StaffNo(db *gorm.DB, version string) error {
	return db.Transaction(func(tx *gorm.DB) error {
		has, err := staffNoColumnExists(tx)
		if err != nil {
			return err
		}
		if !has {
			if err := tx.Exec(
				"ALTER TABLE sys_user ADD COLUMN staff_no varchar(16) NULL COMMENT '员工编号（YG+序号，回收员专用）' AFTER status",
			).Error; err != nil {
				return fmt.Errorf("add staff_no column: %w", err)
			}
		}

		// 续号而不是从 1 重来：迁移重跑（换库、回滚重建）时不能用新号覆盖旧号。
		maxSeq, err := staffNoMaxSeq(tx)
		if err != nil {
			return err
		}

		var ids []int
		if err := tx.Raw(
			"SELECT u.user_id FROM sys_user u " +
				"JOIN sys_role r ON r.role_id = u.role_id AND r.role_key = 'recycler' AND r.deleted_at = 0 " +
				"WHERE u.deleted_at = 0 AND (u.staff_no IS NULL OR u.staff_no = '') " +
				"ORDER BY u.created_at ASC, u.user_id ASC",
		).Scan(&ids).Error; err != nil {
			return fmt.Errorf("query staff without no: %w", err)
		}
		for _, id := range ids {
			maxSeq++
			if err := tx.Exec(
				"UPDATE sys_user SET staff_no = ? WHERE user_id = ?", staffNoFormat(maxSeq), id,
			).Error; err != nil {
				return fmt.Errorf("backfill staff_no for %d: %w", id, err)
			}
		}

		exists, err := staffNoIndexExists(tx)
		if err != nil {
			return err
		}
		if !exists {
			if err := tx.Exec("ALTER TABLE sys_user ADD UNIQUE KEY " + staffNoIndex + " (staff_no)").Error; err != nil {
				return fmt.Errorf("add staff_no unique index: %w", err)
			}
		}

		// 记录必须由迁移自己写：框架的 apply 循环只查 sys_migration 决定是否
		// 执行，不代写记录。少了这句，本条会一直停在 pending，每次 migrate
		// 都重跑一遍。
		return tx.Create(&common.Migration{Version: version}).Error
	})
}

// staffNoFormat 序号补足三位；超过 999 自然扩位（YG1000），不做定长截断——
// 编号一旦发给员工就不能再变，扩位比回绕安全。
func staffNoFormat(seq int) string {
	return fmt.Sprintf("YG%03d", seq)
}

func staffNoColumnExists(tx *gorm.DB) (bool, error) {
	var cnt int64
	err := tx.Raw(
		"SELECT COUNT(*) FROM information_schema.columns " +
			"WHERE table_schema = DATABASE() AND table_name = 'sys_user' AND column_name = 'staff_no'",
	).Scan(&cnt).Error
	if err != nil {
		return false, fmt.Errorf("check column staff_no: %w", err)
	}
	return cnt > 0, nil
}

func staffNoIndexExists(tx *gorm.DB) (bool, error) {
	var cnt int64
	err := tx.Raw(
		"SELECT COUNT(*) FROM information_schema.statistics "+
			"WHERE table_schema = DATABASE() AND table_name = 'sys_user' AND index_name = ?",
		staffNoIndex,
	).Scan(&cnt).Error
	if err != nil {
		return false, fmt.Errorf("check index %s: %w", staffNoIndex, err)
	}
	return cnt > 0, nil
}

func staffNoMaxSeq(tx *gorm.DB) (int, error) {
	var maxSeq int
	err := tx.Raw(
		"SELECT COALESCE(MAX(CAST(SUBSTRING(staff_no, 3) AS UNSIGNED)), 0) FROM sys_user WHERE staff_no LIKE 'YG%'",
	).Scan(&maxSeq).Error
	if err != nil {
		return 0, fmt.Errorf("query max staff_no: %w", err)
	}
	return maxSeq, nil
}
