<template>
  <div v-if="rows.length" class="order-timeline">
    <el-timeline>
      <el-timeline-item
        v-for="(event, index) in rows"
        :key="index"
        :timestamp="formatTime(event.at)"
        placement="top"
        :type="event.kind === 'settle' ? 'success' : 'primary'"
        :hollow="event.kind !== 'settle'"
      >
        <div class="event" :class="{ 'event--card': card }">
          <div class="event-head">
            <el-tag size="small" :type="event.kind === 'settle' ? 'success' : 'primary'">
              {{ event.kind === 'settle' ? $t('biz.trace.settle') : $t('biz.trace.load') + ' ' + event.pointSeq }}
            </el-tag>
            <el-tag size="small" type="info">
              {{ event.dataSource === 1 ? $t('biz.trace.dataSourceAdmin') : $t('biz.trace.dataSourceDriver') }}
            </el-tag>
          </div>

          <div v-if="event.stationName" class="event-row">
            <span>{{ $t('biz.trace.station') }}：</span>{{ event.stationName }}
          </div>
          <div class="event-row"><span>{{ $t('biz.trace.address') }}：</span>{{ event.address || '-' }}</div>

          <!-- GPS：司机端打卡应当带定位；后台补录本来就没有，整行不渲染，
               免得每一条都是「未记录」把真正缺定位的那次淹掉 -->
          <div v-if="event.gpsVisible" class="event-row">
            <span>{{ $t('biz.trace.gps') }}：</span>
            <template v-if="event.gpsHasCoord">
              <span class="gps-coord">{{ event.gpsCoord }}</span>
              <el-tooltip
                v-if="event.gpsAccuracy"
                :content="$t('biz.trace.gpsAccuracyTip')"
                placement="top"
              >
                <el-tag size="small" :type="event.gpsAccuracy.type" class="gps-acc">
                  {{ event.gpsAccuracy.text }}
                </el-tag>
              </el-tooltip>
              <!-- 回溯页内嵌了轨迹图，按钮只负责把图挪到这个点；
                   回收单列表的展开行没有图，仍然开弹窗 -->
              <el-button
                v-if="locateMode === 'inline'"
                link
                type="primary"
                size="small"
                class="gps-map"
                @click="emit('locate', event.pointKey)"
              >
                {{ $t('biz.trace.locate') }}
              </el-button>
              <el-button
                v-else-if="locateMode === 'dialog'"
                link
                type="primary"
                size="small"
                class="gps-map"
                @click="openMap(event)"
              >
                {{ $t('biz.trace.gpsMap') }}
              </el-button>
            </template>
            <span v-else class="gps-missing">{{ $t('biz.trace.gpsMissing') }}</span>
          </div>

          <div v-if="event.kind === 'settle'" class="event-row">
            <span>{{ $t('biz.trace.totalWeight') }}：</span>{{ event.totalWeight || '-' }}
          </div>
          <div v-if="event.goodsList && event.goodsList.length" class="event-row">
            <span>{{ $t('biz.trace.goods') }}：</span>
            <el-tag v-for="(g, gi) in event.goodsList" :key="gi" size="small" class="goods-tag">
              {{ g.goodsName }}
            </el-tag>
          </div>
          <div v-if="event.photos && event.photos.length" class="photos">
            <el-image
              v-for="(url, pi) in event.photos"
              :key="pi"
              :src="url"
              :preview-src-list="event.photos"
              :initial-index="pi"
              fit="cover"
              preview-teleported
              lazy
              class="photo"
            />
          </div>
          <div v-if="event.remark" class="event-row"><span>{{ $t('biz.trace.remark') }}：</span>{{ event.remark }}</div>
        </div>
      </el-timeline-item>
    </el-timeline>

    <MapPreview
      v-model="mapVisible"
      :lng="mapTarget?.lng"
      :lat="mapTarget?.lat"
      :accuracy="mapTarget?.accuracy"
      :address="mapTarget?.address || ''"
    />
  </div>
  <el-empty v-else :image-size="60" :description="$t('biz.trace.noData')" />
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import type { BizTraceEvent } from '@/api/bizOrder'
import { hasCoord, traceKey } from '@/utils/orderTrace'
import MapPreview from './MapPreview.vue'

/**
 * 收运时间线（作业回溯 / 回收单列表展开行共用）。
 *
 * 只负责渲染，不负责取数：回溯页与列表展开行的数据来源、加载时机不同，
 * 取数逻辑留在各自容器里，避免组件内部隐式发请求。
 */
defineOptions({ name: 'OrderTimeline' })

const props = withDefaults(defineProps<{
  events: BizTraceEvent[]
  card?: boolean
  /**
   * 定位入口的行为：
   * inline  回溯页有内嵌轨迹图，按钮触发 locate 事件让图挪过去
   * dialog  列表展开行没有图，开单点预览弹窗
   * none    不显示入口
   */
  locateMode?: 'inline' | 'dialog' | 'none'
}>(), { locateMode: 'dialog' })

const emit = defineEmits<{ (e: 'locate', key: string): void }>()

const formatTime = (value?: string) => value ? String(value).replace('T', ' ').slice(0, 19) : ''

const mapVisible = ref(false)
const mapTarget = ref<BizTraceEvent | null>(null)

function openMap(event: BizTraceEvent) {
  mapTarget.value = event
  mapVisible.value = true
}

/**
 * 精度档位。
 *
 * 实测坐标偏 100 米地址就开始含糊，偏 500 米直接变成隔壁小区，所以阈值按这个来：
 * ≤30 米可信、≤100 米够用、再大就要怀疑这次打卡是不是没定到真实位置。
 */
function accuracyTag(e: BizTraceEvent): { type: 'info' | 'warning' | 'danger', text: string } | null {
  if (e.accuracy == null || !Number.isFinite(Number(e.accuracy))) return null
  const n = Math.round(Number(e.accuracy))
  if (n <= 30) return { type: 'info', text: `±${n} 米` }
  if (n <= 100) return { type: 'warning', text: `±${n} 米` }
  return { type: 'danger', text: `±${n} 米 · 偏差大` }
}

/**
 * 模板里不做判断，先把每个事件要展示的 GPS 状态算好。
 * 好处是 el-tag 的类型能被 TS 收窄（模板里直接调函数会得到联合类型 + undefined，
 * vue-tsc 会报类型不匹配）。
 */
const rows = computed(() => (props.events || []).map((e) => {
  const coord = hasCoord(e)
  return {
    ...e,
    pointKey: traceKey(e),
    gpsVisible: e.dataSource !== 1,
    gpsHasCoord: coord,
    gpsCoord: coord ? `${Number(e.lng).toFixed(6)}, ${Number(e.lat).toFixed(6)}` : '',
    gpsAccuracy: coord ? accuracyTag(e) : null,
  }
}))
</script>

<style scoped>
.event--card {
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 6px;
  padding: 10px 12px;
}
.event-head { display: flex; gap: 8px; margin-bottom: 6px; }
.event-row { margin: 4px 0; font-size: 13px; }
.event-row > span { color: #86909c; }

/* 坐标用等宽 + 全选，运营核查时一点就能复制整段去比对 */
.gps-coord {
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-variant-numeric: tabular-nums;
  user-select: all;
}
.gps-acc { margin-left: 8px; }
.gps-map { margin-left: 4px; }
.gps-missing { color: var(--el-color-warning); }

.goods-tag { margin-right: 6px; }
.photos { display: flex; flex-wrap: wrap; gap: 8px; margin-top: 8px; }
.photo { width: 72px; height: 72px; border-radius: 4px; }
</style>
