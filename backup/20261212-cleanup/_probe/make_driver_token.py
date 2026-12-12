import base64, hashlib, hmac, json, time

def b64(obj):
    return base64.urlsafe_b64encode(json.dumps(obj, separators=(',', ':')).encode()).rstrip(b'=').decode()

SECRET = '<ADMIN_JWT_SECRET>'
now = int(time.time())
header = {'alg': 'HS256', 'typ': 'JWT'}
payload = {
    'datascope': '1', 'deptid': 1, 'exp': now + 1800, 'identity': 2,
    'nice': 'driver01', 'orig_iat': now, 'roleid': 2,
    'rolename': '回收站员工', 'rolekey': 'driver'
}
signing = b64(header) + '.' + b64(payload)
sig = base64.urlsafe_b64encode(hmac.new(SECRET.encode(), signing.encode(), hashlib.sha256).digest()).rstrip(b'=').decode()
open('/tmp/wb-batchAA-order-crud/driver_token.txt', 'w', encoding='utf-8').write(signing + '.' + sig)
print('temporary driver token generated (no account changes)')
