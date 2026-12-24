package version_local

import (
	"errors"
	"fmt"
	"runtime"

	"gorm.io/gorm"

	"go-admin/app/admin/models"
	bizModels "go-admin/app/biz/models"
	"go-admin/cmd/migrate/migration"
	common "go-admin/common/models"
)

// 车辆管理：车辆档案表 + 回收单/结算记录车辆与重量快照列 + 后台菜单/API/权限。
//
// 重量口径：total_weight 存净重（gross_weight - tare_weight_snapshot）；
// biz_order 与 biz_order_settle_record 的 total_weight 都必须写净重，因为
// 看板与清运统计都是 SUM(biz_order_settle_record.total_weight)。
//
// 全部操作幂等：建表用 IF NOT EXISTS，加列先查 information_schema。
func init() {
	_, fileName, _, _ := runtime.Caller(0)
	migration.Migrate.SetVersion(migration.GetFilename(fileName), _1796700000000VehicleMgmt)
}

// 车辆管理菜单挂在清运业务（9029）下，排在分类设置（sort 50）之后。
const (
	vehicleMgmtMenuID   = 9048
	vehicleMgmtParentID = 9029
)

type vehicleAPI struct {
	title  string
	path   string
	action string
	handle string
}

var vehicleAPIs = []vehicleAPI{
	{"车辆列表", "/api/v1/biz-vehicle", "GET", "go-admin/app/biz/apis.AdminVehicleApi.List"},
	{"车辆下拉选项", "/api/v1/biz-vehicle/options", "GET", "go-admin/app/biz/apis.AdminVehicleApi.Options"},
	{"车辆新增", "/api/v1/biz-vehicle", "POST", "go-admin/app/biz/apis.AdminVehicleApi.Insert"},
	{"车辆启停", "/api/v1/biz-vehicle/:id/status", "PUT", "go-admin/app/biz/apis.AdminVehicleApi.UpdateStatus"},
	{"车辆删除", "/api/v1/biz-vehicle/:id", "DELETE", "go-admin/app/biz/apis.AdminVehicleApi.Delete"},
	{"车辆照片上传", "/api/v1/biz-vehicle/upload", "POST", "go-admin/app/biz/apis.AdminVehicleApi.Upload"},
}

func _1796700000000VehicleMgmt(db *gorm.DB, version string) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if err := createBizVehicleTable(tx); err != nil {
			return err
		}
		if err := addVehicleOrderColumns(tx); err != nil {
			return err
		}
		if err := setupVehicleMenuAndAPIs(tx); err != nil {
			return err
		}
		return tx.Create(&common.Migration{Version: version}).Error
	})
}

func createBizVehicleTable(tx *gorm.DB) error {
	if tx.Migrator().HasTable(&bizModels.BizVehicle{}) {
		return nil
	}
	ddl := "CREATE TABLE IF NOT EXISTS `biz_vehicle` (" +
		"`id` bigint NOT NULL AUTO_INCREMENT," +
		"`plate_no` varchar(32) NOT NULL COMMENT '车牌号'," +
		"`tare_weight` decimal(12,3) NOT NULL COMMENT '车辆自重(kg)'," +
		"`photos` json DEFAULT NULL COMMENT '车辆照片(最多2张)'," +
		"`status` tinyint NOT NULL DEFAULT 1 COMMENT '1启用 0停用'," +
		"`remark` varchar(255) NOT NULL DEFAULT '' COMMENT '备注'," +
		"`create_by` bigint DEFAULT NULL," +
		"`update_by` bigint DEFAULT NULL," +
		"`created_at` datetime(3) DEFAULT CURRENT_TIMESTAMP(3)," +
		"`updated_at` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3)," +
		"`deleted_at` bigint NOT NULL DEFAULT 0 COMMENT '软删标记（go-admin 约定）'," +
		"PRIMARY KEY (`id`)," +
		"UNIQUE KEY `uk_biz_vehicle_plate_no` (`plate_no`,`deleted_at`)," +
		"KEY `idx_biz_vehicle_deleted_at` (`deleted_at`)" +
		") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='车辆档案（全公司共享，只增不改）'"
	return tx.Exec(ddl).Error
}

