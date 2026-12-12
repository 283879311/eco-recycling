<template>
  <PageContainer>
    <ProTable :table="table" row-key="id">
      <template #search>
        <el-form-item :label="$t('biz.order.orderNo')">
          <el-input v-model="table.query.orderNo" :placeholder="$t('biz.order.orderNoPlaceholder')" clearable />
        </el-form-item>
        <el-form-item :label="$t('biz.order.driverId')">
          <el-input-number v-model="table.query.driverId" :min="0" controls-position="right" />
        </el-form-item>
        <el-form-item :label="$t('biz.order.status')">
          <el-select v-model="table.query.status" :placeholder="$t('biz.order.statusPlaceholder')" clearable>
            <el-option :label="$t('biz.order.statusPending')" :value="10" />
            <el-option :label="$t('biz.order.statusActive')" :value="20" />
            <el-option :label="$t('biz.order.statusSettled')" :value="30" />
          </el-select>
        </el-form-item>
        <el-form-item :label="$t('biz.order.source')">
          <el-select v-model="table.query.source" :placeholder="$t('biz.order.sourcePlaceholder')" clearable>
            <el-option :label="$t('biz.order.source1')" :value="1" />
            <el-option :label="$t('biz.order.source2')" :value="2" />
            <el-option :label="$t('biz.order.source3')" :value="3" />
            <el-option :label="$t('biz.order.source4')" :value="4" />
          </el-select>
        </el-form-item>
        <el-form-item :label="$t('biz.order.beginTime')" class="is-wide">
          <el-date-picker v-model="table.query.beginTime" type="date" value-format="YYYY-MM-DD" clearable />
        </el-form-item>
        <el-form-item :label="$t('biz.order.endTime')" class="is-wide">
          <el-date-picker v-model="table.query.endTime" type="date" value-format="YYYY-MM-DD" clearable />
        </el-form-item>
      </template>

      <template #toolbar>
        <el-button v-permisaction="['admin:bizOrder:add']" type="primary" @click="formRef?.open()">
          {{ $t('common.add') }}
        </el-button>
      </template>

      <el-table-column :label="$t('biz.order.orderNo')" prop="orderNo" min-width="150" />
      <el-table-column :label="$t('biz.order.driverId')" prop="driverId" min-width="90" />
      <el-table-column :label="$t('biz.order.status')" prop="status" min-width="100">
        <template #default="{ row }">
          <el-tag :type="row.status === 30 ? 'success' : (row.status === 20 ? 'primary' : 'info')">
            {{ statusLabel(row.status) }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column :label="$t('biz.order.source')" prop="source" min-width="110">
        <template #default="{ row }">{{ sourceLabel(row.source) }}</template>
      </el-table-column>
      <el-table-column :label="$t('biz.order.planAddress')" prop="planAddress" min-width="180" show-overflow-tooltip />
      <el-table-column :label="$t('biz.order.pointCount')" prop="pointCount" min-width="80" align="right" />
      <el-table-column :label="$t('biz.order.totalWeight')" prop="totalWeight" min-width="110" align="right" />
      <el-table-column :label="$t('common.createdAt')" min-width="140">
        <template #default="{ row }"><DateCell :value="row.createdAt" /></template>
      </el-table-column>

      <template #actions="{ row }">
        <el-button v-permisaction="['admin:bizOrder:query']" link type="primary" @click="openTrace(row)">
          {{ $t('biz.order.trace') }}
        </el-button>
        <el-button v-permisaction="['admin:bizOrder:add']" link type="primary" @click="supplyRef?.open(row)">
          {{ $t('biz.order.supply') }}
        </el-button>
      </template>
    </ProTable>

    <OrderForm ref="formRef" @success="table.getList()" />
    <SupplyDialog ref="supplyRef" @success="table.getList()" />
  </PageContainer>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'

import PageContainer from '@/components/PageContainer/index.vue'
import ProTable from '@/components/ProTable/index.vue'
import DateCell from '@/components/DateCell/index.vue'
import { useTable } from '@/composables'

import { listBizOrder } from '@/api/bizOrder'
import type { BizOrderItem, BizOrderQuery } from '@/api/bizOrder'
import OrderForm from '../order/form.vue'
import SupplyDialog from '../supply/index.vue'

defineOptions({ name: 'BizOrderLedgerManage' })

const router = useRouter()
const { t } = useI18n()

const table = useTable<BizOrderItem, BizOrderQuery>({
  api: listBizOrder,
  idKey: 'id',
  defaultQuery: () => ({
    orderNo: undefined,
    driverId: undefined,
    status: undefined,
    source: undefined,
    beginTime: undefined,
    endTime: undefined
  })
})

const formRef = ref<{ open: () => void }>()
const supplyRef = ref<{ open: (row: BizOrderItem) => void }>()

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

const openTrace = (row: BizOrderItem) => {
  void router.push({ name: 'BizTraceManage', query: { id: String(row.id) }})
}
</script>
