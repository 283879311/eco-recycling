#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""天地图地图选点：前端改动（API + 站点表单接入）。"""
import io
import os
import shutil
import sys

BASE = "/home/hp/go-admin/web"
STAMP = "20261202-2355"


def backup(path):
    b = path + ".bak-" + STAMP
    if not os.path.exists(b):
        shutil.copy2(path, b)
        print("  backup ->", os.path.basename(b))


def edit(path, pairs):
    full = os.path.join(BASE, path)
    s = io.open(full, encoding="utf-8").read()
    for old, new in pairs:
        n = s.count(old)
        if n != 1:
            print("FAIL %s: 片段出现 %d 次（要求 1 次）：\n%s" % (path, n, old[:200]))
            sys.exit(1)
        s = s.replace(old, new)
    backup(full)
    io.open(full, "w", encoding="utf-8", newline="\n").write(s)
    print("patched", path)


# ------------------------------------------------------- 1. api/bizSetting.ts
API_APPEND = '''

/* ------------------------------------------------------------------ *
 * 地图选点（天地图）
 *
 * 坐标口径：geo-search / geo-reverse 的 lng/lat 都是**天地图坐标系
 * （CGCS2000 ≈ WGS84）**，而库里 biz_community.lng/lat 存的是 GCJ-02
 * （与小程序 wx.getLocation 同口径，附近站点按它算距离）。两者在上海一带
 * 相差约 500 米：入库前用 utils/coord 的 wgs84ToGcj02 转，回显地图前用
 * gcj02ToWgs84 转回去，漏了任何一边都会整体错位。
 * ------------------------------------------------------------------ */

export interface GeoPlace {
  name: string
  address: string
  lng: number
  lat: number
}

export interface GeoConfig {
  /** 浏览器端 tk；为空说明后台没配 extend.tianditu.browserKey，选点不可用 */
  tk: string
  enabled: boolean
  center: { lng: number, lat: number }
}

export interface GeoReverseResult {
  address: string
  district: string
  /** 乡镇/街道，用于校验坐标是否落在表单所选区域 */
  town: string
  adcode: string
  source: string
}

/** 地图选点配置（下发浏览器端 tk，服务端 tk 不会出现在响应里） */
export function getGeoConfig() {
  return request<ApiResponse<GeoConfig>>({
    url: '/api/v1/biz-community/geo-config',
    method: 'get'
  })
}

/** 按关键词搜地点；关键词建议拼上区县/乡镇，否则容易命中外地同名点 */
export function geoSearch(params: { keyword: string, bound?: string }) {
  return request<ApiResponse<GeoPlace[]>>({
    url: '/api/v1/biz-community/geo-search',
    method: 'get',
    params
  })
}

/** 坐标反查地址（lng/lat 传天地图坐标系 WGS84，不是 GCJ-02） */
export function geoReverse(lng: number, lat: number) {
  return request<ApiResponse<GeoReverseResult>>({
    url: '/api/v1/biz-community/geo-reverse',
    method: 'get',
    params: { lng, lat }
  })
}
'''

p = os.path.join(BASE, "src/api/bizSetting.ts")
s = io.open(p, encoding="utf-8").read()
if "getGeoConfig" in s:
    print("SKIP api: 已存在")
else:
    backup(p)
    io.open(p, "w", encoding="utf-8", newline="\n").write(s + API_APPEND)
    print("appended src/api/bizSetting.ts")

# ------------------------------------------------- 2. community.vue 模板改造
edit("src/views/biz/setting/community.vue", [
    # 2.1 经纬度行：两个数字框 + 地图选点按钮；不一致提示单独占一行
    ('''      <el-row :gutter="16">
        <el-col :span="12">
          <el-form-item :label="$t('biz.setting.lng')" prop="lng">
            <el-input-number v-model="form.model.lng" :precision="7" :controls="false" />
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item :label="$t('biz.setting.lat')" prop="lat">
            <el-input-number v-model="form.model.lat" :precision="7" :controls="false" />
          </el-form-item>
        </el-col>
      </el-row>''',
     '''      <el-row :gutter="16">
        <el-col :span="7">
          <el-form-item :label="$t('biz.setting.lng')" prop="lng">
            <el-input-number v-model="form.model.lng" :precision="7" :controls="false" />
          </el-form-item>
        </el-col>
        <el-col :span="7">
          <el-form-item :label="$t('biz.setting.lat')" prop="lat">
            <el-input-number v-model="form.model.lat" :precision="7" :controls="false" />
          </el-form-item>
        </el-col>
        <el-col :span="10">
          <el-form-item label-width="0">
            <el-button @click="openMapPicker">地图选点</el-button>
            <span class="geo-hint">点地图或搜索地点，自动回填经纬度</span>
          </el-form-item>
        </el-col>
      </el-row>

      <!-- 坐标与所选区域不一致时提示：站点区域填错会让附近站点和统计整体偏掉 -->
      <el-form-item v-if="geoWarn" label-width="0">
        <span style="color: var(--el-color-warning); font-size: 12px">{{ geoWarn }}</span>
      </el-form-item>'''),

    # 2.2 弹窗结束后挂载地图选点组件
    ('''    <template #footer>
      <el-button @click="form.close">{{ $t('common.dialogCancel') }}</el-button>
      <el-button type="primary" :loading="form.submitting" @click="form.submit">
        {{ $t('common.dialogConfirm') }}
      </el-button>
    </template>
  </el-dialog>
</template>''',
     '''    <template #footer>
      <el-button @click="form.close">{{ $t('common.dialogCancel') }}</el-button>
      <el-button type="primary" :loading="form.submitting" @click="form.submit">
        {{ $t('common.dialogConfirm') }}
      </el-button>
    </template>
  </el-dialog>

  <MapPicker
    v-model="mapVisible"
    :center="mapCenter"
    :keyword-hint="mapKeywordHint"
    @confirm="onMapConfirm"
  />
</template>'''),
])

