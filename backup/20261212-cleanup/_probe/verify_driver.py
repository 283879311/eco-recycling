import json, subprocess, sys, urllib.error, urllib.request

BASE = 'http://127.0.0.1:8000'
ADMIN = open('/tmp/wb-batchAA-order-crud/admin_token.txt', encoding='utf-8').read().strip()
DRIVER = open('/tmp/wb-batchAA-order-crud/driver_token.txt', encoding='utf-8').read().strip()
MYSQL = ['mysql', '--default-character-set=utf8mb4', '-h127.0.0.1', '-P33068',
         '-ugoadmin', '-p<DB_PASSWORD>', 'goadmin', '-e']

def req(method, path, data=None, token=ADMIN):
    headers = {'Authorization': 'Bearer ' + token, 'Content-Type': 'application/json'}
    body = json.dumps(data).encode('utf-8') if data is not None else None
    r = urllib.request.Request(BASE + path, data=body, headers=headers, method=method)
    try:
        with urllib.request.urlopen(r) as resp:
            return resp.status, json.load(resp)
    except urllib.error.HTTPError as e:
        return e.code, json.loads(e.read())

def sql(query):
    return subprocess.run(MYSQL + [query], capture_output=True, text=True).stdout.strip()

print('== admin creates temp order ==')
status, body = req('POST', '/api/v1/biz-order', {
    'driverId': 2, 'source': 1, 'status': 10,
    'planAddress': 'AA批次员工权限测试',
    'goodsDesc': '测试货物', 'remark': '员工权限测试', 'images': []
})
oid = (body.get('data') or {}).get('id')
print(status, 'id=', oid)
if not oid:
    sys.exit('create failed')

print('== driver edits (expected 200) ==')
status, body = req('PUT', '/api/v1/biz-order/%s' % oid, {
    'driverId': 2, 'source': 1, 'status': 10,
    'planAddress': 'AA批次员工权限测试', 'goodsDesc': '测试货物',
    'remark': '员工已编辑', 'images': []
}, token=DRIVER)
print(status, json.dumps(body, ensure_ascii=False)[:180])

print('== driver deletes (expected 403) ==')
status, body = req('DELETE', '/api/v1/biz-order?ids=%s' % oid, token=DRIVER)
print(status, json.dumps(body, ensure_ascii=False)[:180])

print('== order still exists ==')
print(sql("SELECT id,remark FROM biz_order WHERE id=%s AND deleted_at=0" % oid))

print('== driver edit log operator ==')
print(sql("SELECT id,title,oper_name FROM sys_opera_log WHERE title='回收单编辑' ORDER BY id DESC LIMIT 1"))

print('== cleanup by admin ==')
print(req('DELETE', '/api/v1/biz-order?ids=%s' % oid))
print(sql("SELECT CONCAT('left=',COUNT(*)) AS r FROM biz_order WHERE id=%s" % oid))
