<template>
  <PageContainer card>
    <div v-loading="loading">
      <div class="trace-toolbar">
        <span class="trace-toolbar__hint">
          {{ $t('biz.trace.lastUpdated') }} {{ lastUpdated || '-' }}
          <el-tag v-if="newCount" type="success" size="small" class="trace-toolbar__new">
            {{ $t('biz.trace.newRecords', { n: newCount }) }}
          </el-tag>
          <el-tooltip v-else-if="hasUpdate" :content="$t('biz.trace.hasUpdateTip')" placement="top">
            <el-tag type="warning" size="small" class="trace-toolbar__clickable" @click="load('manual')">
              {{ $t('biz.trace.hasUpdate') }}
            </el-tag>
          </el-tooltip>
          <el-tag v-else-if="polling" type="info" size="small" effect="plain">
            {{ $t('biz.trace.autoRefreshOn') }}
          </el-tag>
          <el-tooltip v-else-if="probing" :content="$t('biz.trace.silentProbingTip')" placement="top">
            <el-tag type="info" size="small" effect="plain">
              {{ $t('biz.trace.silentProbing') }}
            </el-tag>
          </el-tooltip>
        </span>
        <el-button size="small" :loading="refreshing" @click="load('manual')">
          {{ $t('biz.trace.refresh') }}
        </el-button>
      </div>

      <el-descriptions :column="3" border>
        <el-descriptions-item :label="$t('biz.order.orderNo')">{{ trace?.order?.orderNo || '-' }}</el-descriptions-item>
        <el-descriptions-item :label="$t('biz.order.driver')">{{ trace?.driverName || '-' }}</el-descriptions-item>
        <el-descriptions-item :label="$t('biz.order.status')">{{ statusLabel(trace?.order?.status as number) }}</el-descriptions-item>
        <el-descriptions-item :label="$t('biz.order.planAddress')">{{ trace?.order?.planAddress || '-' }}</el-descriptions-item>
        <el-descriptions-item :label="$t('biz.order.source')">{{ sourceLabel(trace?.order?.source as number) }}</el-descriptions-item>
        <el-descriptions-item :label="$t('biz.order.totalWeight')">
          <span v-if="orderTotalWeight != null">{{ orderTotalWeight }} kg</span>
          <span v-else>-</span>
        </el-descriptions-item>
        <el-descriptions-item :label="$t('common.createdAt')">
          <DateCell v-if="trace?.order?.createdAt" :value="trace.order.createdAt as string" />
          <span v-else>-</span>
        </el-descriptions-item>
        <el-descriptions-item :label="$t('biz.order.goodsDesc')" :span="2">
          {{ trace?.order?.goodsDesc || '-' }}
        </el-descriptions-item>
        <el-descriptions-item :label="$t('biz.order.images')" :span="3">
          <div v-if="orderImages.length" class="order-images">
            <el-image
              v-for="(img, i) in orderImages"
              :key="i"
              :src="img"
              :preview-src-list="orderImages"
              :initial-index="i"
              fit="cover"
              preview-teleported
              lazy
              class="order-images__thumb"
            />
            <span class="order-images__count">{{ $t('biz.trace.photoCount', { n: orderImages.length }) }}</span>
          </div>
          <span v-else>-</span>
        </el-descriptions-item>
      </el-descriptions>

      <el-divider content-position="left">{{ $t('biz.trace.track') }}</el-divider>

      <OrderTrackMap ref="trackMapRef" :events="events" />

      <el-divider content-position="left">{{ $t('biz.trace.timeline') }}</el-divider>

      <OrderTimeline :events="events" card locate-mode="inline" @locate="onLocate" />
    </div>
  </PageContainer>
</template>

