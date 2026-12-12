import json
import urllib.parse
import urllib.request

TK = "<TIANDITU_TK>"


def search(kw, bound, level=12, count=3):
    post = json.dumps({"keyWord": kw, "level": level, "mapBound": bound,
                       "queryType": 1, "start": 0, "count": count},
                      ensure_ascii=False)
    u = "https://api.tianditu.gov.cn/v2/search?postStr=%s&type=query&tk=%s" % (
        urllib.parse.quote(post), TK)
    try:
        with urllib.request.urlopen(u, timeout=10) as r:
            return r.read().decode("utf-8", "replace")
    except Exception as e:  # noqa: BLE001
        return "ERR: %s" % e


print("=== 1. 全局 bound（-180,-90,180,90）+ 上海站点 ===")
print(search("阳光海岸 奉贤", "-180,-90,180,90")[:400])

print()
print("=== 2. 全局 bound + 不存在关键词 ===")
print(search("zzzz不存在的地方qqq", "-180,-90,180,90")[:400])

print()
print("=== 3. 奉贤区附近 bound ===")
print(search("阳光海岸", "121.30,30.70,121.70,31.00")[:400])

print()
print("=== 4. 空关键词 ===")
print(search("", "-180,-90,180,90")[:300])
