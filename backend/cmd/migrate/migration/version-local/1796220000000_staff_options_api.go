package version_local

import (
	"errors"
	"runtime"

	"gorm.io/gorm"

	"go-admin/app/admin/models"
	"go-admin/cmd/migrate/migration"
	common "go-admin/common/models"
)

// 回收人员下拉的新路径 /api/v1/biz-order/staff-options。
//
// 旧路径 /driver-options 保留：后台页面可能还有缓存版本在用，两套路径指向
// 同一个 handler，删旧路径放到下一轮清理。只补新路径的接口记录与授权。
func init() {
	_, fileName, _, _ := runtime.Caller(0)
	migration.Migrate.SetVersion(migration.GetFilename(fileName), _1796220000000StaffOptionsApi)
}

// orderMenuIDStaffOptions 「回收单列表」菜单 id，与 1796111232247 保持一致。
const orderMenuIDStaffOptions = 9030

func _1796220000000StaffOptionsApi(db *gorm.DB, version string) error {
	return db.Transaction(func(tx *gorm.DB) error {
		want := models.SysApi{Title: "回收人员下拉（staff）", Path: "/api/v1/biz-order/staff-options", Action: "GET"}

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

		// 菜单接口权限：角色管理保存时会从这张表回填，只写 casbin 会被覆盖丢失。
		if err := tx.Exec(
			"INSERT INTO sys_menu_api_rule (sys_menu_menu_id, sys_api_id) SELECT ?, ? WHERE NOT EXISTS (SELECT 1 FROM sys_menu_api_rule WHERE sys_menu_menu_id = ? AND sys_api_id = ?)",
			orderMenuIDStaffOptions, api.Id, orderMenuIDStaffOptions, api.Id,
		).Error; err != nil {
			return err
		}

		// 站点管理员需要在录入/编辑回收单时选人；admin 走中间件旁路，不需要策略。
		if err := tx.Exec(
			"INSERT INTO casbin_rule (ptype, v0, v1, v2, v3, v4, v5) SELECT 'p', ?, ?, ?, '', '', '' WHERE NOT EXISTS (SELECT 1 FROM casbin_rule WHERE ptype = 'p' AND v0 = ? AND v1 = ? AND v2 = ?)",
			"station_admin", api.Path, api.Action, "station_admin", api.Path, api.Action,
		).Error; err != nil {
			return err
		}

		return tx.Create(&common.Migration{Version: version}).Error
	})
}
