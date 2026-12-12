"""只读扫描：接口契约里的 driver 引用（后端 JSON 字段、路由、DB 接口表）。"""
import os
import re
import collections

ROOT = '/home/hp/go-admin/backend'

# 1) JSON 对外字段
field_pat = re.compile(r'json:"(driver[A-Za-z]*)"')
hits = collections.defaultdict(list)
for dirpath, _, files in os.walk(ROOT):
    if '/.git' in dirpath or 'node_modules' in dirpath:
        continue
    for name in files:
        if not name.endswith('.go') or '.bak' in name:
            continue
        path = os.path.join(dirpath, name)
        try:
            text = open(path, encoding='utf-8').read()
        except Exception:
            continue
        for lineno, line in enumerate(text.splitlines(), 1):
            for m in field_pat.finditer(line):
                hits[m.group(1)].append('%s:%d' % (path.replace(ROOT + '/', ''), lineno))

print('== 后端 JSON 字段 ==')
for key in sorted(hits):
    locs = hits[key]
    print('%-16s %2d  %s' % (key, len(locs), ', '.join(locs[:10])))
    if len(locs) > 10:
        print('%-16s     ... 另 %d 处' % ('', len(locs) - 10))

# 2) 路由注册
print()
print('== /app/driver 路由清单 ==')
router = os.path.join(ROOT, 'app/driver/router/driver_router.go')
for lineno, line in enumerate(open(router, encoding='utf-8').read().splitlines(), 1):
    s = line.strip()
    if 'g.' in s and ('GET(' in s or 'POST(' in s or 'PUT(' in s or 'DELETE(' in s or 'PATCH(' in s):
        print('%4d  %s' % (lineno, s))

# 3) admin 侧接口路径
print()
print('== admin /api 路径里的 driver ==')
for dirpath, _, files in os.walk(os.path.join(ROOT, 'app')):
    for name in files:
        if not name.endswith('.go') or '.bak' in name:
            continue
        path = os.path.join(dirpath, name)
        try:
            text = open(path, encoding='utf-8').read()
        except Exception:
            continue
        for lineno, line in enumerate(text.splitlines(), 1):
            if 'driver' in line.lower() and ('Group(' in line or '.GET(' in line or '.POST(' in line or '.PUT(' in line):
                if 'router' in path:
                    print('%s:%d  %s' % (path.replace(ROOT + '/', ''), lineno, line.strip()))
