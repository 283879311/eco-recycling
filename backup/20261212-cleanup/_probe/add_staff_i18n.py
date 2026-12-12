import io

BASE = '/home/hp/go-admin/web/src/lang/'

patches = [
    (BASE + 'zh-CN/biz.ts', [
        ("    driverName: '回收人员',\n",
         "    driverName: '回收人员',\n    staffName: '回收人员',\n"),
        ("    driverId: '回收人员ID',\n",
         "    driverId: '回收人员ID',\n    staffId: '回收人员ID',\n"),
    ]),
    (BASE + 'en-US/biz.ts', [
        ("    driverName: 'Collector',\n",
         "    driverName: 'Collector',\n    staffName: 'Collector',\n"),
        ("    driverId: 'Recycler ID',\n",
         "    driverId: 'Recycler ID',\n    staffId: 'Collector ID',\n"),
    ]),
]

for path, pairs in patches:
    s = io.open(path, encoding='utf-8').read()
    for old, new in pairs:
        n = s.count(old)
        if n != 1:
            raise SystemExit('FAIL %s | %r matched %d' % (path, old, n))
        s = s.replace(old, new)
        print('ok %s  +%s' % (path.split('/lang/')[1], new.strip().split(':')[0]))
    io.open(path, 'w', encoding='utf-8').write(s)
    print('written', path.split('/lang/')[1])
