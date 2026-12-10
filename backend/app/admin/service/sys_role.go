package service

import (
	"errors"
	"fmt"

	"github.com/go-admin-team/go-admin-core/v2/sdk/config"
	"gorm.io/gorm/clause"

	"github.com/casbin/casbin/v3"

	"github.com/go-admin-team/go-admin-core/v2/sdk/service"
	"gorm.io/gorm"

	"go-admin/app/admin/models"
	"go-admin/app/admin/service/dto"
	cDto "go-admin/common/dto"
)

type SysRole struct {
	service.Service
}

// RoleInUseError 角色仍被账号引用。单独一个类型而不是字符串错误：
// api 层要据此返回 400（参数/业务校验），而不是 500（服务端故障）。
type RoleInUseError struct {
	Count int64
}

func (e *RoleInUseError) Error() string {
	return fmt.Sprintf("该角色下还有 %d 名员工，不能删除或停用", e.Count)
}

// LockRoleById 在事务内锁住角色行（SELECT ... FOR UPDATE），返回加锁后的角色。
//
// 这是「员工建号」与「角色删除/停用」之间唯一的同步点。sys_user.role_id 没有
// 外键，数据库不会拦住一个指向已删角色的账号，只能靠两边争抢同一行的写锁来排序：
//   - 删除方先锁行、再数人数，此刻建号方排在锁外；
//   - 建号方先锁行、再插 sys_user，此刻删除方排在锁外。
//
// 任何一侧漏掉这把锁，就会出现「账号建好了、角色被删了」——那个人能登录，
// 但基于角色的鉴权什么都查不到，而列表里看起来一切正常。
//
// 一律按主键 role_id 加锁，不按 role_key：role_key 是二级唯一索引，走它会先锁
// 索引项再锁主键行，与只锁主键的路径形成两种加锁顺序；同一把锁走同一条索引，
// 才不会两边互相咬住。
//
// 角色已被软删时返回 gorm.ErrRecordNotFound（soft_delete 插件自动带上
// deleted_at = 0），调用方据此判定「角色已不存在」。
func LockRoleById(tx *gorm.DB, roleId int) (*models.SysRole, error) {
	if tx == nil {
		return nil, errors.New("锁定角色时缺少数据库事务")
	}
	if roleId <= 0 {
		return nil, errors.New("角色标识无效")
	}
	var role models.SysRole
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("role_id = ?", roleId).Limit(1).Find(&role).Error; err != nil {
		return nil, err
	}
	if role.RoleId == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &role, nil
}

// assertRoleUnused 角色被账号引用时禁止删除或停用。
//
// 先锁角色行再计数：计数与删除之间如果有人被赋了该角色，那个人的 role_id 会
// 指向一个不存在的角色。锁在手上时，所有建号事务都排在锁外，数出来的就是
// 「删除生效那一刻」的人数。
// assertCanDisableRole 只在「本次把角色从启用改成停用」时校验是否还有人用。
//
// Update（PUT /role/:id）的 DTO 带 Status，但不走 UpdateStatus，早先这里既不
// 锁也不查人数：改个表单把 status 从 2 改成 1，就能绕开「有人在用禁止停用」，
// 那批人下次登录菜单和接口全 403，现场只会报「系统坏了」。已是停用状态的角
// 色再编辑其他字段不拦——挂在它下面的员工是历史数据。
func (e *SysRole) assertCanDisableRole(tx *gorm.DB, roleId int, newStatus string) error {
	if newStatus != models.RoleStatusDisabled {
		return nil
	}
	role, err := LockRoleById(tx, roleId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("角色不存在")
		}
		e.Log.Errorf("lock role %d error: %s", roleId, err)
		return err
	}
	if role.Status != models.RoleStatusEnabled {
		return nil
	}
	var used int64
	if err = tx.Model(&models.SysUser{}).
		Where("role_id = ? AND deleted_at = 0", roleId).Count(&used).Error; err != nil {
		e.Log.Errorf("count role usage %d error: %s", roleId, err)
		return err
	}
	if used > 0 {
		return &RoleInUseError{Count: used}
	}
	return nil
}

