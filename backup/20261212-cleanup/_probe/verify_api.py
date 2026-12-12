import json, subprocess, sys, urllib.error, urllib.request

BASE = 'http://127.0.0.1:8000'
TOKEN = open('/tmp/wb-batchAA-order-crud/admin_token.txt', encoding='utf-8').read().strip()
MYSQL = ['mysql', '--default-character-set=utf8mb4', '-h127.0.0.1', '-P33068',
         '-ugoadmin', '-p<DB_PASSWORD>', 'goadmin', '-e']

def req(method, path, data=None, token=TOKEN):
    headers = {'Authorization': 'Bearer ' + token, 'Content-Type': 'application/json'}
    body = json.dumps(data).encode('utf-8') if data is not None else None
    r = urllib.request.Request(BASE + path, data=body, headers=headers, method=method)
    try:
        with urllib.request.urlopen(r) as resp:
            return resp.status, json.load(resp)
    except urllib.error.HTTPError as e:
        return e.code, json.loads(e.read())

def sql(query):
    p = subprocess.run(MYSQL + [query], capture_output=True, text=True)
    return p.stdout.strip() + ('\nERR:' + p.stderr.strip() if p.returncode else '')

print('== 1. create test order ==')
status, body = req('POST', '/api/v1/biz-order', {
    'driverId': 2, 'source': 1, 'status': 10,
    'planAddress': 'AA批次测试地址',
    'goodsDesc': '测试货物', 'remark': 'AA批次编辑删除测试',
    'images': [], 'totalWeight': 12.5
})
print(status, json.dumps(body, ensure_ascii=False)[:300])
if status != 200 or not body.get('data') or not body['data'].get('id'):
    sys.exit('create failed')
oid = body['data']['id']
print('test order id =', oid)

print('== 2. edit test order ==')
status, body = req('PUT', '/api/v1/biz-order/%s' % oid, {
    'driverId': 2, 'source': 2, 'status': 20,
    'planAddress': 'AA批次测试地址(改)',
    'goodsDesc': '测试货物', 'remark': 'AA批次已编辑',
    'images': [], 'totalWeight': 23.75
})
print(status, json.dumps(body, ensure_ascii=False)[:200])

print('== 3. read back via GET ==')
status, body = req('GET', '/api/v1/biz-order/%s' % oid)
order = (body.get('data') or {}).get('order') or {}
print(status, 'remark=', order.get('remark'), 'weight=', order.get('totalWeight'), 'status=', order.get('status'))

print('== 4. edit log in sys_opera_log ==')
print(sql("SELECT id,title,oper_name,request_method,LEFT(oper_param,220) FROM sys_opera_log WHERE title='回收单编辑' ORDER BY id DESC LIMIT 1"))

print('== 5. hard delete ==')
status, body = req('DELETE', '/api/v1/biz-order?ids=%s' % oid)
print(status, json.dumps(body, ensure_ascii=False)[:200])

print('== 6. verify hard delete ==')
print(sql("SELECT CONCAT('orders=',COUNT(*)) AS r FROM biz_order WHERE id=%s" % oid))
print(sql("SELECT CONCAT('loads=',COUNT(*)) AS r FROM biz_order_load_record WHERE order_id=%s" % oid))
print(sql("SELECT CONCAT('settles=',COUNT(*)) AS r FROM biz_order_settle_record WHERE order_id=%s" % oid))
print(sql("SELECT id,title,oper_name,oper_param FROM sys_opera_log WHERE title='回收单删除' ORDER BY id DESC LIMIT 1"))

print('== 7. real order untouched ==')
print(sql("SELECT id,order_no FROM biz_order WHERE order_no='GD202611300004' AND deleted_at=0"))
