#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""地图缩到 240px 后，表头那行说明文字太长会挤掉「矢量/影像」切换，
把「坐标为天地图坐标系（已从系统坐标 GCJ-02 转换）」这类实现细节去掉。"""
import io
import sys

TARGETS = [
    ('/home/hp/go-admin/web/src/lang/zh-CN/biz.ts',
     "    trackTip: '标记按点位序号排列，连线为收运顺序；点标记看详情。坐标为天地图坐标系（已从系统坐标 GCJ-02 转换）',",
     "    trackTip: '按点位序号排列，连线为收运顺序；点标记看详情',"),
    ('/home/hp/go-admin/web/src/lang/en-US/biz.ts',
     "    trackTip: 'Markers are ordered by point number and the line follows the collection order; click a marker for details. Coordinates use the Tianditu datum (converted from GCJ-02)',",
     "    trackTip: 'Markers follow the point order and the line shows the route; click a marker for details',"),
]

for path, old, new in TARGETS:
    with io.open(path, encoding='utf-8') as f:
        src = f.read()
    if old not in src:
        print(f'!! {path} 未匹配')
        sys.exit(1)
    with io.open(path, 'w', encoding='utf-8') as f:
        f.write(src.replace(old, new, 1))
    print(f'{path}: OK')
