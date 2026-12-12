"""只读扫描：staff 重命名批次涉及的全部后端文件与符号。"""
import os
import re
import collections

ROOT = '/home/hp/go-admin/backend'
SKIP_DIRS = {'.git', 'node_modules', '_rollback', 'dist'}


def go_files(base=ROOT):
    for dirpath, dirnames, files in os.walk(base):
        dirnames[:] = [d for d in dirnames if d not in SKIP_DIRS]
        for name in files:
            if name.endswith('.go') and '.bak' not in name:
                yield os.path.join(dirpath, name)


def rel(p):
    return p.replace(ROOT + '/', '')


# 1) app/driver 目录清单
print('== app/driver 文件 ==')
for dirpath, _, files in os.walk(os.path.join(ROOT, 'app/driver')):
    for name in sorted(files):
        if '.bak' in name:
            continue
        p = os.path.join(dirpath, name)
        print('  %-52s %6d B' % (rel(p), os.path.getsize(p)))

# 2) import 引用 go-admin/app/driver 的文件
print()
print('== 引用 go-admin/app/driver 的文件 ==')
for p in go_files():
    text = open(p, encoding='utf-8').read()
    n = text.count('go-admin/app/driver')
    if n:
        print('  %-52s ×%d' % (rel(p), n))

# 3) 中间件 driver 文件
print()
print('== common/middleware 里 driver 相关文件 ==')
for dirpath, _, files in os.walk(os.path.join(ROOT, 'common/middleware')):
    for name in sorted(files):
        if 'driver' in name.lower() and '.bak' not in name:
            p = os.path.join(dirpath, name)
            print('  %-52s %6d B' % (rel(p), os.path.getsize(p)))

# 4) 导出的 Driver* 标识符（定义位置）
print()
print('== 导出的 Driver* 标识符定义 ==')
decl = re.compile(r'^(?:type|func|var|const)\s+(?:\([^)]*\)\s*)?(Driver[A-Za-z0-9_]*)')
for p in go_files():
    for lineno, line in enumerate(open(p, encoding='utf-8').read().splitlines(), 1):
        m = decl.match(line.strip())
        if m:
            print('  %-20s %s:%d  %s' % (m.group(1), rel(p), lineno, line.strip()[:90]))

# 5) 引用次数统计：Driver* / driver* 标识符
print()
print('== 标识符出现次数（含定义与引用）==')
counter = collections.Counter()
idents = ['InitDriverRouter', 'DriverOptions', 'DriverApi', 'DriverUser', 'DriverLogin',
          'DriverPayloadFunc', 'DriverIdentityHandler', 'DriverAuthenticator',
          'GetDriverAuthMiddleware', 'DriverAuthMiddleware', 'DriverKeyPrefix', 'GetDriverRedis',
          'DriverKey', 'DriverId', 'DriverName', 'DriverNotFound']
for p in go_files():
    text = open(p, encoding='utf-8').read()
    for ident in idents:
        c = len(re.findall(r'\b' + ident + r'\b', text))
        if c:
            counter[ident] += c
for ident, c in counter.most_common():
    print('  %-24s %3d' % (ident, c))
