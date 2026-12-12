import base64, hashlib, hmac, json, time, io, yaml, sys

cfg = yaml.safe_load(io.open("/home/hp/go-admin/backend/config/settings.yml", encoding="utf-8"))
secret = str(cfg["settings"]["jwt"]["secret"]).encode()

def b64(b):
    return base64.urlsafe_b64encode(b).rstrip(b"=")

uid = int(sys.argv[1]) if len(sys.argv) > 1 else 1
rid = int(sys.argv[2]) if len(sys.argv) > 2 else 1
rkey = sys.argv[3] if len(sys.argv) > 3 else "admin"
rname = sys.argv[4] if len(sys.argv) > 4 else "admin"

now = int(time.time())
header = {"alg": "HS256", "typ": "JWT"}
payload = {
    "identity": uid,
    "nice": "probe",
    "roleid": rid,
    "rolekey": rkey,
    "rolename": rname,
    "deptid": 1,
    "datascope": "1",
    "exp": now + 3600,
    "orig_iat": now,
}
seg = b64(json.dumps(header, separators=(",", ":")).encode()) + b"." + \
      b64(json.dumps(payload, separators=(",", ":")).encode())
sig = hmac.new(secret, seg, hashlib.sha256).digest()
print((seg + b"." + b64(sig)).decode())
