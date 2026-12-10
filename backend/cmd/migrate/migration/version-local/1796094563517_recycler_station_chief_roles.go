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

// 拆分回收站角色：原 driver 改名为「回收员」(recycler)，仅保留小程序上报能力；
// 新增「回收站长」(station_chief)，授予回收单新增/列表/查询/详情/编辑/改状态/
// 回溯/统计权限，但不授予删除。回收站长的接口权限通过 sys_menu_api_rule 绑定，
// 后续在角色管理里保存该角色时不会丢失。
func init() {
	_, fileName, _, _ := runtime.Caller(0)
	migration.Migrate.SetVersion(migration.GetFilename(fileName), _1796094563517RecyclerStationChiefRoles)
}

func _1796094563517RecyclerStationChiefRoles(db *gorm.DB, version string) error {
	return db.Transaction(func(tx *gorm.DB) error {
		// 干净库上 sys_role 由 1599190683659 的 AutoMigrate 建出，而那份模型
		// （cmd/migrate/migration/models）没有 is_staff / need_station —— 这两列
		// 当初是 12-04 对生产库手工 ALTER 加的。本迁移之后所有角色读写都依赖它
		// 们，先按 runtime 模型补齐；HasColumn 幂等，生产库早已有列，不受影响。
		m := tx.Migrator()
		for _, column := range []string{"IsStaff", "NeedStation"} {
			if !m.HasColumn(&models.SysRole{}, column) {
				if err := m.AddColumn(&models.SysRole{}, column); err != nil {
					return err
				}
			}
		}
		if err := ensureRecyclerRole(tx); err != nil {
			return err
		}
		chief, err := ensureStationChiefRole(tx)
		if err != nil {
			return err
		}
		editMenu, err := ensureOrderEditMenu(tx)
		if err != nil {
			return err
		}
		if err := grantStationChief(tx, chief.RoleId, editMenu.MenuId); err != nil {
			return err
		}
		var adminRole models.SysRole
		if err := tx.Where("role_key = ? AND deleted_at = 0", "admin").First(&adminRole).Error; err != nil {
			return err
		}
		if err := tx.Exec(
			"INSERT INTO sys_role_menu (role_id, menu_id) SELECT ?, ? WHERE NOT EXISTS (SELECT 1 FROM sys_role_menu WHERE role_id = ? AND menu_id = ?)",
			adminRole.RoleId, editMenu.MenuId, adminRole.RoleId, editMenu.MenuId,
		).Error; err != nil {
			return err
		}
		return tx.Create(&common.Migration{Version: version}).Error
	})
}

