#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""A: 给 backend/config/db.sql 的 biz_order 补齐 7 列 + idx_region。

只动 biz_order 段（第 332 行起），段外一律不碰。
每处锚点必须命中 1 次，否则整体不写盘。
"""
import io
import sys
import shutil
import time

P = "/home/hp/go-admin/backend/config/db.sql"
BEGIN = "CREATE TABLE IF NOT EXISTS biz_order ("
END = ") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='回收单（趟）';"


def col(name, typ, comment):
    # 与相邻行同款：2 空格 + 列名 14 宽 + 类型 22 宽 + DEFAULT NULL
    return "  %-14s%-22sDEFAULT NULL COMMENT '%s'," % (name, typ, comment)


ADD = [
    # 插在 goods_desc 之后
    col("total_weight", "decimal(10,2)", "总重量kg 选填"),
    # 插在 remark 之后
    col("images", "varchar(2000)", "现场图片URL JSON数组"),
    # 插在 deleted_at 之后
    col("province_id", "varchar(32)", "省份ID biz_region.id"),
    col("city_id", "varchar(32)", "城市ID biz_region.id"),
    col("county_id", "varchar(32)", "区县ID biz_region.id"),
    col("town_id", "varchar(32)", "乡镇ID biz_region.id"),
    col("region_name", "varchar(256)", "区域全称（省市区乡）冗余"),
]


def main():
    s = io.open(P, encoding="utf-8", newline="").read()

    a = s.find(BEGIN)
    b = s.find(END, a)
    if a < 0 or b < 0:
        print("ABORT —— 找不到 biz_order 段边界")
        return 1
    a_end = s.index("\n", a) + 1
    block = s[a_end:b]

    # 段内锚点，各自必须唯一
    anchors = {
        "goods_desc": "  goods_desc    varchar(1000)         DEFAULT NULL COMMENT '货物描述（录入/自动拼接）',",
        "remark": "  remark        varchar(500)          DEFAULT NULL COMMENT '备注',",
        "deleted_at": "  deleted_at    bigint       NOT NULL DEFAULT 0 COMMENT '软删标记（go-admin 约定）',",
        "idx_created": "  KEY idx_created (created_at)",
    }
    for k, v in anchors.items():
        if block.count(v) != 1:
            print("ABORT —— 锚点 %s 命中 %d 次（期望 1）" % (k, block.count(v)))
            return 1
    if "idx_region" in block:
        print("ABORT —— 段内已有 idx_region，可能已改过")
        return 1

    new = block
    new = new.replace(anchors["goods_desc"], anchors["goods_desc"] + "\n" + ADD[0])
    new = new.replace(anchors["remark"], anchors["remark"] + "\n" + ADD[1])
    new = new.replace(anchors["deleted_at"], anchors["deleted_at"] + "\n" + "\n".join(ADD[2:]))
    new = new.replace(anchors["idx_created"], "  KEY idx_created (created_at),\n  KEY idx_region (county_id, town_id)")

    # 自检：列数 23，索引 5 个
    names = ["id", "order_no", "staff_id", "status", "source", "plan_address", "plan_lng",
             "plan_lat", "appoint_time", "goods_desc", "total_weight", "remark", "images",
             "create_by", "update_by", "created_at", "updated_at", "deleted_at",
             "province_id", "city_id", "county_id", "town_id", "region_name"]
    for n in names:
        if ("\n  %-14s" % n) not in "\n" + new:
            print("ABORT —— 自检失败，缺列 %s" % n)
            return 1
    for k in ["PRIMARY KEY", "uk_order_no", "idx_staff_status", "idx_created", "idx_region"]:
        if k not in new:
            print("ABORT —— 自检失败，缺索引 %s" % k)
            return 1

    bak = P + ".bak-a7-" + time.strftime("%Y%m%d%H%M%S")
    shutil.copy2(P, bak)
    io.open(P, "w", encoding="utf-8", newline="").write(s[:a_end] + new + s[b:])

    print("OK  已写盘，备份:", bak)
    print("  新增列  %d 行" % len(ADD))
    print("  idx_region 已加")
    return 0


if __name__ == "__main__":
    sys.exit(main())
