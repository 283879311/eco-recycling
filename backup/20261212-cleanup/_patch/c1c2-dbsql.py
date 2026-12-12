#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""C1 + C2: 让 backend/config/db.sql 基线与当前库结构/文案一致。

规则：每条 (old, new, expect) 必须精确命中 expect 次，否则整体不写盘，
避免部分替换导致半新半旧的基线。
"""
import io
import sys

P = "/home/hp/go-admin/backend/config/db.sql"

# (old, new, 期望命中次数)
JOBS = [
    # ---- C1: biz_order 列名 / 索引名 / 注释 ----
    (
        "  driver_id     bigint       NOT NULL COMMENT '司机用户ID（sys_user.user_id）',",
        "  staff_id      bigint       NOT NULL COMMENT '回收人员用户ID（sys_user.user_id）',",
        1,
    ),
    (
        "COMMENT '来源：1物业 2街道 3公司计划 4司机自建'",
        "COMMENT '来源：1物业 2街道 3公司计划 4回收员自建'",
        1,
    ),
    (
        "  KEY idx_driver_status (driver_id, status, deleted_at),",
        "  KEY idx_staff_status (staff_id, status, deleted_at),",
        1,
    ),
    (
        "COMMENT '1后台补录 2司机打卡'",
        "COMMENT '1后台补录 2回收人员打卡'",
        2,
    ),
    # ---- C1: 站点设置段注释 ----
    (
        "-- 站点设置（小区档案 + 司机维护）· 阶段 5 追加",
        "-- 站点设置（小区档案 + 回收人员维护）· 阶段 5 追加",
        1,
    ),
    (
        "-- 司机不另建表：就是 sys_user 中 role_id 指向 role_key='driver' 的账号。",
        "-- 回收人员不另建表：就是 sys_user 中 role_id 指向 role_key='recycler' 的账号。",
        1,
    ),
    # ---- C1: biz_community.points 整行删除 ----
    (
        "  points        int          NOT NULL DEFAULT 0 COMMENT '积分',\n",
        "",
        1,
    ),
    # ---- C1: 站点员工段 role_key 对齐 ----
    (
        "-- 员工就是 sys_user 中 role_id 指向 role_key='driver' 的账号；站点归属放关联表，一人多站点。",
        "-- 员工就是 sys_user 中 role_id 指向 role_key='recycler' 的账号；站点归属放关联表，一人多站点。",
        1,
    ),
    (
        "-- role_key 保持 driver 不动（司机端鉴权按 key 判定），只改显示名。",
        "-- role_key 用 recycler（回收端鉴权按 key 判定），这里只同步显示名。",
        1,
    ),
    (
        "UPDATE sys_role SET role_name = '回收站员工' WHERE role_key = 'driver';",
        "UPDATE sys_role SET role_name = '回收员' WHERE role_key = 'recycler';",
        1,
    ),
    # ---- C2: sys_api 员工种子标题，与库内 9046-9050 对齐 ----
    ("'司机列表'", "'员工列表'", 1),
    ("'司机详情'", "'员工详情'", 1),
    ("'司机新增'", "'员工新增'", 1),
    ("'司机修改'", "'员工修改'", 1),
    ("'司机删除'", "'员工删除'", 1),
]


def main():
    s = io.open(P, encoding="utf-8", newline="").read()
    plan = []
    for old, new, want in JOBS:
        got = s.count(old)
        plan.append((old, new, want, got))
    bad = [(o, w, g) for o, n, w, g in plan if w != g]
    if bad:
        print("ABORT —— 命中数不符，未写盘：")
        for o, w, g in bad:
            print("  期望 %d 实际 %d : %s" % (w, g, o.strip()[:70]))
        return 1

    before_driver = s.count("driver")
    before_siji = s.count("司机")
    before_points = s.count("points")

    for old, new, _w in JOBS:
        s = s.replace(old, new)

    io.open(P, "w", encoding="utf-8", newline="").write(s)

    print("OK  已写盘")
    print("  driver  %d -> %d" % (before_driver, s.count("driver")))
    print("  司机    %d -> %d" % (before_siji, s.count("司机")))
    print("  points  %d -> %d" % (before_points, s.count("points")))
    return 0


if __name__ == "__main__":
    sys.exit(main())
