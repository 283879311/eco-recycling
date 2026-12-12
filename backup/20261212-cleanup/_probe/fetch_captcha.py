import json, base64, urllib.request

r = json.load(urllib.request.urlopen('http://127.0.0.1:8000/api/v1/captcha'))
print('top keys:', list(r.keys()))
for k, v in r.items():
    if k != 'data':
        print(k, '=', v)
data = r.get('data')
if isinstance(data, str) and data.startswith('data:image'):
    open('/tmp/wb-batchAA-order-crud/captcha.png', 'wb').write(base64.b64decode(data.split(',', 1)[1]))
    print('saved png')
elif isinstance(data, dict):
    print('data keys:', list(data.keys()))
    print('data:', {k: v for k, v in data.items() if 'img' not in k and 'image' not in k})
