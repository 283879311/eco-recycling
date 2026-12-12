<template>
  <PageContainer card>
    <div v-loading="loading">
      <el-descriptions :column="3" border>
        <el-descriptions-item :label="$t('biz.order.orderNo')">{{ trace?.order?.orderNo || '-' }}</el-descriptions-item>
        <el-descriptions-item :label="$t('biz.order.driverId')">{{ trace?.order?.driverId || '-' }}</el-descriptions-item>
        <el-descriptions-item :label="$t('biz.order.status')">{{ statusLabel(trace?.order?.status as number) }}</el-descriptions-item>
        <el-descriptions-item :label="$t('biz.order.planAddress')">{{ trace?.order?.planAddress || '-' }}</el-descriptions-item>
        <el-descriptions-item :label="$t('biz.order.source')">{{ sourceLabel(trace?.order?.source as number) }}</el-descriptions-item>
        <el-descriptions-item :label="$t('common.createdAt')">
          <DateCell v-if="trace?.order?.createdAt" :value="trace.order.createdAt as string" />
          <span v-else>-</span>
        </el-descriptions-item>
        <el-descriptions-item :label="$t('biz.order.images')" :span="3">
          <div v-if="parseImages(trace?.order?.images).length" class="order-images">
            <el-image
              v-for="(img, i) in parseImages(trace?.order?.images)"
              :key="i"
              :src="img"
              :preview-src-list="parseImages(trace?.order?.images)"
              :initial-index="i"
              fit="cover"
              preview-teleported
              lazy
              class="order-images__thumb"
            />
          </div>
          <span v-else>-</span>
        </el-descriptions-item>
      </el-descriptions>

      <el-divider content-position="left">{{ $t('biz.trace.timeline') }}</el-divider>

      <el-timeline v-if="events.length">
        <el-timeline-item
          v-for="(event, index) in events"
          :key="index"
          :timestamp="formatTime(event.at)"
          placement="top"
        >
          <el-card shadow="never">
            <div class="event-head">
              <el-tag :type="event.kind === 'settle' ? 'success' : 'primary'">
                {{ event.kind === 'settle' ? $t('biz.trace.settle') : $t('biz.trace.load') + ' ' + event.pointSeq }}
              </el-tag>
              <el-tag size="small">{{ $t('biz.trace.dataSourceDriver') }}</el-tag>
            </div>

            <div class="event-row"><span>{{ $t('biz.trace.address') }}：</span>{{ event.address || '-' }}</div>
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
                fit="cover"
                class="photo"
              />
            </div>
            <div v-if="event.remark" class="event-row"><span>{{ $t('biz.trace.remark') }}：</span>{{ event.remark }}</div>
          </el-card>
        </el-timeline-item>
      </el-timeline>
      <el-empty v-else :description="$t('biz.trace.noData')" />
    </div>
  </PageContainer>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'

import PageContainer from '@/components/PageContainer/index.vue'
import DateCell from '@/components/DateCell/index.vue'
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

const loading = ref(false)
const trace = ref<BizTraceResp | null>(null)

const events = computed<BizTraceEvent[]>(() => trace.value?.timeline || [])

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

const formatTime = (value?: string) => value ? String(value).replace('T', ' ').slice(0, 19) : ''

onMounted(() => {
  const id = route.query.id
  if (!id) return
  loading.value = true
  getBizOrderTrace(String(id)).then((res) => {
    trace.value = res.data || null
  }, () => {
    trace.value = null
  }).finally(() => {
    loading.value = false
  })
})
</script>

<style scoped>
.order-images {
  display: flex;
  gap: 6px;
  flex-wrap: wrap;
}
.order-images__thumb {
  width: 56px;
  height: 56px;
  border-radius: 4px;
}

.event-head { display: flex; gap: 8px; margin-bottom: 8px; }
.event-row { margin: 4px 0; font-size: 13px; }
.event-row > span { color: #86909c; }
.goods-tag { margin-right: 6px; }
.photos { display: flex; flex-wrap: wrap; gap: 8px; margin-top: 8px; }
.photo { width: 72px; height: 72px; border-radius: 4px; }
</style>
