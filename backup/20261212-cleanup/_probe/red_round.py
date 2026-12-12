import json, re, subprocess, urllib.request, urllib.error

BASE = "http://127.0.0.1:8000"
TOK = open("/tmp/token.txt").read().strip()
LOG = []


def dsn():
    txt = open("/home/hp/go-admin/backend/config/settings.yml", encoding="utf-8").read()
    m = re.search(r"([A-Za-z0-9_]+):([^@\s]+)@tcp\(([^)]+)\)/([^?\s]+)", txt)
    if not m:
        raise SystemExit("dsn parse failed")
    user, pwd, hp, db = m.groups()
    host, port = hp.split(":")
    return dict(host=host, port=port, user=user, pwd=pwd, db=db)


D = dsn()


def sql(q):
    p = subprocess.run(
        ["mysql", "-h", D["host"], "-P", D["port"], "-u", D["user"], "-p" + D["pwd"],
         D["db"], "-N", "-B", "-e", q],
        capture_output=True, text=True)
    if p.returncode != 0:
        return "SQLERR:" + p.stderr.strip().splitlines()[-1][:120]
    return p.stdout.strip()


def api(method, path, payload=None):
    data = json.dumps(payload).encode() if payload is not None else None
    req = urllib.request.Request(
        BASE + path, data=data, method=method,
        headers={"Content-Type": "application/json", "Authorization": "Bearer " + TOK})
    try:
        with urllib.request.urlopen(req, timeout=20) as r:
            return r.status, json.loads(r.read().decode())
    except urllib.error.HTTPError as e:
        try:
            return e.code, json.loads(e.read().decode())
        except Exception:
            return e.code, {"raw": "unparsable"}


def rec(tag, **kw):
    kw["tag"] = tag
    LOG.append(kw)
    print("[" + tag + "] " + json.dumps(kw, ensure_ascii=False))


def body_code(b):
    return b.get("code"), b.get("msg") or b.get("message")


def user_payload(username, role_id, user_type, phone):
    return {
        "username": username, "password": "RedTest@2026", "nickName": "红轮测试账号",
        "phone": phone, "email": username + "@test.local", "roleId": role_id,
        "userType": user_type, "deptId": 1, "status": "2", "sex": "1",
        "avatar": "", "postId": 0, "remark": "P1-01 red round",
    }


def uid_of(username):
    v = sql("SELECT user_id FROM sys_user WHERE username='%s' AND deleted_at=0" % username)
    return int(v) if v.isdigit() else None


role2 = sql("SELECT role_name,role_sort,status FROM sys_role WHERE role_id=2").split("\t")
R2_NAME, R2_SORT = role2[0], role2[1]

