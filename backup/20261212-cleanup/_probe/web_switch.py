"""前端切换：driverId/driverName -> staffId/staffName，下拉接口换新路径。"""
import io
import os
import sys

ROOT = '/home/hp/go-admin/web/src'
FILES = [
    'api/bizOrder.ts',
    'views/biz/order/form.vue',
    'views/biz/order/index.vue',
    'views/biz/stat/index.vue',
    'views/biz/trace/index.vue',
]
PAIRS = [
    ('/api/v1/biz-order/driver-options', '/api/v1/biz-order/staff-options'),
    ('listDriverOptions', 'listStaffOptions'),
    ('DriverOption', 'StaffOption'),
    ('driverOptions', 'staffOptions'),
    ('driverSites', 'staffSites'),
    ('driverLabel', 'staffLabel'),
    ('loadDrivers', 'loadStaffs'),
    ('driverId', 'staffId'),
    ('driverName', 'staffName'),
]

for rel in FILES:
    path = os.path.join(ROOT, rel)
    s = io.open(path, encoding='utf-8').read()
    orig = s
    hits = []
    for old, new in PAIRS:
        n = s.count(old)
        if n:
            hits.append('%s×%d' % (old, n))
            s = s.replace(old, new)
    if s == orig:
        print('-  %s 未变' % rel)
        continue
    io.open(path, 'w', encoding='utf-8').write(s)
    print('ok %s  %s' % (rel, ', '.join(hits)))

# 残留检查：这些文件里还剩哪些 driver 字样（应只剩 i18n key 与注释）
print()
print('== 残留 driver ==')
for rel in FILES:
    path = os.path.join(ROOT, rel)
    for lineno, line in enumerate(io.open(path, encoding='utf-8').read().splitlines(), 1):
        low = line.lower()
        if 'driver' in low:
            print('  %s:%d  %s' % (rel, lineno, line.strip()[:110]))
