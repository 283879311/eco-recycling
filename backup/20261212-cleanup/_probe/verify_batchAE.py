import datetime
import json
import subprocess
import sys
import urllib.error
import urllib.request

BASE = 'http://127.0.0.1:8000'
TOKEN = open('/tmp/wb-batchAE-appoint-time/admin_token.txt', encoding='utf-8').read().strip()
MYSQL = ['mysql', '-N', '-B', '--default-character-set=utf8mb4', '-h127.0.0.1', '-P33068',
         '-ugoadmin', '-p<DB_PASSWORD>', 'goadmin', '-e']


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
    return p.stdout.strip()


def payload(remark, appoint='__OMIT__'):
    d = {'driverId': 2, 'source': 1, 'status': 10, 'planAddress': 'AE批次测试地址',
         'goodsDesc': '测试货物', 'remark': remark, 'images': [], 'totalWeight': 1.5}
    if appoint != '__OMIT__':
        d['appointTime'] = appoint
    return d


created = []


def create(remark, appoint='__OMIT__'):
    status, body = req('POST', '/api/v1/biz-order', payload(remark, appoint))
    print('  create:', status, json.dumps(body, ensure_ascii=False)[:120])
    if status != 200 or not (body.get('data') or {}).get('id'):
        sys.exit('create failed')
    oid = body['data']['id']
    created.append(oid)
    return oid


def get_time(oid):
    return sql("SELECT DATE_FORMAT(appoint_time,'%%Y-%%m-%%d %%H:%%i:%%s') FROM biz_order WHERE id=%d" % oid)


print('== 1. 新建不填收运时间 -> 应为当前时间 ==')
t0 = datetime.datetime.now()
a = create('AE测试-不填时间')
t1 = datetime.datetime.now()
got = get_time(a)
print('  落库:', got, '| 本地区间:', t0.strftime('%Y-%m-%d %H:%M:%S'), '~', t1.strftime('%Y-%m-%d %H:%M:%S'))
try:
    dt = datetime.datetime.strptime(got, '%Y-%m-%d %H:%M:%S')
    assert t0 - datetime.timedelta(seconds=5) <= dt <= t1 + datetime.timedelta(seconds=5), '时间不在当前区间'
    print('  PASS')
except Exception as e:
    sys.exit('FAIL 默认当前时间: %s' % e)

print('== 2. 新建手填时间 -> 应保留 ==')
b = create('AE测试-手填时间', '2020-01-02T03:04:05+08:00')
got = get_time(b)
print('  落库:', got)
assert got == '2020-01-02 03:04:05', '手填时间丢失'
print('  PASS')

print('== 3. 编辑清空时间 -> 应保留原时间 ==')
u = payload('AE测试-清空保留', None)
u['appointTime'] = None
status, body = req('PUT', '/api/v1/biz-order/%d' % b, u)
print('  edit:', status, json.dumps(body, ensure_ascii=False)[:120])
assert status == 200
got = get_time(b)
print('  落库:', got)
assert got == '2020-01-02 03:04:05', '清空后原时间被覆盖'
print('  PASS')

print('== 4. 编辑录入新时间 -> 应更新 ==')
u = payload('AE测试-改新时间', '2021-05-06T07:08:09+08:00')
status, body = req('PUT', '/api/v1/biz-order/%d' % b, u)
print('  edit:', status, json.dumps(body, ensure_ascii=False)[:120])
assert status == 200
got = get_time(b)
print('  落库:', got)
assert got == '2021-05-06 07:08:09', '新时间未生效'
print('  PASS')

print('== 5. 清理测试单并核对真实单 ==')
for oid in created:
    status, body = req('DELETE', '/api/v1/biz-order?ids=%d' % oid)
    print('  delete', oid, status)
print('  剩余订单:', sql("SELECT GROUP_CONCAT(order_no) FROM biz_order WHERE deleted_at=0"))
