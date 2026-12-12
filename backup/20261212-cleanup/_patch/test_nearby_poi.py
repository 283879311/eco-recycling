#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""周边搜索需要 keyWord：测试各关键词在叶榭镇/海湾的覆盖情况。"""
import json
import subprocess
import urllib.parse

TK = "<TIANDITU_TK>"
URL = "https://api.tianditu.gov.cn/v2/search"


def search(lng, lat, keyword, radius=1000, query_type=3):
    post = {
        "keyWord": keyword,
        "level": 12,
        "mapBound": f"{lng-0.02},{lat-0.02},{lng+0.02},{lat+0.02}",
        "queryType": query_type,
        "pointLonlat": f"{lng},{lat}",
        "queryRadius": radius,
        "start": 0,
        "count": 15,
    }
    qs = urllib.parse.urlencode({
        "postStr": json.dumps(post, ensure_ascii=False),
        "type": "query",
        "tk": TK,
    })
    p = subprocess.run(["curl", "-s", "--max-time", "12", URL + "?" + qs],
                       capture_output=True, text=True)
    return json.loads(p.stdout)


CASES = [
    ("叶榭镇", 121.3120, 30.9300, ["小区", "停车场", "强恕"]),
    ("海湾阳光海岸", 121.5112, 30.8228, ["小区", "停车场"]),
]

for name, lng, lat, keywords in CASES:
    print("=" * 78)
    print(f"【{name}】 圆心 {lng},{lat}")
    for kw in keywords:
        d = search(lng, lat, kw, radius=1000)
        st = d.get("status")
        pois = d.get("pois") or []
        ok = isinstance(st, dict) and st.get("infocode") == 1000
        print(f"\n  关键词「{kw}」 status={st} count={d.get('count')} 返回={len(pois)}")
        for i, p in enumerate(pois[:8], 1):
            print(f"     {i}. {p.get('name')}  距离={p.get('distance')}  地址={p.get('address') or '-'}")
