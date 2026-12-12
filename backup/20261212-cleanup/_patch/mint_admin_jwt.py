import base64, hashlib, hmac, json, time, io, yaml

cfg = yaml.safe_load(io.open("/home/hp/go-admin/backend/config/settings.yml", encoding="utf-8"))
secret = str(cfg["settings"]["jwt"]["secret"]).encode()

def b64(b):
    return base64.urlsafe_b64encode(b).rstrip(b"=")

now = int(time.time())
header = {"alg": "HS256", "typ": "JWT"}
payload = {
    "identity": 1,
    "nice": "admin",
    "roleid": 1,
    "rolekey": "admin",
    "rolename": "admin",
    "deptid": 1,
    "datascope": "1",
    "exp": now + 3600,
    "orig_iat": now,
}
seg = b64(json.dumps(header, separators=(",", ":")).encode()) + b"." + \
      b64(json.dumps(payload, separators=(",", ":")).encode())
sig = hmac.new(secret, seg, hashlib.sha256).digest()
token = (seg + b"." + b64(sig)).decode()
open("/tmp/admin_token.txt", "w").write(token)
print("token_len", len(token))
