import json
import urllib.request

TOKEN = open('/tmp/wb-batchAE-appoint-time/admin_token.txt', encoding='utf-8').read().strip()
data = {
    'driverId': 2, 'source': 1, 'status': 10,
    'planAddress': 'AE页面清空测试', 'goodsDesc': '测试货物',
    'remark': 'AE页面清空测试', 'images': [], 'totalWeight': 1.5,
    'appointTime': '2020-01-02T03:04:05+08:00'
}
r = urllib.request.Request('http://127.0.0.1:8000/api/v1/biz-order',
                           data=json.dumps(data).encode('utf-8'),
                           headers={'Authorization': 'Bearer ' + TOKEN,
                                    'Content-Type': 'application/json'},
                           method='POST')
body = json.load(urllib.request.urlopen(r))
oid = body['data']['id']
open('/tmp/wb-batchAE-appoint-time/ui_test_order.txt', 'w', encoding='utf-8').write(str(oid))
print('created test order id =', oid)
