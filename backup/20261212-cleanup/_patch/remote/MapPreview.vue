<template>
  <el-dialog
    :model-value="modelValue"
    title="定位位置"
    width="760px"
    top="8vh"
    append-to-body
    destroy-on-close
    @update:model-value="onVisibleChange"
    @opened="initMap"
    @closed="destroyMap"
  >
    <div class="map-preview">
      <div class="map-preview__meta">
        <div class="meta-row">
          <span class="k">系统坐标</span>
          <span class="v mono">{{ coordText }}</span>
        </div>
        <div class="meta-row">
          <span class="k">定位精度</span>
          <span class="v">{{ accuracyText }}</span>
        </div>
        <div v-if="address" class="meta-row meta-row--addr">
          <span class="k">记录地址</span>
          <span class="v">{{ address }}</span>
        </div>
      </div>

      <div class="map-preview__body">
        <div ref="mapEl" class="map-preview__map" />
        <div v-if="loading" class="map-preview__mask">地图加载中…</div>
        <div v-else-if="loadError" class="map-preview__mask">{{ loadError }}</div>
      </div>

      <p class="map-preview__tip">
        地图为天地图坐标系，已自动从系统坐标（GCJ-02）转换；标记点是本次打卡上报的位置。
      </p>
    </div>

    <template #footer>
      <el-button @click="onVisibleChange(false)">关闭</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'

import { ensureTianditu, tiandituFailText } from '@/utils/tianditu'
import { gcj02ToWgs84 } from '@/utils/coord'

/**
 * 只读位置预览（作业回溯时间线里点「地图」打开）。
 *
 * 与 MapPicker 的分工：那个是「选一个点」，带搜索和确认；这个是「看一眼这个点在哪」，
 * 只有一个标记，不允许改动。分成两个组件而不是加个 readonly 开关，是因为两者的
 * 交互面差太多，塞进一个组件后条件分支会盖过主体逻辑。
 */
defineOptions({ name: 'MapPreview' })

const props = defineProps<{
  modelValue: boolean
  /** 系统坐标（GCJ-02），组件内部转天地图坐标系 */
  lng?: number | null
  lat?: number | null
  /** 客户端上报的定位精度（米），用于判断坐标可信度 */
  accuracy?: number | null
  address?: string
}>()

const emit = defineEmits<{ (e: 'update:modelValue', v: boolean): void }>()

const mapEl = ref<HTMLElement | null>(null)
const loading = ref(false)
const loadError = ref('')
let map: any = null

const coordText = computed(() => (props.lng == null || props.lat == null
  ? '-'
  : `${Number(props.lng).toFixed(6)}, ${Number(props.lat).toFixed(6)}`))

const accuracyText = computed(() => {
  const raw = props.accuracy
  if (raw == null || !Number.isFinite(Number(raw))) return '未上报'
  const n = Math.round(Number(raw))
  if (n <= 30) return `±${n} 米（正常）`
  if (n <= 100) return `±${n} 米（一般）`
  return `±${n} 米（偏差较大，坐标可能落在相邻小区）`
})

const onVisibleChange = (v: boolean) => emit('update:modelValue', v)

async function initMap() {
  loadError.value = ''
  if (props.lng == null || props.lat == null) {
    loadError.value = '该次记录没有定位坐标'
    return
  }

  loading.value = true
  try {
    await ensureTianditu()
  } catch (e) {
    loadError.value = tiandituFailText(e)
    loading.value = false
    return
  }
  loading.value = false
  if (!mapEl.value) return

  const T = (window as any).T
  // 库里存的是 GCJ-02，天地图要 WGS84，上海一带差约 500 米。
  // 不转的话红点会漂到隔壁小区——而这个弹窗就是用来核对位置的，转错等于白做。
  const [wlng, wlat] = gcj02ToWgs84(Number(props.lng), Number(props.lat))

  map = new T.Map(mapEl.value)
  map.centerAndZoom(new T.LngLat(wlng, wlat), 17)
  // 4.0 里方法名与 3.x 不同，存在才调用，避免版本差异直接抛错
  if (typeof map.enableScrollWheelZoom === 'function') {
    map.enableScrollWheelZoom()
  }
  map.addOverLay(new T.Marker(new T.LngLat(wlng, wlat)))
}

function destroyMap() {
  map = null
}
</script>

<style scoped>
.map-preview__meta {
  /* 用 flex 换行而不是三等分网格：坐标是核对位置最关键的字段，
     定宽列会把它截成「121.582139, 30.9731…」，等于白给 */
  display: flex;
  flex-wrap: wrap;
  gap: 8px 24px;
  margin-bottom: 10px;
}
.meta-row {
  display: flex;
  gap: 6px;
  font-size: 13px;
  min-width: 0;
}
.meta-row .k {
  color: var(--el-text-color-secondary);
  flex: none;
}
.meta-row .v {
  white-space: nowrap;
}
/* 地址可能很长，允许它占满剩余宽度并省略 */
.meta-row--addr {
  flex: 1 1 240px;
}
.meta-row--addr .v {
  overflow: hidden;
  text-overflow: ellipsis;
}
.mono {
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-variant-numeric: tabular-nums;
  /* 一点即整段选中，运营核查时可以直接复制坐标去别处比对 */
  user-select: all;
}

.map-preview__body {
  position: relative;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 4px;
  overflow: hidden;
}
.map-preview__map {
  /* 天地图会给内部容器很高的 z-index，压回 0 层，避免遮住加载态与错误提示 */
  position: relative;
  z-index: 0;
  width: 100%;
  height: 380px;
}
.map-preview__mask {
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
.map-preview__tip {
  margin: 8px 0 0;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}
</style>
