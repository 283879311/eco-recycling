import json
import urllib.request

TOKEN = open('/tmp/wb-batchAF-status-text/admin_token.txt', encoding='utf-8').read().strip()


def req(method, path, data=None):
    body = json.dumps(data).encode('utf-8') if data is not None else None
    r = urllib.request.Request('http://127.0.0.1:8000' + path, data=body,
                               headers={'Authorization': 'Bearer ' + TOKEN,
                                        'Content-Type': 'application/json'},
                               method=method)
    return json.load(urllib.request.urlopen(r))


body = req('POST', '/api/v1/biz-order', {
    'driverId': 2, 'source': 1, 'status': 10,
    'planAddress': 'AF状态文案测试', 'goodsDesc': '测试货物',
    'remark': 'AF状态文案测试', 'images': [], 'totalWeight': 1.5
})
oid = body['data']['id']
print('created', oid)
print('set status 20:', json.dumps(req('PUT', '/api/v1/biz-order/%d/status' % oid, {'status': 20}), ensure_ascii=False)[:120])
open('/tmp/wb-batchAF-status-text/ui_order.txt', 'w', encoding='utf-8').write(str(oid))