func addVehicleOrderColumns(tx *gorm.DB) error {
	orderCols := []struct {
		name string
		ddl  string
	}{
		{"vehicle_id", "ALTER TABLE biz_order ADD COLUMN vehicle_id BIGINT NULL COMMENT '车辆ID biz_vehicle.id' AFTER source"},
		{"plate_no_snapshot", "ALTER TABLE biz_order ADD COLUMN plate_no_snapshot VARCHAR(32) NULL COMMENT '车牌号快照' AFTER vehicle_id"},
		{"tare_weight_snapshot", "ALTER TABLE biz_order ADD COLUMN tare_weight_snapshot DECIMAL(12,3) NULL COMMENT '车辆自重快照(kg)' AFTER plate_no_snapshot"},
		{"gross_weight", "ALTER TABLE biz_order ADD COLUMN gross_weight DECIMAL(12,3) NULL COMMENT '总毛重(kg)' AFTER tare_weight_snapshot"},
		{"net_weight", "ALTER TABLE biz_order ADD COLUMN net_weight DECIMAL(12,3) NULL COMMENT '货物净重(kg)' AFTER gross_weight"},
	}
	for _, c := range orderCols {
		exists, err := vehicleColumnExists(tx, "biz_order", c.name)
		if err != nil {
			return err
		}
		if exists {
			continue
		}
		if err := tx.Exec(c.ddl).Error; err != nil {
			return fmt.Errorf("add biz_order.%s: %w", c.name, err)
		}
	}
	// 精度与结算记录/净重字段对齐：3 位小数，避免写净重时静默舍入。
	var colType string
	if err := tx.Raw(
		"SELECT COLUMN_TYPE FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'biz_order' AND column_name = 'total_weight'",
	).Scan(&colType).Error; err != nil {
		return err
	}
	if colType != "decimal(12,3)" {
		if err := tx.Exec("ALTER TABLE biz_order MODIFY COLUMN total_weight DECIMAL(12,3) NULL COMMENT '货物净重(kg)（同步 net_weight，历史单保留原值）'").Error; err != nil {
			return fmt.Errorf("modify biz_order.total_weight: %w", err)
		}
	}
	hasIdx, err := vehicleIndexExists(tx, "biz_order", "idx_biz_order_vehicle")
	if err != nil {
		return err
	}
	if !hasIdx {
		if err := tx.Exec("ALTER TABLE biz_order ADD INDEX idx_biz_order_vehicle (vehicle_id)").Error; err != nil {
			return fmt.Errorf("add idx_biz_order_vehicle: %w", err)
		}
	}

	settleCols := []struct {
		name string
		ddl  string
	}{
		{"vehicle_id", "ALTER TABLE biz_order_settle_record ADD COLUMN vehicle_id BIGINT NULL COMMENT '车辆ID biz_vehicle.id' AFTER order_id"},
		{"plate_no", "ALTER TABLE biz_order_settle_record ADD COLUMN plate_no VARCHAR(32) NULL COMMENT '车牌号快照' AFTER vehicle_id"},
		{"tare_weight", "ALTER TABLE biz_order_settle_record ADD COLUMN tare_weight DECIMAL(12,3) NULL COMMENT '车辆自重(kg)' AFTER plate_no"},
		{"gross_weight", "ALTER TABLE biz_order_settle_record ADD COLUMN gross_weight DECIMAL(12,3) NULL COMMENT '总毛重(kg)' AFTER total_weight"},
		{"net_weight", "ALTER TABLE biz_order_settle_record ADD COLUMN net_weight DECIMAL(12,3) NULL COMMENT '货物净重(kg)' AFTER gross_weight"},
	}
	for _, c := range settleCols {
		exists, err := vehicleColumnExists(tx, "biz_order_settle_record", c.name)
		if err != nil {
			return err
		}
		if exists {
			continue
		}
		if err := tx.Exec(c.ddl).Error; err != nil {
			return fmt.Errorf("add biz_order_settle_record.%s: %w", c.name, err)
		}
	}
	return nil
}

func vehicleColumnExists(tx *gorm.DB, table, column string) (bool, error) {
	var n int64
	if err := tx.Raw(
		"SELECT COUNT(*) FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = ? AND column_name = ?",
		table, column,
	).Scan(&n).Error; err != nil {
		return false, err
	}
	return n > 0, nil
}

