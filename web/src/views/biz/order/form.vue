<template>
  <el-dialog
    v-model="form.visible"
    :title="form.title"
    width="760px"
    :close-on-click-modal="false"
    @closed="onClosed"
  >
    <el-form
      :ref="form.bindFormRef"
      v-loading="form.loading"
      :model="form.model"
      :rules="form.rules"
      label-width="auto"
    >
      <el-form-item :label="$t('biz.order.staff')" prop="staffId">
        <el-select
          v-model="form.model.staffId"
          filterable
          clearable
          :placeholder="$t('biz.order.ruleStaff')"
        >
          <el-option
            v-for="item in staffOptions"
            :key="item.userId"
            :label="staffLabel(item)"
            :value="item.userId"
          />
        </el-select>
      </el-form-item>
      <el-form-item :label="$t('biz.order.vehicle')" prop="vehicleId">
        <div class="vehicle-pick">
          <el-select
            v-model="form.model.vehicleId"
            filterable
            :placeholder="$t('biz.order.ruleVehicle')"
            class="vehicle-pick__select"
          >
            <el-option
              v-for="item in vehicleList"
              :key="item.id"
              :label="vehicleLabel(item)"
              :value="item.id as number"
            />
          </el-select>
          <el-button link type="primary" :icon="Plus" @click="vehicleDialogRef?.open()">
            {{ $t('biz.order.vehicleAdd') }}
          </el-button>
        </div>
      </el-form-item>
      <el-form-item :label="$t('biz.order.source')" prop="source">
        <el-select v-model="form.model.source" :placeholder="$t('biz.order.ruleSource')">
          <el-option :label="$t('biz.order.source1')" :value="1" />
          <el-option :label="$t('biz.order.source2')" :value="2" />
          <el-option :label="$t('biz.order.source3')" :value="3" />
        </el-select>
      </el-form-item>
      <el-form-item :label="$t('biz.order.orderStatus')">
        <el-radio-group v-model="form.model.status">
          <el-radio :value="10">{{ $t('biz.order.createStatusPending') }}</el-radio>
          <el-radio v-if="form.isEdit" :value="20">{{ $t('biz.order.statusActive') }}</el-radio>
          <el-radio :value="30">{{ $t('biz.order.createStatusDone') }}</el-radio>
          <el-radio :value="90">{{ $t('biz.order.createStatusCancelled') }}</el-radio>
        </el-radio-group>
      </el-form-item>
      <el-form-item :label="$t('biz.order.appointTime')" prop="appointTime">
        <el-date-picker
          v-model="form.model.appointTime"
          type="datetime"
          value-format="YYYY-MM-DDTHH:mm:ssZ"
          :placeholder="$t('common.selectPlaceholder')"
        />
      </el-form-item>
      <el-form-item :label="$t('biz.order.goodsDesc')" prop="goodsDesc">
        <el-tree-select
          v-model="goodsIds"
          multiple
          filterable
          default-expand-all
          clearable
          :data="categoryTree"
          node-key="id"
          :props="{ label: 'name', children: 'children' }"
          :placeholder="$t('biz.order.goodsDescPlaceholder')"
        />
      </el-form-item>

      <!-- 收运现场：一单可多次收运，每个现场各自一组补拍图片 -->
      <el-form-item :label="$t('biz.order.sites')" class="site-item">
        <div class="site-block">
          <!-- 回收人员打卡上报的现场只读：后台只做补录，不覆盖回收人员数据 -->
          <div v-if="staffSites.length" class="site-readonly">
            <div class="site-readonly__title">{{ $t('biz.order.siteReadonlyTip') }}</div>
            <div v-for="(rec, i) in staffSites" :key="'staff-' + i" class="site-readonly__row">
              <el-tag size="small" type="info">
                {{ $t('biz.order.siteFromStaff') }} {{ rec.pointSeq }}
              </el-tag>
              <span class="site-readonly__name">{{ rec.stationName || '-' }}</span>
              <span class="site-readonly__addr">{{ rec.address || '-' }}</span>
              <span class="site-readonly__count">{{ $t('biz.trace.photoCount', { n: (rec.photos || []).length }) }}</span>
            </div>
          </div>

          <div v-for="(row, i) in siteRows" :key="'site-' + i" class="site-card">
            <div class="site-card__head">
              <span class="site-card__no">{{ $t('biz.order.siteNo', { n: staffSites.length + i + 1 }) }}</span>
              <el-button link type="danger" @click="removeSite(i)">
                {{ $t('common.delete') }}
              </el-button>
            </div>
            <el-select
              v-model="row.stationId"
              filterable
              clearable
              class="site-card__station"
              :placeholder="$t('biz.order.siteStationPlaceholder')"
              @change="(v: number) => onSiteStationChange(row, v)"
            >
              <el-option
                v-for="item in communityList"
                :key="item.id"
                :label="siteOptionLabel(item)"
                :value="item.id as number"
              />
            </el-select>
            <el-input
              v-model="row.address"
              clearable
              class="site-card__address"
              :placeholder="$t('biz.order.siteAddressPlaceholder')"
            />
            <el-upload
              v-model:file-list="row.files"
              list-type="picture-card"
              accept="image/*"
              :limit="6"
              :http-request="(opts: UploadRequestOptions) => uploadSiteImage(opts, row)"
              :on-preview="previewImage"
              :on-exceed="() => msgError(t('biz.order.siteImagesMax'))"
              class="site-card__upload"
            >
              <el-icon><Plus /></el-icon>
            </el-upload>
          </div>

          <el-empty
            v-if="!siteRows.length && !staffSites.length"
            :image-size="52"
            :description="$t('biz.order.siteEmpty')"
          />
          <el-button link type="primary" :icon="Plus" @click="addSite">
            {{ $t('biz.order.siteAdd') }}
          </el-button>
        </div>
      </el-form-item>

      <!-- 回场结算：回到分拣站补拍图片 + 整车总重量，录完回收单即完成 -->
      <el-form-item :label="$t('biz.order.settleSection')" class="site-item">
        <div class="settle-block">
          <div class="settle-block__row">
            <el-select
              v-model="settleStationId"
              filterable
              clearable
              class="settle-block__station"
              :placeholder="$t('biz.order.settleSortingStationPlaceholder')"
            >
              <el-option
                v-for="item in sortingStations"
                :key="item.id"
                :label="siteOptionLabel(item)"
                :value="item.id as number"
              />
            </el-select>
            <el-input-number
              v-model="settleWeight"
              :min="0"
              :max="999999"
              :precision="3"
              :controls="false"
              class="settle-block__weight"
              :placeholder="$t('biz.order.settleGrossWeightPlaceholder')"
            />
            <span class="settle-block__unit">kg</span>
          </div>
          <div class="settle-block__tip">
            {{ selectedVehiclePlate ? $t('biz.order.settleVehicleHint', { plate: selectedVehiclePlate, tare: selectedVehicleTare }) : $t('biz.order.ruleVehicle') }}
            · {{ $t('biz.order.settleNetWeight') }} {{ settleNetWeight == null ? '-' : settleNetWeight + ' kg' }}
          </div>
          <el-upload
            v-model:file-list="settleFiles"
            list-type="picture-card"
            accept="image/*"
            :limit="6"
            :http-request="uploadSettleImage"
            :on-preview="previewImage"
            :on-exceed="() => msgError(t('biz.order.siteImagesMax'))"
            class="site-card__upload"
          >
            <el-icon><Plus /></el-icon>
          </el-upload>
          <div class="settle-block__tip">{{ $t('biz.order.settleTip') }}</div>
          <div v-if="hasSettle" class="settle-block__warn">{{ $t('biz.order.settleExisting') }}</div>
          <div v-if="!sortingStations.length" class="settle-block__warn">
            {{ $t('biz.order.settleNoStation') }}
          </div>
        </div>
      </el-form-item>

      <el-form-item :label="$t('biz.order.remark')" prop="remark">
        <el-input v-model="form.model.remark" type="textarea" :rows="2" />
      </el-form-item>
    </el-form>
    <el-image-viewer
      v-if="viewerVisible"
      :url-list="[viewerUrl]"
      @close="viewerVisible = false"
    />
    <template #footer>
      <el-button @click="form.close">{{ $t('common.dialogCancel') }}</el-button>
      <el-button type="primary" :loading="form.submitting" @click="submit">
        {{ $t('biz.order.save') }}
      </el-button>
    </template>
  </el-dialog>
  <VehicleCreateDialog ref="vehicleDialogRef" @created="onVehicleCreated" />
