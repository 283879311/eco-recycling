#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""A 验证：用改后的 db.sql 里 biz_order 的 DDL 建临时表，与生产 biz_order 逐项比对。

比对口径：
  严格断言 = 列顺序/列名/类型/可空/默认/extra + 索引名与列序
  仅提示   = 注释文案（生产库仍是旧的「作业/司机」，db.sql 已改新词，属预期差异）
"""
import io
import subprocess
import sys

P = "/home/hp/go-admin/backend/config/db.sql"
TEST = "ddt_a7_biz_order"
PROD = "biz_order"
MYSQL = ["mysql", "-h127.0.0.1", "-P33068", "-ugoadmin", "-p<DB_PASSWORD>", "goadmin"]


def run(sql):
    r = subprocess.run(MYSQL + ["-N", "-B", "-e", sql], capture_output=True, text=True)
    if r.returncode != 0:
        print("SQL 失败:", sql[:200])
        print(r.stderr)
        sys.exit(2)
    return r.stdout


def main():
    s = io.open(P, encoding="utf-8", newline="").read()
    BEGIN = "CREATE TABLE IF NOT EXISTS biz_order ("
    END = ") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='回收单（趟）';"
    a = s.index(BEGIN)
    b = s.index(END, a) + len(END)
    ddl = s[a:b].replace(BEGIN, "CREATE TABLE %s (" % TEST, 1)

    run("DROP TABLE IF EXISTS %s" % TEST)
    run(ddl)

    def cols(t):
        q = ("SELECT ORDINAL_POSITION,COLUMN_NAME,COLUMN_TYPE,IS_NULLABLE,"
             "IFNULL(COLUMN_DEFAULT,'<null>'),EXTRA,COLUMN_COMMENT "
             "FROM information_schema.COLUMNS WHERE TABLE_SCHEMA='goadmin' "
             "AND TABLE_NAME='%s' ORDER BY ORDINAL_POSITION") % t
        out = []
        for ln in run(q).strip().split("\n"):
            if ln.strip():
                out.append(ln.split("\t"))
        return out

    def idx(t):
        q = ("SELECT INDEX_NAME,GROUP_CONCAT(COLUMN_NAME ORDER BY SEQ_IN_INDEX),"
             "IF(MIN(NON_UNIQUE)=0,'UNIQUE','NONUNIQUE') "
             "FROM information_schema.STATISTICS WHERE TABLE_SCHEMA='goadmin' "
             "AND TABLE_NAME='%s' GROUP BY INDEX_NAME ORDER BY INDEX_NAME") % t
        out = []
        for ln in run(q).strip().split("\n"):
            if ln.strip():
                out.append(ln.split("\t"))
        return out

    cp, ct = cols(PROD), cols(TEST)
    ip, it = idx(PROD), idx(TEST)
    fails = []

    print("列数       生产 %d / 基线 %d" % (len(cp), len(ct)))
    if len(cp) != len(ct):
        fails.append("列数不同")
    for i in range(min(len(cp), len(ct))):
        p, t = cp[i], ct[i]
        if p[:6] != t[:6]:
            fails.append("第 %s 列结构不同\n   生产 %s\n   基线 %s" % (p[0], p[:6], t[:6]))
        if p[6] != t[6]:
            print("  [注释差异] %-14s 生产=%s | 基线=%s" % (p[1], p[6], t[6]))

    print("索引       生产 %d / 基线 %d" % (len(ip), len(it)))
    if ip != it:
        fails.append("索引不同\n   生产 %s\n   基线 %s" % (ip, it))

    run("DROP TABLE IF EXISTS %s" % TEST)

    print("---")
    if fails:
        print("FAIL")
        for f in fails:
            print("  *", f)
        return 1
    print("PASS  列结构/顺序/索引与生产完全一致；临时表已 DROP")
    return 0


if __name__ == "__main__":
    sys.exit(main())
