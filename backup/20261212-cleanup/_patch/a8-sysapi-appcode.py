#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""新环境 migrate 暴露的问题二：db.sql 的 sys_api 种子写了 app_code 列。

app_code 是迁移 1786700006000 才 AddColumn 加的（not null default ''），而
db.sql 是第 1 条迁移 1599190683659 里执行的初始种子，那时列还不存在 → 整条
INSERT 报 Error 1054。去掉该列；后续迁移加列时自动补 ''（与生产一致）。
"""
import io
import re
import sys
import shutil
import time

P = "/home/hp/go-admin/backend/config/db.sql"
HEAD_OLD = "INSERT IGNORE INTO sys_api (id, handle, title, path, type, action, app_code) VALUES"
HEAD_NEW = "INSERT IGNORE INTO sys_api (id, handle, title, path, type, action) VALUES"

PAT = re.compile(re.escape(HEAD_OLD) + r"(.*?);", re.S)


def main():
    s = io.open(P, encoding="utf-8", newline="").read()
    hits = PAT.findall(s)
    if len(hits) != 5:
        print("ABORT —— sys_api 种子块命中 %d 个（期望 5）" % len(hits))
        return 1

    def fix(m):
        body = re.sub(r",\s*''\)", ")", m.group(1))
        return HEAD_NEW + body + ";"

    s2, n = PAT.subn(fix, s)
    if n != 5:
        print("ABORT —— 替换了 %d 块" % n)
        return 1

    # 自检：替换后不应再有 app_code 列名，块内每行 values 都应以 ) 结尾
    if "action, app_code)" in s2:
        print("ABORT —— 仍有 app_code 列名")
        return 1
    for blk in re.findall(re.escape(HEAD_NEW) + r"(.*?);", s2, re.S):
        for ln in blk.strip().split("\n"):
            ln = ln.strip()
            if ln and not (ln.endswith(")") or ln.endswith("),")) and not ln.startswith("("):
                print("ABORT —— 行尾异常: %s" % ln[:80])
                return 1

    removed = s.count("'')") - s2.count("'')")
    bak = P + ".bak-a8-" + time.strftime("%Y%m%d%H%M%S")
    shutil.copy2(P, bak)
    io.open(P, "w", encoding="utf-8", newline="").write(s2)
    print("OK  5 块 sys_api 种子已去掉 app_code，行尾空串 %d 处，备份 %s"
          % (removed, bak.split("/")[-1]))
    return 0


if __name__ == "__main__":
    sys.exit(main())
