<template>
  <el-dialog
    :model-value="modelValue"
    title="地图选点"
    width="880px"
    top="6vh"
    append-to-body
    destroy-on-close
    @update:model-value="onVisibleChange"
    @opened="initMap"
    @closed="destroyMap"
  >
    <div class="map-picker">
      <div class="map-picker__bar">
        <el-input
          v-model="keyword"
          placeholder="搜索站点 / 小区 / 地址，例如：阳光海岸"
          clearable
          @keyup.enter="doSearch"
        >
          <template #append>
            <el-button :loading="searching" @click="doSearch">搜索</el-button>
          </template>
        </el-input>
        <span class="map-picker__tip">也可以直接在地图上点击选点</span>
      </div>

      <div class="map-picker__body">
        <div ref="mapEl" class="map-picker__map" />

        <div v-if="loadError" class="map-picker__mask">
          <p>{{ loadError }}</p>
          <p class="sub">经纬度仍可在表单里手动填写。</p>
        </div>

        <div v-if="results.length" class="map-picker__results">
          <div class="map-picker__results-head">
            搜索结果（{{ results.length }}）
            <el-button link size="small" @click="results = []">收起</el-button>
          </div>
          <div
            v-for="(item, idx) in results"
            :key="idx"
            class="map-picker__item"
            @click="pickResult(item)"
          >
            <div class="name">{{ item.name || '未命名地点' }}</div>
            <div class="addr">{{ item.address || '—' }}</div>
          </div>
        </div>

        <div v-if="searching" class="map-picker__loading">
          <el-icon class="is-loading"><Loading /></el-icon>
          搜索中…
        </div>
      </div>

      <div class="map-picker__coord">
        <span class="label">当前选点</span>
        <span v-if="picked" class="value">
          {{ picked.lng.toFixed(6) }}, {{ picked.lat.toFixed(6) }}
          <em>（天地图坐标，保存时自动转为系统坐标）</em>
        </span>
        <span v-else class="value empty">尚未选点</span>
      </div>
    </div>

    <template #footer>
      <el-button @click="onVisibleChange(false)">取消</el-button>
      <el-button type="primary" :disabled="!picked" @click="confirm">确定</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { ElMessage } from 'element-plus'
import { Loading } from '@element-plus/icons-vue'

import { getGeoConfig, geoSearch } from '@/api/bizSetting'
import type { GeoPlace } from '@/api/bizSetting'

defineOptions({ name: 'MapPicker' })

const props = defineProps<{
  modelValue: boolean
  /** 初始中心点，**必须是天地图坐标系(WGS84)**，由调用方从 GCJ-02 转换后传入 */
  center?: { lng: number, lat: number } | null
  /** 搜索关键词上下文（如「奉贤区 海湾镇」），能显著提高命中率 */
  keywordHint?: string
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', v: boolean): void
  (e: 'confirm', v: { lng: number, lat: number }): void
}>()

const mapEl = ref<HTMLElement | null>(null)
const keyword = ref('')
const results = ref<GeoPlace[]>([])
const searching = ref(false)
const loadError = ref('')
const picked = ref<{ lng: number, lat: number } | null>(null)

let map: any = null
let marker: any = null

/**
 * 天地图 JS API 的加载。
 *
 * 这个脚本内部用 document.write 注入子脚本，但实测在页面 load 完成后动态插入
 * 是安全的（不会清空文档），所以按需加载而不是放进 index.html——否则首页会被
 * 一个只在弹窗里用到外网资源拖慢，断网时还会一直等超时。
 *
 * Promise 存在模块级变量里：多个弹窗共用同一次加载，不会重复插 script。
 */
let scriptPromise: Promise<void> | null = null

function loadTianditu(tk: string): Promise<void> {
  const w = window as any
  if (w.T) return Promise.resolve()
  if (scriptPromise) return scriptPromise

  scriptPromise = new Promise<void>((resolve, reject) => {
    const script = document.createElement('script')
    script.src = `https://api.tianditu.gov.cn/api?v=4.0&tk=${tk}`
    script.async = true
    script.onload = () => resolve()
    script.onerror = () => {
      // 允许下次重试：网络恢复后不必刷新整个页面
      scriptPromise = null
      reject(new Error('天地图脚本加载失败'))
    }
    document.head.appendChild(script)
  })
  return scriptPromise
}

function onVisibleChange(v: boolean) {
  emit('update:modelValue', v)
}

