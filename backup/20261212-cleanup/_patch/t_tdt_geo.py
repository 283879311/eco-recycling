import json
import urllib.parse
import urllib.request

TK = "<TIANDITU_TK>"


def get(url):
    try:
        with urllib.request.urlopen(url, timeout=10) as r:
            return r.read().decode("utf-8", "replace")
    except Exception as e:  # noqa: BLE001
        return "ERR: %s" % e


print("=== A. geocoder 正向（ds=keyWord）===")
ds = json.dumps({"keyWord": "阳光海岸"}, ensure_ascii=False)
u = "https://api.tianditu.gov.cn/geocoder?ds=%s&tk=%s" % (
    urllib.parse.quote(ds), TK)
print(get(u)[:600])

print()
print("=== B. v2/search 地名搜索（服务端 tk）===")
post = json.dumps({
    "keyWord": "奉贤区海湾旅游区",
    "level": 12,
    "mapBound": "121.2,30.6,122.0,31.1",
    "queryType": 1,
    "start": 0,
    "count": 3,
    "queryTerm": "名称",
}, ensure_ascii=False)
u = "https://api.tianditu.gov.cn/v2/search?postStr=%s&type=query&tk=%s" % (
    urllib.parse.quote(post), TK)
print(get(u)[:900])

print()
print("=== C. v2/search 按 POI 名称 ===")
post2 = json.dumps({
    "keyWord": "阳光海岸 上海",
    "level": 12,
    "mapBound": "121.2,30.6,122.0,31.1",
    "queryType": 1,
    "start": 0,
    "count": 3,
}, ensure_ascii=False)
u = "https://api.tianditu.gov.cn/v2/search?postStr=%s&type=query&tk=%s" % (
    urllib.parse.quote(post2), TK)
print(get(u)[:900])
