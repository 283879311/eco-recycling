<template>
  <PageContainer card>
    <div v-loading="loading">
      <el-tabs v-model="tab">
        <el-tab-pane :label="$t('biz.stat.tabWeight')" name="weight">
          <el-table :data="data.weight || []" border size="small">
            <el-table-column :label="$t('biz.stat.driverId')" prop="driverId" min-width="90" />
            <el-table-column :label="$t('biz.stat.day')" prop="day" min-width="120" />
            <el-table-column :label="$t('biz.stat.source')" prop="source" min-width="90">
              <template #default="{ row }">{{ sourceLabel(row.source) }}</template>
            </el-table-column>
            <el-table-column :label="$t('biz.stat.totalKg')" prop="totalKg" min-width="110" align="right" />
            <el-table-column :label="$t('biz.stat.trips')" prop="trips" min-width="80" align="right" />
          </el-table>
        </el-tab-pane>

        <el-tab-pane :label="$t('biz.stat.tabGoods')" name="goods">
          <el-table :data="data.goods || []" border size="small">
            <el-table-column :label="$t('biz.stat.goodsName')" prop="goodsName" min-width="180" />
            <el-table-column :label="$t('biz.stat.categoryId')" prop="categoryId" min-width="110" />
            <el-table-column :label="$t('biz.stat.times')" prop="times" min-width="90" align="right" />
          </el-table>
        </el-tab-pane>

        <el-tab-pane :label="$t('biz.stat.tabDistrict')" name="district">
          <el-table :data="data.district || []" border size="small">
            <el-table-column :label="$t('biz.stat.district')" prop="district" min-width="160" />
            <el-table-column :label="$t('biz.stat.adcode')" prop="adcode" min-width="110" />
            <el-table-column :label="$t('biz.stat.points')" prop="points" min-width="90" align="right" />
            <el-table-column :label="$t('biz.stat.trips')" prop="trips" min-width="80" align="right" />
          </el-table>
        </el-tab-pane>

        <el-tab-pane :label="$t('biz.stat.tabAudit')" name="audit">
          <el-table :data="data.auditLag || []" border size="small">
            <el-table-column :label="$t('biz.stat.recordId')" prop="id" min-width="110" />
            <el-table-column :label="$t('biz.stat.lagMin')" prop="lagMin" min-width="130" align="right" />
          </el-table>
        </el-tab-pane>
      </el-tabs>
      <el-empty v-if="empty" :description="$t('biz.stat.noData')" />
    </div>
  </PageContainer>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'

import PageContainer from '@/components/PageContainer/index.vue'
import { getBizStatSummary } from '@/api/bizOrder'
import type { BizStatResp } from '@/api/bizOrder'

defineOptions({ name: 'BizStatManage' })

const { t } = useI18n()
const loading = ref(false)
const tab = ref('weight')
const data = reactive<BizStatResp>({ weight: [], goods: [], district: [], auditLag: [] })
const empty = computed(() => !data.weight?.length && !data.goods?.length && !data.district?.length)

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

onMounted(() => {
  loading.value = true
  getBizStatSummary().then((res) => {
    const resp = res.data || {}
    data.weight = resp.weight || []
    data.goods = resp.goods || []
    data.district = resp.district || []
    data.auditLag = resp.auditLag || []
  }, () => {
    data.weight = []
    data.goods = []
    data.district = []
    data.auditLag = []
  }).finally(() => {
    loading.value = false
  })
})
</script>
