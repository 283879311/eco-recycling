package version_local

import (
	"errors"
	"runtime"

	"gorm.io/gorm"

	"go-admin/app/admin/models"
	"go-admin/cmd/migrate/migration"
	common "go-admin/common/models"
)

// 扫码绑定微信：补三条后台接口的权限记录。
//
// 为什么必须显式补：Casbin 中间件只对 rolekey == "admin" 旁路，其余角色一律按
// casbin_rule 逐条匹配；不写这三条，站点管理员点「绑定微信」会拿到 403，
// 而前端看起来像按钮坏了。
//
// 同时写入 sys_menu_api_rule：管理员在角色管理里保存角色时，菜单的接口权限
// 是从这张表回填的，只写 casbin_rule 会在下一次保存时被覆盖丢失。
func init() {
	_, fileName, _, _ := runtime.Caller(0)
	migration.Migrate.SetVersion(migration.GetFilename(fileName), _1796210000000StaffWxBind)
}

// staffMenuIDBind 「站点员工」菜单 id，与 1796111232247 保持一致。
const staffMenuIDBind = 9040

func _1796210000000StaffWxBind(db *gorm.DB, version string) error {
	return db.Transaction(func(tx *gorm.DB) error {
		wants := []models.SysApi{
			{Title: "员工生成微信绑定码", Path: "/api/v1/biz-staff/:id/bind-qrcode", Action: "POST"},
			{Title: "员工解绑微信", Path: "/api/v1/biz-staff/:id/unbind-wechat", Action: "POST"},
			{Title: "员工微信绑定状态", Path: "/api/v1/biz-staff/:id/wx-bind-status", Action: "GET"},
		}

		// 菜单不存在时只补接口与策略，不制造孤儿绑定。
		var menuCount int64
		if err := tx.Model(&models.SysMenu{}).
			Where("menu_id = ? AND deleted_at = 0", staffMenuIDBind).Count(&menuCount).Error; err != nil {
			return err
		}

		for _, want := range wants {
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

			if menuCount > 0 {
				if err := tx.Exec(
					"INSERT INTO sys_menu_api_rule (sys_menu_menu_id, sys_api_id) SELECT ?, ? WHERE NOT EXISTS (SELECT 1 FROM sys_menu_api_rule WHERE sys_menu_menu_id = ? AND sys_api_id = ?)",
					staffMenuIDBind, api.Id, staffMenuIDBind, api.Id,
				).Error; err != nil {
					return err
				}
			}

			// 站点管理员（已有员工全部权限）与回收站长（只管自己站点的人）。
			// admin 走中间件旁路，不需要策略。
			for _, role := range []string{"station_admin", "station_chief"} {
				if err := tx.Exec(
					"INSERT INTO casbin_rule (ptype, v0, v1, v2, v3, v4, v5) SELECT 'p', ?, ?, ?, '', '', '' WHERE NOT EXISTS (SELECT 1 FROM casbin_rule WHERE ptype = 'p' AND v0 = ? AND v1 = ? AND v2 = ?)",
					role, api.Path, api.Action, role, api.Path, api.Action,
				).Error; err != nil {
					return err
				}
			}
		}

		return tx.Create(&common.Migration{Version: version}).Error
	})
}
