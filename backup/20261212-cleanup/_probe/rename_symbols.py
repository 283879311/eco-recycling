"""staff 重命名：符号层批量替换（排除备份、配置绑定键、文件存储 DriverType）。"""
import os
import re
import sys

ROOT = '/home/hp/go-admin/backend'
SKIP_FILES = {
    'config/extend.go',                 # 绑定 settings.yml 的 extend.driver 键，改名会读不到配置
    'common/file_store/interface.go',   # DriverType 是存储驱动，与人员无关
}
SKIP_DIRS = {'.git', 'node_modules', '_rollback'}

# 长串必须先替换，避免被短串截断
PAIRS = [
    ('go-admin/app/driver', 'go-admin/app/staff'),
    ('InitDriverRouter', 'InitStaffRouter'),
    ('GetDriverAuthMiddleware', 'GetStaffAuthMiddleware'),
    ('GetDriverRedis', 'GetStaffRedis'),
    ('DriverKeyPrefix', 'StaffKeyPrefix'),
    ('DriverAuthInit', 'StaffAuthInit'),
    ('DriverAuditPending', 'StaffAuditPending'),
    ('DriverAuditApproved', 'StaffAuditApproved'),
    ('DriverAuditRejected', 'StaffAuditRejected'),
    ('DriverAuthorizator', 'StaffAuthorizator'),
    ('DriverUnauthorized', 'StaffUnauthorized'),
    ('DriverAuthenticator', 'StaffAuthenticator'),
    ('DriverIdentityHandler', 'StaffIdentityHandler'),
    ('DriverPayloadFunc', 'StaffPayloadFunc'),
    ('DriverDashboardService', 'StaffDashboardService'),
    ('DriverDashboardCards', 'StaffDashboardCards'),
    ('DriverDashboardScope', 'StaffDashboardScope'),
    ('DriverDashboardResp', 'StaffDashboardResp'),
    ('DriverDashboardReq', 'StaffDashboardReq'),
    ('DriverTrendItem', 'StaffTrendItem'),
    ('DriverCategoryItem', 'StaffCategoryItem'),
    ('DriverRankingItem', 'StaffRankingItem'),
    ('DriverRecentItem', 'StaffRecentItem'),
    ('DriverOptions', 'StaffOptions'),
    ('DriverOptionReq', 'StaffOptionReq'),
    ('DriverOption', 'StaffOption'),
    ('DataSourceDriver', 'DataSourceStaff'),
    ('DriverUser', 'StaffUser'),
    ('DriverLogin', 'StaffLogin'),
    ('driverUserId', 'staffUserId'),
    ('driverRedisOnce', 'staffRedisOnce'),
    ('driverRedis', 'staffRedis'),
    ('getDriverId', 'getStaffId'),
    ('DriverId', 'StaffId'),
    ('DriverName', 'StaffName'),
]


def go_files():
    for dirpath, dirnames, files in os.walk(ROOT):
        dirnames[:] = [d for d in dirnames if d not in SKIP_DIRS]
        for name in files:
            if not name.endswith('.go') or '.bak' in name:
                continue
            path = os.path.join(dirpath, name)
            if path.replace(ROOT + '/', '') in SKIP_FILES:
                continue
            yield path


counts = {old: 0 for old, _ in PAIRS}
changed = 0
for path in go_files():
    text = open(path, encoding='utf-8').read()
    orig = text
    for old, new in PAIRS:
        n = text.count(old)
        if n:
            counts[old] += n
            text = text.replace(old, new)
    if text != orig:
        open(path, 'w', encoding='utf-8').write(text)
        changed += 1

print('改动文件 %d 个' % changed)
for old, _ in PAIRS:
    if counts[old]:
        print('  %-26s ×%d' % (old, counts[old]))

# 残留检查：不该再出现大写 Driver 符号（DriverType / config 已排除）
print()
print('== 残留检查（Driver 开头标识符） ==')
left = re.compile(r'\bDriver[A-Za-z]+\b')
seen = {}
for path in go_files():
    for lineno, line in enumerate(open(path, encoding='utf-8').read().splitlines(), 1):
        for m in left.finditer(line):
            seen.setdefault(m.group(0), []).append('%s:%d' % (path.replace(ROOT + '/', ''), lineno))
for name in sorted(seen):
    locs = seen[name]
    print('  %-24s %d  %s' % (name, len(locs), ', '.join(locs[:5])))
