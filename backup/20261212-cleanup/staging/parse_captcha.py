import json, base64, sys

d = json.load(open('/tmp/captcha.json'))
print('keys:', list(d.keys()))
data = d.get('data')
if isinstance(data, str):
    # data 是完整 dataURL
    b64 = data.split(',', 1)[1]
elif isinstance(data, dict):
    print('data keys:', list(data.keys()))
    sys.exit(0)
else:
    sys.exit('unexpected data')
open('/tmp/captcha.png', 'wb').write(base64.b64decode(b64))
print('captcha.png written')
