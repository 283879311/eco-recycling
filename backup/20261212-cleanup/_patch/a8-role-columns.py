#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""新环境 migrate 暴露的问题三：sys_role 缺 is_staff / need_station。

这两列在本项目 12-04「角色/员工解耦」时是对生产库手工 ALTER 加的：migrate 用的
cmd/migrate/migration/models.SysRole 没有这两个字段，db.sql 也没写，于是干净库
上 1599190683659 建不出它们，而下面这条 1796094563517 就用 app/admin/models
的 SysRole 去 CREATE/查询 → Error 1054。

在同一个事务开头按 runtime 模型补列（HasColumn 幂等），生产已跑过不会重跑。
"""
import io
import sys
import time
import shutil

P = "/home/hp/go-admin/backend/cmd/migrate/migration/version-local/1796094563517_recycler_station_chief_roles.go"

OLD = '''func _1796094563517RecyclerStationChiefRoles(db *gorm.DB, version string) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if err := ensureRecyclerRole(tx); err != nil {'''

NEW = '''func _1796094563517RecyclerStationChiefRoles(db *gorm.DB, version string) error {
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
		if err := ensureRecyclerRole(tx); err != nil {'''


def main():
    s = io.open(P, encoding="utf-8", newline="").read()
    if "HasColumn(&models.SysRole{}, column)" in s:
        print("ABORT —— 已经改过")
        return 1
    if s.count(OLD) != 1:
        print("ABORT —— 锚点命中 %d 次" % s.count(OLD))
        return 1
    s = s.replace(OLD, NEW)
    bak = P + ".bak-a8-" + time.strftime("%Y%m%d%H%M%S")
    shutil.copy2(P, bak)
    io.open(P, "w", encoding="utf-8", newline="").write(s)
    print("OK  已在迁移开头补 is_staff / need_station，备份", bak.split("/")[-1])
    return 0


if __name__ == "__main__":
    sys.exit(main())