func (e *SysRole) assertRoleUnused(tx *gorm.DB, roleId int) error {
	// 计数本身不用再加 FOR UPDATE：角色行锁已经把「数人数 + 删角色」框成临界区。
	// 这一步失败只可能是角色不存在（已被删掉或从未存在）。
	if _, err := LockRoleById(tx, roleId); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("角色不存在")
		}
		e.Log.Errorf("lock role %d error: %s", roleId, err)
		return err
	}

	var used int64
	if err := tx.Model(&models.SysUser{}).
		Where("role_id = ? AND deleted_at = 0", roleId).Count(&used).Error; err != nil {
		e.Log.Errorf("count role usage %d error: %s", roleId, err)
		return err
	}
	if used > 0 {
		return &RoleInUseError{Count: used}
	}
	return nil
}

// GetPage 获取SysRole列表
func (e *SysRole) GetPage(c *dto.SysRoleGetPageReq, list *[]models.SysRole, count *int64) error {
	var err error
	var data models.SysRole

	err = e.Orm.Model(&data).Preload("SysMenu").
		Scopes(
			cDto.MakeCondition(c.GetNeedSearch()),
			cDto.Paginate(c.GetPageSize(), c.GetPageIndex()),
		).
		Find(list).Limit(-1).Offset(-1).
		Count(count).Error
	if err != nil {
		e.Log.Errorf("db error:%s", err)
		return err
	}
	return nil
}

// Get 获取SysRole对象
func (e *SysRole) Get(d *dto.SysRoleGetReq, model *models.SysRole) error {
	var err error
	db := e.Orm.First(model, d.GetId())
	err = db.Error
	if err != nil && errors.Is(err, gorm.ErrRecordNotFound) {
		err = errors.New("查看对象不存在或无权查看")
		e.Log.Errorf("db error:%s", err)
		return err
	}
	if err != nil {
		e.Log.Errorf("db error:%s", err)
		return err
	}
	model.MenuIds, err = e.GetRoleMenuId(model.RoleId)
	if err != nil {
		e.Log.Errorf("get menuIds error, %s", err.Error())
		return err
	}
	return nil
}

// Insert 创建SysRole对象
func (e *SysRole) Insert(c *dto.SysRoleInsertReq, cb *casbin.SyncedEnforcer) error {
	var err error
	var data models.SysRole
	var dataMenu []models.SysMenu
	err = e.Orm.Preload("SysApi").Where("menu_id in ?", c.MenuIds).Find(&dataMenu).Error
	if err != nil {
		e.Log.Errorf("db error:%s", err)
		return err
	}
	c.SysMenu = dataMenu
	c.Generate(&data)
	tx := e.Orm
	if config.DatabaseConfig.Driver != "sqlite3" {
		tx = e.Orm.Begin()
		defer func() {
			if err != nil {
				tx.Rollback()
			} else {
				tx.Commit()
			}
		}()
	}
	var count int64
	err = tx.Model(&data).Where("role_key = ?", c.RoleKey).Count(&count).Error
	if err != nil {
		e.Log.Errorf("db error:%s", err)
		return err
	}

	if count > 0 {
		err = errors.New("roleKey已存在，需更换在提交！")
		e.Log.Errorf("db error:%s", err)
		return err
	}

	err = tx.Create(&data).Error
	if err != nil {
		e.Log.Errorf("db error:%s", err)
		return err
	}

	mp := make(map[string]interface{}, 0)
	polices := make([][]string, 0)
	for _, menu := range dataMenu {
		for _, api := range menu.SysApi {
			if mp[data.RoleKey+"-"+api.Path+"-"+api.Action] != "" {
				mp[data.RoleKey+"-"+api.Path+"-"+api.Action] = ""
				polices = append(polices, []string{data.RoleKey, api.Path, api.Action})
			}
		}
	}

	if len(polices) <= 0 {
		return nil
	}

	// 写入 sys_casbin_rule 权限表里 当前角色数据的记录
	_, err = cb.AddNamedPolicies("p", polices)
	if err != nil {
		return err
	}

	return nil
}

