package version_local

import (
	"errors"
	"fmt"
	"runtime"

	"gorm.io/gorm"

	"go-admin/app/admin/models"
	"go-admin/cmd/migrate/migration"
	common "go-admin/common/models"
)

// 回收员微信自助注册 + 后台审核：
//
//  1. sys_user 增加微信身份与审核状态六列，wx_openid 建唯一索引
//     （一个微信只能对应一个账号，靠数据库约束而不是代码判断来保证）。
//     audit_status 默认 1，让所有存量账号自动视为「已通过」，
//     否则升级之后 driver01 这类老账号会立刻被审核中间件挡在门外。
//  2. 注册审核接口 PUT /api/v1/biz-staff/:id/audit，挂到「站点员工」菜单下，
//     新增按钮级权限 admin:bizStaff:audit，授权给 admin 与 station_chief。
func init() {
	_, fileName, _, _ := runtime.Caller(0)
	migration.Migrate.SetVersion(migration.GetFilename(fileName), _1796183200000RecyclerWxAudit)
}

const (
	wxAuditApiPath         = "/api/v1/biz-staff/:id/audit"
	wxAuditPerm            = "admin:bizStaff:audit"
	wxAuditStaffMenuID     = 9040 // 「站点员工」菜单
	wxAuditStaffParentPath = "/9029/9040"
)

func _1796183200000RecyclerWxAudit(db *gorm.DB, version string) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if err := addWxAuditColumns(tx); err != nil {
			return err
		}
		if err := addWxOpenidIndex(tx); err != nil {
			return err
		}
		if err := markExistingRecyclersApproved(tx); err != nil {
			return err
		}
		if err := grantStaffAuditApi(tx); err != nil {
			return err
		}
		return tx.Create(&common.Migration{Version: version}).Error
	})
}

// addWxAuditColumns 幂等加列：先查 information_schema，已存在则跳过。
// 顺序上把微信身份放在 status 之后、审核字段放在 remark 之后，
// 让 SHOW COLUMNS 的结果仍然读得懂。
func addWxAuditColumns(tx *gorm.DB) error {
	columns := []struct {
		name string
		ddl  string
	}{
		{"wx_openid", "ALTER TABLE sys_user ADD COLUMN wx_openid VARCHAR(64) NULL COMMENT '微信openid（小程序登录身份）' AFTER status"},
		{"wx_unionid", "ALTER TABLE sys_user ADD COLUMN wx_unionid VARCHAR(64) NULL COMMENT '微信unionid' AFTER wx_openid"},
		{"audit_status", "ALTER TABLE sys_user ADD COLUMN audit_status TINYINT NOT NULL DEFAULT 1 COMMENT '审核状态 0待审核 1已通过 2已驳回' AFTER wx_unionid"},
		{"audit_remark", "ALTER TABLE sys_user ADD COLUMN audit_remark VARCHAR(255) NULL COMMENT '审核意见/驳回原因' AFTER audit_status"},
		{"audit_at", "ALTER TABLE sys_user ADD COLUMN audit_at DATETIME(3) NULL COMMENT '审核时间' AFTER audit_remark"},
		{"audit_by", "ALTER TABLE sys_user ADD COLUMN audit_by BIGINT NULL COMMENT '审核人ID（sys_user.user_id）' AFTER audit_at"},
	}
	for _, c := range columns {
		var n int64
		if err := tx.Raw(
			"SELECT COUNT(*) FROM information_schema.columns "+
				"WHERE table_schema = DATABASE() AND table_name = 'sys_user' AND column_name = ?",
			c.name,
		).Scan(&n).Error; err != nil {
			return err
		}
		if n > 0 {
			continue
		}
		if err := tx.Exec(c.ddl).Error; err != nil {
			return fmt.Errorf("add column sys_user.%s failed: %w", c.name, err)
		}
	}
	return nil
}

// addWxOpenidIndex 唯一索引。MySQL 的唯一索引允许多个 NULL，
// 所以后台建的（没有微信的）账号可以共存，不受这条约束影响。
func addWxOpenidIndex(tx *gorm.DB) error {
	var n int64
	if err := tx.Raw(
		"SELECT COUNT(*) FROM information_schema.statistics " +
			"WHERE table_schema = DATABASE() AND table_name = 'sys_user' AND index_name = 'uk_sys_user_wx_openid'",
	).Scan(&n).Error; err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	if err := tx.Exec("ALTER TABLE sys_user ADD UNIQUE KEY uk_sys_user_wx_openid (wx_openid)").Error; err != nil {
		return fmt.Errorf("add unique index uk_sys_user_wx_openid failed: %w", err)
	}
	return nil
}

