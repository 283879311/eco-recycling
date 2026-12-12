"""核对小程序页面调用的 staff.* 是否都在 api/staff.js 的导出里。"""
import io
import os
import re

ROOT = r'C:\Users\tcmag\WorkBuddy\2026-11-27-13-53-29\miniprogram'
api = io.open(os.path.join(ROOT, 'api', 'staff.js'), encoding='utf-8').read()
block = api.split('module.exports = {', 1)[1].split('};', 1)[0]
exported = {ln.strip().rstrip(',') for ln in block.splitlines() if ln.strip()}

print('staff.js 导出 %d 个：%s' % (len(exported), ', '.join(sorted(exported))))

missing = []
used = set()
for dirpath, _, files in os.walk(ROOT):
    if '.workbuddy' in dirpath:
        continue
    for name in files:
        if not name.endswith('.js') or 'api' in dirpath.split(os.sep):
            continue
        p = os.path.join(dirpath, name)
        text = io.open(p, encoding='utf-8').read()
        for m in re.finditer(r'\bstaff\.([A-Za-z0-9_]+)', text):
            used.add(m.group(1))
            if m.group(1) not in exported:
                missing.append('%s -> staff.%s' % (p.replace(ROOT + os.sep, ''), m.group(1)))

print()
print('页面用到的接口 %d 个：%s' % (len(used), ', '.join(sorted(used))))
print()
if missing:
    print('!! 未导出的调用：')
    for m in missing:
        print('  ' + m)
else:
    print('OK：页面调用的方法全部存在')

# 是否还有页面引用旧 driver.js
print()
print('== 仍引用 api/driver.js 的文件 ==')
found = False
for dirpath, _, files in os.walk(ROOT):
    if '.workbuddy' in dirpath:
        continue
    for name in files:
        if not name.endswith('.js'):
            continue
        p = os.path.join(dirpath, name)
        text = io.open(p, encoding='utf-8').read()
        if "api/driver.js" in text and 'api' + os.sep + 'driver.js' not in p:
            print('  ' + p.replace(ROOT + os.sep, ''))
            found = True
if not found:
    print('  无')
