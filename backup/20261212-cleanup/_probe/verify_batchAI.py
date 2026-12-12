import json
import urllib.error
import urllib.request

BASE = 'http://127.0.0.1:8000'
MYSQL = ['mysql', '--default-character-set=utf8mb4', '-h127.0.0.1', '-P33068',
         '-ugoadmin', '-p<DB_PASSWORD>', 'goadmin', '-N', '-B', '-e']


def read(path):
    import subprocess
    return subprocess.run(MYSQL + [path], capture_output=True, text=True).stdout.strip()


def call(token, method, path, body=None):
    data = json.dumps(body).encode() if body is not None else None
    req = urllib.request.Request(BASE + path, data=data, method=method)
    if token:
        req.add_header('Authorization', 'Bearer ' + token)
    if data:
        req.add_header('Content-Type', 'application/json')
    try:
        with urllib.request.urlopen(req) as r:
            return json.loads(r.read().decode())
    except urllib.error.HTTPError as e:
        return {'http': e.code, 'body': e.read().decode()[:200]}
    except Exception as e:
        return {'err': str(e)}


chief = open('/tmp/wb-batchAI-staff-menu/chief_token.txt').read().strip()
recycler = open('/tmp/wb-batchAI-staff-menu/recycler_token.txt').read().strip()

print('=== 1. 回收站长：员工列表 ===')
r = call(chief, 'GET', '/api/v1/biz-staff?page=1&pageSize=5')
print('code=', r.get('code'), 'total=', (r.get('data') or {}).get('total'))

print('=== 2. 回收站长：员工详情 ===')
uid = read('SELECT user_id FROM sys_user WHERE deleted_at=0 AND user_id<>1 LIMIT 1')
print('测试员工 user_id=', uid)
r = call(chief, 'GET', '/api/v1/biz-staff/' + uid)
print('code=', r.get('code'), 'data=', str(r.get('data'))[:120])

print('=== 3. 回收站长：新增员工 ===')
import time
uname = 'verify_stf_' + str(int(time.time()))[-6:]
r = call(chief, 'POST', '/api/v1/biz-staff', {
    'username': uname, 'nickName': '验证员工', 'password': \"<PASSWORD>\",
    'sex': '0', 'status': '2', 'stationIds': [],
})
print('code=', r.get('code'), r.get('msg') or r.get('message'))

print('=== 4. 回收站长：修改员工 ===')
newid = read("SELECT user_id FROM sys_user WHERE username='%s'" % uname)
if newid:
    r = call(chief, 'PUT', '/api/v1/biz-staff/' + newid, {
        'username': uname, 'nickName': '验证员工改', 'password': '',
        'sex': '0', 'status': '2', 'stationIds': [],
    })
    print('code=', r.get('code'), r.get('msg') or r.get('message'))

print('=== 5. 回收站长：状态切换 ===')
if newid:
    r = call(chief, 'PUT', '/api/v1/biz-staff/' + newid + '/status', {'status': '1'})
    print('code=', r.get('code'), r.get('msg') or r.get('message'))

print('=== 6. 回收站长：删除员工 ===')
if newid:
    r = call(chief, 'DELETE', '/api/v1/biz-staff/' + newid)
    print('code=', r.get('code'), r.get('msg') or r.get('message'))
    print('残留 user_id=', read("SELECT COUNT(*) FROM sys_user WHERE username='%s'" % uname))

print('=== 7. 回收站长：删除回收单（应 403，不含删除权）===')
r = call(chief, 'DELETE', '/api/v1/biz-order?ids=9030')
print('code=', r.get('code'), r.get('msg') or r.get('message'))

print('=== 8. 回收员：员工列表（应 403）===')
r = call(recycler, 'GET', '/api/v1/biz-staff?page=1&pageSize=5')
print('code=', r.get('code'), r.get('msg') or r.get('message'))

print('=== 9. 回收员：新增员工（应 403）===')
r = call(recycler, 'POST', '/api/v1/biz-staff', {
    'username': 'should_not_create', 'nickName': 'x', 'password': \"<PASSWORD>\",
    'sex': '0', 'status': '2', 'stationIds': [],
})
print('code=', r.get('code'), r.get('msg') or r.get('message'))

print('=== 10. 回收站长：回收单列表仍正常 ===')
r = call(chief, 'GET', '/api/v1/biz-order?page=1&pageSize=1')
print('code=', r.get('code'))