</template>

<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { Plus } from '@element-plus/icons-vue'
import { useI18n } from 'vue-i18n'
import type { FormRules } from 'element-plus'

import { useForm } from '@/composables'
import { addBizOrder, getBizOrder, listStaffOptions, updateBizOrder, uploadOrderImage } from '@/api/bizOrder'
import VehicleCreateDialog from '@/components/biz/VehicleCreateDialog.vue'
import { vehicleOptions as fetchVehicleOptions } from '@/api/bizVehicle'
import type { VehicleOption } from '@/api/bizVehicle'
import { msgError } from '@/utils/message'
import type { UploadFile, UploadRequestOptions } from 'element-plus'
import { listGoodsCategoryTree } from '@/api/bizCategory'
import { communityOptions } from '@/api/bizSetting'
import type {
  BizOrderForm, BizOrderItem, BizOrderLoadRecord, BizTraceResp,
  StaffOption, OrderSettleInput, OrderSiteInput
} from '@/api/bizOrder'
import type { CommunityOption } from '@/api/bizSetting'
import type { GoodsCategoryNode } from '@/api/bizCategory'
import type { ApiResponse } from '@/types/api'

defineOptions({ name: 'BizOrderForm' })

const emit = defineEmits<{ success: [] }>()
const { t } = useI18n()
const staffOptions = ref<StaffOption[]>([])
const vehicleList = ref<VehicleOption[]>([])
const vehicleDialogRef = ref<InstanceType<typeof VehicleCreateDialog>>()

