import base64, hmac, hashlib, json, time, urllib.request, urllib.error, subprocess

SECRET = b'<ADMIN_JWT_SECRET>'
BASE = 'http://127.0.0.1:8000'


def b64(x):
    return base64.urlsafe_b64encode(x).rstrip(b'=')


def token():
    h = b64(json.dumps({'alg': 'HS256', 'typ': 'JWT'}, separators=(',', ':')).encode())
    n = int(time.time())
    p = b64(json.dumps({'identity': 1, 'nice': 'admin', 'roleid': 1, 'rolekey': 'admin',
                       'datascope': '1', 'exp': n + 1800, 'orig_iat': n,
                       'iss': 'go-admin'}, separators=(',', ':')).encode())
    return (h + b'.' + p + b'.' + b64(hmac.new(SECRET, h + b'.' + p, hashlib.sha256).digest())).decode()


TOKEN = token()


def call(method, path, body=None):
    data = json.dumps(body).encode() if body is not None else None
    req = urllib.request.Request(BASE + path, data=data, method=method)
    req.add_header('Authorization', 'Bearer ' + TOKEN)
    req.add_header('Content-Type', 'application/json')
    try:
        with urllib.request.urlopen(req, timeout=15) as r:
            return json.loads(r.read().decode())
    except urllib.error.HTTPError as e:
        return {'code': e.code, 'msg': e.read().decode()[:200]}


def sql(q):
    return subprocess.run(['mysql', '-h127.0.0.1', '-P33068', '-ugoadmin', '-p<DB_PASSWORD>',
                           'goadmin', '-N', '-B', '-e', q], capture_output=True, text=True).stdout.strip()


def show(tag, res):
    print('%-26s code=%s msg=%s' % (tag, res.get('code'), res.get('msg')))


print('--- 0. 基线 ---')
base_max = sql("SELECT COALESCE(MAX(staff_no),'-') FROM sys_user")
print('MAX staff_no =', base_max, '| ledger =', sql('SELECT COUNT(*) FROM biz_staff_no_ledger'))

print('--- 1. 建探针（自动账号）---')
res = call('POST', '/api/v1/biz-staff', {'password': 'Test@123', 'roleKey': 'recycler',
                                        'stationIds': [9004], 'nickName': '探针C'})
show('create', res)
uid = (res.get('data') or {}).get('userId')
print('  userId=%s staffNo=%s username=%s' % (uid, (res.get('data') or {}).get('staffNo'),
                                              (res.get('data') or {}).get('username')))

print('--- 2. 编辑改登录账号 ---')
res = call('PUT', '/api/v1/biz-staff/%d' % uid, {'username': 'probe_renamed', 'nickName': '探针C',
                                                'roleKey': 'recycler', 'stationIds': [9004],
                                                'sex': '0', 'status': '2'})
show('rename', res)
print('  DB:', sql('SELECT user_id,username,staff_no FROM sys_user WHERE user_id=%d' % uid))

print('--- 3. 提交改过的员工编号应被拒 ---')
res = call('PUT', '/api/v1/biz-staff/%d' % uid, {'staffNo': 'YG900', 'username': 'probe_renamed',
                                                'nickName': '探针C', 'roleKey': 'recycler',
                                                'stationIds': [9004], 'sex': '0', 'status': '2'})
show('staffNo=YG900', res)
print('  DB:', sql('SELECT user_id,username,staff_no FROM sys_user WHERE user_id=%d' % uid))

print('--- 4. 账号填成 YG 格式应被拒 ---')
res = call('PUT', '/api/v1/biz-staff/%d' % uid, {'username': 'YG901', 'nickName': '探针C',
                                                'roleKey': 'recycler', 'stationIds': [9004],
                                                'sex': '0', 'status': '2'})
show('username=YG901', res)

print('--- 5. 账号重名应被拒（admin 已存在）---')
res = call('PUT', '/api/v1/biz-staff/%d' % uid, {'username': 'admin', 'nickName': '探针C',
                                                'roleKey': 'recycler', 'stationIds': [9004],
                                                'sex': '0', 'status': '2'})
show('username=admin', res)

print('--- 6. 原样回传 staffNo 应放行 ---')
cur_no = sql('SELECT staff_no FROM sys_user WHERE user_id=%d' % uid)
res = call('PUT', '/api/v1/biz-staff/%d' % uid, {'staffNo': cur_no, 'username': 'probe_renamed',
                                                'nickName': '探针C', 'roleKey': 'recycler',
                                                'stationIds': [9004], 'sex': '0', 'status': '2'})
show('staffNo=same(%s)' % cur_no, res)

print('--- 7. 清理 ---')
sql('DELETE FROM sys_user WHERE user_id=%d' % uid)
sql('DELETE FROM biz_staff_station WHERE user_id=%d' % uid)
sql('DELETE FROM biz_staff_no_ledger WHERE user_id=%d' % uid)
sql("DELETE FROM biz_staff_no_ledger WHERE user_id NOT IN (SELECT user_id FROM sys_user)")
print('  probe 残留:', sql("SELECT COUNT(*) FROM sys_user WHERE username LIKE 'probe%'"))
print('  MAX staff_no =', sql("SELECT COALESCE(MAX(staff_no),'-') FROM sys_user"),
      '| ledger =', sql('SELECT COUNT(*) FROM biz_staff_no_ledger'))