// Update 修改SysRole对象
func (e *SysRole) Update(c *dto.SysRoleUpdateReq, cb *casbin.SyncedEnforcer) error {
	var err error
	tx := e.Orm
	if config.DatabaseConfig.Driver != "sqlite3" {
		tx = e.Orm.Begin()
		defer func() {
			if err != nil {
				tx.Rollback()
			} else {
				tx.Commit()
			}
		}()
	}
	var model = models.SysRole{}
	var mlist = make([]models.SysMenu, 0)
	// 停用方向的校验必须排在第一次普通读之前：read view 一旦在这里定下来，
	// 后面即使等到锁，COUNT 也看不见等锁期间提交的新员工。
	if err = e.assertCanDisableRole(tx, c.RoleId, c.Status); err != nil {
		return err
	}
	tx.Preload("SysMenu").First(&model, c.GetId())
	tx.Preload("SysApi").Where("menu_id in ?", c.MenuIds).Find(&mlist)
	err = tx.Model(&model).Association("SysMenu").Delete(model.SysMenu)
	if err != nil {
		e.Log.Errorf("delete policy error:%s", err)
		return err
	}
	c.Generate(&model)
	model.SysMenu = &mlist
	// 更新关联的数据，使用 FullSaveAssociations 模式
	db := tx.Session(&gorm.Session{FullSaveAssociations: true}).Debug().Save(&model)

	if err = db.Error; err != nil {
		e.Log.Errorf("db error:%s", err)
		return err
	}
	if db.RowsAffected == 0 {
		return errors.New("无权更新该数据")
	}

	// 清除 sys_casbin_rule 权限表里 当前角色的所有记录
	_, err = cb.RemoveFilteredPolicy(0, model.RoleKey)
	if err != nil {
		e.Log.Errorf("delete policy error:%s", err)
		return err
	}
	mp := make(map[string]interface{}, 0)
	polices := make([][]string, 0)
	for _, menu := range mlist {
		for _, api := range menu.SysApi {
			if mp[model.RoleKey+"-"+api.Path+"-"+api.Action] != "" {
				mp[model.RoleKey+"-"+api.Path+"-"+api.Action] = ""
				//_, err = cb.AddNamedPolicy("p", model.RoleKey, api.Path, api.Action)
				polices = append(polices, []string{model.RoleKey, api.Path, api.Action})
			}
		}
	}
	if len(polices) <= 0 {
		return nil
	}

	// 写入 sys_casbin_rule 权限表里 当前角色数据的记录
	_, err = cb.AddNamedPolicies("p", polices)
	if err != nil {
		return err
	}
	return nil
}

// Remove 删除SysRole
func (e *SysRole) Remove(c *dto.SysRoleDeleteReq, cb *casbin.SyncedEnforcer) error {
	var err error
	tx := e.Orm
	if config.DatabaseConfig.Driver != "sqlite3" {
		tx = e.Orm.Begin()
		defer func() {
			if err != nil {
				tx.Rollback()
			} else {
				tx.Commit()
			}
		}()
	}
	if len(c.Ids) == 0 {
		return errors.New("未指定要删除的角色")
	}
	// 批量删除逐个检查：只要有一个角色还有人用，整批拒绝，不做「删一半」。
	for _, roleId := range c.Ids {
		if err = e.assertRoleUnused(tx, roleId); err != nil {
			return err
		}
	}
	var model = models.SysRole{}
	tx.Preload("SysMenu").Preload("SysDept").First(&model, c.GetId())
	//删除 SysRole 时，同时删除角色所有 关联其它表 记录 (SysMenu 和 SysMenu)
	db := tx.Select(clause.Associations).Delete(&model)

	if err = db.Error; err != nil {
		e.Log.Errorf("db error:%s", err)
		return err
	}
	if db.RowsAffected == 0 {
		return errors.New("无权更新该数据")
	}

	// 清除 sys_casbin_rule 权限表里 当前角色的所有记录
	_, _ = cb.RemoveFilteredPolicy(0, model.RoleKey)

	return nil
}

// GetRoleMenuId 获取角色对应的菜单ids
func (e *SysRole) GetRoleMenuId(roleId int) ([]int, error) {
	menuIds := make([]int, 0)
	model := models.SysRole{}
	model.RoleId = roleId
	if err := e.Orm.Model(&model).Preload("SysMenu").First(&model).Error; err != nil {
		return nil, err
	}
	l := *model.SysMenu
	for i := 0; i < len(l); i++ {
		menuIds = append(menuIds, l[i].MenuId)
	}
	return menuIds, nil
}