uid_a = uid_b = rid = None
try:
    # ---------- T1-16 ----------
    st, b = api("POST", "/api/v1/sys-user", user_payload("red_ghost_a", 2, 1, "13800000916"))
    uid_a = uid_of("red_ghost_a")
    row = sql("SELECT user_id,user_type,role_id FROM sys_user WHERE user_id=%s" % (uid_a or 0))
    r2 = sql("SELECT is_staff FROM sys_role WHERE role_id=2")
    rec("T1-16", http=st, code=body_code(b)[0], msg=body_code(b)[1], user_row=row, recycler_is_staff=r2,
        verdict="幽灵账号已创建" if row else "未创建")

    # ---------- T1-17 ----------
    pl = user_payload("red_ghost_a", 3, None, "13800000916")
    pl.pop("userType")
    pl["userId"] = uid_a
    st, b = api("PUT", "/api/v1/sys-user", pl)
    row = sql("SELECT user_id,user_type,role_id FROM sys_user WHERE user_id=%s" % uid_a)
    rec("T1-17", http=st, code=body_code(b)[0], msg=body_code(b)[1], user_row=row,
        verdict="系统用户角色被改成 is_staff=1 的站长角色" if row.endswith("\t3") else "未变更")

    # ---------- T1-22 ----------
    st1, b1 = api("POST", "/api/v1/role", {
        "roleName": "红轮测试角色", "roleKey": "red_ops_x", "roleSort": 99,
        "isStaff": 0, "needStation": 0, "dataScope": "1", "status": "2",
        "admin": False, "menuIds": [], "remark": "P1-01 red round"})
    v = sql("SELECT role_id FROM sys_role WHERE role_key='red_ops_x' AND deleted_at=0")
    rid = int(v) if v.isdigit() else None
    if rid is None:
        raise SystemExit("T1-22 前置失败：角色未创建，链式步骤无法继续")
    st2, b2 = api("PUT", "/api/v1/sys-user", dict(
        {k: v2 for k, v2 in user_payload("red_ghost_a", rid, None, "13800000916").items()
         if k != "userType"}, userId=uid_a))
    st3, b3 = api("PUT", "/api/v1/role/%d" % rid, {
        "roleName": "红轮测试角色", "roleKey": "red_ops_x", "roleSort": 99,
        "isStaff": 1, "needStation": 0, "status": "2", "menuIds": [], "admin": False})
    cross = sql("SELECT u.user_id,u.user_type,u.role_id,r.is_staff FROM sys_user u "
                "JOIN sys_role r ON r.role_id=u.role_id WHERE u.user_id=%s" % uid_a)
    rec("T1-22", create_role=[st1, body_code(b1)[0]], bind=[st2, body_code(b2)[0]],
        set_is_staff=[st3, body_code(b3)[0]], cross_row=cross,
        verdict="幽灵角色链成立" if cross.endswith("\t1") else "未成立")

    # ---------- T1-18 ----------
    st, b = api("POST", "/api/v1/sys-user", user_payload("red_ghost_b", 99999, 1, "13800000918"))
    uid_b = uid_of("red_ghost_b")
    row = sql("SELECT u.user_id,u.role_id,IFNULL(r.role_key,'<no-such-role>') FROM sys_user u "
              "LEFT JOIN sys_role r ON r.role_id=u.role_id WHERE u.user_id=%s" % (uid_b or 0))
    rec("T1-18", http=st, code=body_code(b)[0], msg=body_code(b)[1], user_row=row,
        verdict="悬挂角色账号已创建" if row else "未创建")

    # ---------- T1-21 ----------
    st, b = api("PUT", "/api/v1/role/2", {
        "roleName": R2_NAME, "roleKey": "recycler", "roleSort": int(R2_SORT),
        "isStaff": 0, "needStation": 0, "status": "2", "menuIds": [], "admin": False})
    r2 = sql("SELECT role_id,role_key,is_staff,need_station,status FROM sys_role WHERE role_id=2")
    emp = sql("SELECT user_id,user_type,role_id FROM sys_user WHERE deleted_at=0 AND user_type=2")
    rec("T1-21", http=st, code=body_code(b)[0], msg=body_code(b)[1], recycler_row=r2, employees=emp,
        verdict="员工角色被改成非员工角色" if r2.split("\t")[2] == "0" else "未变更")
finally:
    # ---------- 恢复 ----------
    st_r, b_r = api("PUT", "/api/v1/role/2", {
        "roleName": R2_NAME, "roleKey": "recycler", "roleSort": int(R2_SORT),
        "isStaff": 1, "needStation": 1, "status": "2", "menuIds": [], "admin": False})
    ids = [x for x in (uid_a, uid_b) if x]
    del_user = api("DELETE", "/api/v1/sys-user", {"ids": ids}) if ids else (0, {})
    del_role = api("DELETE", "/api/v1/role", {"ids": [rid]}) if rid else (0, {})
    rec("RESTORE", role2_restore=[st_r, body_code(b_r)[0]], del_users=[del_user[0], body_code(del_user[1])[0]],
        del_role=[del_role[0], body_code(del_role[1])[0]],
        final_users=sql("SELECT user_id,username,user_type,role_id,deleted_at FROM sys_user WHERE deleted_at=0 ORDER BY user_id"),
        final_roles=sql("SELECT role_id,role_key,is_staff,need_station,status,deleted_at FROM sys_role WHERE deleted_at=0 ORDER BY role_id"))
    open("/home/hp/p1-01-red/red-round.json", "w").write(
        json.dumps(LOG, ensure_ascii=False, indent=2))
    print("saved /home/hp/p1-01-red/red-round.json")

open("/home/hp/p1-01-red/red-round.json", "w").write(json.dumps(LOG, ensure_ascii=False, indent=2))
print("saved /home/hp/p1-01-red/red-round.json")
