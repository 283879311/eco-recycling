#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""撤销 backend/.gitignore 中 version-local 的忽略规则。

删掉两行：
  cmd/migrate/migration/version-local/*
  !cmd/migrate/migration/version-local/doc.go

理由：9000+ 的业务 sys_api / sys_menu 全由 version-local 迁移插入，这些
迁移不入库会导致换机 clone 后建出的库缺整套业务菜单与接口权限。

写盘前断言：两条规则各命中 1 次；删除后文件里不再出现 version-local；
行数正好少 2。写盘前自动备份。
"""
import shutil
import sys
import time

P = "/home/hp/go-admin/backend/.gitignore"

A = "cmd/migrate/migration/version-local/*"
B = "!cmd/migrate/migration/version-local/doc.go"

s = open(P, encoding="utf-8").read()
if s.count(A) != 1:
    print("ABORT —— 规则 A 命中 %d 次（期望 1）" % s.count(A))
    sys.exit(1)
if s.count(B) != 1:
    print("ABORT —— 规则 B 命中 %d 次（期望 1）" % s.count(B))
    sys.exit(1)

before = s.count("\n")
lines = s.split("\n")
kept = [ln for ln in lines if ln.strip() != A and ln.strip() != B]
s2 = "\n".join(kept)

if "version-local" in s2:
    print("ABORT —— 删除后仍出现 version-local")
    sys.exit(1)
if s2.count("\n") != before - 2:
    print("ABORT —— 行数 %d != %d - 2" % (s2.count("\n"), before))
    sys.exit(1)

bak = P + ".bak-a8e-" + time.strftime("%Y%m%d%H%M%S")
shutil.copy2(P, bak)
open(P, "w", encoding="utf-8").write(s2)

print("备份 ->", bak)
print("行数 %d -> %d" % (before, s2.count("\n")))
