#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""A8h：给 179619 / 179620 补上「迁移自己写 sys_migration 记录」。

框架的 apply 循环只查 sys_migration 判断是否执行，从不代写记录（见
cmd/migrate/migration/init.go 的 run()），所以每条迁移必须在自己的事务里
tx.Create(&common.Migration{Version: version})。这两个文件漏了这一步，
导致逻辑被执行却永远 pending、每次 migrate 重跑一遍。

做法：把「索引已存在就 return nil」的提前返回改成 if !exists 包住建索引，
事务末尾统一写记录——两条路径都能落记录。
"""
import os
import re
import shutil
import sys

BASE = "/home/hp/go-admin/backend/cmd/migrate/migration/version-local"
F619 = os.path.join(BASE, "1796190000000_user_login_phone.go")
F620 = os.path.join(BASE, "1796200000000_staff_no.go")

IMPORT_OLD = '\t"go-admin/cmd/migrate/migration"\n'
IMPORT_NEW = ('\t"go-admin/cmd/migrate/migration"\n'
              '\tcommon "go-admin/cmd/migrate/migration/models"\n')

PN_OLD = """		// 重复执行时索引已在，直接跳过。迁移重跑是常态（换库、回滚重建）。
		exists, err := loginPhoneIndexExists(tx)
		if err != nil {
			return err
		}
		if exists {
			return nil
		}
		if err := tx.Exec(
			"ALTER TABLE sys_user ADD UNIQUE KEY " + loginPhoneIndex + " (phone, deleted_at)",
		).Error; err != nil {
			return fmt.Errorf("add phone unique index: %w", err)
		}
		return nil
"""

PN_NEW = """		// 重复执行时索引已在，跳过建索引。迁移重跑是常态（换库、回滚重建）。
		exists, err := loginPhoneIndexExists(tx)
		if err != nil {
			return err
		}
		if !exists {
			if err := tx.Exec(
				"ALTER TABLE sys_user ADD UNIQUE KEY " + loginPhoneIndex + " (phone, deleted_at)",
			).Error; err != nil {
				return fmt.Errorf("add phone unique index: %w", err)
			}
		}

		// 记录必须由迁移自己写：框架的 apply 循环只查 sys_migration 决定是否
		// 执行，不代写记录。少了这句，本条会一直停在 pending，每次 migrate
		// 都重跑一遍。
		return tx.Create(&common.Migration{Version: version}).Error
"""

SN_OLD = """		exists, err := staffNoIndexExists(tx)
		if err != nil {
			return err
		}
		if exists {
			return nil
		}
		if err := tx.Exec("ALTER TABLE sys_user ADD UNIQUE KEY " + staffNoIndex + " (staff_no)").Error; err != nil {
			return fmt.Errorf("add staff_no unique index: %w", err)
		}
		return nil
"""

SN_NEW = """		exists, err := staffNoIndexExists(tx)
		if err != nil {
			return err
		}
		if !exists {
			if err := tx.Exec("ALTER TABLE sys_user ADD UNIQUE KEY " + staffNoIndex + " (staff_no)").Error; err != nil {
				return fmt.Errorf("add staff_no unique index: %w", err)
			}
		}

		// 记录必须由迁移自己写：框架的 apply 循环只查 sys_migration 决定是否
		// 执行，不代写记录。少了这句，本条会一直停在 pending，每次 migrate
		// 都重跑一遍。
		return tx.Create(&common.Migration{Version: version}).Error
"""


def patch(path, old, new, label):
    with open(path, encoding="utf-8") as f:
        src = f.read()
    if IMPORT_NEW in src:
        print("%s: 已有 common 导入，跳过" % label)
    else:
        if src.count(IMPORT_OLD) != 1:
            print("FAIL %s: 导入锚点次数=%d" % (label, src.count(IMPORT_OLD)))
            sys.exit(1)
        src = src.replace(IMPORT_OLD, IMPORT_NEW)
    if old not in src:
        print("FAIL %s: 主体锚点未找到" % label)
        sys.exit(1)
    src = src.replace(old, new)
    with open(path, "w", encoding="utf-8") as f:
        f.write(src)
    print("%s: 已补记录语句" % label)


for path in (F619, F620):
    shutil.copyfile(path, path + ".bak-a8h")

patch(F619, PN_OLD, PN_NEW, "179619")
patch(F620, SN_OLD, SN_NEW, "179620")

# 复检：每个文件必须恰好 1 处 Migration{，且不再有「if exists { return nil }」
for path in (F619, F620):
    src = open(path, encoding="utf-8").read()
    n = src.count("Migration{")
    early = len(re.findall(r"if exists \{\s*\n\s*return nil", src))
    print("%-46s Migration{=%d 提前返回=%d" % (os.path.basename(path), n, early))
    if n != 1 or early != 0:
        print("FAIL 复检不通过")
        sys.exit(1)
print("OK")
