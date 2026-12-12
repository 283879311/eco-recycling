import json
import urllib.error
import urllib.request

BASE = 'http://127.0.0.1:8000'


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
        return {'http': e.code}
    except Exception as e:
        return {'err': str(e)}


admin = open('/tmp/wb-batchAI-staff-menu/admin_token.txt').read().strip()
chief = open('/tmp/wb-batchAI-staff-menu/chief_token.txt').read().strip()
recycler = open('/tmp/wb-batchAI-staff-menu/recycler_token.txt').read().strip()

checks = [
    ('admin 回收单列表', admin, 'GET', '/api/v1/biz-order?page=1&pageSize=1', None, 200),
    ('admin 员工列表', admin, 'GET', '/api/v1/biz-staff?page=1&pageSize=1', None, 200),
    ('站长 员工列表', chief, 'GET', '/api/v1/biz-staff?page=1&pageSize=1', None, 200),
    ('站长 回收单列表', chief, 'GET', '/api/v1/biz-order?page=1&pageSize=1', None, 200),
    ('站长 回收单详情', chief, 'GET', '/api/v1/biz-order/9030', None, 200),
    ('站长 删除回收单(禁)', chief, 'DELETE', '/api/v1/biz-order?ids=9030', None, 403),
    ('站长 统计', chief, 'GET', '/api/v1/biz-stat/summary', None, 200),
    ('回收员 员工列表(禁)', recycler, 'GET', '/api/v1/biz-staff?page=1&pageSize=1', None, 403),
    ('回收员 回收单列表(禁)', recycler, 'GET', '/api/v1/biz-order?page=1&pageSize=1', None, 403),
    ('回收员 员工新增(禁)', recycler, 'POST', '/api/v1/biz-staff', {'username': 'x1', 'nickName': 'x', 'password': \"<PASSWORD>\", 'sex': '0', 'status': '2', 'stationIds': []}, 403),
]
ok = True
for name, tok, method, path, body, want in checks:
    r = call(tok, method, path, body)
    got = r.get('code')
    flag = 'PASS' if got == want else 'FAIL'
    if got != want:
        ok = False
    print(f'{flag}  {name}: code={got} (期望 {want})')

print('全部通过' if ok else '存在失败项')
