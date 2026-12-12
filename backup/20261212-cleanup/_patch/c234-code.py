#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""第 2/3/4 项代码部分：清掉最后的 driver 标识符与兜底密钥，并让迁移不再植入旧路径。

每处都断言命中次数，不符即整体不写盘。
"""
import io
import sys

BASE = "/home/hp/go-admin/backend/"

JOBS = [
    # ---- 第 4 项：dev 兜底密钥（settings.yml 已配 secret，此值从未生效）----
    (
        BASE + "common/middleware/staff_auth.go",
        'secret = "<DEV_FALLBACK_SECRET>"',
        'secret = "<DEV_FALLBACK_SECRET>"',
        1,
    ),
    # ---- 第 3 项：变量名、包别名、日志文案 ----
    (
        BASE + "common/middleware/handler/staff_auth_handler.go",
        "driverLoginRoleKeys",
        "staffLoginRoleKeys",
        3,
    ),
    (
        BASE + "cmd/api/staff.go",
        "driverrouter",
        "staffrouter",
        3,
    ),
    (
        BASE + "app/biz/service/admin_service.go",
        'e.Log.Errorf("trace driver name %d error: %s", order.StaffId, err)',
        'e.Log.Errorf("trace staff name %d error: %s", order.StaffId, err)',
        1,
    ),
    # ---- 第 2 项：迁移不再植入已下线的 driver-options ----
    # 改后新环境只会在 9030 下留一条 staff-options；1796220000000 按 path 查重会跳过创建。
    (
        BASE + "cmd/migrate/migration/version-local/1796094563517_recycler_station_chief_roles.go",
        'Path: "/api/v1/biz-order/driver-options"',
        'Path: "/api/v1/biz-order/staff-options"',
        1,
    ),
]


def main():
    plan = []
    for path, old, new, want in JOBS:
        s = io.open(path, encoding="utf-8", newline="").read()
        got = s.count(old)
        plan.append((path, old, new, want, got))
    bad = [p for p in plan if p[3] != p[4]]
    if bad:
        print("ABORT —— 命中数不符：")
        for path, old, _n, want, got in bad:
            print("  期望 %d 实际 %d  %s" % (want, got, path.split("/backend/")[-1]))
        return 1

    for path, old, new, _w, got in plan:
        s = io.open(path, encoding="utf-8", newline="").read()
        io.open(path, "w", encoding="utf-8", newline="").write(s.replace(old, new))
        print("OK  %-58s %d 处" % (path.split("/backend/")[-1], got))
    return 0


if __name__ == "__main__":
    sys.exit(main())