func vehicleIndexExists(tx *gorm.DB, table, index string) (bool, error) {
	var n int64
	if err := tx.Raw(
		"SELECT COUNT(*) FROM information_schema.statistics WHERE table_schema = DATABASE() AND table_name = ? AND index_name = ?",
		table, index,
	).Scan(&n).Error; err != nil {
		return false, err
	}
	return n > 0, nil
}

func setupVehicleMenuAndAPIs(tx *gorm.DB) error {
	var menu models.SysMenu
	err := tx.Where("menu_id = ?", vehicleMgmtMenuID).First(&menu).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		menu = models.SysMenu{
			MenuId:     vehicleMgmtMenuID,
			MenuName:   "BizVehicleManage",
			Title:      "车辆管理",
			Icon:       "table",
			Path:       "/biz/vehicle",
			Paths:      fmt.Sprintf("/%d/%d", vehicleMgmtParentID, vehicleMgmtMenuID),
			MenuType:   "C",
			Action:     "无",
			Permission: "admin:bizVehicle:list",
			ParentId:   vehicleMgmtParentID,
			Component:  "/biz/vehicle/index",
			Sort:       55,
			Visible:    "0",
			IsFrame:    "1",
		}
		if err := tx.Create(&menu).Error; err != nil {
			return fmt.Errorf("create vehicle menu: %w", err)
		}
	} else if err != nil {
		return err
	}

	for _, item := range vehicleAPIs {
		var api models.SysApi
		err := tx.Where("path = ? AND action = ? AND deleted_at = 0", item.path, item.action).First(&api).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			api = models.SysApi{Handle: item.handle, Title: item.title, Path: item.path, Action: item.action, Type: "SYS"}
			if err := tx.Create(&api).Error; err != nil {
				return fmt.Errorf("create vehicle api %s %s: %w", item.action, item.path, err)
			}
		} else if err != nil {
			return err
		}
		if err := tx.Exec(
			"INSERT INTO sys_menu_api_rule (sys_menu_menu_id, sys_api_id) SELECT ?, ? WHERE NOT EXISTS (SELECT 1 FROM sys_menu_api_rule WHERE sys_menu_menu_id = ? AND sys_api_id = ?)",
			vehicleMgmtMenuID, api.Id, vehicleMgmtMenuID, api.Id,
		).Error; err != nil {
			return err
		}
	}

	// station_admin 拥有车辆管理全部接口；station_chief 录单时需要选车/新增/上传。
	grants := map[string][]string{
		"station_admin": {"GET", "POST", "PUT", "DELETE"},
		"station_chief": {"GET /api/v1/biz-vehicle/options", "POST /api/v1/biz-vehicle", "POST /api/v1/biz-vehicle/upload"},
	}
	for roleKey, methods := range grants {
		for _, item := range vehicleAPIs {
			if !vehicleRoleHasAPI(roleKey, item, methods) {
				continue
			}
			if err := tx.Exec(
				"INSERT INTO casbin_rule (ptype, v0, v1, v2, v3, v4, v5) SELECT 'p', ?, ?, ?, '', '', '' WHERE NOT EXISTS (SELECT 1 FROM casbin_rule WHERE ptype = 'p' AND v0 = ? AND v1 = ? AND v2 = ?)",
				roleKey, item.path, item.action, roleKey, item.path, item.action,
			).Error; err != nil {
				return err
			}
		}
	}

	// 菜单授权：管理员与站点管理员在侧边栏可见车辆管理。
	for _, roleKey := range []string{"admin", "station_admin"} {
		if err := tx.Exec(
			"INSERT INTO sys_role_menu (role_id, menu_id) SELECT r.role_id, ? FROM sys_role r WHERE r.role_key = ? AND r.deleted_at = 0 AND NOT EXISTS (SELECT 1 FROM sys_role_menu rm WHERE rm.role_id = r.role_id AND rm.menu_id = ?)",
			vehicleMgmtMenuID, roleKey, vehicleMgmtMenuID,
		).Error; err != nil {
			return err
		}
	}
	return nil
}

func vehicleRoleHasAPI(roleKey string, item vehicleAPI, methods []string) bool {
	if roleKey == "station_admin" {
		for _, m := range methods {
			if m == item.action {
				return true
			}
		}
		return false
	}
	want := item.action + " " + item.path
	for _, m := range methods {
		if m == want {
			return true
		}
	}
	return false
}
