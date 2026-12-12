#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""给收运轨迹加「矢量 / 影像」底图切换的两个文案键。"""
import io
import sys

TARGETS = [
    ('/home/hp/go-admin/web/src/lang/zh-CN/biz.ts',
     "    mapLoading: '地图加载中…',",
     "    mapLoading: '地图加载中…',\n    mapVec: '矢量',\n    mapImg: '影像',"),
    ('/home/hp/go-admin/web/src/lang/en-US/biz.ts',
     "    mapLoading: 'Loading map…',",
     "    mapLoading: 'Loading map…',\n    mapVec: 'Map',\n    mapImg: 'Satellite',"),
]

for path, old, new in TARGETS:
    with io.open(path, encoding='utf-8') as f:
        src = f.read()
    if "mapVec:" in src:
        print(f'{path}: 已存在，跳过')
        continue
    if old not in src:
        print(f'!! {path} 未匹配到 mapLoading 行')
        sys.exit(1)
    with io.open(path, 'w', encoding='utf-8') as f:
        f.write(src.replace(old, new, 1))
    print(f'{path}: OK')