/** 「车牌号（自重 kg）」：选车时一眼看到自重，便于核对净重计算基准 */
function vehicleLabel(item: VehicleOption) {
  const tare = item.tareWeight != null ? Number(item.tareWeight) : 0
  return (item.plateNo || '') + '（' + tare + ' kg）'
}

/** 拉取启用中的车辆；编辑回填时若原车辆已停用，保留一条快照选项以便显示 */
const loadVehicles = async(keep?: { id?: number; plateNo?: string; tareWeight?: number | string | null }) => {
  try {
    const res = await fetchVehicleOptions()
    vehicleList.value = res.data || []
  } catch {
    vehicleList.value = []
  }
  if (keep?.id && !vehicleList.value.some((item) => item.id === keep.id)) {
    vehicleList.value.push({
      id: keep.id,
      plateNo: `${keep.plateNo || ''} (${t('biz.order.vehicleDisabled')})`,
      tareWeight: keep.tareWeight ?? 0
    })
  }
}

const onVehicleCreated = async(item: { id?: number }) => {
  await loadVehicles()
  if (item?.id) {
    form.model.vehicleId = item.id
  }
}

/**
 * 员工下拉里的人员名：姓名 → 微信昵称 → 员工编号，与后台各列表口径一致。
 *
 * 不拿 username 兜底：微信注册账号的 username 是 "wx_"+openid，下拉里显示
 * 一长串 openid，选人的管理员根本不知道自己选的是谁。
 */
function staffLabel(item: StaffOption) {
  const name = item.nickName || item.wxNickName || item.staffNo || '未填姓名'
  // 已经有姓名/昵称时把工号放括号里，方便和员工列表、审核页对号
  return item.staffNo && name !== item.staffNo ? `${name}（${item.staffNo}）` : name
}
const communityList = ref<CommunityOption[]>([])
const categoryTree = ref<GoodsCategoryNode[]>([])
const viewerUrl = ref('')
const viewerVisible = ref(false)
const goodsIds = ref<number[]>([])
// 编辑回填期间禁止把 goodsIds 反写回 goodsDesc，否则未匹配到分类树的文本会丢失。
let hydrating = false

/** 一个后台补录的收运现场：站点 + 地址 + 该现场补拍图片 */
interface SiteRow {
  stationId?: number
  address?: string
  files: UploadFile[]
}

const siteRows = ref<SiteRow[]>([])
/** 回收人员打卡上报的现场：只读展示，不参与提交 */
const staffSites = ref<BizOrderLoadRecord[]>([])
const settleStationId = ref<number>()
/** 回场结算录入的总毛重（净重 = 毛重 - 车辆自重，仅展示，后端会按库中车辆重算） */
const settleWeight = ref<number>()
const settleFiles = ref<UploadFile[]>([])
const hasSettle = ref(false)

