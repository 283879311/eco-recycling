#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""第 3 批：后端（注释 / swagger / 用户可见 msg）与后台前端注释里的「作业」→「回收」。

范围：
  - /home/hp/go-admin/backend 下所有 *.go，但跳过 cmd/migrate/migration/version-local/
    （已执行的历史迁移，改动对 DB 无影响，且不入库）
  - config/db.sql 是脱敏 schema 快照，不在本批范围
  - /home/hp/go-admin/web/src 下 *.ts / *.vue
"""
import io
import os

BK = "/home/hp/go-admin/backend"
WEB = "/home/hp/go-admin/web/src"
SKIP_DIR = os.path.join(BK, "cmd/migrate/migration/version-local")

# 顺序敏感：长串先替换，避免「作业单台账」被拆成「回收单台账」
RULES = [
    ("作业单台账列表", "回收单列表"),
    ("作业单回溯", "回收单明细"),
    ("（原作业台账）", ""),
    ("大件垃圾清运-作业单", "大件垃圾清运-回收单"),
    ("作业单", "回收单"),
    ("作业中", "回收中"),
    ("作业回溯", "回收明细"),
    ("现场作业", "现场回收"),
    ("自己的作业记录", "自己的回收记录"),
    ("该次作业对应", "该次回收对应"),
    ("老账号的历史作业", "老账号的历史回收"),
]


def patch(path):
    s = io.open(path, encoding="utf-8", newline="").read()
    if "作业" not in s:
        return 0
    before = s.count("作业")
    for old, new in RULES:
        s = s.replace(old, new)
    if s.count("作业") == before:
        return 0
    io.open(path, "w", encoding="utf-8", newline="").write(s)
    return before - s.count("作业")


def walk(root, exts, skip=None):
    for dirpath, dirnames, filenames in os.walk(root):
        if skip and dirpath.startswith(skip):
            continue
        dirnames[:] = [d for d in dirnames if not (skip and os.path.join(dirpath, d).startswith(skip))]
        for fn in filenames:
            if fn.endswith(exts):
                yield os.path.join(dirpath, fn)


total = 0
for p in sorted(walk(BK, (".go",), SKIP_DIR)):
    n = patch(p)
    if n:
        print("  go   %-58s -%d" % (p[len(BK) + 1:], n))
        total += n

for p in sorted(walk(WEB, (".ts", ".vue"))):
    n = patch(p)
    if n:
        print("  web  %-58s -%d" % (p[len(WEB) + 1:], n))
        total += n

print("total replaced tokens: %d" % total)

# 收尾自检：除历史迁移与 db.sql 外不应再有「作业」
left = []
for p in walk(BK, (".go",)):
    s = io.open(p, encoding="utf-8").read()
    if "作业" in s:
        left.append(p[len(BK) + 1:])
for p in walk(WEB, (".ts", ".vue")):
    s = io.open(p, encoding="utf-8").read()
    if "作业" in s:
        left.append("web:" + p[len(WEB) + 1:])
print("剩下：", left if left else "无")
