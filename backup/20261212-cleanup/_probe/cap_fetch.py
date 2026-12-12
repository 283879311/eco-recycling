import json, base64, urllib.request

URL = "http://127.0.0.1:8000/api/v1/captcha"
with urllib.request.urlopen(URL, timeout=10) as r:
    d = json.loads(r.read().decode())

print("code:", d.get("code"), "id:", d.get("id"))
open("/tmp/cap.id", "w").write(d.get("id", ""))
raw = base64.b64decode(d["data"].split(",", 1)[1])
open("/tmp/cap.png", "wb").write(raw)
print("png bytes:", len(raw))
