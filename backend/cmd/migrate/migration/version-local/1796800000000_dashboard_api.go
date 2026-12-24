package version_local

import (
	"errors"
	"runtime"

	"gorm.io/gorm"

	"go-admin/app/admin/models"
	"go-admin/cmd/migrate/migration"
	common "go-admin/common/models"
)

// 后台首页业务看板接口 GET /api/v1/biz-stat/dashboard 的登记与授权。
//
// 与 1796600000000 同一套口径：按 path + action 定位 sys_api（不硬编码 id），
// 同时补 sys_menu_api_rule（防止保存角色时策略被重建覆盖）与 station_admin 策略。
// admin 走中间件旁路，无需策略。
func init() {
	_, fileName, _, _ := runtime.Caller(0)
	migration.Migrate.SetVersion(migration.GetFilename(fileName), _1796800000000DashboardApi)
}

// statMenuIDDashboard 「清运统计」菜单 id，与生产 9032 一致。
const statMenuIDDashboard = 9032

func _1796800000000DashboardApi(db *gorm.DB, version string) error {
	return db.Transaction(func(tx *gorm.DB) error {
		want := models.SysApi{
			Title:  "首页业务看板",
			Path:   "/api/v1/biz-stat/dashboard",
			Action: "GET",
			Handle: "go-admin/app/biz/apis.AdminStatApi.Dashboard",
		}

		var api models.SysApi
		err := tx.Where("path = ? AND action = ? AND deleted_at = 0", want.Path, want.Action).First(&api).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			api = want
			api.Type = "SYS"
			if err := tx.Create(&api).Error; err != nil {
				return err
			}
		} else if err != nil {
			return err
		}

		if err := tx.Exec(
			"INSERT INTO sys_menu_api_rule (sys_menu_menu_id, sys_api_id) SELECT ?, ? WHERE NOT EXISTS (SELECT 1 FROM sys_menu_api_rule WHERE sys_menu_menu_id = ? AND sys_api_id = ?)",
			statMenuIDDashboard, api.Id, statMenuIDDashboard, api.Id,
		).Error; err != nil {
			return err
		}

		if err := tx.Exec(
			"INSERT INTO casbin_rule (ptype, v0, v1, v2, v3, v4, v5) SELECT 'p', ?, ?, ?, '', '', '' WHERE NOT EXISTS (SELECT 1 FROM casbin_rule WHERE ptype = 'p' AND v0 = ? AND v1 = ? AND v2 = ?)",
			"station_admin", api.Path, api.Action, "station_admin", api.Path, api.Action,
		).Error; err != nil {
			return err
		}

		return tx.Create(&common.Migration{Version: version}).Error
	})
}
