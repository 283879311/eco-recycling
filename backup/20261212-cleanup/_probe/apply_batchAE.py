import io

BASE = '/home/hp/go-admin/'


def patch(rel, pairs):
    path = BASE + rel
    with io.open(path, encoding='utf-8') as f:
        s = f.read()
    for old, new in pairs:
        n = s.count(old)
        if n != 1:
            raise SystemExit('FAIL %s: expected 1 match, got %d for %r' % (rel, n, old[:70]))
        s = s.replace(old, new)
    with io.open(path, 'w', encoding='utf-8', newline='') as f:
        f.write(s)
    print('OK', rel)


# 1. 后台录单：未填收运时间时取当前时间
patch('backend/app/biz/service/order_service.go', [(
    '\to := &models.BizOrder{\n\t\tDriverId:    driverId,',
    '\t// 后台录单未填收运时间时，默认当前时间落库。\n'
    '\tif appointTime == nil {\n'
    '\t\tt := now()\n'
    '\t\tappointTime = &t\n'
    '\t}\n'
    '\to := &models.BizOrder{\n\t\tDriverId:    driverId,'
)])

# 2. 编辑：清空收运时间时不覆盖原值
patch('backend/app/biz/service/admin_service.go', [(
    '\tupdates := map[string]interface{}{\n'
    '\t\t"driver_id": req.DriverId, "source": req.Source, "status": req.Status,\n'
    '\t\t"plan_address": req.PlanAddress, "plan_lng": req.PlanLng, "plan_lat": req.PlanLat,\n'
    '\t\t"appoint_time": req.AppointTime, "goods_desc": req.GoodsDesc, "remark": req.Remark,\n'
    '\t\t"images": images, "total_weight": req.TotalWeight, "update_by": op.UserId,\n'
    '\t}\n',
    '\tupdates := map[string]interface{}{\n'
    '\t\t"driver_id": req.DriverId, "source": req.Source, "status": req.Status,\n'
    '\t\t"plan_address": req.PlanAddress, "plan_lng": req.PlanLng, "plan_lat": req.PlanLat,\n'
    '\t\t"goods_desc": req.GoodsDesc, "remark": req.Remark,\n'
    '\t\t"images": images, "total_weight": req.TotalWeight, "update_by": op.UserId,\n'
    '\t}\n'
    '\t// 收运时间清空时不覆盖原值：只有手动录入了新时间才更新。\n'
    '\tif req.AppointTime != nil {\n'
    '\t\tupdates["appoint_time"] = req.AppointTime\n'
    '\t}\n'
)])

# 3. 前端：预填当前时间 + 提交时空值归一（清空 => 不发该字段）
patch('web/src/views/biz/order/form.vue', [
    ('const rules = computed<FormRules>(() => ({',
     '// 新建弹窗默认预填当前时间，格式与 el-date-picker 的 value-format 一致。\n'
     'const currentDateTime = (): string => {\n'
     '  const d = new Date()\n'
     "  const pad = (n: number): string => String(n).padStart(2, '0')\n"
     '  const offset = -d.getTimezoneOffset()\n'
     "  const sign = offset >= 0 ? '+' : '-'\n"
     '  const zone = `${sign}${pad(Math.floor(Math.abs(offset) / 60))}:${pad(Math.abs(offset) % 60)}`\n'
     '  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}${zone}`\n'
     '}\n\n'
     'const rules = computed<FormRules>(() => ({'),
    ('    appointTime: undefined,', '    appointTime: currentDateTime(),'),
    ('    add: addBizOrder,\n'
     '    update: (model: BizOrderForm) => updateBizOrder(model.id as number, model)',
     '    add: (model: BizOrderForm) => addBizOrder({ ...model, appointTime: model.appointTime || undefined }),\n'
     '    update: (model: BizOrderForm) => updateBizOrder(model.id as number, {\n'
     '      ...model,\n'
     '      appointTime: model.appointTime || undefined\n'
     '    })'),
])

# 4. 文案：作业时间 -> 收运时间
patch('web/src/lang/zh-CN/biz.ts', [
    ("    appointTime: '作业时间',", "    appointTime: '收运时间',"),
    ("    timeline: '作业时间线',", "    timeline: '收运时间线',"),
])
patch('web/src/lang/en-US/biz.ts', [
    ("    appointTime: 'Appointment',", "    appointTime: 'Collection time',"),
    ("    timeline: 'Timeline',", "    timeline: 'Collection timeline',"),
])
