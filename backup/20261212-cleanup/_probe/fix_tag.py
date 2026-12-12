import io

p = '/home/hp/go-admin/backend/app/biz/models/biz_order.go'
s = io.open(p, encoding='utf-8').read()
old = '\t\tDriverId int64 \n'
new = '\t\tDriverId int64 `json:"driverId"`\n'
n = s.count(old)
if n != 1:
    raise SystemExit('expect 1 match, got %d' % n)
s = s.replace(old, new)
io.open(p, 'w', encoding='utf-8').write(s)
print('fixed tag')
print(open(p, encoding='utf-8').read()[1100:1400])
