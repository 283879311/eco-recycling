#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""把作业回溯页的「收运轨迹」地图挪到时间线下方（页面最底部）。

改前顺序：订单信息 -> 收运轨迹(地图) -> 收运时间线
改后顺序：订单信息 -> 收运时间线 -> 收运轨迹(地图)

地图缩到 240px（组件默认值里改），不再占半屏；时间线是运营实际在逐条核对的内容，
放前面才符合阅读顺序，轨迹图退到底部当辅证。
"""
import io
import sys

PATH = '/home/hp/go-admin/web/src/views/biz/trace/index.vue'

OLD = """      <el-divider content-position="left">{{ $t('biz.trace.track') }}</el-divider>

      <OrderTrackMap ref="trackMapRef" :events="events" />

      <el-divider content-position="left">{{ $t('biz.trace.timeline') }}</el-divider>

      <OrderTimeline :events="events" card locate-mode="inline" @locate="onLocate" />"""

NEW = """      <el-divider content-position="left">{{ $t('biz.trace.timeline') }}</el-divider>

      <OrderTimeline :events="events" card locate-mode="inline" @locate="onLocate" />

      <el-divider content-position="left">{{ $t('biz.trace.track') }}</el-divider>

      <OrderTrackMap ref="trackMapRef" :events="events" />"""

with io.open(PATH, encoding='utf-8') as f:
    src = f.read()

if NEW in src and OLD not in src:
    print('已经是目标顺序，无需修改')
    sys.exit(0)

if OLD not in src:
    print('!! 未匹配到模板段落，未做任何修改')
    sys.exit(1)

src = src.replace(OLD, NEW, 1)
with io.open(PATH, 'w', encoding='utf-8') as f:
    f.write(src)
print('OK: 地图已挪到时间线下方')
