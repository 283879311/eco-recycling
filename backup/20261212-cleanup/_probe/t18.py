import json, re, subprocess, urllib.request, urllib.error

BASE = "http://127.0.0.1:8000"
TOK = open("/tmp/token.txt").read().strip()
txt = open("/home/hp/go-admin/backend/config/settings.yml", encoding="utf-8").read()
m = re.search(r"([A-Za-z0-9_]+):([^@\s]+)@tcp\(([^)]+)\)/([^?\s]+)", txt)
user, pwd, hp, db = m.groups()
host, port = hp.split(":")


def sql(q):
    p = subprocess.run(["mysql", "-h", host, "-P", port, "-u", user, "-p" + pwd, db, "-N", "-B", "-e", q],
                       capture_output=True, text=True)
    return p.stdout.strip() if p.returncode == 0 else "SQLERR:" + p.stderr.strip()[-120:]


def api(method, path, payload=None):
    data = json.dumps(payload).encode() if payload is not None else None
    req = urllib.request.Request(BASE + path, data=data, method=method,
                                 headers={"Content-Type": "application/json", "Authorization": "Bearer " + TOK})
    try:
        with urllib.request.urlopen(req, timeout=20) as r:
            return r.status, json.loads(r.read().decode())
    except urllib.error.HTTPError as e:
        return e.code, json.loads(e.read().decode())


# 先归还空串占用的唯一索引（仅清理本轮自建测试行）
print("cleanup_before:", sql("UPDATE sys_user SET staff_no=NULL WHERE staff_no='' AND deleted_at<>0"))

st, b = api("POST", "/api/v1/sys-user", {
    "username": "red_ghost_c", "password": "RedTest@2026", "nickName": "红轮悬挂角色",
    "phone": "13800000919", "email": "red_ghost_c@test.local", "roleId": 99999,
    "userType": 1, "deptId": 1, "status": "2", "sex": "1", "avatar": "", "postId": 0,
    "remark": "P1-01 red round T1-18"})
uid = sql("SELECT user_id FROM sys_user WHERE username='red_ghost_c' AND deleted_at=0")
row = sql("SELECT u.user_id,u.user_type,u.role_id,IFNULL(r.role_key,'<no-such-role>') "
          "FROM sys_user u LEFT JOIN sys_role r ON r.role_id=u.role_id "
          "WHERE u.username='red_ghost_c' AND u.deleted_at=0")
print(json.dumps({"tag": "T1-18", "http": st, "code": b.get("code"), "msg": b.get("msg") or b.get("message"),
                  "user_row": row, "verdict": "以不存在的角色建号成功" if row else "未创建"}, ensure_ascii=False))

if uid.isdigit():
    d1 = api("DELETE", "/api/v1/sys-user", {"ids": [int(uid)]})
    print("del:", d1[0], d1[1].get("code"))
print("cleanup_after:", sql("UPDATE sys_user SET staff_no=NULL WHERE staff_no=''"))
print("final_users:", sql("SELECT user_id,username,user_type,role_id,IFNULL(staff_no,'<NULL>'),deleted_at "
                           "FROM sys_user WHERE deleted_at=0 ORDER BY user_id"))
print("empty_staff_no_now:", sql("SELECT COUNT(*) FROM sys_user WHERE staff_no=''"))
