"""验证双路由 + 字段双写。"""
import hashlib
import hmac
import json
import base64
import time
import urllib.request

DRIVER_SECRET = b'<JWT_SECRET>'
ADMIN_SECRET = b'<ADMIN_JWT_SECRET>'


def b64(raw):
    return base64.urlsafe_b64encode(raw).rstrip(b'=')


def token(secret, claims):
    head = b64(json.dumps({'alg': 'HS256', 'typ': 'JWT'}, separators=(',', ':')).encode())
    body = b64(json.dumps(claims, separators=(',', ':')).encode())
    sig = b64(hmac.new(secret, head + b'.' + body, hashlib.sha256).digest())
    return (head + b'.' + body + b'.' + sig).decode()


now = int(time.time())
driver_tok = token(DRIVER_SECRET, {'identity': 2, 'driverId': 2, 'staffId': 2, 'nice': 'YG001',
                                   'rolekey': 'recycler', 'exp': now + 1800, 'orig_iat': now, 'iss': 'go-admin'})
admin_tok = token(ADMIN_SECRET, {'identity': 1, 'nice': 'admin', 'roleid': 1, 'rolekey': 'admin',
                                 'datascope': '1', 'exp': now + 1800, 'orig_iat': now, 'iss': 'go-admin'})


def get(path, tok=None):
    req = urllib.request.Request('http://127.0.0.1:8000' + path)
    if tok:
        req.add_header('Authorization', 'Bearer ' + tok)
    try:
        with urllib.request.urlopen(req, timeout=10) as resp:
            return resp.status, json.loads(resp.read().decode())
    except urllib.error.HTTPError as e:
        return e.code, json.loads(e.read().decode())


print('== 小程序双前缀 ==')
for prefix in ('/app/driver', '/app/staff'):
    code, body = get(prefix + '/orders?page=1&pageSize=1', driver_tok)
    item = (body.get('data') or {}).get('list') or [{}]
    print('  %-14s HTTP %s  code=%s  keys=%s' % (prefix, code, body.get('code'), sorted(item[0].keys())[:8]))
    print('  %-14s staffId=%s driverId=%s' % ('', item[0].get('staffId'), item[0].get('driverId')))

print()
print('== admin 订单列表（字段双写） ==')
code, body = get('/api/v1/biz-order?pageIndex=1&pageSize=1', admin_tok)
row = ((body.get('data') or {}).get('list') or [{}])[0]
print('  HTTP %s code=%s' % (code, body.get('code')))
print('  staffId=%s driverId=%s staffName=%r driverName=%r' % (
    row.get('staffId'), row.get('driverId'), row.get('staffName'), row.get('driverName')))

print()
print('== 下拉接口新旧路径 ==')
for path in ('/api/v1/biz-order/driver-options', '/api/v1/biz-order/staff-options'):
    code, body = get(path, admin_tok)
    data = body.get('data') or []
    print('  %-36s HTTP %s code=%s rows=%d' % (path, code, body.get('code'), len(data)))

print()
print('== 旧入参兼容（只传 driverId 建单） ==')
req = urllib.request.Request('http://127.0.0.1:8000/api/v1/biz-order', method='POST',
                             data=json.dumps({'driverId': 99999, 'source': 1}).encode())
req.add_header('Authorization', 'Bearer ' + admin_tok)
req.add_header('Content-Type', 'application/json')
try:
    with urllib.request.urlopen(req, timeout=10) as resp:
        print('  HTTP %s %s' % (resp.status, resp.read().decode()[:160]))
except urllib.error.HTTPError as e:
    print('  HTTP %s %s' % (e.code, e.read().decode()[:160]))
