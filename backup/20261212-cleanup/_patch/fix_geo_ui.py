#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""修正：① 搜索结果面板被天地图容器遮盖 ② 搜索关键词拼乡镇反而降低命中率。"""
import io
import os
import sys

BASE = "/home/hp/go-admin/web"


def edit(path, pairs):
    full = os.path.join(BASE, path)
    s = io.open(full, encoding="utf-8").read()
    for old, new in pairs:
        n = s.count(old)
        if n != 1:
            print("FAIL %s: 片段出现 %d 次：\n%s" % (path, n, old[:160]))
            sys.exit(1)
        s = s.replace(old, new)
    io.open(full, "w", encoding="utf-8", newline="\n").write(s)
    print("patched", path)


# 1. 地图容器会创建自己的层叠上下文，兄弟浮层必须显式抬高 z-index
edit("src/components/biz/MapPicker.vue", [(
    '''.map-picker__map {
  width: 100%;
  height: 460px;
  background: var(--el-fill-color-light);
}''',
    '''.map-picker__map {
  /* 天地图会给内部容器很高的 z-index，这里把地图压回 0 层，
     否则搜索结果列表、加载态这些兄弟浮层会被地图整块盖住 */
  position: relative;
  z-index: 0;
  width: 100%;
  height: 460px;
  background: var(--el-fill-color-light);
}'''), (
    '''.map-picker__mask {
  position: absolute;
  inset: 0;''',
    '''.map-picker__mask {
  position: absolute;
  z-index: 20;
  inset: 0;'''), (
    '''.map-picker__results {
  position: absolute;
  top: 8px;''',
    '''.map-picker__results {
  position: absolute;
  z-index: 20;
  top: 8px;'''), (
    '''.map-picker__loading {
  position: absolute;
  top: 50%;''',
    '''.map-picker__loading {
  position: absolute;
  z-index: 20;
  top: 50%;''')])

# 2. 关键词只拼到区县
edit("src/views/biz/setting/community.vue", [(
    '''/** 搜索上下文：带上表单已选的区县/乡镇，避免命中外地同名地点 */
const mapKeywordHint = computed(() => {
  const county = nameOf(formCounties.list, form.model.countyId)
  const town = nameOf(formTowns.list, form.model.townId)
  return [county, town].filter(Boolean).join(' ')
})''',
    '''/**
 * 搜索上下文：只拼到区县，不拼乡镇。
 *
 * 实测过：搜「阳光海岸 奉贤区」第一条就是目标；再加一个乡镇变成
 * 「阳光海岸 奉贤区 海湾旅游区」，天地图会按多词匹配，第一条反而跳到
 * 奉城镇一个带「奉贤旅游」字样的 POI。关键词不是越多越准。
 */
const mapKeywordHint = computed(() => nameOf(formCounties.list, form.model.countyId))'''), (
    '''            <span class="geo-hint">点地图或搜索地点，自动回填经纬度</span>''',
    '''            <span class="geo-hint">或直接在图上点选</span>''')])
print("FIX_DONE")