/** 当前选中的车辆（结算区展示车牌与自重，并实时计算净重） */
const selectedVehicle = computed(() =>
  vehicleList.value.find((item) => item.id === form.model.vehicleId)
)
const selectedVehiclePlate = computed(() => selectedVehicle.value?.plateNo || '')
const selectedVehicleTare = computed(() => {
  const raw = selectedVehicle.value?.tareWeight
  return raw == null ? 0 : Number(raw)
})
const settleNetWeight = computed<number | null>(() => {
  if (settleWeight.value == null || !selectedVehicle.value) return null
  const n = Number(settleWeight.value) - selectedVehicleTare.value
  if (!Number.isFinite(n)) return null
  return Math.round(n * 1000) / 1000
})
/** 每次编辑打开时暂存 Trace 响应，回填现场区用 */
let editTrace: BizTraceResp = {}

/** 回场结算只允许选分拣站（biz_community.type=2） */
const sortingStations = computed(() => communityList.value.filter((item) => item.type === 2))

const siteOptionLabel = (item: CommunityOption): string =>
  item.district ? `${item.name}（${item.district}）` : (item.name || '')

const categoryNameMap = computed(() => {
  const map = new Map<number, string>()
  const walk = (nodes: GoodsCategoryNode[]) => {
    for (const n of nodes || []) {
      if (n.id !== undefined && n.name) map.set(n.id, n.name)
      if (n.children?.length) walk(n.children)
    }
  }
  walk(categoryTree.value)
  return map
})

watch(goodsIds, (ids) => {
  if (hydrating) return
  form.model.goodsDesc = (ids || [])
    .map((id) => categoryNameMap.value.get(id))
    .filter(Boolean)
    .join('、')
})

