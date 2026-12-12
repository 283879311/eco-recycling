#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""C3: 清掉 web/src 与两个历史迁移脚本里的「司机」。

规则：
  1) web/src 全部 .ts/.vue：先 司机端 -> 回收端，再 司机 -> 回收人员。
     （顺序必须先长后短，否则「司机端」会被拆成「回收人员端」）
  2) migration_staff.sql / migration_station.sql 逐条精确替换，命中数不符即中止。
"""
import io
import os
import sys

ROOT = "/home/hp/go-admin/web/src"
CFG = "/home/hp/go-admin/backend/config"

# migration_staff.sql / migration_station.sql 精确替换
SQL_JOBS = [
    (
        os.path.join(CFG, "migration_staff.sql"),
        [
            (
                "-- 站点员工（司机管理升级）迁移 · 2026-11-30",
                "-- 站点员工（回收人员管理升级）迁移 · 2026-11-30",
                1,
            ),
            (
                "-- role_key 保持 driver 不动：司机端 DriverAuthenticator 与 casbin 都按 key 判定；",
                "-- role_key 用 recycler（原为 driver）：回收端鉴权与 casbin 都按 key 判定；",
                1,
            ),
            (
                "UPDATE sys_role SET role_name = '回收站员工' WHERE role_key = 'driver';",
                "UPDATE sys_role SET role_name = '回收员' WHERE role_key = 'recycler';",
                1,
            ),
            (
                "-- ---------------------------------------------------------------- 5. 移除站点设置下的旧司机按钮",
                "-- ---------------------------------------------------------------- 5. 移除站点设置下的旧回收人员按钮",
                1,
            ),
            (
                "-- 司机维护改为独立页面后，站点设置里不再有司机 tab，这两个按钮一并撤掉。",
                "-- 回收人员维护改为独立页面后，站点设置里不再有回收人员 tab，这两个按钮一并撤掉。",
                1,
            ),
        ],
    ),
    (
        os.path.join(CFG, "migration_station.sql"),
        [
            (
                "-- 司机端打卡时按定位选中的附近站点记到点位记录上，站点名由后端按 id 回查写入。",
                "-- 回收端打卡时按定位选中的附近站点记到点位记录上，站点名由后端按 id 回查写入。",
                1,
            ),
        ],
    ),
]


def patch_sql():
    total = 0
    for path, jobs in SQL_JOBS:
        s = io.open(path, encoding="utf-8", newline="").read()
        for old, new, want in jobs:
            got = s.count(old)
            if got != want:
                print("ABORT %s 期望 %d 实际 %d : %s" % (os.path.basename(path), want, got, old[:50]))
                return None
        for old, new, _w in jobs:
            s = s.replace(old, new)
            total += 1
        io.open(path, "w", encoding="utf-8", newline="").write(s)
        left = s.count("司机") + s.lower().count("driver")
        print("OK  %-24s 替换 %d 条，剩余 司机+driver = %d" % (os.path.basename(path), len(jobs), left))
    return total


def patch_web():
    files = []
    for dirpath, _dirs, names in os.walk(ROOT):
        for fn in names:
            if fn.endswith((".ts", ".vue", ".js")):
                files.append(os.path.join(dirpath, fn))
    files.sort()

    changed = []
    for p in files:
        s = io.open(p, encoding="utf-8", newline="").read()
        if "司机" not in s:
            continue
        n = s.count("司机")
        s2 = s.replace("司机端", "回收端").replace("司机", "回收人员")
        io.open(p, "w", encoding="utf-8", newline="").write(s2)
        changed.append((p[len(ROOT) + 1:].replace("\\", "/"), n))

    for rel, n in changed:
        print("  %-42s %d" % (rel, n))
    print("web/src: %d 个文件 %d 处" % (len(changed), sum(n for _r, n in changed)))

    left = 0
    for p in files:
        left += io.open(p, encoding="utf-8", newline="").read().count("司机")
    print("web/src 剩余「司机」= %d" % left)
    return left


if __name__ == "__main__":
    t = patch_sql()
    if t is None:
        sys.exit(1)
    left = patch_web()
    sys.exit(0 if left == 0 else 1)
