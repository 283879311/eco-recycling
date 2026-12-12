#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""同上一类：sys_menu 的种子也写了 app_code（2 块）。

app_code 列由迁移 1786700006000 添加，db.sql 执行时还不存在。去掉列名与该列
对应的值（列在末尾，值为 ''）。
"""
import io
import re
import sys
import shutil
import time

P = "/home/hp/go-admin/backend/config/db.sql"
PAT = re.compile(r"(INSERT IGNORE INTO sys_menu\s*\()([^;]*?)(VALUES)(.*?);", re.S)


def main():
    s = io.open(P, encoding="utf-8", newline="").read()
    total = 0
    hits = 0

    def fix(m):
        nonlocal total, hits
        cols, vals = m.group(2), m.group(4)
        if "app_code" not in cols:
            return m.group(0)
        hits += 1
        if not cols.rstrip().endswith("app_code)"):
            raise SystemExit("ABORT —— app_code 不在列名末尾: %r" % cols[-60:])
        cols = cols.replace(", app_code)", ")")
        before = vals.count("''")
        vals = re.sub(r",\s*''\)", ")", vals)
        total += before - vals.count("''")
        return m.group(1) + cols + m.group(3) + vals + ";"

    s2 = PAT.sub(fix, s)
    if hits != 2:
        print("ABORT —— 含 app_code 的块 %d 个（期望 2）" % hits)
        return 1
    if re.search(r"INSERT IGNORE INTO sys_menu\s*\([^;]*?app_code", s2, re.S):
        print("ABORT —— 仍有 app_code 列名")
        return 1

    bak = P + ".bak-a8-" + time.strftime("%Y%m%d%H%M%S")
    shutil.copy2(P, bak)
    io.open(P, "w", encoding="utf-8", newline="").write(s2)
    print("OK  sys_menu 2 块已去掉 app_code，删掉行尾空串 %d 处，备份 %s"
          % (total, bak.split("/")[-1]))
    return 0


if __name__ == "__main__":
    sys.exit(main())
