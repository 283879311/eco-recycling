import json
import math
import urllib.parse
import urllib.request

TK = "<TIANDITU_TK>"


def get(url):
    try:
        with urllib.request.urlopen(url, timeout=10) as r:
            return r.read().decode("utf-8", "replace")
    except Exception as e:  # noqa: BLE001
        return "ERR: %s" % e


# 已知：v2/search 返回「阳光海岸 上海市奉贤区海湾路369弄」= 121.5112,30.82281
LNG, LAT = 121.5112, 30.82281

print("=== 1. 拿该坐标直接逆编码（不做任何转换）===")
post = json.dumps({"lon": LNG, "lat": LAT, "ver": 1})
u = "https://api.tianditu.gov.cn/geocoder?postStr=%s&type=geocode&tk=%s" % (
    urllib.parse.quote(post), TK)
r = get(u)
print(r[:500])

print()
print("=== 2. 不传 mapBound 的 v2/search ===")
post2 = json.dumps({
    "keyWord": "阳光海岸 奉贤区",
    "level": 12,
    "queryType": 1,
    "start": 0,
    "count": 3,
}, ensure_ascii=False)
u = "https://api.tianditu.gov.cn/v2/search?postStr=%s&type=query&tk=%s" % (
    urllib.parse.quote(post2), TK)
print(get(u)[:700])

print()
print("=== 3. 搜不到的关键词 ===")
post3 = json.dumps({"keyWord": "zzzz不存在的地方qqq", "level": 12,
                    "queryType": 1, "start": 0, "count": 3}, ensure_ascii=False)
u = "https://api.tianditu.gov.cn/v2/search?postStr=%s&type=query&tk=%s" % (
    urllib.parse.quote(post3), TK)
print(get(u)[:400])
