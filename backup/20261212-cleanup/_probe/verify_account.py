import base64, hmac, hashlib, json, time, urllib.request, urllib.error, subprocess

SECRET = b'<ADMIN_JWT_SECRET>'
BASE = 'http://127.0.0.1:8000'


def b64(x):
    return base64.urlsafe_b64encode(x).rstrip(b'=')


def admin_token():
    h = b64(json.dumps({'alg': 'HS256', 'typ': 'JWT'}, separators=(',', ':')).encode())
    n = int(time.time())
    p = b64(json.dumps({'identity': 1, 'nice': 'admin', 'roleid': 1, 'rolekey': 'admin',
                        'datascope': '1', 'exp': n + 1800, 'orig_iat': n,
                        'iss': 'go-admin'}, separators=(',', ':')).encode())
    s = b64(hmac.new(SECRET, h + b'.' + p, hashlib.sha256).digest())
    return (h + b'.' + p + b'.' + s).decode()


TOKEN = admin_token()


def call(method, path, body=None):
    data = json.dumps(body).encode() if body is not None else None
    req = urllib.request.Request(BASE + path, data=data, method=method)
    req.add_header('Authorization', 'Bearer ' + TOKEN)
    req.add_header('Content-Type', 'application/json')
    try:
        with urllib.request.urlopen(req, timeout=15) as r:
            return json.loads(r.read().decode())
    except urllib.error.HTTPError as e:
        return {'code': e.code, 'message': e.read().decode()[:300]}


def sql(q):
    out = subprocess.run(
        ['mysql', '-h127.0.0.1', '-P33068', '-ugoadmin', '-p<DB_PASSWORD>',
         'goadmin', '-N', '-B', '-e', q],
        capture_output=True, text=True)
    return out.stdout.strip()


print('--- 1. 自定义账号新增 ---')
res = call('POST', '/api/v1/biz-staff', {
    'username': 'probe_custom_a', 'password': 'Test@123', 'roleKey': 'recycler',
    'stationIds': [9004], 'nickName': '探针A', 'sex': '0', 'status': '2',
})
print('resp:', json.dumps(res, ensure_ascii=False)[:200])
d = (res.get('data') or {})
uidA = d.get('userId')
print('userId=%s staffNo=%s username=%s' % (uidA, d.get('staffNo'), d.get('username')))
if uidA:
    print('DB:', sql('SELECT user_id,username,staff_no FROM sys_user WHERE user_id=%d' % uidA))

print('--- 2. 编号填 YG 格式应被拒 ---')
res = call('POST', '/api/v1/biz-staff', {
    'username': 'YG777', 'password': 'Test@123', 'roleKey': 'recycler',
    'stationIds': [9004],
})
print('resp:', json.dumps(res, ensure_ascii=False)[:200])

print('--- 3. 改自定义账号者的编号：账号不应被覆盖 ---')
if uidA:
    new_no = sql("SELECT CONCAT('YG', LPAD(MAX(CAST(SUBSTRING(staff_no,3) AS UNSIGNED))+1,3,'0')) FROM sys_user WHERE staff_no LIKE 'YG%'")
    res = call('PUT', '/api/v1/biz-staff/%d' % uidA, {
        'staffNo': new_no, 'username': 'probe_custom_a', 'nickName': '探针A',
        'roleKey': 'recycler', 'stationIds': [9004], 'sex': '0', 'status': '2',
    })
    print('resp:', json.dumps(res, ensure_ascii=False)[:200], 'target=', new_no)
    print('DB:', sql('SELECT user_id,username,staff_no FROM sys_user WHERE user_id=%d' % uidA))

print('--- 4. 留空账号：用编号当账号，改编号后账号应跟随 ---')
res = call('POST', '/api/v1/biz-staff', {
    'password': 'Test@123', 'roleKey': 'recycler', 'stationIds': [9004], 'nickName': '探针B',
})
d = (res.get('data') or {})
uidB = d.get('userId')
print('resp:', json.dumps(res, ensure_ascii=False)[:200])
print('DB:', sql('SELECT user_id,username,staff_no FROM sys_user WHERE user_id=%d' % (uidB or 0)))
if uidB:
    new_no = sql("SELECT CONCAT('YG', LPAD(MAX(CAST(SUBSTRING(staff_no,3) AS UNSIGNED))+1,3,'0')) FROM sys_user WHERE staff_no LIKE 'YG%'")
    res = call('PUT', '/api/v1/biz-staff/%d' % uidB, {
        'staffNo': new_no, 'nickName': '探针B', 'roleKey': 'recycler',
        'stationIds': [9004], 'sex': '0', 'status': '2',
    })
    print('resp:', json.dumps(res, ensure_ascii=False)[:200], 'target=', new_no)
    print('DB:', sql('SELECT user_id,username,staff_no FROM sys_user WHERE user_id=%d' % uidB))

print('--- 5. 清理探针数据 ---')
for uid in [x for x in (uidA, uidB) if x]:
    print(sql('DELETE FROM sys_user WHERE user_id=%d' % uid))
    sql('DELETE FROM biz_staff_station WHERE user_id=%d' % uid)
    sql('DELETE FROM biz_staff_no_ledger WHERE user_id=%d' % uid)
sql("DELETE FROM biz_staff_no_ledger WHERE staff_no LIKE 'YG%' AND user_id NOT IN (SELECT user_id FROM sys_user)")
print('剩余 probe:', sql("SELECT COUNT(*) FROM sys_user WHERE username LIKE 'probe%'"))
print('MAX staff_no:', sql("SELECT COALESCE(MAX(staff_no),'none') FROM sys_user"))
print('ledger 行数:', sql('SELECT COUNT(*) FROM biz_staff_no_ledger'))
