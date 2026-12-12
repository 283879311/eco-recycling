<template>
  <PageContainer>
    <ProTable ref="tableRef" :table="table" selection row-key="id" :search-expanded="true" :actions-width="160">
      <template #search>
        <!-- 地址五级占第一排（六列栅格：五个下拉 + 按钮列），订单号与时间落第二排。 -->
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
        <el-form-item :label="$t('biz.order.station')">
          <el-select v-model="table.query.stationId" :placeholder="$t('biz.order.stationPlaceholder')" clearable filterable @change="loadStations">
            <el-option v-for="s in stations" :key="s.id" :label="s.name" :value="s.id" />
          </el-select>
        </el-form-item>
        <el-form-item :label="$t('biz.order.orderNo')" class="is-wide">
          <el-input v-model="table.query.orderNo" :placeholder="$t('biz.order.orderNoPlaceholder')" clearable />
        </el-form-item>
        <el-form-item :label="$t('biz.order.beginTime')">
          <el-date-picker v-model="table.query.beginTime" type="date" value-format="YYYY-MM-DD" clearable />
        </el-form-item>
        <el-form-item :label="$t('biz.order.endTime')">
          <el-date-picker v-model="table.query.endTime" type="date" value-format="YYYY-MM-DD" clearable />
        </el-form-item>
      </template>

      <template #toolbar>
        <el-button v-permisaction="['admin:bizOrder:add']" type="primary" @click="formRef?.open()">
          {{ $t('common.add') }}
        </el-button>
        <el-button @click="selectAll">{{ $t('biz.order.selectAll') }}</el-button>
        <el-button @click="selectNone">{{ $t('biz.order.selectNone') }}</el-button>
        <el-button
          v-permission="['admin']"
          type="danger"
          plain
          :disabled="table.multiple"
          :loading="removing"
          @click="remove(table.selectedIds)"
        >
          {{ $t('common.delete') }}
        </el-button>
      </template>

      <el-table-column :label="$t('biz.order.orderNo')" prop="orderNo" min-width="160" />
      <el-table-column :label="$t('biz.order.stationNames')" prop="stationNames" min-width="140" show-overflow-tooltip>
        <template #default="{ row }">{{ row.stationNames || $t('biz.order.unassigned') }}</template>
      </el-table-column>
      <el-table-column :label="$t('biz.order.driverName')" prop="driverName" min-width="100">
        <template #default="{ row }">{{ row.driverName || '-' }}</template>
      </el-table-column>
      <el-table-column :label="$t('biz.order.status')" prop="status" min-width="110">
        <template #default="{ row }">
          <el-dropdown trigger="click" @command="(cmd: number) => changeStatus(row, cmd)">
            <el-tag
              class="status-tag"
              :type="row.status === 30 ? 'success' : (row.status === 20 ? 'primary' : 'info')"
            >
              {{ statusLabel(row.status) }}
            </el-tag>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item
                  v-for="opt in STATUS_OPTIONS"
                  :key="opt.value"
                  :command="opt.value"
                  :disabled="opt.value === row.status"
                >
                  {{ opt.label }}
                </el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </template>
      </el-table-column>
      <el-table-column :label="$t('biz.order.stationRegions')" prop="stationRegions" min-width="200" show-overflow-tooltip>
        <template #default="{ row }">{{ row.stationRegions || '-' }}</template>
      </el-table-column>
      <el-table-column :label="$t('biz.order.collectAddress')" min-width="160" show-overflow-tooltip>
        <template #default="{ row }">{{ row.planAddress || row.loadAddress || '-' }}</template>
      </el-table-column>
      <el-table-column :label="$t('biz.order.images')" min-width="140">
        <template #default="{ row }">
          <div v-if="parseImages(row).length" class="order-cell-images">
            <el-image
              v-for="(img, i) in parseImages(row)"
              :key="i"
              :src="img"
              :preview-src-list="parseImages(row)"
              :initial-index="i"
              fit="cover"
              preview-teleported
              lazy
            />
          </div>
          <span v-else>-</span>
        </template>
      </el-table-column>
      <el-table-column :label="$t('biz.order.totalWeight')" prop="totalWeight" min-width="100">
        <template #default="{ row }">
          <span v-if="row.totalWeight != null">{{ row.totalWeight }} kg</span>
          <span v-else>-</span>
        </template>
      </el-table-column>
      <el-table-column :label="$t('biz.order.createdAt')" min-width="150">
        <template #default="{ row }"><DateCell :value="row.createdAt" /></template>
      </el-table-column>

      <template #actions="{ row }">
        <el-button v-permisaction="['admin:bizOrder:query']" link type="primary" @click="openTrace(row)">
          {{ $t('biz.order.viewDetail') }}
        </el-button>
        <el-button v-permisaction="['admin:bizOrder:edit']" link type="primary" @click="formRef?.openEdit(row)">
          {{ $t('common.edit') }}
        </el-button>
        <el-dropdown trigger="click" @command="(cmd: string) => onRowCommand(cmd, row)">
          <el-button link type="primary">{{ $t('common.actions') }}</el-button>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item command="supply">{{ $t('biz.order.supply') }}</el-dropdown-item>
              <el-dropdown-item v-permission="['admin']" command="delete" divided>{{ $t('common.delete') }}</el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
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
import { useRemove, useTable } from '@/composables'

