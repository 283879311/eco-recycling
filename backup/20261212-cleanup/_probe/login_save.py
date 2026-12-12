import json, sys, urllib.request

code = sys.argv[1]
uuid = open("/tmp/cap.id").read().strip()
p = ('{"username":"admin","password":\"<PASSWORD>\","code":"%s","uuid":"%s"}' % (code, uuid)).encode()
req = urllib.request.Request(
    "http://127.0.0.1:8000/api/v1/login",
    data=p, headers={"Content-Type": "application/json"}, method="POST")
with urllib.request.urlopen(req, timeout=10) as r:
    d = json.loads(r.read().decode())

tok = d.get("token")
print("code:", d.get("code"), "success:", d.get("success"), "expire:", d.get("expire"))
if tok:
    open("/tmp/token.txt", "w").write(tok)
    print("token len:", len(tok), "head:", tok[:12], "tail:", tok[-8:])
else:
    print("no token; keys:", list(d.keys()))
