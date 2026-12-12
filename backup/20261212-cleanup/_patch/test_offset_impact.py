#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""量化实验：坐标每偏移 N 米，天地图逆编码给出的地址变化多大。
用来判断「地址不准」主要来自坐标精度还是解析服务。
"""
import json
import math
import subprocess
import urllib.parse

TK = "<TIANDITU_TK>"
BASE = (121.5112, 30.8228)   # 阳光海岸，WGS84
NAMES = ["0m 基准", "+50m 北", "+100m 北", "+200m 北", "+500m 北", "+1000m 北"]


def fetch(lng, lat):
    payload = json.dumps({"lon": round(lng, 6), "lat": round(lat, 6), "ver": 1})
    qs = urllib.parse.urlencode({"postStr": payload, "type": "geocode", "tk": TK})
    p = subprocess.run(["curl", "-s", "--max-time", "10",
                        "https://api.tianditu.gov.cn/geocoder?" + qs],
                       capture_output=True, text=True)
    return json.loads(p.stdout)


lat_deg_per_m = 1 / 111320.0
print("=" * 76)
print("实验：从阳光海岸向北偏移，看逆编码结果漂移到哪里（GCJ/WGS 精度影响量化）")
print("=" * 76)
for name, dm in zip(NAMES, [0, 50, 100, 200, 500, 1000]):
    lat = BASE[1] + dm * lat_deg_per_m
    d = fetch(BASE[0], lat)
    if d.get("status") != "0":
        print(f"{name:12s} -> 查询失败 {d.get('msg')}")
        continue
    r = d.get("result", {})
    ac = r.get("addressComponent", {})
    print(f"{name:12s} -> {r.get('formatted_address')}")
    print(f"{'':12s}    poi={ac.get('poi')!r} poi距离={ac.get('poi_distance')}m")

print()
print("=" * 76)
print("结论参考：若 100m 偏移就换到了别的小区，则坐标精度（非解析服务）是主因。")
