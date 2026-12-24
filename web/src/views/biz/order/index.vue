<template>
  <PageContainer>
    <!-- 站长只看自己站点的单，未绑站点时列表必然为空：把原因说清楚，
         否则用户会当成查询出错或数据丢了。 -->
    <el-alert
      v-if="noStation"
      class="order-no-station"
      type="warning"
      :closable="false"
      show-icon
      :title="$t('biz.order.noStationTitle')"
    >
      <template #default>{{ $t('biz.order.noStationHint') }}</template>
    </el-alert>
    <ProTable ref="tableRef" :table="table" selection row-key="id" :search-expanded="true" :actions-width="90">
      <template #search>
        <!-- 地址五级占第一排（六列栅格：五个下拉 + 按钮列），回收单号与时间落第二排。 -->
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

      <!-- 收运时间线：与「查看详细」同权限口径，无 query 权限不显示展开箭头 -->
      <el-table-column v-if="canTrace" type="expand" width="36">
        <template #default="{ row }">
          <OrderTraceExpand :order-id="row.id" />
        </template>
      </el-table-column>

      <el-table-column :label="$t('biz.order.orderNo')" prop="orderNo" min-width="160" />
      <el-table-column :label="$t('biz.order.stationNames')" prop="stationNames" min-width="140" show-overflow-tooltip>
        <template #default="{ row }">{{ row.stationNames || $t('biz.order.unassigned') }}</template>
      </el-table-column>
      <el-table-column :label="$t('biz.order.staffName')" prop="staffName" min-width="100">
        <template #default="{ row }">{{ row.staffName || '-' }}</template>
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
      <el-table-column :label="$t('biz.order.images')" min-width="150">
        <template #default="{ row }">
          <div v-if="orderImages(row).length" class="order-cell-images">
            <el-image
              v-for="(img, i) in orderImages(row).slice(0, 3)"
              :key="i"
              :src="img"
              :preview-src-list="orderImages(row)"
              :initial-index="i"
              fit="cover"
              preview-teleported
              lazy
            />
            <span v-if="orderImages(row).length > 3" class="order-cell-images__more">
              +{{ orderImages(row).length - 3 }}
            </span>
          </div>
          <span v-else>-</span>
        </template>
      </el-table-column>
      <el-table-column :label="$t('biz.order.grossWeight')" prop="grossWeight" min-width="110">
        <template #default="{ row }">
          <span v-if="row.grossWeight != null">{{ row.grossWeight }} kg</span>
          <span v-else>-</span>
        </template>
      </el-table-column>
      <el-table-column :label="$t('biz.order.vehiclePlateTare')" min-width="170">
        <template #default="{ row }">
          <span v-if="row.plateNoSnapshot">
            {{ row.plateNoSnapshot }}（{{ row.tareWeightSnapshot != null ? row.tareWeightSnapshot + ' kg' : '-' }}）
          </span>
          <span v-else>-</span>
        </template>
      </el-table-column>
      <el-table-column :label="$t('biz.order.netWeight')" prop="netWeight" min-width="110">
        <template #default="{ row }">
          <span v-if="netWeightOf(row) != null">{{ netWeightOf(row) }} kg</span>
          <span v-else>-</span>
        </template>
      </el-table-column>
      <el-table-column :label="$t('biz.order.createdAt')" min-width="150">
        <template #default="{ row }"><DateCell :value="row.createdAt" /></template>
      </el-table-column>

      <template #actions="{ row }">
        <!-- 操作列右固定，收成单枚「更多」图标下拉，避免宽列挤占数据列宽度 -->
        <el-dropdown trigger="click" @command="(cmd: string) => onRowCommand(cmd, row)">
          <el-button link type="primary" class="row-icon-action" :title="$t('biz.category.moreActions')">
            <el-icon><MoreFilled /></el-icon>
          </el-button>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item v-permisaction="['admin:bizOrder:query']" command="trace">
                {{ $t('biz.order.viewDetail') }}
              </el-dropdown-item>
              <el-dropdown-item v-permisaction="['admin:bizOrder:edit']" command="edit">
                {{ $t('common.edit') }}
              </el-dropdown-item>
              <el-dropdown-item v-permisaction="['admin:bizOrder:edit']" command="settle">
                {{ $t('biz.order.settleAction') }}
              </el-dropdown-item>
              <el-dropdown-item v-permission="['admin']" command="delete" divided>
                {{ $t('common.delete') }}
              </el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
      </template>
    </ProTable>

    <OrderForm ref="formRef" @success="onFormSuccess" />
    <OrderSettle ref="settleRef" @success="onFormSuccess" />
  </PageContainer>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import type { Ref } from 'vue'

