"""JWT claim 兼容矩阵：旧 token（仅 driverId）/ 新 token（双写）/ 仅 staffId。"""
import hashlib
import hmac
import json
import base64
import time
import urllib.request
import urllib.error

SECRET = b'<JWT_SECRET>'


def tok(claims):
    b = lambda x: base64.urlsafe_b64encode(x).rstrip(b'=')
    n = int(time.time())
    c = dict({'identity': 2, 'nice': 'YG001', 'rolekey': 'recycler', 'exp': n + 900,
              'orig_iat': n, 'iss': 'go-admin'}, **claims)
    h = b(json.dumps({'alg': 'HS256', 'typ': 'JWT'}, separators=(',', ':')).encode())
    p = b(json.dumps(c, separators=(',', ':')).encode())
    return (h + b'.' + p + b'.' + b(hmac.new(SECRET, h + b'.' + p, hashlib.sha256).digest())).decode()


def call(path, t):
    req = urllib.request.Request('http://127.0.0.1:8000' + path)
    req.add_header('Authorization', 'Bearer ' + t)
    try:
        with urllib.request.urlopen(req, timeout=10) as r:
            body = json.loads(r.read().decode())
            return r.status, body.get('code'), body.get('msg')
    except urllib.error.HTTPError as e:
        body = json.loads(e.read().decode())
        return e.code, body.get('code'), body.get('msg')


cases = [
    ('旧 token（仅 driverId）', {'driverId': 2}),
    ('新 token（staffId+driverId）', {'staffId': 2, 'driverId': 2}),
    ('仅 staffId', {'staffId': 2}),
]

for label, claims in cases:
    t = tok(claims)
    row = []
    for prefix in ('/app/driver', '/app/staff'):
        status, code, msg = call(prefix + '/orders?page=1&pageSize=1', t)
        row.append('%s -> HTTP %s body %s %s' % (prefix, status, code, '' if code == 200 else msg))
    print('%-28s %s' % (label, ' | '.join(row)))
