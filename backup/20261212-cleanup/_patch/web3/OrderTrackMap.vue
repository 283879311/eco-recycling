<template>
  <div class="track-map">
    <!-- 没有定位记录时不留整块空地：后台补录的单很常见，
         顶一张空图等于把时间线挤到屏幕外 -->
    <div v-if="!points.length" class="track-map__empty">{{ $t('biz.trace.trackEmpty') }}</div>

    <template v-else>
      <div class="track-map__head">
        <span class="track-map__count">{{ $t('biz.trace.trackPoints', { n: points.length }) }}</span>
        <span class="track-map__tip">{{ $t('biz.trace.trackTip') }}</span>
        <el-radio-group v-model="baseMap" size="small" class="track-map__base" @change="onBaseMapChange">
          <el-radio-button value="vec">{{ $t('biz.trace.mapVec') }}</el-radio-button>
          <el-radio-button value="img">{{ $t('biz.trace.mapImg') }}</el-radio-button>
        </el-radio-group>
      </div>

      <div class="track-map__body" :style="{ height }">
        <div ref="mapEl" class="track-map__canvas" />
        <div v-if="loading" class="track-map__mask">{{ $t('biz.trace.mapLoading') }}</div>
        <div v-else-if="loadError" class="track-map__mask">{{ loadError }}</div>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onActivated, onMounted, onUnmounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'

import type { BizTraceEvent } from '@/api/bizOrder'
import { ensureTianditu, tiandituFailText } from '@/utils/tianditu'
import { gcj02ToWgs84 } from '@/utils/coord'
import { hasCoord, traceKey } from '@/utils/orderTrace'

/**
 * 收运轨迹（作业回溯页内嵌）。
 *
 * 以前是每条记录一个「地图」弹窗，只能看一个点，看完整单要反复开关；
 * 运营真正想确认的是「这一趟跑了哪些地方、有没有跳点」。所以改成页面内
 * 一张图：所有定位点 + 按点位序号连线，一次看全。
 *
 * 本单没有任何坐标时不初始化地图——不为一张空图去拉天地图脚本，
 * 后台补录的单（没有坐标）打开回溯页也不会多一个外网依赖。
 */
defineOptions({ name: 'OrderTrackMap' })

const props = withDefaults(defineProps<{
  events: BizTraceEvent[]
  /** 地图高度。放在时间线下方，只作为「这一趟跑了哪些点」的辅证，不需要占满一屏 */
  height?: string
}>(), { height: '240px' })

const { t } = useI18n()

const mapEl = ref<HTMLElement | null>(null)
const loading = ref(false)
const loadError = ref('')

/**
 * 底图类型。
 *
 * 矢量底图在乡镇未测绘区域是大片米色留白，只剩零星建筑轮廓，很容易被当成
 * 「地图没加载出来」。需要核对真实地表（那个小区在哪、有没有院子可以开车进）
 * 时切成影像，影像图在每个位置都有内容。
 */
const baseMap = ref<'vec' | 'img'>('vec')

function onBaseMapChange(v: string | number | boolean | undefined) {
  const w = window as any
  if (!map || !w.T) return
  try {
    map.setMapType(v === 'img' ? w.TMAP_HYBRID_MAP : w.TMAP_NORMAL_MAP)
  } catch {
    /* 底图切换失败就保持原样，点位和连线不受影响 */
  }
}

/** 天地图实例与当前挂在地图上的覆盖物，重绘时逐一摘掉，避免叠加出重影 */
let map: any = null
let overlays: any[] = []

/**
 * 尺寸监听与上一次的容器尺寸。
 *
 * 天地图只在建图那一刻量一次容器，之后容器怎么变都不管：折叠侧边栏、
 * 拉动浏览器窗口、keep-alive 切回来时容器宽度变了，它仍按老尺寸铺瓦片，
 * 于是右边（或下边）留一条没有任何瓦片的灰底，看起来就是「地图显示不正常」。
 */
let ro: ResizeObserver | null = null
let lastBox = ''

interface TrackPoint {
  key: string
  seq: number | null
  /** 标记上的短标签：装车点位用序号，结算点用「终」 */
  label: string
  /** 是否为回场结算点（决定标记颜色） */
  isSettle: boolean
  title: string
  address: string
  at: string
  /** 系统坐标（GCJ-02） */
  lng: number
  lat: number
  /** 天地图坐标（WGS84） */
  wlng: number
  wlat: number
}

