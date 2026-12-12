import json, sys, urllib.request

code = sys.argv[1]
uuid = open("/tmp/cap.id").read().strip()
p = json.dumps({"username": "admin", "password": \"<PASSWORD>\", "code": code, "uuid": uuid}).encode()
req = urllib.request.Request(
    "http://127.0.0.1:8000/api/v1/login",
    data=p, headers={"Content-Type": "application/json"}, method="POST")
with urllib.request.urlopen(req, timeout=10) as r:
    raw = r.read().decode()
    hdrs = dict(r.headers)

d = json.loads(raw)
print("keys:", list(d.keys()))
print("data type:", type(d.get("data")).__name__)
print("data preview:", json.dumps(d.get("data"), ensure_ascii=False)[:200])
print("cookie hdr:", hdrs.get("Set-Cookie", "none")[:80])

tok = d.get("data")
if isinstance(tok, dict):
    tok = tok.get("token") or tok.get("accessToken")
if isinstance(tok, str) and tok:
    open("/tmp/token.txt", "w").write(tok)
    print("saved token len:", len(tok), "head:", tok[:16])
