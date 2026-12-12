import io

BASE = '/home/hp/go-admin/web/src/lang/'


def patch(rel, pairs):
    path = BASE + rel
    with io.open(path, encoding='utf-8', newline='') as f:
        s = f.read()
    for old, new in pairs:
        n = s.count(old)
        if n != 1:
            raise SystemExit('FAIL %s: expected 1 match, got %d for %r' % (rel, n, old))
        s = s.replace(old, new)
    with io.open(path, 'w', encoding='utf-8', newline='') as f:
        f.write(s)
    print('OK', rel)


patch('zh-CN/biz.ts', [
    ("    collectAddress: '收货地址',", "    collectAddress: '收运地址',"),
    ("    planAddress: '计划地址',", "    planAddress: '收运地址',"),
])
patch('en-US/biz.ts', [
    ("    collectAddress: 'Address',", "    collectAddress: 'Collection address',"),
    ("    planAddress: 'Planned address',", "    planAddress: 'Collection address',"),
])
