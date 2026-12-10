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

//  1. biz_order_settle_record 增加回场分拣站两列（station_id / station_name）：
//     后台回场结算要记「回到哪个分拣站」，回收人员端打卡不传该字段，允许为空。
//  2. 注册「回收单回场结算」接口 PUT /api/v1/biz-order/:id/settle：
//     挂到「回收单编辑」按钮菜单下，并给回收站长授 casbin 权限
//     （admin 在鉴权中间件里按 rolekey 直通，不走 casbin）。
func init() {
	_, fileName, _, _ := runtime.Caller(0)
	migration.Migrate.SetVersion(migration.GetFilename(fileName), _1796136387383SettleStation)
}

const settleApiPath = "/api/v1/biz-order/:id/settle"

func _1796136387383SettleStation(db *gorm.DB, version string) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if err := addSettleStationColumns(tx); err != nil {
			return err
		}
		if err := grantSettleApi(tx); err != nil {
			return err
		}
		return tx.Create(&common.Migration{Version: version}).Error
	})
}

// addSettleStationColumns 幂等加列：先查 information_schema，已存在则跳过。
func addSettleStationColumns(tx *gorm.DB) error {
	columns := []struct {
		name string
		ddl  string
	}{
		{"station_id", "ALTER TABLE biz_order_settle_record ADD COLUMN station_id BIGINT NULL COMMENT '回场分拣站ID' AFTER remark"},
		{"station_name", "ALTER TABLE biz_order_settle_record ADD COLUMN station_name VARCHAR(128) NULL COMMENT '回场分拣站名称' AFTER station_id"},
	}
	for _, c := range columns {
		var n int64
		if err := tx.Raw(
			"SELECT COUNT(*) FROM information_schema.columns "+
				"WHERE table_schema = DATABASE() AND table_name = 'biz_order_settle_record' AND column_name = ?",
			c.name,
		).Scan(&n).Error; err != nil {
			return err
		}
		if n > 0 {
			continue
		}
		if err := tx.Exec(c.ddl).Error; err != nil {
			return fmt.Errorf("add column %s failed: %w", c.name, err)
		}
	}
	return nil
}

// grantSettleApi 注册接口、绑定菜单、授权角色，三步都是「不存在才插入」。
func grantSettleApi(tx *gorm.DB) error {
	const (
		editMenuID = 9046 // 回收单编辑按钮菜单
		apiTitle   = "回收单回场结算"
	)

	var api models.SysApi
	err := tx.Where("path = ? AND action = ? AND deleted_at = 0", settleApiPath, "PUT").First(&api).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		api = models.SysApi{Title: apiTitle, Path: settleApiPath, Action: "PUT"}
		api.Type = "SYS"
		if err := tx.Create(&api).Error; err != nil {
			return err
		}
	} else if err != nil {
		return err
	}

	if err := tx.Exec(
		"INSERT INTO sys_menu_api_rule (sys_menu_menu_id, sys_api_id) SELECT ?, ? "+
			"WHERE NOT EXISTS (SELECT 1 FROM sys_menu_api_rule WHERE sys_menu_menu_id = ? AND sys_api_id = ?)",
		editMenuID, api.Id, editMenuID, api.Id,
	).Error; err != nil {
		return err
	}

	for _, roleKey := range []string{"admin", "station_chief"} {
		if err := tx.Exec(
			"INSERT INTO casbin_rule (ptype, v0, v1, v2, v3, v4, v5) SELECT 'p', ?, ?, ?, '', '', '' "+
				"WHERE NOT EXISTS (SELECT 1 FROM casbin_rule WHERE ptype = 'p' AND v0 = ? AND v1 = ? AND v2 = ?)",
			roleKey, settleApiPath, "PUT", roleKey, settleApiPath, "PUT",
		).Error; err != nil {
			return err
		}
	}
	return nil
}
