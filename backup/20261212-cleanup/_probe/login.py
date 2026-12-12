import json, os, sys, urllib.request, urllib.error

code = sys.argv[1]
pwd = os.environ.get("ADMIN_PWD", "<PASSWORD>")
uuid = open("/tmp/cap.id").read().strip()

payload = json.dumps({"username": "admin", "password": pwd, "code": code, "uuid": uuid}).encode()
req = urllib.request.Request(
    "http://127.0.0.1:8000/api/v1/login",
    data=payload,
    headers={"Content-Type": "application/json"},
    method="POST",
)
try:
    with urllib.request.urlopen(req, timeout=10) as r:
        body = json.loads(r.read().decode())
        hdrs = dict(r.headers)
except urllib.error.HTTPError as e:
    body = json.loads(e.read().decode())
    hdrs = dict(e.headers)

print("code:", body.get("code"), "msg:", body.get("msg"))
data = body.get("data")
if isinstance(data, dict):
    print("data keys:", list(data.keys()))
    tok = data.get("token") or data.get("accessToken")
    if tok:
        open("/tmp/token.txt", "w").write(tok)
        print("token len:", len(tok), "head:", tok[:16])
print("token-ish headers:", {k: v[:16] + "..." for k, v in hdrs.items() if "token" in k.lower()})
