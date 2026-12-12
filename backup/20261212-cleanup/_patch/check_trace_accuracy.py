import json, subprocess

token = open("/tmp/admin_token.txt").read().strip()
out = subprocess.run(
    ["curl", "-s", "--max-time", "15",
     "http://127.0.0.1:8000/api/v1/biz-order/9037/trace",
     "-H", "Authorization: Bearer " + token],
    capture_output=True, text=True).stdout

d = json.loads(out)
print("code:", d.get("code"), d.get("msg"))
data = d.get("data") or {}
tl = data.get("timeline") or []
print("时间线条数:", len(tl))
for e in tl:
    print("  kind=%s seq=%s" % (e.get("kind"), e.get("pointSeq")))
    print("    at=%s" % e.get("at"))
    print("    lng=%s lat=%s accuracy=%s" % (e.get("lng"), e.get("lat"), e.get("accuracy")))
    print("    address=%s" % e.get("address"))
    print("    stationName=%s" % e.get("stationName"))
