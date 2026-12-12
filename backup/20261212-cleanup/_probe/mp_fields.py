"""小程序管理员端：字段切 staffName（保留 driverName 兜底），样式类改 staff。"""
import io
import os

ROOT = r'C:\Users\tcmag\WorkBuddy\2026-11-27-13-53-29\miniprogram'

JOBS = [
    # 列表 / 看板：新字段优先，旧字段兜底
    ('pages/manager/orders/orders.wxml',
     "{{item.driverName || '未指派回收员'}}", "{{item.staffName || item.driverName || '未指派回收员'}}"),
    ('pages/manager/home/home.wxml',
     "{{item.driverName || '未指派'}}", "{{item.staffName || item.driverName || '未指派'}}"),
    ('pages/manager/trace/trace.wxml',
     "{{detail.driverName || '未指派回收员'}}", "{{detail.staffName || detail.driverName || '未指派回收员'}}"),
    ('pages/manager/trace/trace.js',
     "driverName: d.driverName || '',", "staffName: d.staffName || d.driverName || '',"),
    # 样式类：类名与人员命名一致
    ('pages/manager/trace/trace.wxss', '.t-driver', '.t-staff'),
    ('pages/manager/trace/trace.wxml', 'class="t-driver"', 'class="t-staff"'),
    ('pages/manager/orders/orders.wxss', '.o-driver', '.o-staff'),
    ('pages/manager/orders/orders.wxml', 'class="o-driver', 'class="o-staff'),
]

for rel, old, new in JOBS:
    path = os.path.join(ROOT, rel.replace('/', os.sep))
    s = io.open(path, encoding='utf-8').read()
    n = s.count(old)
    if n != 1:
        raise SystemExit('FAIL %s: %r matched %d' % (rel, old, n))
    io.open(path, 'w', encoding='utf-8', newline='\n').write(s.replace(old, new))
    print('ok %-36s %s' % (rel, old[:28]))

# 残留检查
print()
print('== 小程序残留 driverName / driver. ==')
for dirpath, _, files in os.walk(ROOT):
    if '.workbuddy' in dirpath:
        continue
    for name in files:
        if not name.endswith(('.js', '.wxml', '.wxss')):
            continue
        p = os.path.join(dirpath, name)
        for lineno, line in enumerate(io.open(p, encoding='utf-8').read().splitlines(), 1):
            if 'driverName' in line or 'driver.' in line:
                print('  %s:%d  %s' % (p.replace(ROOT + os.sep, ''), lineno, line.strip()[:100]))
