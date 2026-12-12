#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""N-2 修复验证：用独立端口 18011 起一份新二进制，跑断言，不动生产 8000/18000。"""
import base64
import hashlib
import hmac
import io
import json
import os
import subprocess
import sys
import time
import urllib.error
import urllib.request

BACKEND = "/home/hp/go-admin/backend"
BIN = "/tmp/go-admin.n2"
CFG = "/tmp/settings-n2.yml"
PORT = 18011
ADMIN_SECRET = b"<ADMIN_JWT_SECRET>"


def b64(raw):
    return base64.urlsafe_b64encode(raw).rstrip(b"=")


def token(secret, claims):
    head = b64(json.dumps({"alg": "HS256", "typ": "JWT"}, separators=(",", ":")).encode())
    body = b64(json.dumps(claims, separators=(",", ":")).encode())
    sig = b64(hmac.new(secret, head + b"." + body, hashlib.sha256).digest())
    return (head + b"." + body + b"." + sig).decode()


now = int(time.time())
TOK = token(ADMIN_SECRET, {"identity": 1, "nice": "admin", "roleid": 1, "rolekey": "admin",
                           "datascope": "1", "exp": now + 1800, "orig_iat": now, "iss": "go-admin"})


def get(path):
    req = urllib.request.Request("http://127.0.0.1:%d%s" % (PORT, path))
    req.add_header("Authorization", "Bearer " + TOK)
    try:
        with urllib.request.urlopen(req, timeout=15) as r:
            return r.status, json.loads(r.read().decode())
    except urllib.error.HTTPError as e:
        return e.code, json.loads(e.read().decode())


def main():
    # 1) 生成测试配置：换端口 + 换日志目录，其余原样
    src = io.open(os.path.join(BACKEND, "config/settings.yml"), encoding="utf-8").read()
    cfg = src.replace("port: 8000 # 服务端口号", "port: %d # 服务端口号" % PORT)
    cfg = cfg.replace("path: temp/logs", "path: /tmp/n2logs")
    if "port: %d" % PORT not in cfg:
        sys.exit("FAIL 未替换端口")
    io.open(CFG, "w", encoding="utf-8").write(cfg)

    # 2) 起进程
    log = io.open("/tmp/n2.out", "w", encoding="utf-8")
    p = subprocess.Popen([BIN, "server", "-c", CFG], cwd=BACKEND, stdout=log, stderr=subprocess.STDOUT)
    ready = False
    for _ in range(40):
        time.sleep(0.5)
        if p.poll() is not None:
            break
        try:
            urllib.request.urlopen("http://127.0.0.1:%d/api/v1/captcha" % PORT, timeout=2)
            ready = True
            break
        except urllib.error.HTTPError:
            ready = True
            break
        except Exception:
            continue
    if not ready:
        p.kill()
        out = io.open("/tmp/n2.out", encoding="utf-8", errors="replace").read()[-3000:]
        sys.exit("FAIL 进程未就绪（可能 gin 路由 panic）\n" + out)
    print("[OK]   进程启动，端口 %d" % PORT)

    results = []
    for path, want in [
        ("/api/v1/biz-order/driver-options", 404),
        ("/api/v1/biz-order/staff-options?limit=1", 200),
        ("/api/v1/biz-order/abc", 400),
        ("/api/v1/biz-order/99999999", 404),
    ]:
        try:
            _, body = get(path)
        except Exception as e:
            results.append((path, None, want, "EXC %s" % e))
            continue
        results.append((path, body.get("code"), want, body.get("msg")))

    p.terminate()
    try:
        p.wait(timeout=10)
    except Exception:
        p.kill()

    ok = True
    for path, got, want, msg in results:
        flag = "OK  " if got == want else "FAIL"
        if got != want:
            ok = False
        print("[%s] %-42s code=%s（期望 %s）%s" % (flag, path, got, want, msg))
    sys.exit(0 if ok else 1)


main()