func (e *SysRole) UpdateDataScope(c *dto.RoleDataScopeReq) *SysRole {
	var err error
	tx := e.Orm
	if config.DatabaseConfig.Driver != "sqlite3" {
		tx = e.Orm.Begin()
		defer func() {
			if err != nil {
				tx.Rollback()
			} else {
				tx.Commit()
			}
		}()
	}
	var dlist = make([]models.SysDept, 0)
	var model = models.SysRole{}
	tx.Preload("SysDept").First(&model, c.RoleId)
	tx.Where("dept_id in ?", c.DeptIds).Find(&dlist)
	// 删除SysRole 和 SysDept 的关联关系
	err = tx.Model(&model).Association("SysDept").Delete(model.SysDept)
	if err != nil {
		e.Log.Errorf("delete SysDept error:%s", err)
		_ = e.AddError(err)
		return e
	}
	c.Generate(&model)
	model.SysDept = dlist
	// 更新关联的数据，使用 FullSaveAssociations 模式
	db := tx.Model(&model).Session(&gorm.Session{FullSaveAssociations: true}).Debug().Save(&model)
	if err = db.Error; err != nil {
		e.Log.Errorf("db error:%s", err)
		_ = e.AddError(err)
		return e
	}
	if db.RowsAffected == 0 {
		_ = e.AddError(errors.New("无权更新该数据"))
		return e
	}
	return e
}

// UpdateStatus 修改SysRole对象status
func (e *SysRole) UpdateStatus(c *dto.UpdateStatusReq) error {
	var err error
	tx := e.Orm
	if config.DatabaseConfig.Driver != "sqlite3" {
		tx = e.Orm.Begin()
		defer func() {
			if err != nil {
				tx.Rollback()
			} else {
				tx.Commit()
			}
		}()
	}
	var model = models.SysRole{}
	// 停用一个仍有人在用的角色，等于把这批人的权限当场摘掉：他们还能登录，
	// 但菜单和接口全部 403，现场只会报「系统坏了」。启用方向不拦。
	//
	// 顺序上必须先检查、后读行。assertRoleUnused 的 COUNT 依赖「它自己那条
	// 快照读是事务里的第一次」——这样数出来的才是拿到锁那一刻的人数。若在它
	// 之前先 tx.First 一次，read view 就在这里定下来（RR 下整事务复用），
	// 之后即使等到锁，COUNT 也看不见等锁期间提交的新员工，于是「有人在用」
	// 被判成「没人用」，角色照样被停掉。
	if c.Status != models.RoleStatusEnabled {
		if err = e.assertRoleUnused(tx, c.RoleId); err != nil {
			return err
		}
	}
	tx.First(&model, c.GetId())
	c.Generate(&model)
	// 更新关联的数据，使用 FullSaveAssociations 模式
	db := tx.Session(&gorm.Session{FullSaveAssociations: true}).Debug().Save(&model)
	if err = db.Error; err != nil {
		e.Log.Errorf("db error:%s", err)
		return err
	}
	if db.RowsAffected == 0 {
		return errors.New("无权更新该数据")
	}
	return nil
}

// GetWithName 获取SysRole对象
func (e *SysRole) GetWithName(d *dto.SysRoleByName, model *models.SysRole) *SysRole {
	var err error
	db := e.Orm.Where("role_name = ?", d.RoleName).First(model)
	err = db.Error
	if err != nil && errors.Is(err, gorm.ErrRecordNotFound) {
		err = errors.New("查看对象不存在或无权查看")
		e.Log.Errorf("db error:%s", err)
		_ = e.AddError(err)
		return e
	}
	if err != nil {
		e.Log.Errorf("db error:%s", err)
		_ = e.AddError(err)
		return e
	}
	model.MenuIds, err = e.GetRoleMenuId(model.RoleId)
	if err != nil {
		e.Log.Errorf("get menuIds error, %s", err.Error())
		_ = e.AddError(err)
		return e
	}
	return e
}

// GetById 获取SysRole对象
func (e *SysRole) GetById(roleId int) ([]string, error) {
	permissions := make([]string, 0)
	model := models.SysRole{}
	model.RoleId = roleId
	if err := e.Orm.Model(&model).Preload("SysMenu").First(&model).Error; err != nil {
		return nil, err
	}
	l := *model.SysMenu
	for i := 0; i < len(l); i++ {
		if l[i].Permission != "" {
			permissions = append(permissions, l[i].Permission)
		}
	}
	return permissions, nil
}
