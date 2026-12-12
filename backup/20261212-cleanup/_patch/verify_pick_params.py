import json, subprocess

BASE = "http://127.0.0.1:8000"

def curl(args):
    return subprocess.run(["curl", "-s", "--max-time", "25"] + args,
                          capture_output=True, text=True).stdout

body = json.dumps({"username": "YG001", "password": "<TEST_PASSWORD>"})
r = json.loads(curl(["-X", "POST", BASE + "/app/driver/login",
                     "-H", "Content-Type: application/json", "-d", body]))
t = r.get("token") or (r.get("data") or {}).get("token")
if not t:
    print("登录失败:", json.dumps(r, ensure_ascii=False)[:300])
    raise SystemExit(1)
print("登录成功\n")

H = ["-H", "Authorization: Bearer " + t]

def call(lng, lat, radius=3000, keyword=None, label=""):
    url = f"{BASE}/app/driver/location/nearby?lng={lng}&lat={lat}&radius={radius}"
    if keyword:
        url += "&keyword=" + subprocess.run(
            ["python3", "-c", "import urllib.parse,sys;print(urllib.parse.quote(sys.argv[1]))", keyword],
            capture_output=True, text=True).stdout.strip()
    out = curl([url] + H)
    try:
        d = json.loads(out)
    except Exception:
        print(f"[{label}] 非 JSON: {out[:200]}")
        return
    if d.get("code") != 200:
        print(f"[{label}] code={d.get('code')} msg={d.get('msg')}")
        return
    items = d.get("data") or []
    print(f"[{label}] 共 {len(items)} 条")
    prev = -1
    ordered = True
    for it in items:
        dist = it.get("distance")
        if isinstance(dist, int):
            if dist < prev:
                ordered = False
            prev = dist
        print(f"    {str(it.get('name'))[:26]:<28s} {dist:>5}m  {(it.get('address') or '')[:30]}")
    print(f"    ↳ 距离升序: {'✅' if ordered else '❌ 未按距离排序'}\n")

# 页面 onLoad 的默认行为：圆心=GPS(强恕小区附近)，radius=3000，无关键词
call(121.3208, 30.9480, 3000, None, "默认(小区+停车场) r=3000")

# 用户输入关键词
call(121.3208, 30.9480, 3000, "强恕", "关键词=强恕")

# 换个关键词，验证不是只有「小区」能用
call(121.3208, 30.9480, 3000, "叶政路", "关键词=叶政路")