// ensureRecyclerRole 把现有 driver 角色原地改名换 key；干净库上退化为新建。
func ensureRecyclerRole(tx *gorm.DB) error {
	if err := tx.Exec(
		"UPDATE sys_role SET role_key = 'recycler', role_name = '回收员', remark = ? WHERE role_key = 'driver' AND deleted_at = 0",
		"小程序回收员，仅上报回收数据",
	).Error; err != nil {
		return err
	}
	var role models.SysRole
	err := tx.Where("role_key = ? AND deleted_at = 0", "recycler").First(&role).Error
	if err == nil {
		return nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	role = models.SysRole{
		RoleName:  "回收员",
		RoleKey:   "recycler",
		RoleSort:  2,
		Status:    "2",
		DataScope: "1",
		Remark:    "小程序回收员，仅上报回收数据",
	}
	return tx.Create(&role).Error
}

// ensureStationChiefRole 站长角色只建不指派用户，由管理员在角色管理里自行添加。
func ensureStationChiefRole(tx *gorm.DB) (*models.SysRole, error) {
	var role models.SysRole
	err := tx.Where("role_key = ? AND deleted_at = 0", "station_chief").First(&role).Error
	if err == nil {
		return &role, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	role = models.SysRole{
		RoleName:  "回收站长",
		RoleKey:   "station_chief",
		RoleSort:  3,
		Status:    "2",
		DataScope: "1",
		Remark:    "回收站管理：回收单增删改查与回溯统计，不含删除",
	}
	if err := tx.Create(&role).Error; err != nil {
		return nil, err
	}
	return &role, nil
}

// ensureOrderEditMenu 新增独立编辑权限，避免继续借用后台录单的 add 标识。
func ensureOrderEditMenu(tx *gorm.DB) (*models.SysMenu, error) {
	var menu models.SysMenu
	err := tx.Where("permission = ? AND deleted_at = 0", "admin:bizOrder:edit").First(&menu).Error
	if err == nil {
		return &menu, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	var parent models.SysMenu
	if err := tx.Where("permission = ? AND deleted_at = 0", "admin:bizOrder:list").First(&parent).Error; err != nil {
		return nil, err
	}
	menu = models.SysMenu{
		MenuName:   "BizOrderEdit",
		Title:      "修改回收单",
		Icon:       "app-group-fill",
		MenuType:   "F",
		Action:     "PUT",
		Permission: "admin:bizOrder:edit",
		ParentId:   parent.MenuId,
		Sort:       30,
		Visible:    "0",
		IsFrame:    "1",
	}
	if err := tx.Create(&menu).Error; err != nil {
		return nil, err
	}
	menu.Paths = fmt.Sprintf("/%d/%d/%d", parent.ParentId, parent.MenuId, menu.MenuId)
	if err := tx.Save(&menu).Error; err != nil {
		return nil, err
	}
	return &menu, nil
}

// grantStationChief 给站长授菜单、绑定接口并写 casbin 规则。
// 注意：这里刻意不绑定 DELETE /api/v1/biz-order，删除仍仅全局管理员可用。
func grantStationChief(tx *gorm.DB, roleID, editMenuID int) error {
	for _, menuID := range []int{9029, 9030, 9031, 9032, 9033, 9034, editMenuID} {
		if err := tx.Exec(
			"INSERT INTO sys_role_menu (role_id, menu_id) SELECT ?, ? WHERE NOT EXISTS (SELECT 1 FROM sys_role_menu WHERE role_id = ? AND menu_id = ?)",
			roleID, menuID, roleID, menuID,
		).Error; err != nil {
			return err
		}
	}

	bindings := []struct {
		menuID int
		apis   []models.SysApi
	}{
		{9030, []models.SysApi{
			{Title: "回收单列表", Path: "/api/v1/biz-order", Action: "GET"},
			{Title: "回收人员下拉", Path: "/api/v1/biz-order/staff-options", Action: "GET"},
			{Title: "站点列表", Path: "/api/v1/biz-community", Action: "GET"},
			{Title: "站点下拉", Path: "/api/v1/biz-community/options", Action: "GET"},
			{Title: "区域下拉", Path: "/api/v1/biz-region/options", Action: "GET"},
		}},
		{9031, []models.SysApi{
			{Title: "回收单回溯", Path: "/api/v1/biz-order/:id/trace", Action: "GET"},
		}},
		{9032, []models.SysApi{
			{Title: "清运统计", Path: "/api/v1/biz-stat/summary", Action: "GET"},
		}},
		{9033, []models.SysApi{
			{Title: "回收单详情", Path: "/api/v1/biz-order/:id", Action: "GET"},
		}},
		{9034, []models.SysApi{
			{Title: "后台录单", Path: "/api/v1/biz-order", Action: "POST"},
			{Title: "货物分类树", Path: "/api/v1/biz-goods-category/tree", Action: "GET"},
		}},
		{editMenuID, []models.SysApi{
			{Title: "修改回收单", Path: "/api/v1/biz-order/:id", Action: "PUT"},
			{Title: "修改回收单状态", Path: "/api/v1/biz-order/:id/status", Action: "PUT"},
		}},
	}

	for _, binding := range bindings {
		for _, want := range binding.apis {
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
				binding.menuID, api.Id, binding.menuID, api.Id,
			).Error; err != nil {
				return err
			}
			if err := tx.Exec(
				"INSERT INTO casbin_rule (ptype, v0, v1, v2, v3, v4, v5) SELECT 'p', ?, ?, ?, '', '', '' WHERE NOT EXISTS (SELECT 1 FROM casbin_rule WHERE ptype = 'p' AND v0 = ? AND v1 = ? AND v2 = ?)",
				"station_chief", api.Path, api.Action, "station_chief", api.Path, api.Action,
			).Error; err != nil {
				return err
			}
		}
	}
	return nil
}