import { useUserStore } from '@/stores/user'
import PageContainer from '@/components/PageContainer/index.vue'
import ProTable from '@/components/ProTable/index.vue'
import DateCell from '@/components/DateCell/index.vue'
import OrderTraceExpand from '@/components/biz/OrderTraceExpand.vue'
import { invalidateTraceCache } from '@/components/biz/traceCache'
import { useRemove, useTable } from '@/composables'

import { ElMessage } from 'element-plus'
import { delBizOrder, listBizOrder, updateOrderStatus } from '@/api/bizOrder'
import type { BizOrderItem, BizOrderQuery } from '@/api/bizOrder'
import { getRegionOptions, listCommunity } from '@/api/bizSetting'
import type { RegionOption } from '@/api/bizSetting'
import OrderForm from '../order/form.vue'
import OrderSettle from './settle.vue'

defineOptions({ name: 'BizOrderLedgerManage' })

const { t } = useI18n()
const userStore = useUserStore()

// 展开行展示的就是「查看详细」那份回溯数据，权限口径必须一致：
// 没有 query 权限的人不该靠展开箭头绕过去。
const canTrace = computed(() => {
  const permissions = userStore.permisaction || []
  return permissions.includes('*:*:*') || permissions.includes('admin:bizOrder:query')
})

// 站长（回收站长）的数据范围是「自己绑定的站点」，没绑站点就什么都看不到。
// 这种情况不报错、列表就是空的，所以单独探一次站点回落出提示，避免误判为查询失败。
const isStationChief = computed(() => (userStore.roles || []).includes('station_chief'))
const noStation = ref(false)

const checkStationBound = async() => {
  if (!isStationChief.value) return
  try {
    const res = await listCommunity({ status: 1, pageIndex: 1, pageSize: 1 })
    noStation.value = !res.data?.list?.length
  } catch {
    // 探测失败不打扰用户：真正的列表请求会自己报错
    noStation.value = false
  }
}
// 状态下拉选项：四个状态自由互改（后台运营操作，不驱动回收人员打卡状态机）。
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
  invalidateTraceCache(row.id)
  ElMessage.success(t('biz.order.statusUpdated'))
}

// 现场图片合集：一单多现场后后端把该单所有现场图片去重合并到 loadImages，
// 老单（没有现场记录）后端回退主表 images，两个字段都解析。
const orderImages = (row: BizOrderItem): string[] => {
  const raw = row.loadImages || row.images
  if (!raw) return []
  try {
    const arr = JSON.parse(raw)
    return Array.isArray(arr) ? arr.filter((u): u is string => typeof u === 'string' && u !== '') : []
  } catch {
    return []
  }
}

/** 货物净重：新单读 netWeight，老单回退 total_weight（历史单没有拆分列） */
const netWeightOf = (row: BizOrderItem): number | string | null => {
  if (row.netWeight != null) return row.netWeight
  return row.totalWeight != null ? row.totalWeight : null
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
const settleRef = ref<{ open: (row: BizOrderItem) => void }>()

// 全选/全不选只作用于当前页：ProTable 暴露 toggleRowSelection，逐行切换即可。
const tableRef = ref<{ toggleRowSelection: (row: BizOrderItem, selected?: boolean) => void }>()
const selectAll = () => { table.rows.forEach((row) => tableRef.value?.toggleRowSelection(row, true)) }
const selectNone = () => { table.rows.forEach((row) => tableRef.value?.toggleRowSelection(row, false)) }

const { remove, removing } = useRemove({
  api: (ids) => delBizOrder(ids),
  onSuccess: () => {
    // 删除后整表刷新，展开行的回溯缓存一并清掉，避免 id 残留
    invalidateTraceCache()
    table.getList()
  }
})

// 编辑/新增后：时间线可能随货物、重量变化，清缓存再刷新列表
const onFormSuccess = () => {
  invalidateTraceCache()
  table.getList()
}

const onRowCommand = (cmd: string, row: BizOrderItem) => {
  if (cmd === 'trace') {
    openTrace(row)
  } else if (cmd === 'edit') {
    formRef.value?.openEdit(row)
  } else if (cmd === 'settle') {
    settleRef.value?.open(row)
  } else if (cmd === 'delete') {
    void remove(row.id)
  }
}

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
  void checkStationBound()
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
.order-no-station {
  margin-bottom: 12px;
}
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
.order-cell-images__more {
  align-self: center;
  color: var(--el-text-color-secondary);
  font-size: 12px;
}
.status-tag {
  cursor: pointer;
}

/* 操作列只剩一枚图标按钮，居中显示 */
:deep(.pro-table__actions .cell) {
  text-align: center;
}
</style>
