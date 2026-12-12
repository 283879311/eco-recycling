#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""A8j：清理 driver 的最后一批残留（注释 12 处 + 业务错误码 2 个）。

注释类：纯文案，不动逻辑。
  司机 -> 员工（deploy/*、settings*.yml、check-api-contract.mjs）
  driver-options -> staff-options（audit.vue 注释，该接口已下线）
  /app/driver/location/reverse -> /app/staff/location/reverse
    （config.example.js 是模板，原注释写的路径是错的，照着抄会 404）

错误码：DRIVER_INVALID/DRIVER_NOT_FOUND -> STAFF_*。
  已确认前端与小程序零引用（grep 命中 0），只影响返回给调用方的字符串。
"""
import io
import os
import sys

ROOT = "/home/hp/go-admin"

# (相对路径, 旧串, 新串, 期望次数)
EDITS = [
    ("deploy/web-server.mjs", "司机", "员工", 1),
    ("deploy/env.example", "司机", "员工", 2),
    ("backend/config/settings.example.yml", "司机", "员工", 3),
    ("backend/config/settings.yml", "司机", "员工", 3),
    ("web/scripts/check-api-contract.mjs", "司机", "员工", 1),
    ("web/src/views/biz/staff/audit.vue", "（driver-options）", "（staff-options）", 1),
    ("miniprogram/config.example.js", "/app/driver/location/reverse", "/app/staff/location/reverse", 1),
    ("backend/app/biz/service/admin_service.go", '"DRIVER_INVALID"', '"STAFF_INVALID"', 2),
    ("backend/app/biz/service/admin_service.go", '"DRIVER_NOT_FOUND"', '"STAFF_NOT_FOUND"', 2),
]

fail = 0
for rel, old, new, want in EDITS:
    path = os.path.join(ROOT, rel)
    s = io.open(path, encoding="utf-8").read()
    got = s.count(old)
    if got != want:
        print("FAIL %-46s 期望 %d 次，实际 %d 次" % (rel, want, got))
        fail += 1
        continue
    io.open(path, "w", encoding="utf-8").write(s.replace(old, new))
    print("OK   %-46s %2d 处 %s -> %s" % (rel, got, old, new))

if fail:
    print("\n有 %d 项不符预期，未改动其余" % fail)
    sys.exit(1)

# 复检：这些文件里不应再有「司机」，也不应再有 DRIVER_
print("\n--- 复检 ---")
bad = 0
for rel in ("deploy/web-server.mjs", "deploy/env.example",
            "backend/config/settings.example.yml", "backend/config/settings.yml",
            "web/scripts/check-api-contract.mjs", "backend/app/biz/service/admin_service.go"):
    s = io.open(os.path.join(ROOT, rel), encoding="utf-8").read()
    n = s.count("司机") + s.count("DRIVER_")
    if n:
        print("仍有残留 %-44s %d" % (rel, n))
        bad += 1
print("OK 全部清理干净" if not bad else "FAIL 仍有残留")
sys.exit(0 if not bad else 1)
