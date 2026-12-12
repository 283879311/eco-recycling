#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""把 DELETE /api/v1/biz-order 登记进 sys_api 并挂到菜单 9030。

原因：PUT /role/:id 按「角色菜单 → sys_menu_api_rule」重建 Casbin 策略，
未挂菜单的接口保存一次就被抹掉。DELETE /biz-order 没有任何 pattern 兜底，
抹掉就是 403，所以必须让它可被重建。
"""
import subprocess
import sys

MYSQL = ["mysql", "-h127.0.0.1", "-P33068", "-ugoadmin", "-p<DB_PASSWORD>", "goadmin"]
T = chr(9)
PATH_ = "/api/v1/biz-order"
ACTION = "DELETE"
MENU = 9030
TITLE = "删除回收单"


def sql(q):
    r = subprocess.run(MYSQL + ["-N", "-B", "-e", q], capture_output=True, text=True)
    if r.returncode != 0:
        print("SQL ERR:", r.stderr[:300])
        sys.exit(1)
    return [ln.split(T) for ln in r.stdout.rstrip("\n").split("\n") if ln.strip()]


# 1. 前置检查：不能已有同 path+action 的未删除行
exist = sql("SELECT id,title FROM sys_api WHERE path='%s' AND action='%s' AND deleted_at=0"
            % (PATH_, ACTION))
if exist:
    api_id = exist[0][0]
    print("sys_api 已存在（id=%s, title=%s），跳过插入" % (api_id, exist[0][1]))
else:
    sql("INSERT INTO sys_api (handle,title,path,type,action,created_at,app_code,deleted_at) "
        "VALUES ('', '%s', '%s', 'SYS', '%s', NOW(3), '', 0)" % (TITLE, PATH_, ACTION))
    api_id = sql("SELECT id FROM sys_api WHERE path='%s' AND action='%s' AND deleted_at=0"
                 % (PATH_, ACTION))[0][0]
    print("已插入 sys_api id=%s「%s」%s %s" % (api_id, TITLE, ACTION, PATH_))

# 2. 挂到菜单 9030
linked = sql("SELECT 1 FROM sys_menu_api_rule WHERE sys_menu_menu_id=%d AND sys_api_id=%s"
             % (MENU, api_id))
if linked:
    print("菜单 %d 已挂该接口，跳过" % MENU)
else:
    sql("INSERT INTO sys_menu_api_rule (sys_menu_menu_id,sys_api_id) VALUES (%d,%s)"
        % (MENU, api_id))
    print("已挂到菜单 %d（回收单列表）" % MENU)

# 3. 复核
print("\n菜单 %d 当前接口：" % MENU)
for r in sql("SELECT a.id,a.action,a.path FROM sys_menu_api_rule r JOIN sys_api a ON a.id=r.sys_api_id "
             "WHERE r.sys_menu_menu_id=%d ORDER BY a.id" % MENU):
    print("   %-5s %-6s %s" % (r[0], r[1], r[2]))
print("\n角色菜单数：" + str(sql("SELECT GROUP_CONCAT(sys_menu_menu_id ORDER BY sys_menu_menu_id) "
                             "FROM sys_menu_api_rule WHERE sys_menu_menu_id BETWEEN 9029 AND 9047")))