const points = computed<TrackPoint[]>(() => {
  const list = (props.events || []).filter(hasCoord).map((e) => {
    const [wlng, wlat] = gcj02ToWgs84(Number(e.lng), Number(e.lat))
    const isSettle = e.kind === 'settle'
    return {
      key: traceKey(e),
      seq: e.pointSeq ?? null,
      label: isSettle ? t('biz.trace.settleMark') : String(e.pointSeq ?? '·'),
      isSettle,
      title: isSettle ? t('biz.trace.settle') : `${t('biz.trace.load')} ${e.pointSeq ?? ''}`.trim(),
      address: e.address || '',
      at: String(e.at || '').replace('T', ' ').slice(0, 19),
      lng: Number(e.lng),
      lat: Number(e.lat),
      wlng,
      wlat,
    }
  })
  // 连线要按收运顺序画：装车点位按序号升序，结算点是终点排最后
  return list.sort((a, b) => {
    const sa = a.seq ?? Number.MAX_SAFE_INTEGER
    const sb = b.seq ?? Number.MAX_SAFE_INTEGER
    if (sa !== sb) return sa - sb
    return a.at < b.at ? -1 : a.at > b.at ? 1 : 0
  })
})

/** 重绘判据：点位键与坐标都参与，只有真的变了才重画 */
const signature = computed(() => points.value
  .map((p) => `${p.key}@${p.wlng.toFixed(6)},${p.wlat.toFixed(6)}`)
  .join(';'))

const esc = (s: string) => String(s).replace(/[&<>"']/g, (c) => ({
  '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;',
} as Record<string, string>)[c])

/** 信息窗内容：地址来自数据库，必须转义后再拼 HTML */
function infoHtml(p: TrackPoint): string {
  const rows = [
    `<div style="font-weight:600;margin-bottom:4px">${esc(p.title)}</div>`,
    p.address ? `<div style="color:#4e5969">${esc(p.address)}</div>` : '',
    p.at ? `<div style="color:#86909c">${esc(p.at)}</div>` : '',
    `<div style="color:#86909c;font-family:ui-monospace,Menlo,Consolas,monospace">`
      + `${p.lng.toFixed(6)}, ${p.lat.toFixed(6)}</div>`,
  ]
  return `<div style="font-size:13px;line-height:1.6">${rows.join('')}</div>`
}

function openInfo(p: TrackPoint) {
  const T = (window as any).T
  if (!map || !T) return
  try {
    let win: any
    try {
      win = new T.InfoWindow(infoHtml(p), { offset: new T.Point(0, -26) })
    } catch {
      // 4.0 各小版本对 opts 的容忍度不同，退化成默认偏移也要能弹出来
      win = new T.InfoWindow(infoHtml(p))
    }
    map.openInfoWindow(win, new T.LngLat(p.wlng, p.wlat))
  } catch {
    /* 信息窗失败不影响点位和连线本身 */
  }
}

function clearOverlays() {
  if (!map) return
  overlays.forEach((o) => {
    try {
      map.removeOverLay(o)
    } catch {
      /* 已随地图一起销毁的情况忽略 */
    }
  })
  overlays = []
}

/**
 * 标记图标：带序号的圆点。
 *
 * 一开始用的是「默认大头针 + T.Label 浮字」，实测 4.0 的 Label 插进去后 DOM 里
 * 什么都没有（不报错、也不显示），多个标记挨在一起就分不清谁是谁。改成把序号
 * 画进 SVG 当图标，只依赖 Icon + Marker 这两个最稳的类。
 */
function markerIcon(T: any, text: string, color: string) {
  const svg = '<svg xmlns="http://www.w3.org/2000/svg" width="30" height="30" viewBox="0 0 30 30">'
    + `<circle cx="15" cy="15" r="12" fill="${color}" stroke="#ffffff" stroke-width="2.5"/>`
    + '<text x="15" y="19.5" text-anchor="middle" font-size="13" font-weight="600" fill="#ffffff"'
    + ' font-family="system-ui,-apple-system,sans-serif">' + text + '</text></svg>'
  return new T.Icon({
    iconUrl: `data:image/svg+xml;charset=utf-8,${encodeURIComponent(svg)}`,
    iconSize: new T.Point(30, 30),
    iconAnchor: new T.Point(15, 15),
  })
}

