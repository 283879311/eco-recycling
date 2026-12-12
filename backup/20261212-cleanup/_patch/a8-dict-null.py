#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""新环境 migrate 暴露的问题：品类字典种子里 deleted_at 传了 0。

当前框架的 sys_dict_type / sys_dict_data 用 gorm.DeletedAt（datetime NULL），
传 0 会报 Error 1292。这两段过去因带 -- 注释被 ExecSql 整段跳过，从没真正
执行过，所以一直没暴露。改成 NULL 与框架自带种子一致。
"""
import io
import sys
import shutil
import time

P = "/home/hp/go-admin/backend/config/db.sql"
JOBS = [("NOW(3), 0)", "NOW(3), NULL)", 6),
        ("deleted_at = 0;", "deleted_at = NULL;", 2)]


def main():
    s = io.open(P, encoding="utf-8", newline="").read()
    for old, new, want in JOBS:
        got = s.count(old)
        if got != want:
            print("ABORT —— %r 出现 %d 次（期望 %d）" % (old, got, want))
            return 1
    for old, new, _ in JOBS:
        s = s.replace(old, new)
    bak = P + ".bak-a8-" + time.strftime("%Y%m%d%H%M%S")
    shutil.copy2(P, bak)
    io.open(P, "w", encoding="utf-8", newline="").write(s)
    print("OK  6 处 VALUES + 2 处 ON DUPLICATE 已改为 NULL，备份", bak.split("/")[-1])
    return 0


if __name__ == "__main__":
    sys.exit(main())
