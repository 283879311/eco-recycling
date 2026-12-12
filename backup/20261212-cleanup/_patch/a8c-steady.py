#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""验证 A 的效果：保存角色后 DELETE /api/v1/biz-order 能自动重建，
且被丢掉的策略都有别的 pattern 兜住（keyMatch2 语义，与 Enforce 的 matcher 一致）。
"""
import base64
import hashlib
import hmac
import json
import re
import subprocess
import sys
import time
import urllib.request

SECRET = b"<ADMIN_JWT_SECRET>"
BASE = "http://127.0.0.1:8000"
T = chr(9)
MYSQL = ["mysql", "-h127.0.0.1", "-P33068", "-ugoadmin", "-p<DB_PASSWORD>", "goadmin"]
TARGET_PATH = "/api/v1/biz-order"
TARGET_METHOD = "DELETE"


def b64(b):
    return base64.urlsafe_b64encode(b).rstrip(b"=").decode()


def token():
    h = b64(json.dumps({"alg": "HS256", "typ": "JWT"}, separators=(",", ":")).encode())
    now = int(time.time())
    p = b64(json.dumps({
        "identity": 1, "roleid": 1, "rolekey": "admin", "nice": "admin",
        "datascope": "1", "rolename": "系统管理员", "deptid": 1,
        "exp": now + 3600, "orig_iat": now,
    }, separators=(",", ":"), ensure_ascii=False).encode())
    sig = b64(hmac.new(SECRET, (h + "." + p).encode(), hashlib.sha256).digest())
    return h + "." + p + "." + sig


TOKEN = token()


def sql(q):
    r = subprocess.run(MYSQL + ["-N", "-B", "-e", q], capture_output=True, text=True)
    if r.returncode != 0:
        print("SQL ERR:", r.stderr[:300])
        sys.exit(1)
    return [ln.split(T) for ln in r.stdout.rstrip("\n").split("\n") if ln.strip()]


def casbin_set(role_key):
    return set(tuple(x) for x in sql("SELECT v1,v2 FROM casbin_rule WHERE v0='%s'" % role_key))


def keymatch2(key1, key2):
    """casbin util.KeyMatch2：先 /* → /.*，再把 :param 换成 [^/]+"""
    k2 = key2.replace("/*", "/.*")
    k2 = re.sub(r":[^/]+", "[^/]+", k2)
    try:
        return re.fullmatch(k2, key1) is not None
    except re.error:
        return False


def keymatch(key1, key2):
    return re.fullmatch(key2.replace("*", ".*"), key1) is not None


def covered(path, method, policies):
    """这条策略是否被剩下的某条 policy 用 pattern 兜住（等价 Enforce 仍放行）"""
    for p_path, p_method in policies:
        if p_method not in (method, "*"):
            continue
        if keymatch2(path, p_path) or keymatch(path, p_path):
            return p_path + " " + p_method
    return None


def call(path, tok):
    req = urllib.request.Request(BASE + path, headers={"Authorization": "Bearer " + tok})
    try:
        with urllib.request.urlopen(req, timeout=10) as r:
            body = json.loads(r.read().decode())
        return body.get("code")
    except urllib.error.HTTPError as e:
        return "HTTP" + str(e.code)


rows = sql("SELECT r.role_id, r.role_key, r.role_name, r.status, r.is_staff, r.need_station, "
           "r.role_sort, IFNULL(r.flag,''), IFNULL(r.remark,''), r.admin, r.data_scope "
           "FROM sys_role r WHERE r.deleted_at=0 AND r.role_id=4")
if not rows:
    print("找不到角色 4")
    sys.exit(1)
rid, rkey, rname, status, is_staff, need_station, rsort, flag, remark, admin, dscope = rows[0]
rid = int(rid)
menus = sorted(int(x[0]) for x in sql("SELECT menu_id FROM sys_role_menu WHERE role_id=%d" % rid))
print("角色 %s(id=%d) 菜单 %d 个" % (rkey, rid, len(menus)))

before = casbin_set(rkey)
print("保存前策略 %d 条，DELETE /biz-order：%s"
      % (len(before), "在" if (TARGET_PATH, TARGET_METHOD) in before else "不在"))

payload = {
    "roleId": rid, "roleName": rname, "roleKey": rkey, "status": status,
    "isStaff": int(is_staff), "needStation": int(need_station), "roleSort": int(rsort),
    "flag": flag, "remark": remark, "admin": bool(int(admin)), "dataScope": dscope,
    "menuIds": menus,
}
data = json.dumps(payload, ensure_ascii=False).encode()
req = urllib.request.Request(BASE + "/api/v1/role/%d" % rid, data=data, method="PUT",
                             headers={"Authorization": "Bearer " + TOKEN,
                                      "Content-Type": "application/json"})
with urllib.request.urlopen(req, timeout=15) as r:
    resp = json.loads(r.read().decode())
print("保存结果: code=%s msg=%s" % (resp.get("code"), resp.get("msg")))

after = casbin_set(rkey)
dropped = sorted(before - after)
added = sorted(after - before)
kept_target = (TARGET_PATH, TARGET_METHOD) in after
print("保存后策略 %d 条，DELETE /biz-order：%s" % (len(after), "在" if kept_target else "不在"))
print("丢失 %d 条 / 新增 %d 条" % (len(dropped), len(added)))
for x in added:
    print("   + %s %s" % (x[1], x[0]))

uncovered = []
for path, method in dropped:
    c = covered(path, method, after)
    if c:
        print("   - %s %s  ← 被 %s 兜住" % (method, path, c))
    else:
        uncovered.append((path, method))
        print("   - %s %s  ← **无兜底**" % (method, path))

# station_admin 端到端复查
who = sql("SELECT u.user_id FROM sys_user u WHERE u.role_id=%d AND u.deleted_at=0 LIMIT 1" % rid)
st_tok = None
if who:
    h = b64(json.dumps({"alg": "HS256", "typ": "JWT"}, separators=(",", ":")).encode())
    now = int(time.time())
    p = b64(json.dumps({"identity": int(who[0][0]), "roleid": rid, "rolekey": rkey,
                        "nice": "verify", "datascope": dscope, "rolename": rname,
                        "deptid": 1, "exp": now + 600, "orig_iat": now},
                       separators=(",", ":"), ensure_ascii=False).encode())
    sig = b64(hmac.new(SECRET, (h + "." + p).encode(), hashlib.sha256).digest())
    st_tok = h + "." + p + "." + sig
    print("\nstation_admin 接口复查：")
    for path in ["/api/v1/biz-order", "/api/v1/biz-stat/summary",
                 "/api/v1/biz-staff/role-options", "/api/v1/biz-community/geo-config"]:
        print("   %s -> code=%s" % (path, call(path, st_tok)))

print("\n---")
ok = kept_target and not uncovered
print("PASS  DELETE 已自动重建；丢失的策略全有 pattern 兜底" if ok else "FAIL")
sys.exit(0 if ok else 1)