/**
 * 按点位范围算出中心点与缩放级别。
 *
 * 本来想用 map.setViewport(latlngs) 一把梭，实测在 4.0 上会把地图内部尺寸算坏：
 * 调用之后一个瓦片都不再请求，整张图变灰底，只有覆盖物还挂着。自己算反而稳。
 *
 * 经度方向每像素跨越的度数按 Web 墨卡托算：256 * 2^z 像素覆盖 360 度；
 * 纬度方向在墨卡托里被 cos(lat) 拉伸，所以要除一下。
 */
function fitView(pts: TrackPoint[]): { lng: number, lat: number, zoom: number } {
  const lngs = pts.map((p) => p.wlng)
  const lats = pts.map((p) => p.wlat)
  const minLng = Math.min(...lngs)
  const maxLng = Math.max(...lngs)
  const minLat = Math.min(...lats)
  const maxLat = Math.max(...lats)
  const cLng = (minLng + maxLng) / 2
  const cLat = (minLat + maxLat) / 2

  // 单点或所有点重合：给一个看得清建筑的固定级别
  const dLng = maxLng - minLng
  const dLat = maxLat - minLat
  if (pts.length < 2 || (dLng < 1e-7 && dLat < 1e-7)) return { lng: cLng, lat: cLat, zoom: 17 }

  const w = mapEl.value?.clientWidth || 800
  const h = mapEl.value?.clientHeight || 240
  const cos = Math.cos((cLat * Math.PI) / 180) || 1

  const zLng = dLng > 0 ? Math.log2(w / (256 * (dLng / 360))) : 20
  const zLat = dLat > 0 ? Math.log2(h / (256 * (dLat / (360 * cos)))) : 20

  // 减 1 级留边距，否则最近的点会贴着边框；天地图瓦片只到 18 级
  const zoom = Math.max(3, Math.min(18, Math.floor(Math.min(zLng, zLat)) - 1))
  return { lng: cLng, lat: cLat, zoom }
}

function draw() {
  const T = (window as any).T
  if (!map || !T || !points.value.length) return

  clearOverlays()
  const latlngs: any[] = []

  points.value.forEach((p) => {
    const ll = new T.LngLat(p.wlng, p.wlat)
    latlngs.push(ll)

    let marker: any
    try {
      marker = new T.Marker(ll, { icon: markerIcon(T, p.label, p.isSettle ? '#00b42a' : '#1d63ed') })
    } catch {
      // 图标不可用也要有点位：退回默认大头针
      marker = new T.Marker(ll)
    }
    marker.addEventListener('click', () => openInfo(p))
    map.addOverLay(marker)
    overlays.push(marker)
  })

  if (latlngs.length > 1) {
    try {
      const line = new T.Polyline(latlngs, { color: '#1d63ed', weight: 4, opacity: 0.75 })
      map.addOverLay(line)
      overlays.push(line)
    } catch {
      /* 连线失败不影响点位 */
    }
  }

  const view = fitView(points.value)
  map.centerAndZoom(new T.LngLat(view.lng, view.lat), view.zoom)
}

const nextFrame = () => new Promise<void>((r) => requestAnimationFrame(() => r()))

/**
 * 等容器量出真实尺寸。
 *
 * 卡片进入动画、keep-alive 首次激活、表格高度自适应这些都会让容器在一两帧内
 * 还是 0×0。这时候把容器交给天地图，它会按 0 张瓦片铺底，等尺寸正常了也不补，
 * 页面上就是一块只有 logo 的灰底。宁可多等两帧，也不要建一张废图。
 */
function waitForSize(el: HTMLElement, timeout = 1500): Promise<boolean> {
  return new Promise((resolve) => {
    const hasSize = () => el.clientWidth > 0 && el.clientHeight > 0
    if (hasSize()) return resolve(true)
    const start = Date.now()
    const tick = () => {
      if (hasSize()) return resolve(true)
      if (Date.now() - start > timeout) return resolve(false)
      requestAnimationFrame(tick)
    }
    requestAnimationFrame(tick)
  })
}

