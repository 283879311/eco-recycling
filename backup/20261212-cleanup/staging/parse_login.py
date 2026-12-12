import json

d = json.load(open('/tmp/login.json'))
open('/tmp/token.txt', 'w').write(d.get('currentAuthority', ''))
print('token saved, len =', len(d.get('currentAuthority', '')))
