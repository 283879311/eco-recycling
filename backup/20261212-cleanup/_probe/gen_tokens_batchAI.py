import base64, hashlib, hmac, json, time

SECRET = '<ADMIN_JWT_SECRET>'


def b64(obj):
    return base64.urlsafe_b64encode(json.dumps(obj, separators=(',', ':')).encode()).rstrip(b'=').decode()


def make(role_id, key, name, user_id, out):
    now = int(time.time())
    signing = b64({'alg': 'HS256', 'typ': 'JWT'}) + '.' + b64({
        'datascope': '1', 'deptid': 1, 'exp': now + 1800, 'identity': user_id,
        'nice': 'verify_' + key, 'orig_iat': now,
        'roleid': role_id, 'rolename': name, 'rolekey': key,
    })
    sig = base64.urlsafe_b64encode(hmac.new(SECRET.encode(), signing.encode(), hashlib.sha256).digest()).rstrip(b'=').decode()
    open(out, 'w', encoding='utf-8').write(signing + '.' + sig)


make(3, 'station_chief', '回收站长', 9001, '/tmp/wb-batchAI-staff-menu/chief_token.txt')
make(2, 'recycler', '回收员', 9002, '/tmp/wb-batchAI-staff-menu/recycler_token.txt')
make(1, 'admin', '系统管理员', 1, '/tmp/wb-batchAI-staff-menu/admin_token.txt')
print('tokens generated')
