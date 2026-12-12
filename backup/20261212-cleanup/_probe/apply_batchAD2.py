# -*- coding: utf-8 -*-
import io, sys

ROOT = '/home/hp/go-admin'

def read(path):
    with io.open(path, 'r', encoding='utf-8') as f:
        return f.read()

def write(path, text):
    with io.open(path, 'w', encoding='utf-8', newline='\n') as f:
        f.write(text)

def cut(text, start, end, label):
    i = text.find(start)
    if i < 0:
        sys.exit('NOT FOUND start: ' + label)
    j = text.find(end, i)
    if j < 0:
        sys.exit('NOT FOUND end: ' + label)
    return text[:i] + text[j:]

def replace(text, old, new, label):
    if old not in text:
        sys.exit('NOT FOUND: ' + label)
    return text.replace(old, new, 1)

# 1. 回溯页：去掉「后台补录」标签，统一显示回收员打卡
p = ROOT + '/web/src/views/biz/trace/index.vue'
s = read(p)
s = replace(s,
            '              <el-tag v-if="event.dataSource === 1" type="warning" size="small">\n'
            "                {{ $t('biz.trace.dataSourceAdmin') }}\n"
            '              </el-tag>\n'
            "              <el-tag v-else size=\"small\">{{ $t('biz.trace.dataSourceDriver') }}</el-tag>",
            "              <el-tag size=\"small\">{{ $t('biz.trace.dataSourceDriver') }}</el-tag>",
            'trace dataSource tags')
write(p, s)

# 2. 统计页：移除「补录时间差」tab 及相关数据
p = ROOT + '/web/src/views/biz/stat/index.vue'
s = read(p)
s = cut(s, '        <el-tab-pane :label="$t(\'biz.stat.tabAudit\')" name="audit">',
        '      </el-tabs>', 'stat audit tab')
s = replace(s, "const data = reactive<BizStatResp>({ weight: [], goods: [], district: [], auditLag: [] })",
            "const data = reactive<BizStatResp>({ weight: [], goods: [], district: [] })", 'stat data init')
s = replace(s, "    data.auditLag = resp.auditLag || []\n", '', 'stat audit assign 1')
s = replace(s, "    data.auditLag = []\n", '', 'stat audit assign 2')
write(p, s)

# 3. 语言包：清理补录相关键
for path, zh in [(ROOT + '/web/src/lang/zh-CN/biz.ts', True), (ROOT + '/web/src/lang/en-US/biz.ts', False)]:
    s = read(path)
    if zh:
        s = replace(s, "    dataSourceAdmin: '后台补录',\n", '', 'zh dataSourceAdmin')
        s = replace(s, "    tabAudit: '补录时间差',\n", '', 'zh tabAudit')
        s = replace(s, "    recordId: '记录ID',\n", '', 'zh recordId')
        s = replace(s, "    lagMin: '时间差(分钟)',\n", '', 'zh lagMin')
    else:
        s = replace(s, "    dataSourceAdmin: 'Admin backfill',\n", '', 'en dataSourceAdmin')
        s = replace(s, "    tabAudit: 'Backfill delay',\n", '', 'en tabAudit')
        s = replace(s, "    recordId: 'Record ID',\n", '', 'en recordId')
        s = replace(s, "    lagMin: 'Delay (min)',\n", '', 'en lagMin')
    write(path, s)

# 4. API 注释与类型：auditLag 字段仅前端不再使用，删掉类型字段与注释里的补录字样
p = ROOT + '/web/src/api/bizOrder.ts'
s = read(p)
s = replace(s, "/** 统计汇总（三口径 + 补录时间差） */", "/** 统计汇总（总重 / 货物 / 区域三口径） */", 'stat api comment')
s = replace(s, "  auditLag?: { id?: number, lagMin?: number }[]\n", '', 'BizStatResp auditLag')
write(p, s)

print('apply_batchAD2 OK')
