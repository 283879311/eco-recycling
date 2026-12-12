import base64, hashlib, hmac, json, time, urllib.request

# 从 settings.yml 取 settings.jwt.secret。不打印密钥。
lines = open("/home/hp/go-admin/backend/config/settings.yml", encoding="utf-8").read().splitlines()
secret, in_jwt, indent_jwt = None, False, None
for ln in lines:
    if ln.strip().startswith("jwt:") and "settings" not in ln:
        in_jwt, indent_jwt = True, len(ln) - len(ln.lstrip())
        continue
    if in_jwt:
        cur = len(ln) - len(ln.lstrip())
        if ln.strip() and cur <= (indent_jwt or 0):
            break
        if ln.strip().startswith("secret:"):
            secret = ln.split("secret:", 1)[1].strip().strip('"').strip("'")
            break
if not secret:
    raise SystemExit("secret not found")

def b64(x):
    return base64.urlsafe_b64encode(x).rstrip(b"=")

now = int(time.time())
payload = {
    "datascope": "1", "deptid": 1, "exp": now + 3600, "identity": 1,
    "nice": "admin", "orig_iat": now, "roleid": 1, "rolekey": "admin",
    "rolename": "系统管理员",
}
head = b64(json.dumps({"alg": "HS256", "typ": "JWT"}, separators=(",", ":")).encode())
body = b64(json.dumps(payload, separators=(",", ":"), ensure_ascii=False).encode())
sig = b64(hmac.new(secret.encode(), head + b"." + body, hashlib.sha256).digest())
tok = (head + b"." + body + b"." + sig).decode()

req = urllib.request.Request("http://127.0.0.1:8000/api/v1/sys-user?pageIndex=1&pageSize=1",
                             headers={"Authorization": "Bearer " + tok})
try:
    with urllib.request.urlopen(req, timeout=10) as r:
        d = json.loads(r.read().decode())
    print("verify code:", d.get("code"), "msg:", d.get("msg"))
    if d.get("code") == 200:
        open("/tmp/token.txt", "w").write(tok)
        print("saved, len:", len(tok))
except urllib.error.HTTPError as e:
    print("HTTP", e.code, e.read().decode()[:200])
