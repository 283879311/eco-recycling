#!/usr/bin/env python3
# 用幂等中间件反证：同一个 Idempotency-Key 打两次，第二次命中 Redis 缓存（requestId 相同）
# 说明 extend.staff.redis 的 db/key_prefix 被正确读到；payload 故意非法，不落数据。
import base64, hashlib, hmac, json, re, time, urllib.request, uuid

CFG = "/home/hp/go-admin/backend/config/settings.yml"
secret = re.search(r"^    staff:\n      jwt:\n        secret:\s*(\S+)",
                   open(CFG, encoding="utf-8").read(), re.M).group(1).encode()

def b64(b):
    return base64.urlsafe_b64encode(b).rstrip(b"=")

now = int(time.time())
claims = {"identity": 2, "nice": "YG001", "staffId": 2, "rolekey": "recycler",
          "exp": now + 600, "orig_iat": now}
h = b64(json.dumps({"alg": "HS256", "typ": "JWT"}, separators=(",", ":")).encode())
b = b64(json.dumps(claims, separators=(",", ":")).encode())
s = b64(hmac.new(secret, h + b"." + b, hashlib.sha256).digest())
token = (h + b"." + b + b"." + s).decode()

def post(key):
    req = urllib.request.Request(
        "http://127.0.0.1:8000/app/staff/load",
        data=b"{}", method="POST",
        headers={"Authorization": "Bearer " + token,
                 "Content-Type": "application/json",
                 "Idempotency-Key": key})
    r = urllib.request.urlopen(req, timeout=10)
    return r.status, r.read().decode("utf-8", "replace")

k = "p2-smoke-" + uuid.uuid4().hex[:12]
r1 = post(k)
time.sleep(0.5)
r2 = post(k)
j1, j2 = json.loads(r1[1]), json.loads(r2[1])
print("第一次 HTTP %s code=%s requestId=%s msg=%s" % (r1[0], j1.get("code"), j1.get("requestId"), j1.get("msg")))
print("第二次 HTTP %s code=%s requestId=%s msg=%s" % (r2[0], j2.get("code"), j2.get("requestId"), j2.get("msg")))
if j1.get("requestId") and j1.get("requestId") == j2.get("requestId"):
    print("IDEM_OK 命中缓存 -> extend.staff.redis 已生效")
else:
    print("IDEM_MISS 未命中缓存（降级路径，Redis 配置或连接异常）")
