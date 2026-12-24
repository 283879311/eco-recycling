<template>
  <PageContainer card>
    <!-- 筛选区独立三行：地址选择 / 时间选择 / 其余条件+操作，
         不受 ProTable 单一栅格的折叠计数影响 -->
    <el-card class="stat-filter-card" shadow="never">
      <el-form :model="table.query" label-width="auto" @submit.prevent="table.search">
        <div class="stat-filter-row">
          <el-form-item :label="$t('biz.order.province')">
            <el-select v-model="table.query.provinceId" :placeholder="$t('biz.order.province')" clearable @change="onProvinceChange">
              <el-option v-for="r in provinces" :key="r.id" :label="r.name" :value="String(r.id)" />
            </el-select>
          </el-form-item>
          <el-form-item :label="$t('biz.order.city')">
            <el-select v-model="table.query.cityId" :placeholder="$t('biz.order.city')" :disabled="!table.query.provinceId" clearable @change="onCityChange">
              <el-option v-for="r in cities" :key="r.id" :label="r.name" :value="String(r.id)" />
            </el-select>
          </el-form-item>
          <el-form-item :label="$t('biz.order.county')">
            <el-select v-model="table.query.countyId" :placeholder="$t('biz.order.county')" :disabled="!table.query.cityId" clearable @change="onCountyChange">
              <el-option v-for="r in counties" :key="r.id" :label="r.name" :value="String(r.id)" />
            </el-select>
          </el-form-item>
          <el-form-item :label="$t('biz.order.town')">
            <el-select v-model="table.query.townId" :placeholder="$t('biz.order.town')" :disabled="!table.query.countyId" clearable @change="onTownChange">
              <el-option v-for="r in towns" :key="r.id" :label="r.name" :value="String(r.id)" />
            </el-select>
          </el-form-item>
          <el-form-item :label="$t('biz.order.station')" class="stat-span-2">
            <el-select
              v-model="table.query.stationId"
              :placeholder="$t('biz.order.stationPlaceholder')"
              clearable
              filterable
              @change="onStationChange"
            >
              <el-option v-for="s in stations" :key="s.id" :label="s.name" :value="s.id" />
            </el-select>
          </el-form-item>
        </div>

        <div class="stat-filter-row stat-filter-row--time">
          <!-- 月份快捷选：选定后自动填开始/结束日期，仍走后端现有 beginTime/endTime，
               不新增任何查询参数；手动改起止日期会清掉月份高亮。 -->
          <el-form-item :label="$t('biz.stat.month')">
            <el-date-picker
              v-model="month"
              type="month"
              value-format="YYYY-MM"
              :placeholder="$t('biz.stat.month')"
              clearable
              @change="onMonthChange"
            />
          </el-form-item>
          <el-form-item :label="$t('biz.order.beginTime')">
            <el-date-picker
              v-model="table.query.beginTime"
              type="date"
              value-format="YYYY-MM-DD"
              clearable
              @change="onDateChange"
            />
          </el-form-item>
          <el-form-item :label="$t('biz.order.endTime')">
            <el-date-picker
              v-model="table.query.endTime"
              type="date"
              value-format="YYYY-MM-DD"
              clearable
              @change="onDateChange"
            />
          </el-form-item>
        </div>

        <div class="stat-filter-row">
          <el-form-item :label="$t('biz.order.orderNo')">
            <el-input v-model="table.query.orderNo" :placeholder="$t('biz.order.orderNoPlaceholder')" clearable />
          </el-form-item>
          <el-form-item :label="$t('biz.order.staffName')">
            <el-select
              v-model="table.query.staffId"
              :placeholder="$t('biz.stat.staffPlaceholder')"
              clearable
              filterable
            >
              <el-option v-for="s in staffOptions" :key="s.userId" :label="staffLabel(s)" :value="s.userId" />
            </el-select>
          </el-form-item>
          <el-form-item :label="$t('biz.order.status')">
            <el-select v-model="table.query.status" :placeholder="$t('biz.order.statusPlaceholder')" clearable>
              <el-option v-for="opt in STATUS_OPTIONS" :key="opt.value" :label="opt.label" :value="opt.value" />
            </el-select>
          </el-form-item>
          <el-form-item :label="$t('biz.order.source')">
            <el-select v-model="table.query.source" :placeholder="$t('biz.order.sourcePlaceholder')" clearable>
              <el-option v-for="opt in SOURCE_OPTIONS" :key="opt.value" :label="opt.label" :value="opt.value" />
            </el-select>
          </el-form-item>
          <div class="stat-filter-actions">
            <el-button type="primary" native-type="submit" :loading="table.loading">{{ $t('common.search') }}</el-button>
            <el-button @click="table.resetQuery">{{ $t('common.reset') }}</el-button>
            <el-button
              type="primary"
              plain
              :loading="exporting"
              :disabled="table.loading || table.total === 0"
              @click="exportDetail"
            >
              {{ $t('biz.stat.export') }}
            </el-button>
          </div>
        </div>
      </el-form>
    </el-card>

    <ProTable :table="table" row-key="id" border stripe size="small">
      <!-- 保留 ProTable 自带的右上角刷新按钮；导出按钮已并入筛选区最后一行 -->
      <template #toolbar><div class="stat-toolbar-spacer" /></template>

      <!-- 一单一行（趟次口径）：与回收单列表同字段，但不带操作列，纯报表展示 -->
      <el-table-column :label="$t('biz.order.createdAt')" prop="createdAt" min-width="112">
        <template #default="{ row }"><DateCell :value="row.createdAt" /></template>
      </el-table-column>
      <el-table-column :label="$t('biz.order.orderNo')" prop="orderNo" min-width="165" show-overflow-tooltip />
      <el-table-column :label="$t('biz.order.staffName')" prop="staffName" min-width="95" show-overflow-tooltip>
        <template #default="{ row }">{{ row.staffName || '-' }}</template>
      </el-table-column>
      <el-table-column :label="$t('biz.order.stationNames')" prop="stationNames" min-width="140" show-overflow-tooltip>
        <template #default="{ row }">{{ row.stationNames || $t('biz.order.unassigned') }}</template>
      </el-table-column>
      <el-table-column :label="$t('biz.order.stationRegions')" prop="stationRegions" min-width="190" show-overflow-tooltip>
        <template #default="{ row }">{{ row.stationRegions || '-' }}</template>
      </el-table-column>
      <el-table-column :label="$t('biz.order.collectAddress')" min-width="170" show-overflow-tooltip>
        <template #default="{ row }">{{ row.planAddress || row.loadAddress || '-' }}</template>
      </el-table-column>
      <el-table-column :label="$t('biz.order.vehiclePlateTare')" min-width="155" show-overflow-tooltip>
        <template #default="{ row }">
          <span v-if="row.plateNoSnapshot">
            {{ row.plateNoSnapshot }}（{{ row.tareWeightSnapshot != null ? row.tareWeightSnapshot + ' kg' : '-' }}）
          </span>
          <span v-else>-</span>
        </template>
      </el-table-column>
      <el-table-column :label="$t('biz.order.grossWeight')" prop="grossWeight" min-width="105" align="right">
        <template #default="{ row }">{{ row.grossWeight != null ? row.grossWeight + ' kg' : '-' }}</template>
      </el-table-column>
      <el-table-column :label="$t('biz.order.netWeight')" min-width="110" align="right">
        <template #default="{ row }">{{ netWeightOf(row) != null ? netWeightOf(row) + ' kg' : '-' }}</template>
      </el-table-column>
      <el-table-column :label="$t('biz.order.pointCount')" prop="pointCount" min-width="80" align="right" />
      <el-table-column :label="$t('biz.order.status')" prop="status" min-width="100">
        <template #default="{ row }">
          <el-tag :type="statusTagType(row.status)">{{ statusLabel(row.status) }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column :label="$t('biz.order.source')" prop="source" min-width="95">
        <template #default="{ row }">{{ sourceLabel(row.source) }}</template>
      </el-table-column>
      <el-table-column :label="$t('biz.order.goodsDesc')" prop="goodsDesc" min-width="180" show-overflow-tooltip>
        <template #default="{ row }">{{ row.goodsDesc || '-' }}</template>
      </el-table-column>
      <el-table-column :label="$t('biz.order.remark')" prop="remark" min-width="150" show-overflow-tooltip>
        <template #default="{ row }">{{ row.remark || '-' }}</template>
      </el-table-column>
    </ProTable>
  </PageContainer>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import type { Ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'

import PageContainer from '@/components/PageContainer/index.vue'
import ProTable from '@/components/ProTable/index.vue'
import DateCell from '@/components/DateCell/index.vue'
import { useExport, useTable } from '@/composables'
import { listBizOrder, listStaffOptions } from '@/api/bizOrder'
import type { BizOrderItem, BizOrderQuery, StaffOption } from '@/api/bizOrder'
import type { PageQuery } from '@/types/api'
import { getRegionOptions, listCommunity } from '@/api/bizSetting'
import type { RegionOption } from '@/api/bizSetting'
import { parseTime } from '@/utils/costum'

defineOptions({ name: 'BizStatManage' })

const { t } = useI18n()

const STATUS_OPTIONS = [
  { value: 10, label: t('biz.order.statusPending') },
  { value: 20, label: t('biz.order.statusActive') },
  { value: 30, label: t('biz.order.statusSettled') },
  { value: 90, label: t('biz.order.statusCancelled') }
]
const SOURCE_OPTIONS = [
  { value: 1, label: t('biz.order.source1') },
  { value: 2, label: t('biz.order.source2') },
  { value: 3, label: t('biz.order.source3') },
  { value: 4, label: t('biz.order.source4') }
]

const statusLabel = (status?: number) => STATUS_OPTIONS.find(o => o.value === status)?.label || t('biz.order.statusPending')
const statusTagType = (status?: number): 'success' | 'primary' | 'info' =>
  status === 30 ? 'success' : (status === 20 ? 'primary' : 'info')
const sourceLabel = (source?: number) => SOURCE_OPTIONS.find(o => o.value === source)?.label || '-'

/** 货物净重：新单读 netWeight，老单回退 total_weight（历史单没有拆分列） */
const netWeightOf = (row: BizOrderItem): number | string | null => {
  if (row.netWeight != null) return row.netWeight
  return row.totalWeight != null ? row.totalWeight : null
}

/**
 * 后端 BeginTime/EndTime 是 gte/lte 字符串比较，直接传 YYYY-MM-DD 会把结束日
 * 截到 00:00:00、漏掉当天数据。这里统一补上起止时刻；已是完整时间串的不重复补。
 */
const withTimeRange = (query: BizOrderQuery & PageQuery): BizOrderQuery & PageQuery => {
  const q: BizOrderQuery & PageQuery = { ...query }
  if (q.beginTime && /^\d{4}-\d{2}-\d{2}$/.test(q.beginTime)) q.beginTime += ' 00:00:00'
  if (q.endTime && /^\d{4}-\d{2}-\d{2}$/.test(q.endTime)) q.endTime += ' 23:59:59'
  return q
}

const table = useTable<BizOrderItem, BizOrderQuery>({
  api: (query) => listBizOrder(withTimeRange(query)),
  defaultQuery: () => ({
    orderNo: undefined,
    staffId: undefined,
    status: undefined,
    source: undefined,
    beginTime: undefined,
    endTime: undefined,
    provinceId: undefined,
    cityId: undefined,
    countyId: undefined,
    townId: undefined,
    stationId: undefined
  }),
  pageSize: 20
})

const month = ref<string>('')
const lastDayOf = (ym: string): string => {
  const [y, m] = ym.split('-').map(Number)
  const day = new Date(y, m, 0).getDate()
  return ym + '-' + String(day).padStart(2, '0')
}
const onMonthChange = (val?: string) => {
  table.query.beginTime = val ? val + '-01' : undefined
  table.query.endTime = val ? lastDayOf(val) : undefined
  void table.search()
}
const onDateChange = () => { month.value = '' }

// —— 省市区镇四级联动 + 站点 / 回收员下拉 ——
const provinces = ref<RegionOption[]>([])
const cities = ref<RegionOption[]>([])
const counties = ref<RegionOption[]>([])
const towns = ref<RegionOption[]>([])
const stations = ref<{ id?: number, name?: string }[]>([])
const staffOptions = ref<StaffOption[]>([])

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
const loadStaff = async() => {
  const stationId = table.query.stationId || undefined
  try {
    const res = await listStaffOptions('', stationId)
    staffOptions.value = res.data || []
  } catch {
    staffOptions.value = []
  }
}
const staffLabel = (s: StaffOption) => {
  const name = s.nickName || s.wxNickName || s.username || '-'
  return s.staffNo ? `${name}（${s.staffNo}）` : name
}

const onProvinceChange = (v?: string) => {
  table.query.cityId = undefined
  table.query.countyId = undefined
  table.query.townId = undefined
  table.query.stationId = undefined
  table.query.staffId = undefined
  cities.value = []
  counties.value = []
  towns.value = []
  if (v) void loadRegion(2, Number(v), cities)
  void loadStations().then(loadStaff)
}
const onCityChange = (v?: string) => {
  table.query.countyId = undefined
  table.query.townId = undefined
  table.query.stationId = undefined
  table.query.staffId = undefined
  counties.value = []
  towns.value = []
  if (v) void loadRegion(3, Number(v), counties)
  void loadStations().then(loadStaff)
}
const onCountyChange = (v?: string) => {
  table.query.townId = undefined
  table.query.stationId = undefined
  table.query.staffId = undefined
  towns.value = []
  if (v) void loadRegion(4, Number(v), towns)
  void loadStations().then(loadStaff)
}
const onTownChange = () => {
  table.query.stationId = undefined
  table.query.staffId = undefined
  void loadStations().then(loadStaff)
}
const onStationChange = () => {
  table.query.staffId = undefined
  void loadStaff()
}

onMounted(() => {
  void loadRegion(1, 0, provinces)
  void loadStations()
  void loadStaff()
})

// —— 导出：按当前筛选条件循环分页拉全量，生成回收明细单 ——
const EXPORT_HEADER = [
  t('biz.order.createdAt'),
  t('biz.order.orderNo'),
  t('biz.order.staffName'),
  t('biz.order.stationNames'),
  t('biz.order.stationRegions'),
  t('biz.order.collectAddress'),
  t('biz.stat.plateNo'),
  t('biz.order.grossWeight'),
  t('biz.stat.tareWeight'),
  t('biz.order.netWeight'),
  t('biz.order.pointCount'),
  t('biz.order.status'),
  t('biz.order.source'),
  t('biz.order.goodsDesc'),
  t('biz.order.remark')
]
const EXPORT_FIELDS = [
  'createdAt', 'orderNo', 'staffName', 'stationNames', 'stationRegions',
  'collectAddress', 'plateNo', 'grossWeight', 'tareWeight', 'netWeight',
  'pointCount', 'status', 'source', 'goodsDesc', 'remark'
]

const { exportExcel, exporting } = useExport()

const fetchAll = async(): Promise<BizOrderItem[]> => {
  const base = withTimeRange(table.query)
  const size = 500
  const all: BizOrderItem[] = []
  let page = 1
  let total = 0
  for (;;) {
    const res = await listBizOrder({ ...base, pageIndex: page, pageSize: size })
    const list = res.data?.list || []
    total = res.data?.count || 0
    all.push(...list)
    if (!list.length || all.length >= total) break
    page += 1
  }
  return all
}

const exportDetail = async() => {
  try {
    const all = await fetchAll()
    if (!all.length) {
      ElMessage.warning(t('biz.stat.exportEmpty'))
      return
    }
    const rows: Record<string, unknown>[] = all.map((row) => ({
      createdAt: parseTime(row.createdAt) || '',
      orderNo: row.orderNo || '',
      staffName: row.staffName || '',
      stationNames: row.stationNames || '',
      stationRegions: row.stationRegions || '',
      collectAddress: row.planAddress || row.loadAddress || '',
      plateNo: row.plateNoSnapshot || '',
      grossWeight: row.grossWeight ?? '',
      tareWeight: row.tareWeightSnapshot ?? '',
      netWeight: netWeightOf(row) ?? '',
      pointCount: row.pointCount ?? '',
      status: statusLabel(row.status),
      source: sourceLabel(row.source),
      goodsDesc: row.goodsDesc || '',
      remark: row.remark || ''
    }))
    const range = table.query.beginTime && table.query.endTime
      ? `_${table.query.beginTime}_${table.query.endTime}`
      : ''
    await exportExcel({
      header: EXPORT_HEADER,
      fields: EXPORT_FIELDS,
      rows,
      filename: `${t('biz.stat.fileName')}${range}`,
      confirmText: t('biz.stat.exportConfirm', { count: rows.length })
    })
  } catch {
    // 请求失败已由响应拦截器提示，不再重复弹窗
  }
}
</script>

<style scoped>
.stat-filter-card {
  margin-bottom: 12px;
}
.stat-filter-row {
  display: grid;
  grid-template-columns: repeat(6, minmax(0, 1fr));
  column-gap: 16px;
  row-gap: 12px;
  align-items: center;
}
.stat-filter-row + .stat-filter-row {
  margin-top: 12px;
  padding-top: 12px;
  border-top: 1px solid var(--el-border-color-lighter);
}
.stat-filter-row :deep(.el-form-item) {
  margin: 0;
}
.stat-filter-row :deep(.el-input),
.stat-filter-row :deep(.el-select),
.stat-filter-row :deep(.el-date-editor) {
  width: 100%;
}
.stat-span-2 {
  grid-column: span 2;
}
.stat-filter-row--time :deep(.el-form-item) {
  grid-column: span 2;
}
.stat-filter-actions {
  grid-column: 5 / -1;
  display: flex;
  justify-content: flex-end;
  gap: 8px;
}
.stat-toolbar-spacer {
  display: none;
}

@media (max-width: 1050px) {
  .stat-filter-row {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }
  .stat-filter-row--time :deep(.el-form-item) {
    grid-column: span 1;
  }
  .stat-filter-actions {
    grid-column: 1 / -1;
  }
}
@media (max-width: 640px) {
  .stat-filter-row {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
  .stat-span-2,
  .stat-filter-row--time :deep(.el-form-item) {
    grid-column: span 2;
  }
}
@media (max-width: 420px) {
  .stat-filter-row {
    grid-template-columns: 1fr;
  }
  .stat-span-2,
  .stat-filter-row--time :deep(.el-form-item) {
    grid-column: span 1;
  }
}
</style>
