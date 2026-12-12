import json, urllib.request
uuid = open("/tmp/cap.id").read().strip()
p = json.dumps({"username":"admin","password":\"<PASSWORD>\","code":open("/tmp/cap.code").read().strip(),"uuid":uuid}).encode()
req = urllib.request.Request("http://127.0.0.1:8000/api/v1/login", data=p, headers={"Content-Type":"application/json"}, method="POST")
with urllib.request.urlopen(req, timeout=10) as r:
    b = r.read().decode()
    print("BODY:", b[:800])
    print("HEADERS:", json.dumps(dict(r.headers), ensure_ascii=False)[:500])
