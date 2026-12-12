"""站点管理员角色 · 接口级验证。

覆盖：新增时站点被清空、列表回显 roleKey、改回回收员必须带站点、
改回管理员再清空站点。全部走真实 HTTP，不碰数据库。
"""
import json
import urllib.error
import urllib.request

BASE = "http://127.0.0.1:8000"
TOKEN = open("/tmp/admin_token.txt", encoding="utf-8").read().strip()


def call(method, path, body=None):
    data = json.dumps(body).encode() if body is not None else None
    req = urllib.request.Request(BASE + path, data=data, method=method)
    req.add_header("Authorization", "Bearer " + TOKEN)
    req.add_header("Content-Type", "application/json")
    try:
        with urllib.request.urlopen(req, timeout=10) as r:
            return json.loads(r.read().decode())
    except urllib.error.HTTPError as e:
        return json.loads(e.read().decode() or "{}")


def ok(name, cond, detail=""):
    print(("PASS " if cond else "FAIL ") + name + ("  " + str(detail) if detail else ""))
    return cond


results = []

# 1. 列表里能查到刚建的账号，角色标识正确
r = call("GET", "/api/v1/biz-staff?pageIndex=1&pageSize=10")
rows = (r.get("data") or {}).get("list") or []
target = next((x for x in rows if x.get("staffNo") == "YG006"), None)
results.append(ok("列表包含 YG006", target is not None, len(rows)))
if target:
    results.append(ok("角色标识 station_admin", target.get("roleKey") == "station_admin", target.get("roleKey")))
    results.append(ok("角色名 站点管理员", target.get("roleName") == "站点管理员", target.get("roleName")))
    results.append(ok("站点为空（全站不写归属）", target.get("stationIds") == [], target.get("stationIds")))
    uid = target["userId"]

# 2. 改回回收员但不给站点 —— 必须被拦住
r = call("PUT", "/api/v1/biz-staff/%d" % uid, {"nickName": "权限测试管理员", "roleKey": "recycler", "status": "2", "sex": "0"})
results.append(ok("改回收员缺站点被拒", r.get("code") != 200, r.get("msg")))

# 3. 改回回收员并指定站点 —— 成功
r = call("PUT", "/api/v1/biz-staff/%d" % uid, {"nickName": "权限测试管理员", "roleKey": "recycler", "status": "2", "sex": "0", "stationIds": [9901]})
results.append(ok("改回收员带站点成功", r.get("code") == 200, r.get("msg")))

r = call("GET", "/api/v1/biz-staff/%d" % uid)
d = r.get("data") or {}
results.append(ok("已是回收员", d.get("roleKey") == "recycler", d.get("roleKey")))
results.append(ok("站点已写入", d.get("stationIds") == [9901], d.get("stationIds")))

# 4. 不传 roleKey 时不改角色（老客户端漏字段不该把人降级）
r = call("PUT", "/api/v1/biz-staff/%d" % uid, {"nickName": "权限测试管理员2", "status": "2", "sex": "0", "stationIds": [9901]})
results.append(ok("不传 roleKey 仍为回收员", (r.get("data") or {}).get("roleKey") == "recycler", r.get("msg")))

# 5. 升回站点管理员 —— 站点应被清空
r = call("PUT", "/api/v1/biz-staff/%d" % uid, {"nickName": "权限测试管理员", "roleKey": "station_admin", "status": "2", "sex": "0", "stationIds": [9901, 9004]})
results.append(ok("升回管理员成功", r.get("code") == 200, r.get("msg")))
r = call("GET", "/api/v1/biz-staff/%d" % uid)
d = r.get("data") or {}
results.append(ok("管理员站点清空", d.get("stationIds") == [], d.get("stationIds")))
results.append(ok("角色已改回管理员", d.get("roleKey") == "station_admin", d.get("roleKey")))

print("\n%d/%d 通过" % (sum(results), len(results)))
print("TEST_USER_ID=%d" % uid)
