#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""判定 casbin 策略缺失是否真的会变成 403（纯只读，不改任何数据）。

对照组：
  A 有策略   GET /api/v1/biz-stat/summary        -> 期望 200
  B 无策略   GET /api/v1/biz-order/driver-options -> 403 说明策略决定放行；
                                                    404 说明请求已到 handler。
  C 无策略   GET /api/v1/biz-community/geo-config 同上
  D 有策略   GET /api/v1/biz-staff/role-options   -> 期望 200
"""
import base64
import hashlib
import hmac
import json
import subprocess
import time
import urllib.request

SECRET = b"<ADMIN_JWT_SECRET>"
BASE = "http://127.0.0.1:8000"
T = chr(9)
MYSQL = ["mysql", "-h127.0.0.1", "-P33068", "-ugoadmin", "-p<DB_PASSWORD>", "goadmin"]


def b64(b):
    return base64.urlsafe_b64encode(b).rstrip(b"=").decode()


def sql(q):
    r = subprocess.run(MYSQL + ["-N", "-B", "-e", q], capture_output=True, text=True)
    if r.returncode != 0:
        print("SQL ERR", r.stderr[:200])
        raise SystemExit(1)
    return [ln.split(T) for ln in r.stdout.rstrip("\n").split("\n") if ln.strip()]


def token(identity, roleid, rolekey, rolename, datascope):
    h = b64(json.dumps({"alg": "HS256", "typ": "JWT"}, separators=(",", ":")).encode())
    now = int(time.time())
    p = b64(json.dumps({
        "identity": identity, "roleid": roleid, "rolekey": rolekey, "nice": "verify",
        "datascope": datascope, "rolename": rolename, "deptid": 1,
        "exp": now + 3600, "orig_iat": now,
    }, separators=(",", ":"), ensure_ascii=False).encode())
    sig = b64(hmac.new(SECRET, (h + "." + p).encode(), hashlib.sha256).digest())
    return h + "." + p + "." + sig


rows = sql("SELECT u.user_id, u.username, r.role_id, r.role_key, r.role_name, r.data_scope "
           "FROM sys_user u JOIN sys_role r ON r.role_id=u.role_id "
           "WHERE r.role_key='station_admin' AND u.deleted_at=0 LIMIT 1")
uid, uname, rid, rkey, rname, dscope = rows[0]
print("身份: %s (user_id=%s role=%s datascope=%s)\n" % (uname, uid, rkey, dscope))
TOKEN = token(int(uid), int(rid), rkey, rname, dscope)


def call(path):
    req = urllib.request.Request(BASE + path, headers={"Authorization": "Bearer " + TOKEN})
    try:
        with urllib.request.urlopen(req, timeout=10) as r:
            body = json.loads(r.read().decode())
        return r.status, body.get("code"), (body.get("msg") or "")[:40]
    except urllib.error.HTTPError as e:
        return e.code, None, e.read().decode()[:40]


CASES = [
    ("A 有策略", "/api/v1/biz-stat/summary"),
    ("B 无策略", "/api/v1/biz-order/driver-options"),
    ("C 无策略", "/api/v1/biz-community/geo-config"),
    ("D 有策略", "/api/v1/biz-staff/role-options"),
]
for name, p in CASES:
    n = sql("SELECT COUNT(*) FROM casbin_rule WHERE v0='station_admin' AND v1='%s' AND v2='GET'"
            % p)[0][0]
    st, code, msg = call(p)
    print("%-8s 策略%s条  HTTP=%-4s body.code=%-5s msg=%s" % (name, n, st, code, msg))
