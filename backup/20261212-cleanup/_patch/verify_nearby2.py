#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""验证 nearby：用已知 POI 的 GCJ 坐标当圆心，看第一条距离是否≈0（坐标转换自检）。"""
import json
import subprocess
import sys

BASE = "http://127.0.0.1:8000"


def curl(args):
    p = subprocess.run(["curl", "-s", "--max-time", "20"] + args,
                       capture_output=True, text=True)
    return p.stdout


body = json.dumps({"username": "YG001", "password": "<TEST_PASSWORD>"})
r = json.loads(curl(["-X", "POST", BASE + "/app/driver/login",
                     "-H", "Content-Type: application/json", "-d", body]))
token = r.get("token") or (r.get("data") or {}).get("token")
if not token:
    print("登录失败:", json.dumps(r, ensure_ascii=False)[:300])
    sys.exit(1)

# 上一轮接口返回的 GCJ 坐标（天地图 WGS 转过来的）
CASES = [
    ("强恕小区", 121.32077221236446, 30.945464866452003),
    ("阳光海岸", 121.5155567, 30.8205294),
    ("叶榭镇政府(强恕路)", 121.3213, 30.9483),
]

for name, lng, lat in CASES:
    url = f"{BASE}/app/driver/location/nearby?lng={lng}&lat={lat}"
    d = json.loads(curl([url, "-H", "Authorization: Bearer " + token]))
    data = d.get("data") or []
    print("=" * 78)
    print(f"【圆心={name}】 {lng}, {lat}  -> code={d.get('code')} 共 {len(data)} 条")
    prev = -1
    ordered = True
    for i, p in enumerate(data[:10], 1):
        dist = p.get("distance")
        if dist < prev:
            ordered = False
        prev = dist
        print(f"  {i:2d}. {p.get('name'):<24s} {dist:>5d}m  {p.get('address')}")
    print(f"  → 距离升序: {'✅' if ordered else '❌'}")
    if data:
        print(f"  → 首条距离 {data[0].get('distance')}m")
