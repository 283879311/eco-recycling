import base64, hashlib, hmac, json, time, urllib.request, urllib.error

SECRET = '<ADMIN_JWT_SECRET>'
BASE = 'http://127.0.0.1:8000'


def b64(obj):
    return base64.urlsafe_b64encode(json.dumps(obj, separators=(',', ':')).encode()).rstrip(b'=').decode()


def token(role_id, role_key, role_name, user_id):
    now = int(time.time())
    header = {'alg': 'HS256', 'typ': 'JWT'}
    payload = {
        'datascope': '1', 'deptid': 1, 'exp': now + 1800, 'identity': user_id,
        'nice': 'verify_' + role_key, 'orig_iat': now,
        'roleid': role_id, 'rolename': role_name, 'rolekey': role_key,
    }
    signing = b64(header) + '.' + b64(payload)
    sig = base64.urlsafe_b64encode(hmac.new(SECRET.encode(), signing.encode(), hashlib.sha256).digest()).rstrip(b'=').decode()
    return signing + '.' + sig


def call(tk, method, path, data=None):
    body = json.dumps(data).encode() if data is not None else None
    req = urllib.request.Request(BASE + path, data=body, method=method,
                                 headers={'Authorization': 'Bearer ' + tk, 'Content-Type': 'application/json'})
    try:
        with urllib.request.urlopen(req, timeout=10) as resp:
            raw = resp.read().decode('utf-8', 'replace')
    except urllib.error.HTTPError as e:
        raw = e.read().decode('utf-8', 'replace')
    try:
        obj = json.loads(raw)
        return obj.get('code'), str(obj.get('msg', ''))[:60]
    except Exception:
        return None, raw[:100]


chief = token(3, 'station_chief', '回收站长', 9001)
recycler = token(2, 'recycler', '回收员', 9002)

checks = [
    ('站长-列表', chief, 'GET', '/api/v1/biz-order?page=1&pageSize=5', None, 200),
    ('站长-详情', chief, 'GET', '/api/v1/biz-order/9005', None, 200),
    ('站长-回溯', chief, 'GET', '/api/v1/biz-order/9005/trace', None, 200),
    ('站长-统计', chief, 'GET', '/api/v1/biz-stat/summary', None, 200),
    ('站长-新增(空体应校验失败非403)', chief, 'POST', '/api/v1/biz-order', {}, 'not403'),
    ('站长-改状态(不存在单应404非403)', chief, 'PUT', '/api/v1/biz-order/999999/status', {'status': 10}, 'not403'),
    ('站长-删除应403', chief, 'DELETE', '/api/v1/biz-order?ids=999999', None, 403),
    ('回收员-列表应403', recycler, 'GET', '/api/v1/biz-order?page=1&pageSize=5', None, 403),
    ('回收员-详情应403', recycler, 'GET', '/api/v1/biz-order/9005', None, 403),
    ('回收员-编辑应403', recycler, 'PUT', '/api/v1/biz-order/9005', {}, 403),
    ('回收员-改状态应403', recycler, 'PUT', '/api/v1/biz-order/9005/status', {'status': 10}, 403),
    ('回收员-删除应403', recycler, 'DELETE', '/api/v1/biz-order?ids=999999', None, 403),
]

failed = 0
for name, tk, method, path, data, expect in checks:
    code, msg = call(tk, method, path, data)
    ok = (code == expect) if isinstance(expect, int) else (code != 403)
    print('%-32s code=%-5s %s %s' % (name, code, 'OK' if ok else 'FAIL', msg))
    if not ok:
        failed += 1

print('FAILED=%d' % failed)