// markExistingRecyclersApproved 存量回收员一律视为已通过审核。
// 加列时的 DEFAULT 1 已经覆盖了这种情况，这里再显式写一次是为了防止
// 未来有人把默认值改成 0 之后，升级路径把老账号一起变成待审核。
func markExistingRecyclersApproved(tx *gorm.DB) error {
	return tx.Exec(
		"UPDATE sys_user u JOIN sys_role r ON r.role_id = u.role_id AND r.role_key = 'recycler' " +
			"SET u.audit_status = 1 WHERE u.audit_status <> 1 AND u.deleted_at = 0",
	).Error
}

// grantStaffAuditApi 注册接口 → 按钮菜单 → 菜单/接口规则 → 角色授权 → casbin，全部「不存在才插入」。
func grantStaffAuditApi(tx *gorm.DB) error {
	var api models.SysApi
	err := tx.Where("path = ? AND action = ? AND deleted_at = 0", wxAuditApiPath, "PUT").First(&api).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		api = models.SysApi{Title: "员工审核", Path: wxAuditApiPath, Action: "PUT"}
		api.Type = "SYS"
		if err := tx.Create(&api).Error; err != nil {
			return err
		}
	} else if err != nil {
		return err
	}

	menuId, err := ensureAuditMenu(tx)
	if err != nil {
		return err
	}

	if err := tx.Exec(
		"INSERT INTO sys_menu_api_rule (sys_menu_menu_id, sys_api_id) SELECT ?, ? "+
			"WHERE NOT EXISTS (SELECT 1 FROM sys_menu_api_rule WHERE sys_menu_menu_id = ? AND sys_api_id = ?)",
		menuId, api.Id, menuId, api.Id,
	).Error; err != nil {
		return err
	}

	// 角色 1 = admin，3 = station_chief。两个角色都能审核，站点范围由 service 层限制。
	for _, roleId := range []int{1, 3} {
		if err := tx.Exec(
			"INSERT INTO sys_role_menu (role_id, menu_id) SELECT ?, ? "+
				"WHERE NOT EXISTS (SELECT 1 FROM sys_role_menu WHERE role_id = ? AND menu_id = ?)",
			roleId, menuId, roleId, menuId,
		).Error; err != nil {
			return err
		}
	}

	for _, roleKey := range []string{"admin", "station_chief"} {
		if err := tx.Exec(
			"INSERT INTO casbin_rule (ptype, v0, v1, v2, v3, v4, v5) SELECT 'p', ?, ?, ?, '', '', '' "+
				"WHERE NOT EXISTS (SELECT 1 FROM casbin_rule WHERE ptype = 'p' AND v0 = ? AND v1 = ? AND v2 = ?)",
			roleKey, wxAuditApiPath, "PUT", roleKey, wxAuditApiPath, "PUT",
		).Error; err != nil {
			return err
		}
	}
	return nil
}

// ensureAuditMenu 确保「员工审核」按钮菜单存在，返回其 menu_id。
// paths 依赖自增主键，所以必须创建之后再回写，不能在同一条 INSERT 里拼出来。
func ensureAuditMenu(tx *gorm.DB) (int, error) {
	var menu models.SysMenu
	err := tx.Where("permission = ? AND menu_type = 'F' AND deleted_at = 0", wxAuditPerm).First(&menu).Error
	if err == nil {
		return menu.MenuId, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, err
	}

	menu = models.SysMenu{
		MenuName:   "BizStaffAudit",
		Title:      "员工审核",
		MenuType:   "F",
		Action:     "PUT",
		Permission: wxAuditPerm,
		ParentId:   wxAuditStaffMenuID,
		Sort:       8,
		Visible:    "0",
		IsFrame:    "1",
	}
	if err := tx.Create(&menu).Error; err != nil {
		return 0, err
	}
	if err := tx.Model(&models.SysMenu{}).Where("menu_id = ?", menu.MenuId).
		Update("paths", fmt.Sprintf("%s/%d", wxAuditStaffParentPath, menu.MenuId)).Error; err != nil {
		return 0, err
	}
	return menu.MenuId, nil
}
