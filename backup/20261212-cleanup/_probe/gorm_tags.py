"""补 GORM 列映射：字段改成 Staff* 后，SQL 仍返回 driver_id / driver_name 别名。"""
import io

ADMIN = '/home/hp/go-admin/backend/app/biz/dto/admin_dto.go'
DASH = '/home/hp/go-admin/backend/app/biz/dto/staff_dashboard_dto.go'


def patch(path, jobs):
    s = io.open(path, encoding='utf-8').read()
    for old, new in jobs:
        n = s.count(old)
        if n != 1:
            raise SystemExit('FAIL %s matched %d: %r' % (path, n, old[:100]))
        s = s.replace(old, new)
    io.open(path, 'w', encoding='utf-8').write(s)
    print('ok', path.split('/')[-1])


patch(ADMIN, [
    # 列表行：SQL 返回 biz_order.driver_id，字段名已是 StaffId，必须显式指定列
    ('''	StaffId    int64      `json:"staffId"`
	Status      int        `json:"status"`''',
     '''	StaffId    int64      `json:"staffId" gorm:"column:driver_id"`
	Status      int        `json:"status"`'''),
    # 列表行：子查询别名 driver_name
    ('''	StaffName string `json:"staffName"` // 回收人员：sys_user.nick_name（空则回退 username）''',
     '''	StaffName string `json:"staffName" gorm:"column:driver_name"` // 回收人员：sys_user.nick_name（空则回退 username）'''),
    # 统计：weightSQL 直接 SELECT o.driver_id
    ('''	StaffId int64           `json:"staffId"`
	StatDay  string          `json:"day"`''',
     '''	StaffId int64           `json:"staffId" gorm:"column:driver_id"`
	StatDay  string          `json:"day"`'''),
])

patch(DASH, [
    ('''	StaffName string    `json:"staffName"`''',
     '''	StaffName string    `json:"staffName" gorm:"column:driver_name"`'''),
])
