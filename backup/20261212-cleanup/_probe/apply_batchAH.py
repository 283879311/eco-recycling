import io

BASE = '/home/hp/go-admin/'


def patch(rel, pairs):
    path = BASE + rel
    with io.open(path, encoding='utf-8', newline='') as f:
        s = f.read()
    for old, new in pairs:
        n = s.count(old)
        if n != 1:
            raise SystemExit('FAIL %s: expected 1 match, got %d for %r' % (rel, n, old[:80]))
        s = s.replace(old, new)
    with io.open(path, 'w', encoding='utf-8', newline='') as f:
        f.write(s)
    print('OK', rel)


# 1. DTO：回溯响应带回收员名称
patch('backend/app/biz/dto/admin_dto.go', [(
    'type TraceResp struct {\n'
    '\tOrder    models.BizOrder              `json:"order"`\n',
    'type TraceResp struct {\n'
    '\tOrder models.BizOrder `json:"order"`\n'
    '\t// DriverName 回收员名称：昵称优先，为空回退用户名\n'
    '\tDriverName string                     `json:"driverName"`\n'
)])

# 2. Service：回溯时取回收员名称
patch('backend/app/biz/service/admin_service.go', [(
    '\treturn &dto.TraceResp{Order: order, Loads: loads, Settle: settle, Timeline: timeline}, nil\n',
    '\t// 回收员名称：昵称优先，为空回退用户名（与回收单列表口径一致）。\n'
    '\tvar driverName string\n'
    '\tif order.DriverId > 0 {\n'
    '\t\tif err := e.Orm.Raw(\n'
    '\t\t\t"SELECT COALESCE(NULLIF(nick_name, \'\'), username) FROM sys_user WHERE user_id = ? AND deleted_at = 0 LIMIT 1",\n'
    '\t\t\torder.DriverId,\n'
    '\t\t).Scan(&driverName).Error; err != nil {\n'
    '\t\t\te.Log.Errorf("trace driver name %d error: %s", order.DriverId, err)\n'
    '\t\t}\n'
    '\t}\n\n'
    '\treturn &dto.TraceResp{Order: order, DriverName: driverName, Loads: loads, Settle: settle, Timeline: timeline}, nil\n'
)])

# 3. 前端类型
patch('web/src/api/bizOrder.ts', [(
    'export interface BizTraceResp {\n'
    '  order?: Record<string, unknown>\n',
    'export interface BizTraceResp {\n'
    '  order?: Record<string, unknown>\n'
    '  /** 回收员名称（昵称，为空回退用户名） */\n'
    '  driverName?: string\n'
)])

# 4. 回溯页：标签与取值
patch('web/src/views/biz/trace/index.vue', [(
    '        <el-descriptions-item :label="$t(\'biz.order.driverId\')">{{ trace?.order?.driverId || \'-\' }}</el-descriptions-item>\n',
    '        <el-descriptions-item :label="$t(\'biz.order.driver\')">{{ trace?.driverName || \'-\' }}</el-descriptions-item>\n'
)])

# 5. 语言包：回收单段 driverId 改为死键（回溯页已改用 driver），删除；统计段保留
patch('web/src/lang/zh-CN/biz.ts', [(
    "    createStatusCancelled: '已取消',\n"
    "    driverId: '回收人员ID',\n"
    "    driver: '回收人员',\n",
    "    createStatusCancelled: '已取消',\n"
    "    driver: '回收人员',\n"
)])
patch('web/src/lang/en-US/biz.ts', [(
    "    createStatusCancelled: 'Cancelled',\n"
    "    driverId: 'Recycler ID',\n"
    "    driver: 'Recycler',\n",
    "    createStatusCancelled: 'Cancelled',\n"
    "    driver: 'Recycler',\n"
)])

# 6. 小程序地址兜底文案
patch('miniprogram/pages/index/index.wxml', [(
    "{{item.planAddress || '未填写计划小区'}}",
    "{{item.planAddress || '未填写收运地址'}}"
)])
