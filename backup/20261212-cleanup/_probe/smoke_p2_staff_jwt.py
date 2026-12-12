#!/usr/bin/env python3
# P2 冒烟：用 settings.yml 里 extend.staff.jwt.secret 手签 staff JWT，验证配置真的读到了
import base64, hashlib, hmac, json, re, time, urllib.request, urllib.error

CFG = "/home/hp/go-admin/backend/config/settings.yml"
BASE = "http://127.0.0.1:8000"

cfg = open(CFG, encoding="utf-8").read()
m = re.search(r"^    staff:\n      jwt:\n        secret:\s*(\S+)", cfg, re.M)
if not m:
    raise SystemExit("FAIL settings.yml 里读不到 extend.staff.jwt.secret")
secret = m.group(1).encode()
print("secret 前缀 %s... 长度 %d（extend.staff 已生效）" % (secret[:6].decode(), len(secret)))

def b64(b):
    return base64.urlsafe_b64encode(b).rstrip(b"=")

now = int(time.time())
claims = {"identity": 2, "nice": "YG001", "staffId": 2, "rolekey": "recycler",
          "exp": now + 600, "orig_iat": now}
head = b64(json.dumps({"alg": "HS256", "typ": "JWT"}, separators=(",", ":")).encode())
body = b64(json.dumps(claims, separators=(",", ":")).encode())
sig = hmac.new(secret, head + b"." + body, hashlib.sha256).digest()
token = (head + b"." + body + b"." + b64(sig)).decode()

def get(path):
    req = urllib.request.Request(BASE + path, headers={"Authorization": "Bearer " + token})
    try:
        r = urllib.request.urlopen(req, timeout=10)
        return r.status, r.read().decode("utf-8", "replace")
    except urllib.error.HTTPError as e:
        return e.code, e.read().decode("utf-8", "replace")

for path in ["/app/staff/check-records?page=1&pageSize=2",
             "/app/staff/dict/goods-category"]:
    code, text = get(path)
    try:
        body = json.loads(text)
        c = body.get("code")
        msg = body.get("msg", "")
        extra = ""
        if isinstance(body.get("data"), dict):
            extra = " keys=%s" % list(body["data"].keys())
    except Exception:
        c, msg, extra = "?", text[:80], ""
    print("GET %-46s HTTP %s body.code=%s msg=%s%s" % (path, code, c, msg, extra))
    if c != 200:
        raise SystemExit("FAIL 冒烟不通过")
print("SMOKE_OK")
