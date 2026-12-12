#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""重编译后冒烟：自签 admin token，打几个业务接口。"""
import base64
import hashlib
import hmac
import json
import time
import urllib.request

SECRET = b"<ADMIN_JWT_SECRET>"
BASE = "http://127.0.0.1:8000"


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
    ("回收单列表（biz_order 全字段）", "/api/v1/biz-order?pageIndex=1&pageSize=5"),
    ("员工列表", "/api/v1/biz-staff?pageIndex=1&pageSize=5"),
    ("站点档案列表", "/api/v1/biz-community?pageIndex=1&pageSize=5"),
    ("货物分类树", "/api/v1/biz-goods-category/tree"),
]

fail = 0
for name, path in CASES:
    req = urllib.request.Request(BASE + path, headers={"Authorization": "Bearer " + TOKEN})
    try:
        with urllib.request.urlopen(req, timeout=10) as r:
            body = json.loads(r.read().decode())
        code = body.get("code")
        ok = code == 200
        print("%-28s HTTP=%s body.code=%s %s" % (name, r.status, code, "OK" if ok else "FAIL"))
        if not ok:
            print("    ", json.dumps(body, ensure_ascii=False)[:200])
            fail += 1
    except Exception as e:
        print("%-28s 异常 %s" % (name, e))
        fail += 1

print("---")
print("PASS  全部接口 code=200" if fail == 0 else "FAIL %d 项" % fail)
raise SystemExit(1 if fail else 0)
