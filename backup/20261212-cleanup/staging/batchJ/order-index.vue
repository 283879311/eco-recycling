<template>
  <PageContainer>
    <ProTable :table="table" row-key="id" :search-expanded="true">
      <template #search>
        <el-form-item :label="$t('biz.order.province')">
          <el-select v-model="table.query.provinceId" :placeholder="$t('biz.order.province')" clearable style="width: 130px" @change="onProvinceChange">
            <el-option v-for="r in provinces" :key="r.id" :label="r.name" :value="String(r.id)" />
          </el-select>
        </el-form-item>
        <el-form-item :label="$t('biz.order.city')">
          <el-select v-model="table.query.cityId" :placeholder="$t('biz.order.city')" :disabled="!table.query.provinceId" clearable style="width: 130px" @change="onCityChange">
            <el-option v-for="r in cities" :key="r.id" :label="r.name" :value="String(r.id)" />
          </el-select>
        </el-form-item>
        <el-form-item :label="$t('biz.order.county')">
          <el-select v-model="table.query.countyId" :placeholder="$t('biz.order.county')" :disabled="!table.query.cityId" clearable style="width: 130px" @change="onCountyChange">
            <el-option v-for="r in counties" :key="r.id" :label="r.name" :value="String(r.id)" />
          </el-select>
        </el-form-item>
        <el-form-item :label="$t('biz.order.town')">
          <el-select v-model="table.query.townId" :placeholder="$t('biz.order.town')" :disabled="!table.query.countyId" clearable style="width: 130px" @change="onTownChange">
            <el-option v-for="r in towns" :key="r.id" :label="r.name" :value="String(r.id)" />
          </el-select>
        </el-form-item>
        <el-form-item :label="$t('biz.order.station')">
          <el-select v-model="table.query.stationId" :placeholder="$t('biz.order.stationPlaceholder')" clearable filterable style="width: 160px" @change="loadStations">
            <el-option v-for="s in stations" :key="s.id" :label="s.name" :value="s.id" />
          </el-select>
        </el-form-item>
        <el-form-item :label="$t('biz.order.orderNo')">
          <el-input v-model="table.query.orderNo" :placeholder="$t('biz.order.orderNoPlaceholder')" clearable />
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

      <el-table-column :label="$t('biz.order.orderNo')" prop="orderNo" min-width="160" />
      <el-table-column :label="$t('biz.order.stationNames')" prop="stationNames" min-width="140" show-overflow-tooltip>
        <template #default="{ row }">{{ row.stationNames || $t('biz.order.unassigned') }}</template>
      </el-table-column>
      <el-table-column :label="$t('biz.order.driverName')" prop="driverName" min-width="100">
        <template #default="{ row }">{{ row.driverName || '-' }}</template>
      </el-table-column>
      <el-table-column :label="$t('biz.order.status')" prop="status" min-width="100">
        <template #default="{ row }">
          <el-tag :type="row.status === 30 ? 'success' : (row.status === 20 ? 'primary' : 'info')">
            {{ statusLabel(row.status) }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column :label="$t('biz.order.stationRegions')" prop="stationRegions" min-width="200" show-overflow-tooltip>
        <template #default="{ row }">{{ row.stationRegions || '-' }}</template>
      </el-table-column>
      <el-table-column :label="$t('biz.order.collectAddress')" min-width="160" show-overflow-tooltip>
        <template #default="{ row }">{{ row.planAddress || row.loadAddress || '-' }}</template>
      </el-table-column>
      <el-table-column :label="$t('biz.order.createdAt')" min-width="150">
        <template #default="{ row }"><DateCell :value="row.createdAt" /></template>
      </el-table-column>

      <template #actions="{ row }">
        <el-button v-permisaction="['admin:bizOrder:query']" link type="primary" @click="openTrace(row)">
          {{ $t('biz.order.viewDetail') }}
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
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import type { Ref } from 'vue'

import PageContainer from '@/components/PageContainer/index.vue'
import ProTable from '@/components/ProTable/index.vue'
import DateCell from '@/components/DateCell/index.vue'
import { useTable } from '@/composables'

import { listBizOrder } from '@/api/bizOrder'
import type { BizOrderItem, BizOrderQuery } from '@/api/bizOrder'
import { getRegionOptions, listCommunity } from '@/api/bizSetting'
import type { RegionOption } from '@/api/bizSetting'
import OrderForm from '../order/form.vue'
import SupplyDialog from '../supply/index.vue'

defineOptions({ name: 'BizOrderLedgerManage' })

const { t } = useI18n()
const router = useRouter()

const table = useTable<BizOrderItem, BizOrderQuery>({
  api: listBizOrder,
  idKey: 'id',
  defaultQuery: () => ({
    orderNo: undefined,
    status: undefined,
    beginTime: undefined,
    endTime: undefined,
    provinceId: undefined,
    cityId: undefined,
    countyId: undefined,
    townId: undefined,
    stationId: undefined
  })
})

const formRef = ref<{ open: () => void }>()
const supplyRef = ref<{ open: (row: BizOrderItem) => void }>()

// —— 省市区镇四级联动 + 站点下拉（数据源：biz-region/options 与 biz-community 列表） ——
const provinces = ref<RegionOption[]>([])
const cities = ref<RegionOption[]>([])
const counties = ref<RegionOption[]>([])
const towns = ref<RegionOption[]>([])
const stations = ref<{ id?: number, name?: string }[]>([])

const loadRegion = async(level: number, parentId: number, target: Ref<RegionOption[]>) => {
  try {
    const res = await getRegionOptions({ level, parentId })
    target.value = res.data || []
  } catch {
    target.value = []
  }
}

const loadStations = async() => {
  try {
    const res = await listCommunity({
      provinceId: table.query.provinceId,
      cityId: table.query.cityId,
      countyId: table.query.countyId,
      townId: table.query.townId,
      status: 1,
      pageIndex: 1,
      pageSize: 500
    })
    stations.value = (res.data?.list || []).map((c) => ({ id: c.id, name: c.name }))
  } catch {
    stations.value = []
  }
}

// 上级变化：清空下级选中与选项，并按新范围刷新站点
const onProvinceChange = (v?: string) => {
  table.query.cityId = undefined
  table.query.countyId = undefined
  table.query.townId = undefined
  table.query.stationId = undefined
  cities.value = []
  counties.value = []
  towns.value = []
  if (v) void loadRegion(2, Number(v), cities)
  void loadStations()
}

const onCityChange = (v?: string) => {
  table.query.countyId = undefined
  table.query.townId = undefined
  table.query.stationId = undefined
  counties.value = []
  towns.value = []
  if (v) void loadRegion(3, Number(v), counties)
  void loadStations()
}

const onCountyChange = (v?: string) => {
  table.query.townId = undefined
  table.query.stationId = undefined
  towns.value = []
  if (v) void loadRegion(4, Number(v), towns)
  void loadStations()
}

const onTownChange = () => {
  table.query.stationId = undefined
  void loadStations()
}

onMounted(() => {
  void loadRegion(1, 0, provinces)
  void loadStations()
})

const statusLabel = (status?: number) => {
  switch (status) {
    case 30: return t('biz.order.statusSettled')
    case 20: return t('biz.order.statusActive')
    case 90: return t('biz.order.statusCancelled')
    default: return t('biz.order.statusPending')
  }
}

const openTrace = (row: BizOrderItem) => {
  void router.push({ name: 'BizTraceManage', query: { id: String(row.id) }})
}
</script>
