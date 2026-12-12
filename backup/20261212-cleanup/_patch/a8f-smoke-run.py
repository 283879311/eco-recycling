#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""替换二进制后的接口冒烟：只读接口为主，确认服务功能正常。"""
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
        "exp": now + 3600, "orig_iat": now,
    }, separators=(",", ":"), ensure_ascii=False).encode())
    sig = b64(hmac.new(SECRET, (h + "." + p).encode(), hashlib.sha256).digest())
    return h + "." + p + "." + sig


TOKEN = token()


def call(method, path, payload=None):
    data = None
    headers = {"Authorization": "Bearer " + TOKEN}
    if payload is not None:
        data = json.dumps(payload, ensure_ascii=False).encode()
        headers["Content-Type"] = "application/json"
    req = urllib.request.Request(BASE + path, data=data, headers=headers, method=method)
    try:
        with urllib.request.urlopen(req, timeout=20) as r:
            raw = r.read().decode()
            return r.status, (json.loads(raw) if raw.strip() else {})
    except urllib.error.HTTPError as e:
        raw = e.read().decode()
        try:
            return e.code, json.loads(raw)
        except Exception:
            return e.code, {"raw": raw[:120]}


CASES = [
    ("GET", "/api/v1/getinfo", None),
    ("GET", "/api/v1/role?pageIndex=1&pageSize=10", None),
    ("GET", "/api/v1/biz-order?pageIndex=1&pageSize=5", None),
    ("GET", "/api/v1/biz-staff?pageIndex=1&pageSize=5", None),
    ("GET", "/api/v1/biz-staff/role-options", None),
    ("GET", "/api/v1/biz-community?pageIndex=1&pageSize=5", None),
    ("GET", "/api/v1/biz-goods-category/tree", None),
    ("GET", "/api/v1/menu?pageIndex=1&pageSize=10", None),
]

bad = 0
for m, p, body in CASES:
    st, r = call(m, p, body)
    code = r.get("code")
    n = None
    d = r.get("data")
    if isinstance(d, dict):
        n = d.get("count") if "count" in d else (len(d) if isinstance(d, list) else None)
    elif isinstance(d, list):
        n = len(d)
    ok = (code == 200)
    if not ok:
        bad += 1
    print("%-46s HTTP=%s code=%s %s msg=%s"
          % (p, st, code, ("OK n=%s" % n if n is not None else "OK"), (r.get("msg") or "")[:40]))

# 已下线接口：本项目 e.Error 约定为 HTTP 200 + body code=404
st, r = call("GET", "/api/v1/biz-order/driver-options")
ok_retired = (r.get("code") == 404)
print("%-46s HTTP=%s code=%s msg=%s -> %s"
      % ("/biz-order/driver-options(应下线)", st, r.get("code"),
         (r.get("msg") or "")[:24], "OK" if ok_retired else "FAIL"))

print("\n---")
print("PASS 全部正常" if bad == 0 and ok_retired else "存在异常 %d 项" % bad)
raise SystemExit(0 if bad == 0 and ok_retired else 1)
