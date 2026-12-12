#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""用 Go 侧完全相同的参数格式复现，定位 0 结果原因。"""
import json
import subprocess
import urllib.parse

TK = "<TIANDITU_TK>"
URL = "https://api.tianditu.gov.cn/v2/search"


def gcj_to_wgs(lng, lat):
    """简化版：仅用于对照，与后端 geo_transform 结果基本一致。"""
    dlat = -0.0015
    dlng = -0.0045
    return lng + dlng, lat + dlat


def call(lng, lat, kw, radius=1500, level=12, decimals=6):
    d = radius / 111320.0 * 1.2
    f = lambda v: f"{v:.{decimals}f}"
    point = f"{f(lng)},{f(lat)}"
    bound = f"{f(lng-d)},{f(lat-d)},{f(lng+d)},{f(lat+d)}"
    post = {
        "keyWord": kw, "level": level, "mapBound": bound,
        "queryType": 3, "pointLonlat": point, "queryRadius": radius,
        "start": 0, "count": 20,
    }
    qs = urllib.parse.urlencode({
        "postStr": json.dumps(post, ensure_ascii=False),
        "type": "query", "tk": TK,
    })
    p = subprocess.run(["curl", "-s", "--max-time", "12", URL + "?" + qs],
                       capture_output=True, text=True)
    try:
        return json.loads(p.stdout)
    except Exception:
        return {"_raw": p.stdout[:300]}


for name, glng, glat in [("强恕路(GCJ)", 121.3213, 30.9483),
                         ("强恕小区(GCJ)", 121.32077221236446, 30.945464866452003)]:
    wlng, wlat = gcj_to_wgs(glng, glat)
    print("=" * 78)
    print(f"【{name}】 GCJ({glng},{glat}) -> WGS({wlng:.6f},{wlat:.6f})")
    for kw in ["小区", "停车场"]:
        r = call(wlng, wlat, kw)
        st = r.get("status")
        print(f"  kw={kw:<4s} count={r.get('count')} pois={len(r.get('pois') or [])} "
              f"status={json.dumps(st, ensure_ascii=False) if st else '无status字段'}")
        if st is None:
            print(f"     顶层字段: {list(r.keys())}")