/** 容器尺寸变了就校正一次瓦片网格（天地图自己不会感知） */
function observeResize() {
  const el = mapEl.value
  if (ro || !el || typeof ResizeObserver === 'undefined') return
  lastBox = `${el.clientWidth}x${el.clientHeight}`
  ro = new ResizeObserver(() => {
    const box = `${el.clientWidth}x${el.clientHeight}`
    // 滚动条出现这类 1px 抖动不该触发整张图重排
    if (box === lastBox) return
    lastBox = box
    try {
      map?.checkResize?.()
    } catch {
      /* 内部重排异常不影响已有瓦片 */
    }
  })
  ro.observe(el)
}

async function init() {
  if (map || !points.value.length) return

  loading.value = true
  loadError.value = ''
  // 地图容器只在「有坐标」时才渲染，首次拿不到坐标时容器并不存在，
  // 等这一轮 DOM 更新完再取 ref，否则会一头撞在 null 上再也不重试
  await nextTick()
  if (!mapEl.value) {
    loading.value = false
    return
  }

  await waitForSize(mapEl.value)

  try {
    await ensureTianditu()
  } catch (e) {
    loadError.value = tiandituFailText(e)
    loading.value = false
    return
  }
  if (!mapEl.value) {
    loading.value = false
    return
  }

  const T = (window as any).T
  map = new T.Map(mapEl.value)
  if (typeof map.enableScrollWheelZoom === 'function') {
    map.enableScrollWheelZoom()
  }

  // 建图那一帧量到的尺寸未必是最终尺寸（滚动条、侧边栏），下一帧校正后再定视野，
  // 否则 fitView 会按偏大的宽度算缩放，点位被挤到一边
  await nextFrame()
  if (!map) return
  try {
    map.checkResize?.()
  } catch {
    /* 校正失败就按现有尺寸画 */
  }
  loading.value = false
  draw()
  observeResize()
}

/** 供时间线上的「定位」按钮调用：把图挪到该点并弹出详情 */
function focus(key: string) {
  const p = points.value.find((x) => x.key === key)
  if (!p) return
  // 地图在时间线下方，点「定位」时先把这块滚进视野，否则等于点了没反应
  mapEl.value?.scrollIntoView({ block: 'center', behavior: 'smooth' })
  const T = (window as any).T
  if (!map || !T) {
    // 地图还没起来（例如脚本还在加载）：等它起来后 init 会整体铺开，
    // 这里先把错误态清掉，避免停留在「无坐标」的旧提示上
    init()
    return
  }
  try {
    map.centerAndZoom(new T.LngLat(p.wlng, p.wlat), 18)
  } catch {
    /* 平移失败也要继续弹信息窗 */
  }
  openInfo(p)
}

defineExpose({ focus })

onMounted(init)

onActivated(() => {
  // keep-alive 切回来时容器宽度可能已经变了（侧边栏折叠、窗口改过大小），
  // 天地图不会自己感知，补一次校正
  if (!map) return
  try {
    map.checkResize?.()
  } catch {
    /* 忽略 */
  }
})

watch(signature, () => {
  if (!map) {
    init()
    return
  }
  // 刷新后点位变多了要整张重画；只是顺序/文案变化时重画也没有副作用
  draw()
})

onUnmounted(() => {
  ro?.disconnect()
  ro = null
  clearOverlays()
  map = null
  // 天地图会在容器里留一堆 DOM 与事件监听，容器随组件一起销毁前先清空
  if (mapEl.value) mapEl.value.innerHTML = ''
})
</script>

<style scoped>
.track-map__empty {
  padding: 7px 12px;
  border: 1px dashed var(--el-border-color);
  border-radius: 4px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
  background: var(--el-fill-color-lighter);
}

.track-map__head {
  display: flex;
  align-items: baseline;
  gap: 12px;
  flex-wrap: wrap;
  margin-bottom: 6px;
}
.track-map__count {
  font-size: 13px;
  font-weight: 600;
}
.track-map__tip {
  font-size: 12px;
  color: var(--el-text-color-secondary);
}
/* 底图切换靠右：左侧是说明文字，右侧是操作 */
.track-map__base {
  margin-left: auto;
}

.track-map__body {
  position: relative;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 4px;
  overflow: hidden;
}
.track-map__canvas {
  /* 天地图内部容器有很高的 z-index，压回 0 层，否则会盖住加载态和空态提示 */
  position: relative;
  z-index: 0;
  width: 100%;
  height: 100%;
}
.track-map__mask {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 0 24px;
  text-align: center;
  background: var(--el-bg-color);
  color: var(--el-text-color-secondary);
  font-size: 13px;
}
</style>