import { ElMessage } from 'element-plus'
import { delBizOrder, listBizOrder, updateOrderStatus } from '@/api/bizOrder'
import type { BizOrderItem, BizOrderQuery } from '@/api/bizOrder'
import { getRegionOptions, listCommunity } from '@/api/bizSetting'
import type { RegionOption } from '@/api/bizSetting'
import OrderForm from '../order/form.vue'
import SupplyDialog from '../supply/index.vue'

defineOptions({ name: 'BizOrderLedgerManage' })

const { t } = useI18n()
// 状态下拉选项：四个状态自由互改（后台运营操作，不驱动司机打卡状态机）。
const STATUS_OPTIONS = [
  { value: 10, label: t('biz.order.statusPending') },
  { value: 20, label: t('biz.order.statusActive') },
  { value: 30, label: t('biz.order.statusSettled') },
  { value: 90, label: t('biz.order.statusCancelled') }
]

const changeStatus = async(row: BizOrderItem, status: number) => {
  if (row.status === status || row.id === undefined) return
  await updateOrderStatus(row.id, status)
  row.status = status
  ElMessage.success(t('biz.order.statusUpdated'))
}

// images 落库为 JSON 数组字符串；解析失败或为空都按无图处理。
const parseImages = (row: BizOrderItem): string[] => {
  if (!row.images) return []
  try {
    const arr = JSON.parse(row.images)
    return Array.isArray(arr) ? arr.filter((u) => typeof u === 'string' && u.startsWith('/static/uploadfile/')) : []
  } catch {
    return []
  }
}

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

const formRef = ref<{ open: () => void, openEdit: (row: BizOrderItem) => Promise<void> }>()

// 全选/全不选只作用于当前页：ProTable 暴露 toggleRowSelection，逐行切换即可。
const tableRef = ref<{ toggleRowSelection: (row: BizOrderItem, selected?: boolean) => void }>()
const selectAll = () => { table.rows.forEach((row) => tableRef.value?.toggleRowSelection(row, true)) }
const selectNone = () => { table.rows.forEach((row) => tableRef.value?.toggleRowSelection(row, false)) }

const { remove, removing } = useRemove({
  api: (ids) => delBizOrder(ids),
  onSuccess: () => table.getList()
})

const onRowCommand = (cmd: string, row: BizOrderItem) => {
  if (cmd === 'supply') supplyRef.value?.open(row)
  if (cmd === 'delete') void remove(row.id)
}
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

<style scoped>
.order-cell-images {
  display: flex;
  gap: 4px;
  flex-wrap: wrap;
}
.order-cell-images .el-image {
  width: 40px;
  height: 40px;
  border-radius: 4px;
}
.status-tag {
  cursor: pointer;
}
</style>