// 新建弹窗默认预填当前时间，格式与 el-date-picker 的 value-format 一致。
const currentDateTime = (): string => {
  const d = new Date()
  const pad = (n: number): string => String(n).padStart(2, '0')
  const offset = -d.getTimezoneOffset()
  const sign = offset >= 0 ? '+' : '-'
  const zone = `${sign}${pad(Math.floor(Math.abs(offset) / 60))}:${pad(Math.abs(offset) % 60)}`
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}${zone}`
}

const rules = computed<FormRules>(() => ({
  staffId: [{ required: true, message: t('biz.order.ruleStaff'), trigger: 'change' }],
  vehicleId: [{ required: true, message: t('biz.order.ruleVehicle'), trigger: 'change' }],
  source: [{ required: true, message: t('biz.order.ruleSource'), trigger: 'change' }]
}))

/** 组装提交用的现场数组：图片取已上传成功的 URL */
const buildSites = (): OrderSiteInput[] => siteRows.value.map((row) => ({
  stationId: row.stationId,
  address: row.address,
  images: row.files.map((f) => f.url).filter((u): u is string => !!u)
}))

/** 回场结算三项全空表示不提交；只要动了一项就必须填完整（提交前校验拦截） */
const settleTouched = (): boolean =>
  settleStationId.value !== undefined || !!settleWeight.value || settleFiles.value.length > 0

const buildSettle = (): OrderSettleInput | undefined => {
  if (!settleTouched()) return undefined
  return {
    stationId: settleStationId.value,
    images: settleFiles.value.map((f) => f.url).filter((u): u is string => !!u),
    grossWeight: Number(settleWeight.value || 0)
  }
}

/** 计划地址取第一个有地址的现场，列表「收运地址」列直接可见 */
const primaryAddress = (): string | undefined =>
  siteRows.value.map((r) => r.address).find((a) => !!a && a.trim() !== '')

const form = useForm<BizOrderForm, number>({
  defaultModel: () => ({
    staffId: undefined,
    vehicleId: undefined,
    source: undefined,
    status: 10,
    appointTime: currentDateTime(),
    goodsDesc: undefined,
    remark: undefined
  }),
  rules,
  idKey: 'id',
  api: {
    get: async(id: number) => {
      const res = await getBizOrder(id)
      editTrace = res.data || {}
      return { data: toForm((editTrace.order || {}) as Record<string, unknown>) } as unknown as ApiResponse<BizOrderForm>
    },
    add: (model: BizOrderForm) => addBizOrder({
      ...model,
      appointTime: model.appointTime || undefined,
      planAddress: primaryAddress(),
      sites: buildSites(),
      settle: buildSettle()
    }),
    update: (model: BizOrderForm) => updateBizOrder(model.id as number, {
      ...model,
      appointTime: model.appointTime || undefined,
      planAddress: primaryAddress(),
      sites: buildSites(),
      settle: buildSettle()
    })
  },
  title: {
    create: computed(() => t('biz.order.createTitle')),
    edit: computed(() => t('biz.order.editTitle'))
  },
  onSuccess: () => emit('success')
})

// 详情里的 order 是完整模型；只挑表单可编辑字段回填。
// 总重量与现场图片由 load_record / settle_record 承载，这里不再回填主表旧字段。
const toForm = (o: Record<string, unknown>): BizOrderForm => ({
  id: typeof o.id === 'number' ? o.id : undefined,
  staffId: typeof o.staffId === 'number' ? o.staffId : undefined,
  vehicleId: typeof o.vehicleId === 'number' ? o.vehicleId : undefined,
  source: typeof o.source === 'number' ? o.source : undefined,
  status: typeof o.status === 'number' ? o.status : 10,
  planAddress: typeof o.planAddress === 'string' ? o.planAddress : undefined,
  planLng: typeof o.planLng === 'number' ? o.planLng : undefined,
  planLat: typeof o.planLat === 'number' ? o.planLat : undefined,
  appointTime: typeof o.appointTime === 'string' ? o.appointTime : undefined,
  goodsDesc: typeof o.goodsDesc === 'string' ? o.goodsDesc : undefined,
  remark: typeof o.remark === 'string' ? o.remark : undefined
})

// 货物描述是「、」连接的名称，按当前分类树反查成节点 id 才能回填多选。
const findGoodsIds = (desc?: string): number[] => {
  const ids: number[] = []
  for (const name of (desc || '').split('、').filter(Boolean)) {
    let found: number | undefined
    const walk = (nodes: GoodsCategoryNode[]) => {
      for (const n of nodes || []) {
        if (n.name === name && n.id !== undefined) {
          found = n.id
          return
        }
        if (n.children?.length) walk(n.children)
        if (found !== undefined) return
      }
    }
    walk(categoryTree.value)
    if (found !== undefined) ids.push(found)
  }
  return ids
}

/** 把 LoadRecord 还原成编辑行 */
const toSiteRow = (rec: BizOrderLoadRecord): SiteRow => ({
  stationId: rec.stationId,
  address: rec.address || '',
  files: (rec.photos || []).map((url) => ({
    name: url.split('/').pop() || 'photo',
    url
  })) as UploadFile[]
})

const openEdit = async(row: BizOrderItem) => {
  if (row.id === undefined) return
  // 直接点「修改」时新增弹窗可能没打开过，下拉与分类树需要现拉，
  // 否则现场站点会显示成裸 ID、货物多选回填不出来。
  if (!communityList.value.length) await loadCommunities()
  if (!categoryTree.value.length) await loadCategories()
  hydrating = true
  await form.openEdit(row.id)
  const snapOrder = (editTrace.order || {}) as Record<string, unknown>
  await loadVehicles({
    id: typeof snapOrder.vehicleId === 'number' ? snapOrder.vehicleId : undefined,
    plateNo: typeof snapOrder.plateNoSnapshot === 'string' ? snapOrder.plateNoSnapshot : undefined,
    tareWeight: typeof snapOrder.tareWeightSnapshot === 'number'
      ? snapOrder.tareWeightSnapshot
      : (typeof snapOrder.tareWeightSnapshot === 'string' ? Number(snapOrder.tareWeightSnapshot) : undefined)
  })
  if (!staffOptions.value.length) await loadStaffs(undefined, true)
  const loads = editTrace.loads || []
  staffSites.value = loads.filter((item) => item.dataSource !== 1)
  const adminSites = loads.filter((item) => item.dataSource === 1)
  if (adminSites.length) {
    siteRows.value = adminSites.map(toSiteRow)
  } else if (editTrace.defaultSites?.length) {
    // 老单（改造前录的、没有现场记录）：用回收员归属站点 + 原地址/图片补一行，
    // 保存后这类单就有了真实站点，列表展示与筛选不再依赖兜底。
    siteRows.value = editTrace.defaultSites.map((site) => ({
      stationId: site.stationId,
      address: site.address || form.model.planAddress || '',
      files: (site.images || []).map((url) => ({
        name: url.split('/').pop() || 'photo',
        url
      })) as UploadFile[]
    }))
  } else {
    siteRows.value = []
  }
  const settle = editTrace.settle
  hasSettle.value = !!settle
  settleStationId.value = settle?.stationId
  settleWeight.value = settle?.grossWeight != null
    ? Number(settle.grossWeight)
    : (settle?.totalWeight ? Number(settle.totalWeight) : undefined)
  settleFiles.value = (settle?.photos || []).map((url) => ({
    name: url.split('/').pop() || 'photo',
    url
  })) as UploadFile[]
  await nextTick()
  goodsIds.value = findGoodsIds(form.model.goodsDesc)
  await nextTick()
  hydrating = false
}

// 回收人员名单来自站点员工：打开弹窗拉全量，选了收运现场后按第一个站点过滤。
// keepSelected=true 用于编辑回填：单据上已指派的回收人员即便不在当前名单里也保留，
// 避免打开编辑弹窗就把人清掉。
const loadStaffs = async(stationId?: number, keepSelected = false) => {
  try {
    const res = await listStaffOptions('', stationId)
    staffOptions.value = res.data || []
    const hit = staffOptions.value.some((item) => item.userId === form.model.staffId)
    if (!keepSelected && form.model.staffId !== undefined && !hit) {
      form.model.staffId = undefined
    }
  } catch {
    staffOptions.value = []
  }
}

const addSite = () => {
  siteRows.value.push({ stationId: undefined, address: '', files: [] })
}

const removeSite = (index: number) => {
  siteRows.value.splice(index, 1)
}

// 选站点自动带出地址：区县 + 详细地址，用户仍可在现场改。
const onSiteStationChange = (row: SiteRow, stationId: number) => {
  const hit = communityList.value.find((item) => item.id === stationId)
  if (!hit) return
  row.address = [hit.district, hit.address || hit.name].filter(Boolean).join(' ')
  // 回收人员名单随第一个现场联动
  if (siteRows.value[0] === row) void loadStaffs(stationId)
}

const loadCommunities = async() => {
  try {
    const res = await communityOptions()
    communityList.value = res.data || []
  } catch {
    communityList.value = []
  }
}

/**
 * 压缩到 200KB 以内：先按最大边 1600px 缩放画布，再从 quality 0.85 逐步降；
 * 降到 0.4 还超就进一步缩分辨率重压。原图小于 100KB 的不压，直接上传。
 */
const compressImage = (file: File): Promise<Blob> => {
  const MAX_BYTES = 200 * 1024
  if (file.size <= 100 * 1024) return Promise.resolve(file)
  return new Promise((resolve, reject) => {
    const url = URL.createObjectURL(file)
    const img = new Image()
    img.onload = () => {
      URL.revokeObjectURL(url)
      const fit = (maxSide: number) => {
        const scale = Math.min(1, maxSide / Math.max(img.width, img.height))
        return { w: Math.round(img.width * scale), h: Math.round(img.height * scale) }
      }
      let maxSide = 1600
      let quality = 0.85
      const attempt = () => {
        const { w, h } = fit(maxSide)
        const canvas = document.createElement('canvas')
        canvas.width = w
        canvas.height = h
        canvas.getContext('2d')!.drawImage(img, 0, 0, w, h)
        canvas.toBlob(
          (blob) => {
            if (!blob) return reject(new Error('compress failed'))
            if (blob.size <= MAX_BYTES || quality <= 0.4) {
              if (blob.size > MAX_BYTES && maxSide > 1024) {
                maxSide = 1024
                quality = 0.85
                attempt()
                return
              }
              resolve(blob)
              return
            }
            quality -= 0.1
            attempt()
          },
          'image/jpeg',
          quality
        )
      }
      attempt()
    }
    img.onerror = () => {
      URL.revokeObjectURL(url)
      reject(new Error('image load failed'))
    }
    img.src = url
  })
}

/** 上传到指定图片列表：把返回的相对路径挂到最后一个文件项 */
const uploadTo = async(opts: UploadRequestOptions, files: UploadFile[]) => {
  const blob = await compressImage(opts.file as File)
  const res = await uploadOrderImage(blob)
  const path = res.data?.path
  if (!path) throw new Error('upload failed')
  const item = files[files.length - 1]
  if (item) item.url = path
}

const uploadSiteImage = async(opts: UploadRequestOptions, row: SiteRow) => {
  try {
    await uploadTo(opts, row.files)
  } catch {
    msgError(t('biz.order.imagesUploadFail'))
    row.files.pop()
  }
}

const uploadSettleImage = async(opts: UploadRequestOptions) => {
  try {
    await uploadTo(opts, settleFiles.value)
  } catch {
    msgError(t('biz.order.imagesUploadFail'))
    settleFiles.value.pop()
  }
}

const previewImage = (file: UploadFile) => {
  viewerUrl.value = file.url || ''
  viewerVisible.value = true
}

const loadCategories = async() => {
  try {
    const res = await listGoodsCategoryTree({} as never)
    categoryTree.value = res.data || []
  } catch {
    categoryTree.value = []
  }
}

/** 提交前做表单 rules 之外的业务校验：强制选车；现场必须选站点；回场要填全 */
const submit = async() => {
  if (!form.model.vehicleId) {
    msgError(t('biz.order.ruleVehicle'))
    return
  }
  if (siteRows.value.some((row) => !row.stationId)) {
    msgError(t('biz.order.siteStationRequired'))
    return
  }
  if (settleTouched()) {
    if (!settleStationId.value) {
      msgError(t('biz.order.settleStationRequired'))
      return
    }
    if (!settleWeight.value || settleWeight.value <= 0) {
      msgError(t('biz.order.settleGrossWeightRequired'))
      return
    }
    if (settleNetWeight.value == null || settleNetWeight.value <= 0) {
      msgError(t('biz.order.settleNetWeightRequired'))
      return
    }
  }
  await form.submit()
}

const onClosed = () => {
  form.reset()
  siteRows.value = []
  staffSites.value = []
  settleStationId.value = undefined
  settleWeight.value = undefined
  settleFiles.value = []
  hasSettle.value = false
  editTrace = {}
}

defineExpose({
  openEdit,
  open: () => {
    siteRows.value = []
    staffSites.value = []
    settleStationId.value = undefined
    settleWeight.value = undefined
    settleFiles.value = []
    hasSettle.value = false
    editTrace = {}
    goodsIds.value = []
    void loadCommunities()
    void loadCategories()
    void loadStaffs()
    void loadVehicles()
    form.openCreate()
  }
})
</script>

<style scoped>
.site-item :deep(.el-form-item__content) {
  display: block;
}
.vehicle-pick {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
}
.vehicle-pick__select {
  flex: 1;
  min-width: 0;
}
.site-block {
  width: 100%;
}
.site-readonly {
  background: var(--el-fill-color-light);
  border-radius: 4px;
  padding: 8px 12px;
  margin-bottom: 8px;
}
.site-readonly__title {
  font-size: 12px;
  color: var(--el-text-color-secondary);
  margin-bottom: 6px;
}
.site-readonly__row {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 13px;
  line-height: 1.8;
}
.site-readonly__name {
  font-weight: 500;
}
.site-readonly__addr {
  color: var(--el-text-color-secondary);
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.site-readonly__count {
  color: var(--el-text-color-secondary);
  font-size: 12px;
}
.site-card {
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 6px;
  padding: 8px 12px 4px;
  margin-bottom: 8px;
}
.site-card__head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 6px;
}
.site-card__no {
  font-size: 13px;
  font-weight: 500;
}
.site-card__station,
.site-card__address {
  width: 100%;
  margin-bottom: 8px;
}
.site-card__upload :deep(.el-upload--picture-card),
.site-card__upload :deep(.el-upload-list--picture-card .el-upload-list__item) {
  width: 64px;
  height: 64px;
}
.settle-block {
  width: 100%;
}
.settle-block__row {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 8px;
}
.settle-block__station {
  width: 260px;
}
.settle-block__weight {
  width: 150px;
}
.settle-block__unit {
  color: var(--el-text-color-secondary);
}
.settle-block__tip {
  font-size: 12px;
  color: var(--el-text-color-secondary);
  line-height: 1.4;
  margin-top: 4px;
}
.settle-block__warn {
  font-size: 12px;
  color: var(--el-color-warning);
  line-height: 1.4;
  margin-top: 2px;
}
</style>
