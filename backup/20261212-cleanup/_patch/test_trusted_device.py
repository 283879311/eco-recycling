import json
import urllib.request
import urllib.error

BASE = 'http://127.0.0.1:18000'


def call(path, method='GET', body=None, token=None):
    data = json.dumps(body).encode() if body is not None else None
    req = urllib.request.Request(BASE + path, data=data, method=method)
    req.add_header('Content-Type', 'application/json')
    if token:
        req.add_header('Authorization', 'Bearer ' + token)
    try:
        return json.load(urllib.request.urlopen(req, timeout=15))
    except urllib.error.HTTPError as e:
        return {'httpError': e.code, 'body': e.read().decode()[:300]}


admin_token = open('/tmp/token.txt').read().strip()

print('=== 1. 用管理端登录态签发本机令牌 ===')
r = call('/api/v1/login/device', 'POST', {}, admin_token)
print('code=%s msg=%s' % (r.get('code'), r.get('msg')))
dev = (r.get('data') or {}).get('token')
print('token 长度:', len(dev or ''), 'expiresAt:', (r.get('data') or {}).get('expiresAt'))

print()
print('=== 2. trust 接口（应 trusted=true） ===')
r = call('/api/v1/login/device/trust?token=' + dev)
print(json.dumps(r, ensure_ascii=False))

print()
print('=== 3. 不带验证码、只带本机令牌登录（应成功） ===')
r = call('/api/v1/login', 'POST', {
    'username': 'admin', 'password': \"<PASSWORD>\", 'deviceToken': dev,
})
print('code=%s msg=%s token_len=%s' % (r.get('code'), r.get('msg'), len(r.get('token') or '')))

print()
print('=== 4. 不带验证码、也不带令牌（应被拒） ===')
r = call('/api/v1/login', 'POST', {'username': 'admin', 'password': \"<PASSWORD>\"})
print(json.dumps(r, ensure_ascii=False)[:200])

print()
print('=== 5. 带令牌但用户名换成别人（应被拒：令牌绑 user_id） ===')
r = call('/api/v1/login', 'POST', {
    'username': 'zhouxingxing', 'password': \"<PASSWORD>\", 'deviceToken': dev,
})
print(json.dumps(r, ensure_ascii=False)[:200])

print()
print('=== 6. 错误的密码 + 本机令牌（应被拒：令牌不免密码） ===')
r = call('/api/v1/login', 'POST', {
    'username': 'admin', 'password': 'wrong-password', 'deviceToken': dev,
})
print(json.dumps(r, ensure_ascii=False)[:200])

print()
print('=== 7. 伪造令牌（应被拒） ===')
r = call('/api/v1/login', 'POST', {
    'username': 'admin', 'password': \"<PASSWORD>\", 'deviceToken': 'x' * 43,
})
print(json.dumps(r, ensure_ascii=False)[:200])

print()
print('=== 8. 撤销本机信任 ===')
r = call('/api/v1/login/device', 'DELETE', {'token': dev})
print(json.dumps(r, ensure_ascii=False))

print()
print('=== 9. 撤销后 trust 应为 false ===')
r = call('/api/v1/login/device/trust?token=' + dev)
print(json.dumps(r, ensure_ascii=False))

print()
print('=== 10. 撤销后免验证码登录应失败 ===')
r = call('/api/v1/login', 'POST', {
    'username': 'admin', 'password': \"<PASSWORD>\", 'deviceToken': dev,
})
print(json.dumps(r, ensure_ascii=False)[:200])
