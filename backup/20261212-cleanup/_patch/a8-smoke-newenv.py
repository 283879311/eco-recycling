#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""新环境冒烟：8100 独立实例，验证迁移建出的库能被真实接口读写。"""
import base64
import hashlib
import hmac
import json
import time
import urllib.request

SECRET = b"<ADMIN_JWT_SECRET>"
BASE = "http://127.0.0.1:8100"


def b64(b):
    return base64.urlsafe_b64encode(b).rstrip(b"=").decode()


def token():
    h = b64(json.dumps({"alg": "HS256", "typ": "JWT"}, separators=(",", ":")).encode())
    now = int(time.time())
    p = b64(json.dumps({
        "identity": 1, "roleid": 1, "rolekey": "admin", "nice": "admin",
        "datascope": "1", "rolename": "系统管理员", "deptid": 1,
        "exp": now + 7200, "orig_iat": now,
    }, separators=(",", ":"), ensure_ascii=False).encode())
    sig = b64(hmac.new(SECRET, (h + "." + p).encode(), hashlib.sha256).digest())
    return h + "." + p + "." + sig


TOKEN = token()
CASES = [
    ("回收单列表", "/api/v1/biz-order?pageIndex=1&pageSize=5"),
    ("员工列表（读 sys_user 全字段）", "/api/v1/biz-staff?pageIndex=1&pageSize=5"),
    ("站点档案列表", "/api/v1/biz-community?pageIndex=1&pageSize=5"),
    ("用户列表（user_type/wx_nick_name）", "/api/v1/sys-user?pageIndex=1&pageSize=5"),
    ("角色列表（is_staff/need_station）", "/api/v1/role?pageIndex=1&pageSize=5"),
    ("货物分类树", "/api/v1/biz-goods-category/tree"),
    ("员工角色下拉", "/api/v1/biz-staff/role-options"),
]

fail = 0
for name, path in CASES:
    req = urllib.request.Request(BASE + path, headers={"Authorization": "Bearer " + TOKEN})
    try:
        with urllib.request.urlopen(req, timeout=10) as r:
            body = json.loads(r.read().decode())
        code = body.get("code")
        ok = code == 200
        print("%-34s HTTP=%s code=%s %s" % (name, r.status, code, "OK" if ok else "FAIL"))
        if not ok:
            print("    ", json.dumps(body, ensure_ascii=False)[:220])
            fail += 1
    except Exception as e:
        print("%-34s 异常 %s" % (name, e))
        fail += 1

print("---")
print("PASS  新环境全部接口 code=200" if fail == 0 else "FAIL %d 项" % fail)
raise SystemExit(1 if fail else 0)