<script setup lang="ts">
import { computed, onActivated, onDeactivated, onMounted, onUnmounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'

import PageContainer from '@/components/PageContainer/index.vue'
import DateCell from '@/components/DateCell/index.vue'
import OrderTimeline from '@/components/biz/OrderTimeline.vue'
import OrderTrackMap from '@/components/biz/OrderTrackMap.vue'
import { getBizOrderTrace } from '@/api/bizOrder'
import type { BizTraceResp, BizTraceEvent } from '@/api/bizOrder'

defineOptions({ name: 'BizTraceManage' })

const route = useRoute()
const { t } = useI18n()
// 订单现场图片：落库为 JSON 数组字符串；解析失败或为空都按无图处理。
const parseImages = (raw?: unknown): string[] => {
  if (typeof raw !== 'string') return []
  try {
    const arr = JSON.parse(raw)
    return Array.isArray(arr) ? arr.filter((u) => typeof u === 'string' && u.startsWith('/static/uploadfile/')) : []
  } catch {
    return []
  }
}

/**
 * 未结算单的自动刷新间隔。
 *
 * 这个页面以前只在 onMounted 拉一次，司机后续上报的点位不会出现，运营只能按 F5
 * 或者退出去重进。30 秒是权衡：司机两个点位之间通常隔几分钟，30 秒已经"近乎实时"，
 * 而一页一直开着也就 2 次/分钟的请求量，可以忽略。
 */
const POLL_INTERVAL_MS = 30000

/**
 * 已结算单的静默探测间隔。
 *
 * 结算后不再自动把新数据刷到页面上（运营可能正在看照片或核对记录，列表被顶动很烦），
 * 但也不能当成"这单一辈子不变了"——后台仍可能补录或订正。所以退成 2 分钟一次的低频
 * 探测：只比对内容有没有变，变了就挂一个「有更新」，点一下才应用。
 */
const SETTLED_PROBE_MS = 120000

const loading = ref(false)      // 首次加载与手动整页刷新，会遮罩
const refreshing = ref(false)   // 手动点刷新，只让按钮转圈
const trace = ref<BizTraceResp | null>(null)
const lastUpdated = ref('')
const newCount = ref(0)
const hasUpdate = ref(false)
const polling = ref(false)      // 未结算：自动刷新内容
const probing = ref(false)      // 已结算：只探测不刷新

const trackMapRef = ref<InstanceType<typeof OrderTrackMap> | null>(null)

let pollTimer: number | null = null
let newTimer: number | null = null
let inflight = false

const events = computed<BizTraceEvent[]>(() => trace.value?.timeline || [])

// 订单主表的现场图片（后台录单时上传的那批），时间线上的点位照片另在下方展示。
const orderImages = computed<string[]>(() => parseImages(trace.value?.order?.images))

// 录单总重量（kg）：空为未填写，按未设置展示，不补 0。
const orderTotalWeight = computed<number | null>(() => {
  const raw = trace.value?.order?.totalWeight
  if (raw === null || raw === undefined) return null
  const num = Number(raw)
  return Number.isFinite(num) ? num : null
})

const statusLabel = (status?: number) => status === 30
  ? t('biz.order.statusSettled')
  : (status === 20 ? t('biz.order.statusActive') : t('biz.order.statusPending'))

// 来源文案用字面量键逐一映射：i18n 静态检查只认字面量键，拼接键会被判为死键。
const sourceLabel = (source?: number) => {
  switch (source) {
    case 1: return t('biz.order.source1')
    case 2: return t('biz.order.source2')
    case 3: return t('biz.order.source3')
    case 4: return t('biz.order.source4')
    default: return '-'
  }
}

const nowText = () => {
  const d = new Date()
  const p = (n: number) => String(n).padStart(2, '0')
  return `${p(d.getHours())}:${p(d.getMinutes())}:${p(d.getSeconds())}`
}

/** 新增记录的提示标签：几秒后自己消失，不打断正在看的内容 */
function flashNew(n: number) {
  newCount.value = n
  if (newTimer) clearTimeout(newTimer)
  newTimer = window.setTimeout(() => {
    newCount.value = 0
    newTimer = null
  }, 6000)
}

/**
 * 内容指纹：用来判断后端数据有没有变化。
 *
 * 只比时间线的"身份字段"（类型、点位序号、时间、坐标）加单据状态，不比照片数组和
 * 备注——那些变化也会让指纹变，但重算它们成本更高，而且真正需要提示运营的
 * 是「多了记录 / 状态变了」。
 */
function fingerprint(resp: BizTraceResp | null | undefined): string {
  const tl = resp?.timeline || []
  const body = tl.map((e) => [e.kind, e.pointSeq ?? '', e.at || '', e.lng ?? '', e.lat ?? ''].join('|')).join(';')
  return `${resp?.order?.status ?? ''}#${body}`
}

/**
 * 取数。
 * mode=init  首次进入：整页遮罩
 * mode=manual 手动刷新：按钮转圈
 * mode=auto  轮询/切回页面：完全静默，不遮罩不弹错
 */
async function load(mode: 'init' | 'manual' | 'auto' = 'auto') {
  const id = route.query.id
  if (!id) return
  // 自动刷新撞上正在进行的请求时直接跳过，避免切标签页时叠出两个请求
  if (mode === 'auto' && inflight) return

  inflight = true
  if (mode === 'init') loading.value = true
  if (mode === 'manual') refreshing.value = true

  try {
    const res = await getBizOrderTrace(String(id))
    const next = res.data || null
    const prevLen = trace.value?.timeline?.length ?? 0
    const nextLen = next?.timeline?.length ?? 0
    trace.value = next
    lastUpdated.value = nowText()
    // 应用了新数据，「有更新」就该收掉
    hasUpdate.value = false
    // 轮询/切回只提示「多了几条」，不直接弹消息，避免每隔半分钟打扰一次
    if (mode !== 'init' && nextLen > prevLen) flashNew(nextLen - prevLen)
  } catch {
    // 静默失败保留旧数据，等下一轮自己恢复；首次加载失败才清空，走空态
    if (mode === 'init') trace.value = null
  } finally {
    inflight = false
    loading.value = false
    refreshing.value = false
  }
}

/**
 * 静默探测：只判断后端有没有新内容，绝不替换页面上的数据。
 *
 * 已结算的单唯一的诉求是「变了告诉我一声」，而不是「帮我刷新」——运营可能正在看
 * 某条记录的照片，列表被替换会让滚动位置和阅读上下文一起丢。
 */
async function probe() {
  const id = route.query.id
  if (!id || inflight) return

  inflight = true
  try {
    const res = await getBizOrderTrace(String(id))
    if (fingerprint(res.data) !== fingerprint(trace.value)) hasUpdate.value = true
  } catch {
    // 探测失败就当这轮没变：低频任务里偶发网络错误不该打扰运营
  } finally {
    inflight = false
  }
}

/** 已结算的单不再自动更新内容 */
function isSettled() {
  return trace.value?.order?.status === 30
}

function stopPolling() {
  if (pollTimer) {
    clearTimeout(pollTimer)
    pollTimer = null
  }
  polling.value = false
  probing.value = false
}

/**
 * 排下一轮。
 *
 * 用 setTimeout 链而不是 setInterval：间隔要随「是否已结算」在 30 秒 / 2 分钟之间
 * 切换，定时器一旦建好就改不了间隔，只能每轮重排。顺带也避免了慢请求与定时器
 * 叠在一起时连续触发。
 */
function scheduleNext() {
  if (pollTimer) {
    clearTimeout(pollTimer)
    pollTimer = null
  }
  const settled = isSettled()
  polling.value = !settled
  probing.value = settled
  pollTimer = window.setTimeout(tick, settled ? SETTLED_PROBE_MS : POLL_INTERVAL_MS)
}

async function tick() {
  pollTimer = null
  // 标签页不可见时不发请求：运营把页面挂在后台是常事，没必要一直打后端
  if (document.hidden) {
    scheduleNext()
    return
  }
  if (isSettled()) {
    await probe()
  } else {
    await load('auto')
  }
  scheduleNext()
}

function startPolling() {
  stopPolling()
  scheduleNext()
}

/** 浏览器标签页从后台切回可见时补一次（与系统内的顶部标签页是两回事，见 onActivated） */
function onVisibilityChange() {
  if (document.hidden) return
  if (isSettled()) {
    probe()
    return
  }
  load('auto')
}

/** 时间线上的「定位」：把轨迹图挪到对应点位 */
function onLocate(key: string) {
  trackMapRef.value?.focus(key)
}

/**
 * 首次渲染时 mounted 与 activated 都会触发（mounted 在先），
 * 用这个标记区分「首次进页面」和「从别的标签页切回来」，
 * 否则第一次就会多打一次请求。
 */
let activatedOnce = false

// 同一组件实例内换单（例如从别处 router.push 一个新的 ?id=）不会重新挂载，
// 不监听的话页面会一直显示上一单的内容。切单要先清空，避免一瞬看到旧单的数据。
watch(() => route.query.id, (next, prev) => {
  if (!next || next === prev) return
  trace.value = null
  newCount.value = 0
  hasUpdate.value = false
  load('init').then(() => {
    startPolling()
  })
})

onMounted(() => {
  // 轮询要等首次取数回来再启动：单据是否已结算取决于刚拿到的那份数据，
  // 抢在请求发出前调 startPolling 时 trace 还是空的，会误判成「未结算」。
  load('init').then(() => {
    startPolling()
  })
  document.addEventListener('visibilitychange', onVisibilityChange)
})

/**
 * 切回这个标签页：补一次最新数据并恢复调度。
 *
 * 为什么不是 onMounted 兜全部——后台顶部标签页是 keep-alive 缓存的
 * （RouterViewKeepAlive 按组件名匹配 cachedViews），切走再切回既不重新挂载
 * 也不卸载。只在 onMounted 里起定时器的话，关掉标签页后它会一直跑，
 * 在后台白打后端。
 */
onActivated(() => {
  if (activatedOnce) {
    if (isSettled()) {
      probe()
    } else {
      load('auto')
    }
    startPolling()
    return
  }
  activatedOnce = true
})

onDeactivated(() => {
  // 切到别的标签页就停，回来时 onActivated 会重新拉起
  stopPolling()
})

onUnmounted(() => {
  stopPolling()
  document.removeEventListener('visibilitychange', onVisibilityChange)
  if (newTimer) {
    clearTimeout(newTimer)
    newTimer = null
  }
})
</script>

<style scoped>
.trace-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 12px;
}
.trace-toolbar__hint {
  font-size: 12px;
  color: var(--el-text-color-secondary);
  display: inline-flex;
  align-items: center;
  gap: 8px;
}
.trace-toolbar__new {
  animation: trace-flash 1.2s ease-in-out 2;
}
/* 「有更新」是可点的：结算后内容不再自动替换，得点一下才应用 */
.trace-toolbar__clickable {
  cursor: pointer;
}
.trace-toolbar__clickable:hover {
  opacity: 0.8;
}
@keyframes trace-flash {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.45; }
}

.order-images {
  display: flex;
  gap: 6px;
  flex-wrap: wrap;
  align-items: center;
}
.order-images__thumb {
  width: 56px;
  height: 56px;
  border-radius: 4px;
}
.order-images__count {
  color: #86909c;
  font-size: 12px;
}
</style>
