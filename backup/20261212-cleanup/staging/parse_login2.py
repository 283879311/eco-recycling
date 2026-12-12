import json
d = json.load(open("/tmp/login.json"))
data = d.get("data")
tok = None
if isinstance(data, dict):
    tok = data.get("token") or data.get("accessToken") or data.get("Admin-Token")
print("code:", d.get("code"), "msg:", d.get("msg"))
if tok:
    open("/tmp/token.txt", "w").write(tok)
    print("token-saved len:", len(tok))
else:
    print("data keys:", list(data.keys()) if isinstance(data, dict) else data)
