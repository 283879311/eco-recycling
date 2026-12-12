#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""② 把生产库 biz_order 的 4 处列注释 + 1 处表注释改成与 db.sql 一致的新词。

只改注释：MODIFY COLUMN 完整回写原类型/可空/默认/extra，改前改后剥离 COMMENT 后必须逐字相等。
"""
import re
import subprocess
import sys
import io

MYSQL = ["mysql", "-h127.0.0.1", "-P33068", "-ugoadmin", "-p<DB_PASSWORD>",
         "goadmin", "--default-character-set=utf8mb4"]
DDL_BEFORE = "/tmp/a7-biz_order-before.sql"

OLD = {
    "order_no": "作业单号，如 GD202611270001",
    "status": "状态：10待装车 20作业中 30已回场 90已取消",
    "source": "来源：1物业 2街道 3公司计划 4司机自建",
    "appoint_time": "计划作业时间（可选）",
}
NEW = {
    "order_no": "回收单号，如 GD202611270001",
    "status": "状态：10待装车 20回收中 30已回场 90已取消",
    "source": "来源：1物业 2街道 3公司计划 4回收员自建",
    "appoint_time": "计划回收时间（可选）",
}

ALTER = """ALTER TABLE `biz_order`
  MODIFY COLUMN `order_no` varchar(32) NOT NULL COMMENT '回收单号，如 GD202611270001',
  MODIFY COLUMN `status` tinyint NOT NULL DEFAULT '10' COMMENT '状态：10待装车 20回收中 30已回场 90已取消',
  MODIFY COLUMN `source` tinyint NOT NULL COMMENT '来源：1物业 2街道 3公司计划 4回收员自建',
  MODIFY COLUMN `appoint_time` datetime(3) DEFAULT NULL COMMENT '计划回收时间（可选）',
  COMMENT='回收单（趟）';
"""


def mysql(sql):
    r = subprocess.run(MYSQL, input=sql, capture_output=True, text=True, encoding="utf-8")
    if r.returncode != 0:
        print("SQL 失败:", r.stderr[:500])
        sys.exit(2)
    return r.stdout


def show():
    out = subprocess.run(MYSQL + ["-N", "-B", "-e", "SHOW CREATE TABLE biz_order"],
                         capture_output=True, text=True, encoding="utf-8")
    if out.returncode != 0:
        print("取 DDL 失败:", out.stderr[:300])
        sys.exit(2)
    # 第二列是 DDL
    line = out.stdout.strip().split("\n")[0]
    return line.split("\t", 1)[1]


def strip_comments(ddl):
    d = re.sub(r"\s*COMMENT\s*=\s*'[^']*'", "", ddl)
    d = re.sub(r"\s*COMMENT\s+'[^']*'", "", d)
    return d.strip()


def main():
    before = show()
    io.open(DDL_BEFORE, "w", encoding="utf-8").write(before + "\n")
    for c, txt in OLD.items():
        if before.count(txt) != 1:
            print("ABORT —— 旧注释在 %s 未唯一命中：%s" % (c, txt))
            return 1
    if "'作业单（趟）'" not in before:
        print("ABORT —— 表注释不是预期的「作业单（趟）」")
        return 1

    mysql(ALTER)
    after = show()

    if strip_comments(before) != strip_comments(after):
        print("FAIL —— 剥离注释后 DDL 变了，说明动了结构！")
        print("before:", strip_comments(before))
        print("after :", strip_comments(after))
        return 1
    for c, txt in NEW.items():
        if after.count(txt) != 1:
            print("FAIL —— 新注释未生效：%s" % c)
            return 1
    if "'回收单（趟）'" not in after:
        print("FAIL —— 表注释未生效")
        return 1

    print("PASS  4 处列注释 + 表注释已更新；剥离注释后结构逐字未变")
    print("--- 改后 DDL ---")
    print(after)
    return 0


if __name__ == "__main__":
    sys.exit(main())