# ------------------------------------------------------ 3. community.vue 脚本
edit("src/views/biz/setting/community.vue", [
    # 3.1 导入
    ('''import ProTable from '@/components/ProTable/index.vue'
import { useTable, useForm, useRemove } from '@/composables'

import {
  addCommunity,
  delCommunity,
  getCommunity,
  getRegionOptions,
  listCommunity,
  updateCommunity
} from '@/api/bizSetting\'''',
     '''import ProTable from '@/components/ProTable/index.vue'
import { useTable, useForm, useRemove } from '@/composables'
import MapPicker from '@/components/biz/MapPicker.vue'
import { gcj02ToWgs84, wgs84ToGcj02 } from '@/utils/coord'

import {
  addCommunity,
  delCommunity,
  geoReverse,
  getCommunity,
  getRegionOptions,
  listCommunity,
  updateCommunity
} from '@/api/bizSetting\''''),

    # 3.2 状态与方法，插在「弹窗打开后补齐区域选项」之前（此时 form 已定义）
    ('''/**
 * 弹窗打开后补齐区域选项。''',
     '''/* ---------------- 地图选点 ---------------- */

const mapVisible = ref(false)
/** 传给地图的初始中心，必须是天地图坐标系（由库里的 GCJ-02 转来） */
const mapCenter = ref<{ lng: number, lat: number } | null>(null)
/** 坐标落在别的乡镇/区县时的提示 */
const geoWarn = ref('')

/** 搜索上下文：带上表单已选的区县/乡镇，避免命中外地同名地点 */
const mapKeywordHint = computed(() => {
  const county = nameOf(formCounties.list, form.model.countyId)
  const town = nameOf(formTowns.list, form.model.townId)
  return [county, town].filter(Boolean).join(' ')
})

const openMapPicker = () => {
  geoWarn.value = ''
  if (form.model.lng != null && form.model.lat != null) {
    const [lng, lat] = gcj02ToWgs84(Number(form.model.lng), Number(form.model.lat))
    mapCenter.value = { lng, lat }
  } else {
    // 没有坐标时交给组件用默认中心，避免从 (0,0) 开始找
    mapCenter.value = null
  }
  mapVisible.value = true
}

/**
 * 地图确认回调。
 *
 * 入参是天地图坐标系，入库前必须转 GCJ-02；反查地址用的是**原始坐标**，
 * 后端那边也按 WGS84 处理，一来一回不重复转换。
 */
const onMapConfirm = async(p: { lng: number, lat: number }) => {
  const [lng, lat] = wgs84ToGcj02(p.lng, p.lat)
  form.model.lng = Number(lng.toFixed(7))
  form.model.lat = Number(lat.toFixed(7))
  geoWarn.value = ''
  try {
    const res = await geoReverse(p.lng, p.lat)
    const addr = res.data
    if (addr?.address) {
      form.model.address = addr.address
    }
    // 只有表单已选区域时才比对：没选区域就不该硬塞一个提示
    const town = nameOf(formTowns.list, form.model.townId)
    const county = nameOf(formCounties.list, form.model.countyId)
    if (town && addr?.town && addr.town !== town) {
      geoWarn.value = `该坐标落在「${addr.town}」，与所选乡镇「${town}」不一致，请确认是否选错点`
    } else if (!town && county && addr?.district && addr.district !== county) {
      geoWarn.value = `该坐标落在「${addr.district}」，与所选区县「${county}」不一致，请确认是否选错点`
    }
  } catch {
    // 反查地址只是便利功能，失败不影响坐标回填
  }
}

/**
 * 弹窗打开后补齐区域选项。'''),
])
print("ALL_WEB_PATCHES_DONE")
