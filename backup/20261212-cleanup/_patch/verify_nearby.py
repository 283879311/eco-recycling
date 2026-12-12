#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""验证 /app/driver/location/nearby：司机登录 → 周边地址候选。"""
import json
import subprocess
import sys

BASE = "http://127.0.0.1:8000"


def curl(args):
    p = subprocess.run(["curl", "-s", "--max-time", "20"] + args,
                       capture_output=True, text=True)
    return p.stdout


def login(user, pwd):
    body = json.dumps({"username": user, "password": pwd})
    out = curl(["-X", "POST", BASE + "/app/driver/login",
                "-H", "Content-Type: application/json", "-d", body])
    return json.loads(out)


def nearby(token, lng, lat, keyword=""):
    url = f"{BASE}/app/driver/location/nearby?lng={lng}&lat={lat}"
    if keyword:
        url += "&keyword=" + keyword
    out = curl([url, "-H", "Authorization: Bearer " + token])
    return json.loads(out)


r = login("YG001", "<TEST_PASSWORD>")
print("登录:", r.get("code"), r.get("msg"))
token = r.get("token") or (r.get("data") or {}).get("token") or (r.get("data") or {}).get("accessToken")
if not token:
    print("登录返回:", json.dumps(r, ensure_ascii=False)[:400])
    sys.exit(1)
print("token 前 20 位:", token[:20], "...")

# 强恕小区附近（GCJ-02 近似值）
CASES = [
    ("叶榭强恕小区 默认双关键词", 121.3210, 30.9490, ""),
    ("叶榭强恕小区 指定关键词「强恕」", 121.3210, 30.9490, "强恕"),
    ("阳光海岸 默认双关键词", 121.5155567, 30.8205294, ""),
]

for name, lng, lat, kw in CASES:
    print("\n" + "=" * 76)
    print(f"【{name}】 lng={lng} lat={lat} keyword={kw or '(空)'}")
    d = nearby(token, lng, lat, kw)
    print("  code:", d.get("code"), "|", d.get("msg"))
    data = d.get("data") or []
    print(f"  返回 {len(data)} 条（应按距离升序）：")
    for i, p in enumerate(data[:12], 1):
        print(f"   {i:2d}. {p.get('name')}  {p.get('distance')}m  "
              f"[{p.get('keyword')}]  {p.get('address')}")
        print(f"       坐标 {p.get('lng')}, {p.get('lat')}")
