import json, subprocess, time

BASE = "http://127.0.0.1:8000"

def curl(args):
    return subprocess.run(["curl", "-s", "--max-time", "25"] + args,
                          capture_output=True, text=True).stdout

# 1) 登录
body = json.dumps({"username": "YG001", "password": "<TEST_PASSWORD>"})
r = json.loads(curl(["-X", "POST", BASE + "/app/driver/login",
                     "-H", "Content-Type: application/json", "-d", body]))
t = r.get("token") or (r.get("data") or {}).get("token")
H = ["-H", "Authorization: Bearer " + t]
print("1) 登录 OK\n")

# 2) 模拟页面：先搜附近地址，取「强恕小区」这一条（页面里司机就是这样点的）
out = curl([f"{BASE}/app/driver/location/nearby?lng=121.3208&lat=30.9480&radius=3000"] + H)
items = json.loads(out).get("data") or []
target = None
for it in items:
    if "强恕小区" == it.get("name"):
        target = it
        break
if not target:
    print("未找到强恕小区，实际返回:", [i.get("name") for i in items][:10])
    raise SystemExit(1)

print(f"2) 选中: {target['name']}  lng={target['lng']} lat={target['lat']} {target['distance']}m")
print(f"   地址: {target['address']}\n")

# 3) 组装装车请求：与 load.js applyPickedPlace / doSubmit 完全一致
name, detail = target["name"], (target.get("address") or "")
full = f"{name}（{detail}）" if detail and detail != name else name
payload = {
    "orderId": 9037,
    "photos": ["/static/upload/e2e-test-pick.jpg"],
    "goodsList": [{"goodsName": "旧家具", "categoryId": None}],
    "clientTime": time.strftime("%Y-%m-%dT%H:%M:%S.000Z", time.gmtime()),
    "remark": "【E2E 自动化测试·待清理】选择附近地址链路",
    "lng": target["lng"],
    "lat": target["lat"],
    "address": full,
    # 注意：不带 accuracy / district / adcode，模拟 POI 选中后的真实 payload
}
key = "e2e-pick-" + str(int(time.time()))
resp = json.loads(curl(["-X", "POST", BASE + "/app/driver/load",
                        "-H", "Content-Type: application/json",
                        "-H", "Idempotency-Key: " + key,
                        "-d", json.dumps(payload, ensure_ascii=False)] + H))
print("3) 提交结果:", json.dumps(resp, ensure_ascii=False)[:300], "\n")

rid = (resp.get("data") or {}).get("id") or (resp.get("data") or {}).get("recordId")
print("   record id:", rid)
print("   address 长度:", len(full), "字符")
