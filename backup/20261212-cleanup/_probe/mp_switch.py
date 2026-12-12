"""小程序切 staff：新建 api/staff.js、旧文件转发、页面 require 与调用改 staff。"""
import io
import os
import re

ROOT = r'C:\Users\tcmag\WorkBuddy\2026-11-27-13-53-29\miniprogram'
DRIVER = os.path.join(ROOT, 'api', 'driver.js')
STAFF = os.path.join(ROOT, 'api', 'staff.js')

src = io.open(DRIVER, encoding='utf-8').read()
new = src
for old, rep in [
    (' * 司机端业务 API（独立入口 /app/driver，不走 /api/v1 与后台 JWT）',
     ' * 回收人员端（staff）业务 API（独立入口 /app/staff，不走 /api/v1 与后台 JWT）'),
    ("const PREFIX = '/app/driver';", "const PREFIX = '/app/staff';"),
    (' * 保存司机自助填写的资料。', ' * 保存回收人员自助填写的资料。'),
    (' * 「强恕小区」翻译成「叶榭站停车场」。这里列出周边候选让司机自己点，',
     ' * 「强恕小区」翻译成「叶榭站停车场」。这里列出周边候选让回收人员自己点，'),
    ('/** 我的作业单列表：status 20 进行中 / 10 待开始；由后端强制按 driverId 过滤 */',
     '/** 我的作业单列表：status 20 进行中 / 10 待开始；由后端强制按 staffId 过滤 */'),
]:
    if new.count(old) != 1:
        raise SystemExit('staff.js 生成失败，未唯一匹配: %r' % old[:60])
    new = new.replace(old, rep)
io.open(STAFF, 'w', encoding='utf-8', newline='\n').write(new)
print('created api/staff.js')

# 旧文件只转发：未改到的页面引用它时也会走 /app/staff
io.open(DRIVER, 'w', encoding='utf-8', newline='\n').write(
    '''/**
 * 旧入口，保留文件名以免历史引用断掉。
 *
 * 实现已迁到 api/staff.js（PREFIX=/app/staff）。后端同时挂着 /app/driver
 * 与 /app/staff 两套前缀，所以即使有页面还 require 本文件，请求也能通。
 * 全部页面切完之后删除本文件。
 */
module.exports = require('./staff.js');
''')
print('api/driver.js -> forwarder')

PAGES = [
    'pages/index/index.js',
    'pages/history/history.js',
    'pages/workbench/workbench.js',
    'pages/load/load.js',
    'pages/settle/settle.js',
    'pages/profile/profile.js',
    'pages/audit/audit.js',
    'pages/pick-location/pick-location.js',
    'pages/manager/home/home.js',
    'pages/manager/orders/orders.js',
    'pages/manager/trace/trace.js',
]

changed = 0
for rel in PAGES:
    path = os.path.join(ROOT, rel.replace('/', os.sep))
    s = io.open(path, encoding='utf-8').read()
    orig = s
    s2, n_req = re.subn(r"require\('([^']*)api/driver\.js'\)", r"require('\1api/staff.js')", s)
    s2, n_call = re.subn(r'\bdriver\.', 'staff.', s2)
    s2, n_decl = re.subn(r'\bconst driver =', 'const staff =', s2)
    if s2 != orig:
        io.open(path, 'w', encoding='utf-8', newline='\n').write(s2)
        changed += 1
        print('ok %-34s require=%d decl=%d call=%d' % (rel, n_req, n_decl, n_call))
    else:
        print('-- %-34s 无改动' % rel)
print('changed pages:', changed)

# 工具模块的硬编码路径
for rel, old, rep in [
    ('utils/location.js', "'/app/driver/location/reverse'", "'/app/staff/location/reverse'"),
    ('utils/upload.js', "config.baseURL + '/app/driver/upload'", "config.baseURL + '/app/staff/upload'"),
]:
    path = os.path.join(ROOT, rel.replace('/', os.sep))
    s = io.open(path, encoding='utf-8').read()
    if s.count(old) != 1:
        raise SystemExit('FAIL %s: %r matched %d' % (rel, old, s.count(old)))
    io.open(path, 'w', encoding='utf-8', newline='\n').write(s.replace(old, rep))
    print('ok', rel)
