package version_local

import (
	"errors"
	"runtime"

	"gorm.io/gorm"

	"go-admin/app/admin/models"
	"go-admin/cmd/migrate/migration"
	common "go-admin/common/models"
)

// 批量删除回收单的接口记录与授权。
//
// 后台「回收单列表」支持勾选后批量删除，对应 DELETE /api/v1/biz-order。
// 这条接口此前只在生产库手工登记过（sys_api 9077），基线里没有，导致换机
// 重新建库后：角色管理页看不到这个接口，站点管理员保存角色时也回填不出
// 对应策略，批量删除直接 403。
//
// 这里补齐三样东西，缺一不可：
//   1. sys_api 记录（角色管理页的接口树靠它显示）
//   2. sys_menu_api_rule 关联（保存角色时按「角色菜单 → 接口」重建策略，
//      只写 casbin 不写这张表会被下一次保存覆盖掉）
//   3. station_admin 的策略（新环境没人点过「保存角色」，不预置就是 403；
//      admin 走中间件旁路，不需要策略）
func init() {
	_, fileName, _, _ := runtime.Caller(0)
	migration.Migrate.SetVersion(migration.GetFilename(fileName), _1796600000000DeleteOrderApi)
}

// orderMenuIDDeleteOrder 「回收单列表」菜单 id，与 1796111232247 保持一致。
const orderMenuIDDeleteOrder = 9030

func _1796600000000DeleteOrderApi(db *gorm.DB, version string) error {
	return db.Transaction(func(tx *gorm.DB) error {
		want := models.SysApi{Title: "删除回收单", Path: "/api/v1/biz-order", Action: "DELETE"}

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
			orderMenuIDDeleteOrder, api.Id, orderMenuIDDeleteOrder, api.Id,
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
