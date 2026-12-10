package version_local

import (
	"runtime"

	"gorm.io/gorm"

	"go-admin/app/admin/models"
	"go-admin/cmd/migrate/migration"
	common "go-admin/common/models"
)

// 隐藏「回收明细」菜单（menu_id 9031），其余一切保持原样。
//
// 背景：该菜单的页面内容（回收单号/回收人员/状态/收运地址/来源/总重量/创建时间/
// 货物描述/现场图片）在「回收单列表」中已全部具备，该菜单在导航里属于重复入口。
// 但它的路由是前端动态生成的（前端 store 走 getRoutes + import.meta.glob，
// 路由来自后端菜单而非静态路由表），直接删菜单会让回收单列表的「查看详细」按钮
// 变成死链——那个按钮正是 router.push({ name: 'BizTraceManage' })。
//
// 因此这里只把 visible 置为 '1'（隐藏），不删除菜单记录、不动权限、不动接口：
//   - 前端 generaMenu 里 hidden: item.visible != '0'，隐藏只影响侧边栏渲染
//     （SidebarItem.vue 的 v-if="!item.hidden"），路由本身仍然注册，
//     所以「查看详细」按钮依旧可跳转；
//   - 后端 menuCall 原样下发 Visible，接口权限 sys_menu_api_rule / casbin 不变；
//   - 随时把 visible 改回 '0' 即可恢复，无需重新授权。
//
// visible 不在 seed 的 specMenuFields 里（管理员手动隐藏的菜单，重新 seed 也不会
// 被改回可见），且本菜单 seed_code 为 NULL、不受 seed 管辖，因此此变更不会被
// 任何重种流程覆盖。
func init() {
	_, fileName, _, _ := runtime.Caller(0)
	migration.Migrate.SetVersion(migration.GetFilename(fileName), _1796126912050HideTraceMenu)
}

const traceMenuID = 9031

func _1796126912050HideTraceMenu(db *gorm.DB, version string) error {
	return db.Transaction(func(tx *gorm.DB) error {
		var menu models.SysMenu
		if err := tx.Where("menu_id = ? AND deleted_at = 0", traceMenuID).First(&menu).Error; err != nil {
			return err
		}

		if err := tx.Model(&models.SysMenu{}).Where("menu_id = ?", traceMenuID).
			Update("visible", "1").Error; err != nil {
			return err
		}

		return tx.Create(&common.Migration{Version: version}).Error
	})
}
