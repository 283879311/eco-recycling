<template>
  <div v-loading="loading" class="order-trace-expand">
    <OrderTimeline v-if="trace" :events="trace.timeline || []" />
    <el-empty v-else-if="!loading" :image-size="60" :description="$t('biz.trace.noData')" />
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'

import type { BizTraceResp } from '@/api/bizOrder'
import OrderTimeline from './OrderTimeline.vue'
import { loadTrace } from './traceCache'

/**
 * 回收单列表的展开行内容：按需取回溯数据。
 *
 * 展开行由 el-table 在展开时才渲染，onMounted 即「第一次展开」的时机，
 * 未展开的回收单不会产生任何请求；结果进模块级缓存，反复展开不重复拉取。
 */
defineOptions({ name: 'OrderTraceExpand' })

const props = defineProps<{ orderId?: number }>()

const loading = ref(false)
const trace = ref<BizTraceResp | null>(null)

onMounted(async() => {
  const id = props.orderId
  if (id === undefined || id === null) return

  loading.value = true
  trace.value = await loadTrace(id)
  loading.value = false
})
</script>

<style scoped>
.order-trace-expand {
  /* 展开区与数据行同底色时看不出边界，浅灰底把时间线框出来 */
  background: var(--el-fill-color-lighter);
  padding: 8px 16px 8px 56px;
  min-height: 60px;
  box-sizing: border-box;
}
</style>
