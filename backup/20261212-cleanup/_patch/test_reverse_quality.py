#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""实测天地图逆编码在各场景下的解析质量。用 curl 取数（服务端 tk 对 UA 敏感）。"""
import json
import subprocess
import urllib.parse

TK = "<TIANDITU_TK>"

POINTS = [
    ("阳光海岸_转WGS_现网口径", 121.5112, 30.8228),
    ("阳光海岸_未转_漏转对照", 121.5155567, 30.8205294),
    ("奉贤农村点", 121.4656, 30.9221),
    ("奉贤新城住宅区", 121.4740, 30.9180),
    ("上海市中心", 121.4737, 31.2304),
    ("浦东机场附近", 121.8050, 31.1430),
]


def fetch(lng, lat):
    payload = json.dumps({"lon": lng, "lat": lat, "ver": 1}, ensure_ascii=False)
    qs = urllib.parse.urlencode({"postStr": payload, "type": "geocode", "tk": TK})
    url = "https://api.tianditu.gov.cn/geocoder?" + qs
    p = subprocess.run(["curl", "-s", "--max-time", "10", url],
                       capture_output=True, text=True)
    return json.loads(p.stdout)


for name, lng, lat in POINTS:
    print("=" * 74)
    print(f"【{name}】 {lng}, {lat}")
    try:
        d = fetch(lng, lat)
    except Exception as e:
        print("  解析异常:", e)
        continue
    if d.get("status") != "0":
        print("  查询失败:", d.get("msg"), "|", d)
        continue
    res = d.get("result", {})
    ac = res.get("addressComponent", {})
    print("  地址 :", res.get("formatted_address"))
    print("  精度级:", d.get("location", {}).get("level"),
          "| score:", d.get("location", {}).get("score"))
    print(f"  poi={ac.get('poi')!r}")
    print(f"  road={ac.get('road')!r}  street_number={ac.get('street_number')!r}")
    print(f"  距离: road={ac.get('road_distance')}m "
          f"address={ac.get('address_distance')}m poi={ac.get('poi_distance')}m")
