# -*- coding: utf-8 -*-
import io, os, sys

ROOT = '/home/hp/go-admin'

def read(path):
    with io.open(path, 'r', encoding='utf-8') as f:
        return f.read()

def write(path, text):
    with io.open(path, 'w', encoding='utf-8', newline='\n') as f:
        f.write(text)

def cut(text, start, end, label, required=True):
    i = text.find(start)
    if i < 0:
        if required:
            sys.exit('NOT FOUND start: ' + label)
        return text
    j = text.find(end, i)
    if j < 0:
        if required:
            sys.exit('NOT FOUND end: ' + label)
        return text
    return text[:i] + text[j:]

def replace(text, old, new, label, required=True):
    if old not in text:
        if required:
            sys.exit('NOT FOUND: ' + label)
        return text
    return text.replace(old, new, 1)

# ---------- 1. 状态文案：已回场 -> 已完成 ----------
p = ROOT + '/web/src/lang/zh-CN/biz.ts'
s = read(p)
s = replace(s, "statusSettled: '已回场'", "statusSettled: '已完成'", 'zh statusSettled')
write(p, s)

p = ROOT + '/web/src/lang/en-US/biz.ts'
s = read(p)
s = replace(s, "statusSettled: 'Returned'", "statusSettled: 'Completed'", 'en statusSettled')
write(p, s)

# ---------- 2. 移除补录语言段（order.supply 与顶层 supply） ----------
p = ROOT + '/web/src/lang/zh-CN/biz.ts'
s = read(p)
s = cut(s, "    supply: '补录',\n", "    trace: '查看详细',", 'zh order.supply')
s = cut(s, "  supply: {\n", "  trace: {\n", 'zh top supply')
write(p, s)

p = ROOT + '/web/src/lang/en-US/biz.ts'
s = read(p)
s = cut(s, "    supply: 'Backfill',\n", "    trace: 'Details',", 'en order.supply')
s = cut(s, "  supply: {\n", "  trace: {\n", 'en top supply')
write(p, s)

# ---------- 3. 回收单列表：移除补录入口/弹窗/引用 ----------
p = ROOT + '/web/src/views/biz/order/index.vue'
s = read(p)
s = replace(s, "              <el-dropdown-item command=\"supply\">{{ $t('biz.order.supply') }}</el-dropdown-item>\n", '', 'supply dropdown item')
s = replace(s, '    <SupplyDialog ref="supplyRef" @success="table.getList()" />\n', '', 'supply dialog render')
s = replace(s, "import SupplyDialog from '../supply/index.vue'\n", '', 'supply import')
s = replace(s, "  if (cmd === 'supply') supplyRef.value?.open(row)\n", '', 'supply command branch')
s = replace(s, "const supplyRef = ref<{ open: (row: BizOrderItem) => void }>()\n", '', 'supplyRef')
write(p, s)

# ---------- 4. bizOrder.ts：移除补录类型与函数 ----------
p = ROOT + '/web/src/api/bizOrder.ts'
s = read(p)
s = cut(s, "/** 补录装车（对应 Go dto.AdminLoadReq） */\n", "/** 回溯时间线事件（对应 Go dto.TraceEvent） */\n", 'supply types')
s = cut(s, "/** 补录装车 */\n", "/** 统计汇总（三口径 + 补录时间差） */\n", 'supply funcs')
write(p, s)

# ---------- 5. 后端：移除补录路由 ----------
p = ROOT + '/backend/app/biz/router/biz_router.go'
s = read(p)
s = replace(s, "\t\torder.POST(\"/load-record\", api.LoadRecord)\n", '', 'route load-record')
s = replace(s, "\t\torder.POST(\"/settle-record\", api.SettleRecord)\n", '', 'route settle-record')
s = replace(s, '// 作业单：台账 / 录单 / 补录 / 回溯', '// 作业单：台账 / 录单 / 回溯', 'router comment')
write(p, s)

# ---------- 6. 后端：移除补录 handler ----------
p = ROOT + '/backend/app/biz/apis/admin_api.go'
s = read(p)
s = cut(s, '// LoadRecord 后台补录装车', '// Trace 回溯时间线', 'admin handlers')
s = replace(s, '// AdminOrderApi 后台作业单接口（录单 / 台账 / 补录 / 回溯）', '// AdminOrderApi 后台作业单接口（录单 / 台账 / 回溯）', 'api comment')
s = replace(s, '// DriverOptions 司机远程搜索（录单/补录共用）', '// DriverOptions 回收人员远程搜索（录单共用）', 'driveroptions comment')
write(p, s)

# ---------- 7. 后端：移除补录 DTO ----------
p = ROOT + '/backend/app/biz/dto/admin_dto.go'
s = read(p)
s = cut(s, '// AdminLoadReq 后台补录装车', '// DriverOptionReq 后台司机指派下拉', 'admin load/settle dto')
write(p, s)

# ---------- 8. 后端：移除补录 Service 包装 ----------
p = ROOT + '/backend/app/biz/service/admin_service.go'
s = read(p)
s = cut(s, '// LoadByAdmin 后台补录装车', '// UpdateOrderStatus 回收单列表手动改状态', 'admin load/settle service')
write(p, s)

# ---------- 9. 删除补录弹窗文件 ----------
supply_dir = ROOT + '/web/src/views/biz/supply'
if os.path.isdir(supply_dir):
    for f in os.listdir(supply_dir):
        os.remove(os.path.join(supply_dir, f))
    os.rmdir(supply_dir)

print('apply_batchAD OK')
