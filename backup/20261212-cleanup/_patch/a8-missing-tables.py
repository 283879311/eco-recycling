#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""新环境 migrate 暴露的问题四：三张表只存在于生产库，没有任何迁移创建。

  biz_staff_region     员工服务区域
  biz_staff_no_ledger  员工编号发放台账
  sys_trusted_device   后台登录信任设备

生产库是手工 CREATE 的，干净库 migrate 后缺这三张，服务用到就 1054。补进
db.sql 建表段（紧随 biz_goods_service_type 之后），新环境一次建全。
"""
import io
import sys
import shutil
import time

P = "/home/hp/go-admin/backend/config/db.sql"
ANCHOR_TABLE = "CREATE TABLE IF NOT EXISTS biz_goods_service_type ("

ADD = '''
-- ------------------------------------------------------------
-- 以下三张表原先只存在于生产库（手工 CREATE），没有任何迁移或 db.sql 建它们，
-- 干净库 migrate 后缺失。补进基线，新环境一次建全。
-- ------------------------------------------------------------

-- 员工服务区域（区县/乡镇）
CREATE TABLE IF NOT EXISTS biz_staff_region (
  id           bigint       NOT NULL AUTO_INCREMENT COMMENT '主键',
  user_id      bigint       NOT NULL COMMENT 'sys_user.user_id',
  region_id    bigint       NOT NULL COMMENT 'biz_region.id',
  region_level tinyint      NOT NULL COMMENT '3区县 4乡镇（不允许1/2）',
  region_name  varchar(128)          DEFAULT NULL COMMENT '区域名（冗余，展示用）',
  status       tinyint      NOT NULL DEFAULT 1 COMMENT '1启用 0停用',
  create_by    bigint                DEFAULT NULL,
  update_by    bigint                DEFAULT NULL,
  created_at   datetime(3)           DEFAULT CURRENT_TIMESTAMP(3),
  updated_at   datetime(3)           DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at   bigint       NOT NULL DEFAULT 0 COMMENT '软删标记（go-admin 约定）',
  PRIMARY KEY (id),
  UNIQUE KEY uk_user_region (user_id, region_id, deleted_at),
  KEY idx_region (region_id, region_level, deleted_at),
  KEY idx_user (user_id, deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='员工服务区域（区县/乡镇）';

-- 员工编号发放台账：发出的编号永久占用，编号不回收
CREATE TABLE IF NOT EXISTS biz_staff_no_ledger (
  id         bigint      NOT NULL AUTO_INCREMENT COMMENT '主键',
  staff_no   varchar(16) NOT NULL COMMENT '发放过的员工编号',
  user_id    bigint      NOT NULL DEFAULT 0 COMMENT '发放对象 sys_user.user_id；0 表示已占位未绑定',
  action     varchar(16) NOT NULL DEFAULT 'assign' COMMENT 'assign 建号发放 change 改号发放',
  create_by  bigint               DEFAULT NULL,
  update_by  bigint               DEFAULT NULL,
  created_at datetime(3)          DEFAULT CURRENT_TIMESTAMP(3),
  updated_at datetime(3)          DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at bigint      NOT NULL DEFAULT 0 COMMENT '软删标记',
  PRIMARY KEY (id),
  UNIQUE KEY uk_staff_no_ledger (staff_no)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='员工编号发放台账：发出的编号永久占用';

-- 后台登录信任设备（免验证码）
CREATE TABLE IF NOT EXISTS sys_trusted_device (
  id           bigint       NOT NULL AUTO_INCREMENT COMMENT '主键',
  user_id      bigint       NOT NULL COMMENT 'sys_user.user_id',
  token_hash   char(64)     NOT NULL COMMENT 'sha256(明文令牌)，明文只在签发时下发一次',
  user_agent   varchar(255)          DEFAULT NULL COMMENT '签发时的浏览器 UA，便于用户辨认',
  ip           varchar(64)           DEFAULT NULL COMMENT '签发时的客户端 IP',
  last_used_at datetime(3)           DEFAULT NULL COMMENT '最近一次用它免验证码登录的时间',
  expires_at   datetime(3)  NOT NULL COMMENT '过期时间，每次使用滑动续期',
  create_by    bigint                DEFAULT NULL,
  update_by    bigint                DEFAULT NULL,
  created_at   datetime(3)           DEFAULT CURRENT_TIMESTAMP(3),
  updated_at   datetime(3)           DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at   bigint       NOT NULL DEFAULT 0 COMMENT '软删标记（go-admin 约定）',
  PRIMARY KEY (id),
  UNIQUE KEY uk_token_hash (token_hash),
  KEY idx_user (user_id, deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='后台登录信任设备（免验证码）';
'''


def main():
    s = io.open(P, encoding="utf-8", newline="").read()
    if "biz_staff_no_ledger" in s:
        print("ABORT —— db.sql 里已有 biz_staff_no_ledger")
        return 1
    i = s.index(ANCHOR_TABLE)
    j = s.index(") ENGINE=InnoDB", i)
    j = s.index(";", j) + 1
    s2 = s[:j] + ADD + s[j:]
    for t in ("biz_staff_region", "biz_staff_no_ledger", "sys_trusted_device"):
        if s2.count("CREATE TABLE IF NOT EXISTS " + t + " (") != 1:
            print("ABORT —— %s 插入异常" % t)
            return 1
    bak = P + ".bak-a8-" + time.strftime("%Y%m%d%H%M%S")
    shutil.copy2(P, bak)
    io.open(P, "w", encoding="utf-8", newline="").write(s2)
    print("OK  三张表已补进 db.sql（+%d 行），备份 %s" % (ADD.count("\n"), bak.split("/")[-1]))
    return 0


if __name__ == "__main__":
    sys.exit(main())
