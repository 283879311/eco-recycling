#!/usr/bin/env python3
# P2: extend.driver -> extend.staff（配置键与配置结构体整体改名，共 16 处）
# 用法：在 backend 目录执行 python3 apply_p2_staff_extend.py
import sys

EDITS = [
    ("config/extend.go", [
        ("Driver    DriverConfig", "Staff StaffConfig", 1),
        ("DriverConfig 回收人员端（小程序）配置，来自 extend.driver。",
         "StaffConfig 回收人员端（小程序）配置，来自 extend.staff。", 1),
        ("type DriverConfig struct {", "type StaffConfig struct {", 1),
        ("JWT   DriverJWT", "JWT   StaffJWT", 1),
        ("Redis DriverRedis", "Redis StaffRedis", 1),
        ("// DriverJWT 回收人员端 JWT", "// StaffJWT 回收人员端 JWT", 1),
        ("type DriverJWT struct {", "type StaffJWT struct {", 1),
        ("// DriverRedis 幂等用 Redis。", "// StaffRedis 幂等用 Redis。", 1),
        ("type DriverRedis struct {", "type StaffRedis struct {", 1),
    ]),
    ("app/biz/service/staff_redis.go", [
        ("extend.driver.redis", "extend.staff.redis", 1),
        ("config.ExtConfig.Driver.Redis", "config.ExtConfig.Staff.Redis", 2),
    ]),
    ("common/middleware/staff_redis.go", [
        ("ext.ExtConfig.Driver.Redis", "ext.ExtConfig.Staff.Redis", 2),
    ]),
    ("common/middleware/staff_auth.go", [
        ("ext.ExtConfig.Driver.JWT", "ext.ExtConfig.Staff.JWT", 2),
    ]),
]

total = 0
for path, rules in EDITS:
    with open(path, "r", encoding="utf-8") as f:
        src = f.read()
    for old, new, want in rules:
        got = src.count(old)
        if got != want:
            sys.exit("FAIL %s: %r 期望 %d 次，实际 %d 次" % (path, old, want, got))
        src = src.replace(old, new)
        total += got
    with open(path, "w", encoding="utf-8") as f:
        f.write(src)

print("OK 替换 %d 处" % total)
