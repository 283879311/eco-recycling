#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""撤销 .gitignore 中 pages/bind 的忽略规则（D1-A）。

删掉两行：
  # 扫码绑定页（pages/bind）不入库：仅在当前部署使用
  miniprogram/pages/bind/

写盘前：
  1. 断言两行各命中 1 次
  2. 断言删除后文件里不再出现 "pages/bind"
  3. 断言行数正好少 2
  4. 备份到 .gitignore.bak-a8d-<时间戳>
"""
import os
import shutil
import sys
import time

P = "/home/hp/go-admin/.gitignore"

CMT = "# 扫码绑定页（pages/bind）不入库：仅在当前部署使用"
PAT = "miniprogram/pages/bind/"

s = open(P, encoding="utf-8").read()
if s.count(CMT) != 1:
    print("ABORT —— 注释行命中 %d 次（期望 1）" % s.count(CMT))
    sys.exit(1)
if s.count(PAT) != 1:
    print("ABORT —— 路径行命中 %d 次（期望 1）" % s.count(PAT))
    sys.exit(1)

before_lines = s.count("\n")
lines = s.split("\n")
kept = [ln for ln in lines if ln != CMT and ln != PAT]
s2 = "\n".join(kept)

if "pages/bind" in s2:
    print("ABORT —— 删除后仍存在 pages/bind")
    sys.exit(1)
if s2.count("\n") != before_lines - 2:
    print("ABORT —— 行数 %d != %d - 2" % (s2.count("\n"), before_lines))
    sys.exit(1)

bak = P + ".bak-a8d-" + time.strftime("%Y%m%d%H%M%S")
shutil.copy2(P, bak)
open(P, "w", encoding="utf-8").write(s2)

print("备份 ->", bak)
print("行数 %d -> %d" % (before_lines, s2.count("\n")))
print("剩余 pages/bind 命中:", open(P, encoding="utf-8").read().count("pages/bind"))
