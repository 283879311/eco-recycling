#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""3：SysRole.Update（PUT /role/:id）补上停用前的人数校验。

UpdateStatus 已经是「先 assertRoleUnused（含行锁）后 tx.First」的正确顺序，
它不经过 Update，所以这里单独补一条同样的校验。
"""
import io
import sys
import time
import shutil

P = "/home/hp/go-admin/backend/app/admin/service/sys_role.go"

OLD_CALL = '''	var model = models.SysRole{}
	var mlist = make([]models.SysMenu, 0)
	tx.Preload("SysMenu").First(&model, c.GetId())'''

NEW_CALL = '''	var model = models.SysRole{}
	var mlist = make([]models.SysMenu, 0)
	// 停用方向的校验必须排在第一次普通读之前：read view 一旦在这里定下来，
	// 后面即使等到锁，COUNT 也看不见等锁期间提交的新员工。
	if err = e.assertCanDisableRole(tx, c.RoleId, c.Status); err != nil {
		return err
	}
	tx.Preload("SysMenu").First(&model, c.GetId())'''

ANCHOR = "func (e *SysRole) assertRoleUnused(tx *gorm.DB, roleId int) error {"

NEW_FUNC = '''// assertCanDisableRole 只在「本次把角色从启用改成停用」时校验是否还有人用。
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

'''


def main():
    s = io.open(P, encoding="utf-8", newline="").read()

    if "assertCanDisableRole" in s:
        print("ABORT —— 似乎已改过")
        return 1
    if s.count(OLD_CALL) != 1:
        print("ABORT —— Update 里的锚点命中 %d 次" % s.count(OLD_CALL))
        return 1
    if s.count(ANCHOR) != 1:
        print("ABORT —— assertRoleUnused 锚点命中 %d 次" % s.count(ANCHOR))
        return 1

    s = s.replace(OLD_CALL, NEW_CALL)
    s = s.replace(ANCHOR, NEW_FUNC + ANCHOR)

    # 自检：新函数在 assertRoleUnused 之前，且只在 Update 里被调用一次
    if s.index("func (e *SysRole) assertCanDisableRole") > s.index(ANCHOR):
        print("ABORT —— 自检失败：新函数位置不对")
        return 1
    if s.count("e.assertCanDisableRole(") != 1:
        print("ABORT —— 自检失败：调用点数量 %d" % s.count("e.assertCanDisableRole("))
        return 1

    bak = P + ".bak-a8-" + time.strftime("%Y%m%d%H%M%S")
    shutil.copy2(P, bak)
    io.open(P, "w", encoding="utf-8", newline="").write(s)
    print("OK  已写盘，备份", bak.split("/")[-1])
    return 0


if __name__ == "__main__":
    sys.exit(main())
