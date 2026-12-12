#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""反查地址只在详细地址为空时回填：不覆盖人工录入的门牌号。"""
import io
import sys

P = "/home/hp/go-admin/web/src/views/biz/setting/community.vue"
s = io.open(P, encoding="utf-8").read()

OLD = '''    const addr = res.data
    if (addr?.address) {
      form.model.address = addr.address
    }'''
NEW = '''    const addr = res.data
    // 只在地址为空时回填：已有地址往往是人工核过的门牌号（如「海马路1号」），
    // 用天地图的 POI 名覆盖掉反而是退步，用户想换可以手动改。
    if (addr?.address && !form.model.address.trim()) {
      form.model.address = addr.address
    }'''

if s.count(OLD) != 1:
    print("FAIL 片段出现 %d 次" % s.count(OLD))
    sys.exit(1)
s = s.replace(OLD, NEW)
io.open(P, "w", encoding="utf-8", newline="\n").write(s)
print("PATCHED address guard")
