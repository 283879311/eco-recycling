#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""乡镇比对加后缀归一化：站点档案的「海湾旅游区」与天地图返回的「海湾镇」是同一地点。"""
import io
import os
import sys

P = "/home/hp/go-admin/web/src/views/biz/setting/community.vue"
s = io.open(P, encoding="utf-8").read()

OLD = '''    // 只有表单已选区域时才比对：没选区域就不该硬塞一个提示
    const town = nameOf(formTowns.list, form.model.townId)
    const county = nameOf(formCounties.list, form.model.countyId)
    if (town && addr?.town && addr.town !== town) {
      geoWarn.value = `该坐标落在「${addr.town}」，与所选乡镇「${town}」不一致，请确认是否选错点`
    } else if (!town && county && addr?.district && addr.district !== county) {
      geoWarn.value = `该坐标落在「${addr.district}」，与所选区县「${county}」不一致，请确认是否选错点`
    }'''

NEW = '''    // 只有表单已选区域时才比对：没选区域就不该硬塞一个提示
    const town = nameOf(formTowns.list, form.model.townId)
    const county = nameOf(formCounties.list, form.model.countyId)
    if (town && addr?.town && !sameAdminName(addr.town, town)) {
      geoWarn.value = `该坐标落在「${addr.town}」，与所选乡镇「${town}」不一致，请确认是否选错点`
    } else if (!town && county && addr?.district && !sameAdminName(addr.district, county)) {
      geoWarn.value = `该坐标落在「${addr.district}」，与所选区县「${county}」不一致，请确认是否选错点`
    }'''

HELPER = '''/**
 * 比较两个行政区名是否指同一个地方。
 *
 * 不能直接用 ===：站点档案按行政区维护（「海湾旅游区」），天地图逆编码返回的
 * 是它自己的命名（「海湾镇」），同一个地点两种叫法，直接比会天天误报。
 * 去掉「街道/镇/乡/旅游区/开发区/区/县」这类后缀后，再判断是否互相包含。
 */
const stripAdminSuffix = (name: string) =>
  name.replace(/(旅游区|开发区|新区|街道|镇|乡|区|县)$/, '')

const sameAdminName = (a: string, b: string) => {
  if (!a || !b) return true
  if (a === b) return true
  const x = stripAdminSuffix(a)
  const y = stripAdminSuffix(b)
  return !!x && !!y && (x.includes(y) || y.includes(x))
}

const openMapPicker = () => {'''

for old, new in [(OLD, NEW), ('const openMapPicker = () => {', HELPER)]:
    n = s.count(old)
    if n != 1:
        print("FAIL 片段出现 %d 次：%s" % (n, old[:100]))
        sys.exit(1)
    s = s.replace(old, new, 1)

io.open(P, "w", encoding="utf-8", newline="\n").write(s)
print("PATCHED sameAdminName")
