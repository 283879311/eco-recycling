from pathlib import Path

ROOT = Path('/home/hp/go-admin')


def patch(rel, pairs):
    p = ROOT / rel
    s = p.read_text(encoding='utf-8')
    for old, new in pairs:
        if old not in s:
            raise SystemExit('MISS in %s: %r' % (rel, old))
        s = s.replace(old, new)
    p.write_text(s, encoding='utf-8', newline='\n')
    print('patched', rel)


patch('backend/app/biz/service/staff_service.go', [
    ('BizStaff 站点员工（司机/工作人员）维护。', 'BizStaff 站点员工（回收员/工作人员）维护。'),
    ("// 人员不另建表：员工就是 sys_user 中 role_id 指向 role_key='driver' 的账号，",
     "// 人员不另建表：员工就是 sys_user 中 role_id 指向 role_key='recycler' 的账号，"),
    ('// 司机端登录（DriverAuthenticator）也正是按这个关系判定身份。这里只提供',
     '// 回收员端登录（DriverAuthenticator）也正是按这个关系判定身份。这里只提供'),
    ('//  4. 状态切换即停用/启用：停用后司机端登录立刻失效（DriverAuthenticator 校验 status）。',
     '//  4. 状态切换即停用/启用：停用后回收员端登录立刻失效（DriverAuthenticator 校验 status）。'),
    ('// DriverRoleKey 员工角色标识，与司机端 DriverAuthenticator 使用同一常量语义。\nconst DriverRoleKey = "driver"',
     '// RecyclerRoleKey 回收员角色标识，与小程序端 DriverAuthenticator 使用同一常量语义。\nconst RecyclerRoleKey = "recycler"'),
    ('// driverRoleId 读取员工角色 id。', '// recyclerRoleId 读取回收员角色 id。'),
    ('func (e *BizStaff) driverRoleId()', 'func (e *BizStaff) recyclerRoleId()'),
    ('DriverRoleKey)', 'RecyclerRoleKey)'),
    ('e.driverRoleId()', 'e.recyclerRoleId()'),
    ('未找到「站点员工」角色（role_key=driver）', '未找到「回收员」角色（role_key=recycler）'),
    ('// UpdateStatus 行内开关：2 正常 / 1 停用。停用后该员工无法再登录司机端。',
     '// UpdateStatus 行内开关：2 正常 / 1 停用。停用后该员工无法再登录回收员端。'),
])

patch('backend/common/middleware/handler/driver_auth_handler.go', [
    ("// DriverUser 司机登录用户（复用 sys_user，按 role_key='driver' 过滤）",
     "// DriverUser 回收员登录用户（复用 sys_user，按 role_key='recycler' 过滤）"),
    ('// DriverPayloadFunc 只放司机身份相关 claim，隔离后台 role/datascope',
     '// DriverPayloadFunc 只放回收员身份相关 claim，隔离后台 role/datascope'),
    ("// DriverAuthenticator 校验 sys_user（status='2'）+ join sys_role（role_key='driver'）",
     "// DriverAuthenticator 校验 sys_user（status='2'）+ join sys_role（role_key='recycler'）"),
    ("r.role_key = 'driver'", "r.role_key = 'recycler'"),
    ('"司机登录已失效，请重新登录"', '"回收员登录已失效，请重新登录"'),
])

patch('backend/app/biz/dto/staff_dto.go', [
    ("// 「站点员工」角色（role_key='driver'）的账号。role_key='driver' 的过滤在",
     "// 「回收员」角色（role_key='recycler'）的账号。role_key='recycler' 的过滤在"),
])

patch('web/src/views/biz/order/index.vue', [
    ('v-permisaction="[\'admin:bizOrder:add\']" link type="primary" @click="formRef?.openEdit(row)"',
     'v-permisaction="[\'admin:bizOrder:edit\']" link type="primary" @click="formRef?.openEdit(row)"'),
])

patch('web/src/lang/zh-CN/biz.ts', [
    ("source4: '司机自建'", "source4: '回收员自建'"),
    ("ruleDriver: '请选择司机'", "ruleDriver: '请选择回收员'"),
    ("dataSourceDriver: '司机打卡'", "dataSourceDriver: '回收员打卡'"),
])

patch('web/src/lang/en-US/biz.ts', [
    ("source4: 'Driver created'", "source4: 'Collector created'"),
    ("ruleDriver: 'Select a driver'", "ruleDriver: 'Select a collector'"),
    ("dataSourceDriver: 'Driver clock-in'", "dataSourceDriver: 'Collector clock-in'"),
])

patch('miniprogram/pages/index/index.wxml', [
    ('司机登录', '回收员登录'),
    ('使用 go-admin 司机账号登录（需具备 driver 角色）', '使用回收员账号登录（需具备 recycler 角色）'),
    ('（自动生成司机自建单）', '（自动生成回收员自建单）'),
])

patch('miniprogram/pages/index/index.json', [
    ('司机作业', '回收员作业'),
])

patch('miniprogram/pages/index/index.js', [
    ("4: '司机自建'", "4: '回收员自建'"),
])

patch('miniprogram/pages/history/history.wxml', [
    ('司机自建单', '回收员自建单'),
])

patch('miniprogram/pages/load/load.wxml', [
    ('司机自建单', '回收员自建单'),
])

print('batch AB source patch done')
