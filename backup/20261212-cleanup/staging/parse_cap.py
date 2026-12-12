import json, base64
d = json.load(open("/tmp/captcha.json"))
data = d["data"]
cid = d.get("id") or d.get("uuid") or ""
b64 = data.split(",", 1)[1] if data.startswith("data:") else data
open("/tmp/captcha.png", "wb").write(base64.b64decode(b64))
open("/tmp/cid.txt", "w").write(cid)
print("keys:", list(d.keys()), "id:", cid)
