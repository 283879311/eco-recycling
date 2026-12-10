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

//  1. 把「站点员工」菜单从顶级移入「清运业务」目录下，排在「站点设置」之后。
//     菜单 path 保持 /biz/staff 不变：前端路由对以 / 开头的子路由按绝对路径处理，
//     移动父级不影响 /#/biz/staff 的访问地址。
//  2. 给「回收站长」(station_chief) 授予站点员工菜单与对应接口权限：
//     列表/详情/新增/修改/删除/批量删除/状态切换。接口权限同时写入
//     sys_menu_api_rule，管理员后续在角色管理里保存该角色时不会被覆盖丢失。
func init() {
	_, fileName, _, _ := runtime.Caller(0)
	migration.Migrate.SetVersion(migration.GetFilename(fileName), _1796111232247MoveStaffMenuIntoBiz)
}

const (
	staffMenuID = 9040
	bizMenuID   = 9029
	staffAddID  = 9041
	staffDelID  = 9042
	staffSort   = 45
)

func _1796111232247MoveStaffMenuIntoBiz(db *gorm.DB, version string) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if err := moveStaffMenu(tx); err != nil {
			return err
		}
		if err := grantStaffToStationChief(tx); err != nil {
			return err
		}
		return tx.Create(&common.Migration{Version: version}).Error
	})
}

// moveStaffMenu 把站点员工挂到清运业务下，并按 initPaths 的规则同步 paths。
func moveStaffMenu(tx *gorm.DB) error {
	var staff models.SysMenu
	if err := tx.Where("menu_id = ? AND deleted_at = 0", staffMenuID).First(&staff).Error; err != nil {
		return err
	}

	// 清运业务必须是目录型父级，否则移动后菜单树无法渲染。
	var biz models.SysMenu
	if err := tx.Where("menu_id = ? AND deleted_at = 0", bizMenuID).First(&biz).Error; err != nil {
		return err
	}
	if biz.MenuType != "M" {
		return fmt.Errorf("menu %d is not a directory", bizMenuID)
	}

	updates := map[string]interface{}{
		"parent_id": bizMenuID,
		"sort":      staffSort,
		"paths":     fmt.Sprintf("/%d/%d", bizMenuID, staffMenuID),
	}
	if err := tx.Model(&models.SysMenu{}).Where("menu_id = ?", staffMenuID).
		Updates(updates).Error; err != nil {
		return err
	}

	// 子按钮的 paths 是父路径 + / + 自身 id，整体替换旧前缀。
	for _, childID := range []int{staffAddID, staffDelID} {
		var child models.SysMenu
		if err := tx.Where("menu_id = ? AND deleted_at = 0", childID).First(&child).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				continue
			}
			return err
		}
		if err := tx.Model(&models.SysMenu{}).Where("menu_id = ?", childID).
			Update("paths", fmt.Sprintf("/%d/%d/%d", bizMenuID, staffMenuID, childID)).Error; err != nil {
			return err
		}
	}
	return nil
}

// grantStaffToStationChief 给回收站长授站点员工菜单，并绑定/写入接口权限。
func grantStaffToStationChief(tx *gorm.DB) error {
	var chief models.SysRole
	if err := tx.Where("role_key = ? AND deleted_at = 0", "station_chief").First(&chief).Error; err != nil {
		return err
	}

	for _, menuID := range []int{staffMenuID, staffAddID, staffDelID} {
		if err := tx.Exec(
			"INSERT INTO sys_role_menu (role_id, menu_id) SELECT ?, ? WHERE NOT EXISTS (SELECT 1 FROM sys_role_menu WHERE role_id = ? AND menu_id = ?)",
			chief.RoleId, menuID, chief.RoleId, menuID,
		).Error; err != nil {
			return err
		}
	}

	bindings := []struct {
		menuID int
		apis   []models.SysApi
	}{
		{staffMenuID, []models.SysApi{
			{Title: "员工列表", Path: "/api/v1/biz-staff", Action: "GET"},
			{Title: "员工详情", Path: "/api/v1/biz-staff/:id", Action: "GET"},
			{Title: "员工新增", Path: "/api/v1/biz-staff", Action: "POST"},
			{Title: "员工修改", Path: "/api/v1/biz-staff/:id", Action: "PUT"},
			{Title: "员工状态切换", Path: "/api/v1/biz-staff/:id/status", Action: "PUT"},
			{Title: "员工删除", Path: "/api/v1/biz-staff/:id", Action: "DELETE"},
			{Title: "员工批量删除", Path: "/api/v1/biz-staff", Action: "DELETE"},
		}},
		{staffAddID, []models.SysApi{
			{Title: "员工新增", Path: "/api/v1/biz-staff", Action: "POST"},
			{Title: "员工修改", Path: "/api/v1/biz-staff/:id", Action: "PUT"},
		}},
		{staffDelID, []models.SysApi{
			{Title: "员工批量删除", Path: "/api/v1/biz-staff", Action: "DELETE"},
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
