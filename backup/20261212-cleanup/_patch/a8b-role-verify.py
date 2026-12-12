#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""验证 C4：PUT /api/v1/role/:id 不能绕过「有人在用禁止停用」。

做三件事：
  1) 负向：把某个有员工在用的角色 status 改成 1 → 必须 code=400 且说明人数，
     并且库里的 status / 菜单关联 / casbin 策略一个字节都不能变。
  2) 正向：同角色原样回传（status=2、menuIds 用库里现值）→ 必须 code=200，
           且 casbin 策略集合前后完全相同（证明改口没伤到权限重建）。
  3) 若正向把策略改坏了，用跑前 dump 自动还原。
"""
import base64
import hashlib
import hmac
import json
import subprocess
import sys
import time
import urllib.request

SECRET = b"<ADMIN_JWT_SECRET>"
BASE = "http://127.0.0.1:8000"
T = chr(9)
MYSQL = ["mysql", "-h127.0.0.1", "-P33068", "-ugoadmin", "-p<DB_PASSWORD>", "goadmin"]


def b64(b):
    return base64.urlsafe_b64encode(b).rstrip(b"=").decode()


def token():
    h = b64(json.dumps({"alg": "HS256", "typ": "JWT"}, separators=(",", ":")).encode())
    now = int(time.time())
    p = b64(json.dumps({
        "identity": 1, "roleid": 1, "rolekey": "admin", "nice": "admin",
        "datascope": "1", "rolename": "系统管理员", "deptid": 1,
        "exp": now + 7200, "orig_iat": now,
    }, separators=(",", ":"), ensure_ascii=False).encode())
    sig = b64(hmac.new(SECRET, (h + "." + p).encode(), hashlib.sha256).digest())
    return h + "." + p + "." + sig


TOKEN = token()


def sql(q, cols=True):
    r = subprocess.run(MYSQL + ["-N", "-B", "-e", q], capture_output=True, text=True)
    if r.returncode != 0:
        print("SQL ERR:", r.stderr[:300])
        raise SystemExit(1)
    rows = []
    for ln in r.stdout.rstrip("\n").split("\n"):
        if ln.strip():
            rows.append(ln.split(T))
    return rows


def call(method, path, payload=None):
    data = None
    headers = {"Authorization": "Bearer " + TOKEN}
    if payload is not None:
        data = json.dumps(payload, ensure_ascii=False).encode()
        headers["Content-Type"] = "application/json"
    req = urllib.request.Request(BASE + path, data=data, headers=headers, method=method)
    try:
        with urllib.request.urlopen(req, timeout=15) as r:
            raw = r.read().decode()
            return r.status, (json.loads(raw) if raw.strip() else {})
    except urllib.error.HTTPError as e:
        raw = e.read().decode()
        return e.code, (json.loads(raw) if raw.strip() else {})


def casbin_set(role_key):
    rows = sql("SELECT v0,v1,v2 FROM casbin_rule WHERE v0='%s'" % role_key)
    return set(tuple(x) for x in rows)


def menu_set(role_id):
    return set(x[0] for x in sql("SELECT menu_id FROM sys_role_menu WHERE role_id=%d" % role_id))


# ---------- 选目标角色 ----------
if len(sys.argv) > 1:
    where = "r.deleted_at=0 AND r.role_id=%d" % int(sys.argv[1])
else:
    where = ("r.deleted_at=0 AND r.role_key<>'admin' AND r.status='2' "
             "ORDER BY 12 DESC LIMIT 1")
rows = sql(
    "SELECT r.role_id, r.role_key, r.role_name, r.status, r.is_staff, r.need_station, "
    "r.role_sort, IFNULL(r.flag,''), IFNULL(r.remark,''), r.admin, r.data_scope, "
    "(SELECT COUNT(*) FROM sys_user u WHERE u.role_id=r.role_id AND u.deleted_at=0) "
    "FROM sys_role r WHERE " + where)
if not rows:
    print("没有可用的目标角色（都被停用或没员工）")
    raise SystemExit(1)

(role_id, role_key, role_name, status, is_staff, need_station,
 role_sort, flag, remark, admin, data_scope, used) = rows[0]
role_id = int(role_id)
used = int(used)
print("目标角色: id=%d key=%s name=%s status=%s 员工数=%d is_staff=%s need_station=%s"
      % (role_id, role_key, role_name, status, used, is_staff, need_station))
if used <= 0:
    print("该角色没有员工，无法验证停用拦截")
    raise SystemExit(1)

payload_base = {
    "roleId": role_id,
    "roleName": role_name,
    "roleKey": role_key,
    "isStaff": int(is_staff),
    "needStation": int(need_station),
    "roleSort": int(role_sort),
    "flag": flag,
    "remark": remark,
    "admin": bool(int(admin)),
    "dataScope": data_scope,
}

before_menu = menu_set(role_id)
before_casbin = casbin_set(role_key)
print("跑前: 菜单关联 %d 条 / casbin 策略 %d 条" % (len(before_menu), len(before_casbin)))

# ---------- 用例 1：停用被拒 ----------
p1 = dict(payload_base, status="1")
st, body = call("PUT", "/api/v1/role/%d" % role_id, p1)
msg = body.get("msg") or body.get("message") or ""
ok1 = (body.get("code") == 400) and ("员工" in msg)
print("\n[1] 停用有员工的角色  HTTP=%s code=%s msg=%s  -> %s"
      % (st, body.get("code"), msg, "OK" if ok1 else "FAIL"))

after_status = sql("SELECT status FROM sys_role WHERE role_id=%d" % role_id)[0][0]
after_menu = menu_set(role_id)
after_casbin = casbin_set(role_key)
ok1b = (after_status == "2") and (after_menu == before_menu) and (after_casbin == before_casbin)
print("    库状态: status=%s 菜单 %d / casbin %d  -> %s"
      % (after_status, len(after_menu), len(after_casbin), "OK(未改动)" if ok1b else "FAIL(被改了)"))

# ---------- 用例 2：原样回传（正常运行路径） ----------
p2 = dict(payload_base, status="2", menuIds=sorted(int(x) for x in before_menu))
st2, body2 = call("PUT", "/api/v1/role/%d" % role_id, p2)
msg2 = body2.get("msg") or body2.get("message") or ""
ok2 = body2.get("code") == 200
print("\n[2] 原样回传（status=2） HTTP=%s code=%s msg=%s  -> %s"
      % (st2, body2.get("code"), msg2, "OK" if ok2 else "FAIL"))

after2_casbin = casbin_set(role_key)
after2_menu = menu_set(role_id)
ok2b = (after2_casbin == before_casbin) and (after2_menu == before_menu)
print("    权限重建: 菜单 %d / casbin %d  -> %s"
      % (len(after2_menu), len(after2_casbin), "OK(前后一致)" if ok2b else "FAIL(有差异)"))
if not ok2b:
    lost = sorted(before_casbin - after2_casbin)
    add = sorted(after2_casbin - before_casbin)
    print("    少了 %d 条策略，多了 %d 条" % (len(lost), len(add)))
    for x in lost[:6]:
        print("       - ", x)
    for x in add[:6]:
        print("       + ", x)

# ---------- 兜底还原 ----------
if not ok2b or not ok1b:
    print("\n!! 状态或权限有变化，用跑前快照还原")
    subprocess.run(MYSQL + ["-e",
                            "UPDATE sys_role SET status='%s' WHERE role_id=%d" % (status, role_id)],
                   check=False)
    subprocess.run(MYSQL + ["-e", "DELETE FROM casbin_rule WHERE v0='%s'" % role_key], check=False)
    if before_casbin:
        vals = ",".join("('p','%s','%s','%s','','','')" % (a, b, c) for a, b, c in before_casbin)
        subprocess.run(MYSQL + ["-e",
                                "INSERT INTO casbin_rule (ptype,v0,v1,v2,v3,v4,v5) VALUES " + vals],
                       check=False)
    subprocess.run(MYSQL + ["-e", "DELETE FROM sys_role_menu WHERE role_id=%d" % role_id], check=False)
    if before_menu:
        vals = ",".join("(%d,%s)" % (role_id, m) for m in sorted(before_menu))
        subprocess.run(MYSQL + ["-e",
                                "INSERT INTO sys_role_menu (role_id,menu_id) VALUES " + vals], check=False)
    print("还原后 status=%s casbin=%d 菜单=%d"
          % (sql("SELECT status FROM sys_role WHERE role_id=%d" % role_id)[0][0],
             len(casbin_set(role_key)), len(menu_set(role_id))))

print("\n---")
allok = ok1 and ok1b and ok2 and ok2b
print("PASS  停用被拦截且返回 400；正常更新 200 且权限未变" if allok else "FAIL")
raise SystemExit(0 if allok else 1)
