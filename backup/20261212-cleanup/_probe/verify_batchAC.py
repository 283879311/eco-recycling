import json, re, subprocess, sys, urllib.error, urllib.request
from concurrent.futures import ThreadPoolExecutor
from datetime import datetime

BASE = 'http://127.0.0.1:8000'
TOKEN = open('/tmp/wb-batchAA-order-crud/admin_token.txt', encoding='utf-8').read().strip()
MYSQL = ['mysql', '-N', '--default-character-set=utf8mb4', '-h127.0.0.1', '-P33068',
         '-ugoadmin', '-p<DB_PASSWORD>', 'goadmin', '-e']
HOUR = datetime.now().strftime('%Y%m%d%H')
created = []


def req(method, path, data=None):
    headers = {'Authorization': 'Bearer ' + TOKEN, 'Content-Type': 'application/json'}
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


def create(remark):
    status, body = req('POST', '/api/v1/biz-order', {
        'driverId': 2, 'source': 1, 'status': 10,
        'planAddress': 'AC批次单号测试', 'goodsDesc': '测试货物',
        'remark': remark, 'images': [], 'totalWeight': 1.5,
    })
    if status != 200 or not body.get('data') or not body['data'].get('id'):
        raise SystemExit('create failed: %s' % json.dumps(body, ensure_ascii=False)[:300])
    oid = body['data']['id']
    no = sql('SELECT order_no FROM biz_order WHERE id=%s' % oid).strip()
    created.append(oid)
    return oid, no


def remove(oid):
    status, body = req('DELETE', '/api/v1/biz-order?ids=%s' % oid)
    return status, body.get('code')


print('== 1. 串行建单 A/B，核对单号格式与递增 ==')
oid_a, no_a = create('AC测试A')
oid_b, no_b = create('AC测试B')
print('A:', oid_a, no_a, ' B:', oid_b, no_b)
if not re.fullmatch(r'GD\d{10}\d{4}', no_a) or not no_a.startswith('GD' + HOUR):
    sys.exit('单号格式错误: ' + no_a)
if int(no_b[-4:]) != int(no_a[-4:]) + 1:
    sys.exit('序号未递增: %s -> %s' % (no_a, no_b))

print('== 2. 删除最大号 B 后建 C，核对不复用 ==')
print('删B:', remove(oid_b))
oid_c, no_c = create('AC测试C')
print('C:', oid_c, no_c)
if int(no_c[-4:]) != int(no_b[-4:]) + 1:
    sys.exit('单号被复用! B=%s C=%s' % (no_b, no_c))
if sql('SELECT COUNT(*) FROM biz_order WHERE order_no="%s"' % no_b).strip() != '0':
    sys.exit('旧号仍存在')

print('== 3. 并发建 3 单，核对序号原子唯一 ==')
with ThreadPoolExecutor(max_workers=3) as pool:
    results = list(pool.map(lambda i: create('AC并发%d' % i), range(3)))
concurrent_nos = sorted(n[-4:] for _, n in results)
print('并发单号:', [n for _, n in results])
if len(set(concurrent_nos)) != 3:
    sys.exit('并发单号重复')
if int(concurrent_nos[0]) != int(no_c[-4:]) + 1 or int(concurrent_nos[-1]) != int(concurrent_nos[0]) + 2:
    sys.exit('并发序号不连续: %s (C=%s)' % (concurrent_nos, no_c))

print('== 4. 序号表按小时计数，删除不回退 ==')
print(sql('SELECT hour_key, next_seq FROM biz_order_no_seq WHERE hour_key="%s"' % HOUR))

print('== 5. 清理全部测试单 ==')
for oid in created:
    remove(oid)
print('剩余订单:', sql('SELECT id,order_no FROM biz_order WHERE deleted_at=0'))
print('真实单:', sql('SELECT id,order_no FROM biz_order WHERE order_no="GD202611300004" AND deleted_at=0'))
print('VERIFY_OK')