async function initMap() {
  loadError.value = ''
  results.value = []
  picked.value = null
  if (marker) {
    marker = null
  }

  try {
    const res = await getGeoConfig()
    const cfg = res.data
    if (!cfg?.enabled || !cfg.tk) {
      loadError.value = '后台尚未配置天地图浏览器端密钥（extend.tianditu.browserKey）'
      return
    }
    await loadTianditu(cfg.tk)
  } catch (e) {
    loadError.value = '天地图加载失败，请检查服务器能否访问 api.tianditu.gov.cn'
    return
  }

  if (!mapEl.value) return

  const T = (window as any).T
  const center = props.center
    ? new T.LngLat(props.center.lng, props.center.lat)
    : new T.LngLat(121.473701, 31.230416)

  map = new T.Map(mapEl.value)
  // 已有坐标说明这个站点是有位置的，放大一级方便微调；新站点从全市开始找
  map.centerAndZoom(center, props.center ? 16 : 12)
  // 4.0 里滚动缩放的方法名与 3.x 不同，存在才调用，避免版本差异直接抛错
  if (typeof map.enableScrollWheelZoom === 'function') {
    map.enableScrollWheelZoom()
  }

  map.addEventListener('click', (e: any) => {
    setPicked(e.lnglat.getLng(), e.lnglat.getLat())
  })

  if (props.center) {
    setPicked(props.center.lng, props.center.lat)
  }
}

function destroyMap() {
  map = null
  marker = null
}

function setPicked(lng: number, lat: number) {
  picked.value = { lng, lat }
  if (!map) return
  const T = (window as any).T
  if (marker) {
    map.removeOverLay(marker)
  }
  marker = new T.Marker(new T.LngLat(lng, lat))
  map.addOverLay(marker)
}

async function doSearch() {
  const kw = keyword.value.trim()
  if (!kw) return
  searching.value = true
  results.value = []
  try {
    // 把表单已选的区县/乡镇拼进去：实测「阳光海岸」单独搜会命中江苏同名点，
    // 拼上区域后第一条就是目标
    const full = [kw, props.keywordHint].filter(Boolean).join(' ')
    const res = await geoSearch({ keyword: full })
    results.value = res.data ?? []
    if (!results.value.length) {
      ElMessage.warning('没有搜到匹配地点，换个说法或直接在地图上点选')
    }
  } catch {
    ElMessage.error('搜索失败，请稍后重试')
  } finally {
    searching.value = false
  }
}

function pickResult(item: GeoPlace) {
  if (!map) return
  const T = (window as any).T
  map.panTo(new T.LngLat(item.lng, item.lat))
  map.setZoom(16)
  setPicked(item.lng, item.lat)
  results.value = []
  // 用户已经手动点了结果，说明目标明确，直接把地址名带回去更省事
  keyword.value = item.name || keyword.value
}

function confirm() {
  if (!picked.value) return
  emit('confirm', { ...picked.value })
  emit('update:modelValue', false)
}
</script>

<style scoped>
.map-picker__bar {
  display: flex;
  gap: 12px;
  align-items: center;
  margin-bottom: 10px;
}

.map-picker__tip {
  flex: none;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.map-picker__body {
  position: relative;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 4px;
  overflow: hidden;
}

.map-picker__map {
  width: 100%;
  height: 460px;
  background: var(--el-fill-color-light);
}

.map-picker__mask {
  position: absolute;
  inset: 0;
  display: flex;
  flex-direction: column;
  gap: 6px;
  align-items: center;
  justify-content: center;
  padding: 0 32px;
  text-align: center;
  color: var(--el-text-color-regular);
  background: var(--el-fill-color-light);
}

.map-picker__mask .sub {
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.map-picker__results {
  position: absolute;
  top: 8px;
  right: 8px;
  width: 300px;
  max-height: 320px;
  overflow-y: auto;
  border-radius: 4px;
  background: var(--el-bg-color);
  box-shadow: var(--el-box-shadow-light);
}

.map-picker__results-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 8px 12px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
  border-bottom: 1px solid var(--el-border-color-lighter);
}

.map-picker__item {
  padding: 8px 12px;
  cursor: pointer;
  border-bottom: 1px solid var(--el-border-color-lighter);
}

.map-picker__item:last-child {
  border-bottom: none;
}

.map-picker__item:hover {
  background: var(--el-fill-color-light);
}

.map-picker__item .name {
  font-size: 13px;
  color: var(--el-text-color-primary);
}

.map-picker__item .addr {
  margin-top: 2px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
  word-break: break-all;
}

.map-picker__loading {
  position: absolute;
  top: 50%;
  left: 50%;
  display: flex;
  gap: 6px;
  align-items: center;
  padding: 8px 14px;
  font-size: 13px;
  color: var(--el-text-color-regular);
  background: var(--el-bg-color);
  border-radius: 4px;
  box-shadow: var(--el-box-shadow-light);
  transform: translate(-50%, -50%);
}

.map-picker__coord {
  display: flex;
  gap: 10px;
  align-items: baseline;
  margin-top: 10px;
  font-size: 13px;
}

.map-picker__coord .label {
  color: var(--el-text-color-secondary);
}

.map-picker__coord .value {
  color: var(--el-text-color-primary);
  font-variant-numeric: tabular-nums;
}

.map-picker__coord .value em {
  font-style: normal;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.map-picker__coord .value.empty {
  color: var(--el-text-color-placeholder);
}
</style>
