<template>
  <ProTable :table="table" selection row-key="id" :search-expanded="true">
    <!--
      搜索项排序与回收单列表统一：四级地址排第一排（六列栅格下五个位置
      正好一排），站名随后，类型与状态落第二排；面板默认展开。
    -->
    <template #search>
      <el-form-item :label="$t('biz.setting.province')">
        <el-select
          v-model="table.query.provinceId"
          :placeholder="$t('biz.setting.regionPlaceholder')"
          clearable
          @change="onSearchProvinceChange"
        >
          <el-option
            v-for="item in searchProvinces.list"
            :key="item.id"
            :label="item.name"
            :value="String(item.id)"
          />
        </el-select>
      </el-form-item>
      <el-form-item :label="$t('biz.setting.city')">
        <el-select
          v-model="table.query.cityId"
          :placeholder="$t('biz.setting.regionPlaceholder')"
          clearable
          :disabled="!table.query.provinceId"
          @change="onSearchCityChange"
        >
          <el-option
            v-for="item in searchCities.list"
            :key="item.id"
            :label="item.name"
            :value="String(item.id)"
          />
        </el-select>
      </el-form-item>
      <el-form-item :label="$t('biz.setting.county')">
        <el-select
          v-model="table.query.countyId"
          :placeholder="$t('biz.setting.regionPlaceholder')"
          clearable
          :disabled="!table.query.cityId"
          @change="onSearchCountyChange"
        >
          <el-option
            v-for="item in searchCounties.list"
            :key="item.id"
            :label="item.name"
            :value="String(item.id)"
          />
        </el-select>
      </el-form-item>
      <el-form-item :label="$t('biz.setting.town')">
        <el-select
          v-model="table.query.townId"
          :placeholder="$t('biz.setting.regionPlaceholder')"
          clearable
          :disabled="!table.query.countyId"
        >
          <el-option
            v-for="item in searchTowns.list"
            :key="item.id"
            :label="item.name"
            :value="String(item.id)"
          />
        </el-select>
      </el-form-item>
      <el-form-item :label="$t('biz.setting.stationName')">
        <el-input
          v-model="table.query.name"
          :placeholder="$t('biz.setting.stationNamePlaceholder')"
          clearable
        />
      </el-form-item>
      <el-form-item :label="$t('biz.setting.stationType')">
        <el-select
          v-model="table.query.type"
          :placeholder="$t('biz.setting.stationTypePlaceholder')"
          clearable
        >
          <el-option :label="$t('biz.setting.stationTypeMobile')" :value="1" />
          <el-option :label="$t('biz.setting.stationTypeSort')" :value="2" />
          <el-option :label="$t('biz.setting.stationTypeRecycle')" :value="3" />
        </el-select>
      </el-form-item>
      <el-form-item :label="$t('biz.setting.status')">
        <el-select
          v-model="table.query.status"
          :placeholder="$t('biz.setting.statusPlaceholder')"
          clearable
        >
          <el-option :label="$t('biz.setting.statusEnabled')" :value="1" />
          <el-option :label="$t('biz.setting.statusDisabled')" :value="0" />
        </el-select>
      </el-form-item>
    </template>

    <template #toolbar>
      <el-button v-permisaction="['admin:bizCommunity:add']" type="primary" @click="form.openCreate()">
        {{ $t('common.add') }}
      </el-button>
      <!-- 依赖选中才可用，所以用 plain：禁用填充按钮看起来像渲染坏了 -->
      <el-button
        v-permisaction="['admin:bizCommunity:remove']"
        type="danger"
        plain
        :disabled="table.multiple"
        @click="remove(table.selectedIds)"
      >
        {{ $t('common.delete') }}
      </el-button>
    </template>

    <el-table-column :label="$t('biz.setting.stationName')" prop="name" min-width="150" show-overflow-tooltip />
    <el-table-column :label="$t('biz.setting.stationType')" prop="type" min-width="90">
      <template #default="{ row }">
        <el-tag :type="typeTag(row.type)" effect="plain">{{ typeLabel(row.type) }}</el-tag>
      </template>
    </el-table-column>
    <el-table-column :label="$t('biz.setting.stationCode')" prop="code" min-width="120" show-overflow-tooltip />
    <el-table-column :label="$t('biz.setting.stationPoints')" prop="points" min-width="70" align="right" />
    <el-table-column :label="$t('biz.setting.stationRegion')" prop="region" min-width="150" show-overflow-tooltip>
      <template #default="{ row }">
        <span>{{ row.region || row.district || '-' }}</span>
      </template>
    </el-table-column>
    <el-table-column :label="$t('biz.setting.address')" prop="address" min-width="170" show-overflow-tooltip />
    <el-table-column :label="$t('biz.setting.contactName')" prop="contactName" min-width="80" />
    <el-table-column :label="$t('biz.setting.contactPhone')" prop="contactPhone" min-width="110" />
    <el-table-column :label="$t('biz.setting.coordinate')" min-width="160">
      <template #default="{ row }">
        <!-- 列表只给到 5 位小数（约 1 米），完整精度在编辑弹窗里 -->
        <span v-if="row.lng != null && row.lat != null">
          {{ Number(row.lng).toFixed(5) }}, {{ Number(row.lat).toFixed(5) }}
        </span>
        <span v-else>-</span>
      </template>
    </el-table-column>
    <el-table-column :label="$t('biz.setting.status')" prop="status" min-width="80">
      <template #default="{ row }">
        <el-tag :type="row.status === 1 ? 'success' : 'info'">
          {{ row.status === 1 ? $t('biz.setting.statusEnabled') : $t('biz.setting.statusDisabled') }}
        </el-tag>
      </template>
    </el-table-column>

    <template #actions="{ row }">
      <el-button
        v-permisaction="['admin:bizCommunity:add']"
        link
        type="primary"
        @click="form.openEdit(row)"
      >
        {{ $t('common.edit') }}
      </el-button>
      <el-button
        v-permisaction="['admin:bizCommunity:remove']"
        link
        type="danger"
        @click="remove(row.id)"
      >
        {{ $t('common.delete') }}
      </el-button>
    </template>
  </ProTable>

  <el-dialog
    v-model="form.visible"
    :title="form.title"
    width="720px"
    :close-on-click-modal="false"
    @closed="form.reset"
  >
    <el-form
      :ref="form.bindFormRef"
      v-loading="form.loading"
      :model="form.model"
      :rules="form.rules"
      label-width="96px"
    >
      <el-row :gutter="16">
        <el-col :span="12">
          <el-form-item :label="$t('biz.setting.stationName')" prop="name">
            <el-input v-model="form.model.name" :placeholder="$t('biz.setting.stationNamePlaceholder')" />
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item :label="$t('biz.setting.stationType')" prop="type">
            <el-select v-model="form.model.type" :placeholder="$t('biz.setting.stationTypePlaceholder')">
              <el-option :label="$t('biz.setting.stationTypeMobile')" :value="1" />
              <el-option :label="$t('biz.setting.stationTypeSort')" :value="2" />
              <el-option :label="$t('biz.setting.stationTypeRecycle')" :value="3" />
            </el-select>
          </el-form-item>
        </el-col>
      </el-row>

      <el-form-item :label="$t('biz.setting.stationCode')" prop="code">
        <el-input v-model="form.model.code" :placeholder="$t('biz.setting.stationCodePlaceholder')" />
      </el-form-item>

      <!-- 四级区域联动：选上一级才放得开下一级 -->
      <el-row :gutter="16">
        <el-col :span="12">
          <el-form-item :label="$t('biz.setting.province')" prop="provinceId">
            <el-select
              v-model="form.model.provinceId"
              :placeholder="$t('biz.setting.regionPlaceholder')"
              clearable
              @change="onFormProvinceChange"
            >
              <el-option
                v-for="item in formProvinces.list"
                :key="item.id"
                :label="item.name"
                :value="String(item.id)"
              />
            </el-select>
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item :label="$t('biz.setting.city')" prop="cityId">
            <el-select
              v-model="form.model.cityId"
              :placeholder="$t('biz.setting.regionPlaceholder')"
              clearable
              :disabled="!form.model.provinceId"
              @change="onFormCityChange"
            >
              <el-option
                v-for="item in formCities.list"
                :key="item.id"
                :label="item.name"
                :value="String(item.id)"
              />
            </el-select>
          </el-form-item>
        </el-col>
      </el-row>

      <el-row :gutter="16">
        <el-col :span="12">
          <el-form-item :label="$t('biz.setting.county')" prop="countyId">
            <el-select
              v-model="form.model.countyId"
              :placeholder="$t('biz.setting.regionPlaceholder')"
              clearable
              :disabled="!form.model.cityId"
              @change="onFormCountyChange"
            >
              <el-option
                v-for="item in formCounties.list"
                :key="item.id"
                :label="item.name"
                :value="String(item.id)"
              />
            </el-select>
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item :label="$t('biz.setting.town')" prop="townId">
            <el-select
              v-model="form.model.townId"
              :placeholder="$t('biz.setting.regionPlaceholder')"
              clearable
              :disabled="!form.model.countyId"
            >
              <el-option
                v-for="item in formTowns.list"
                :key="item.id"
                :label="item.name"
                :value="String(item.id)"
              />
            </el-select>
          </el-form-item>
        </el-col>
      </el-row>

      <el-form-item :label="$t('biz.setting.address')" prop="address">
        <el-input v-model="form.model.address" />
      </el-form-item>

      <el-row :gutter="16">
        <el-col :span="12">
          <el-form-item :label="$t('biz.setting.contactName')" prop="contactName">
            <el-input v-model="form.model.contactName" />
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item :label="$t('biz.setting.contactPhone')" prop="contactPhone">
            <el-input v-model="form.model.contactPhone" />
          </el-form-item>
        </el-col>
      </el-row>

      <el-row :gutter="16">
        <el-col :span="7">
          <el-form-item :label="$t('biz.setting.lng')" prop="lng">
            <el-input-number v-model="form.model.lng" :precision="7" :controls="false" />
          </el-form-item>
        </el-col>
        <el-col :span="7">
          <el-form-item :label="$t('biz.setting.lat')" prop="lat">
            <el-input-number v-model="form.model.lat" :precision="7" :controls="false" />
          </el-form-item>
        </el-col>
        <el-col :span="10">
          <el-form-item label-width="0">
            <el-button @click="openMapPicker">地图选点</el-button>
            <span class="geo-hint">或直接在图上点选</span>
          </el-form-item>
        </el-col>
      </el-row>

      <!-- 坐标与所选区域不一致时提示：站点区域填错会让附近站点和统计整体偏掉 -->
      <el-form-item v-if="geoWarn" label-width="0">
        <span style="color: var(--el-color-warning); font-size: 12px">{{ geoWarn }}</span>
      </el-form-item>

      <el-form-item :label="$t('biz.setting.status')" prop="status">
        <el-radio-group v-model="form.model.status">
          <el-radio :value="1">{{ $t('biz.setting.statusEnabled') }}</el-radio>
          <el-radio :value="0">{{ $t('biz.setting.statusDisabled') }}</el-radio>
        </el-radio-group>
      </el-form-item>

      <el-form-item :label="$t('biz.setting.remark')" prop="remark">
        <el-input v-model="form.model.remark" type="textarea" :rows="2" />
      </el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="form.close">{{ $t('common.dialogCancel') }}</el-button>
      <el-button type="primary" :loading="form.submitting" @click="form.submit">
        {{ $t('common.dialogConfirm') }}
      </el-button>
    </template>
  </el-dialog>

  <MapPicker
    v-model="mapVisible"
    :center="mapCenter"
    :keyword-hint="mapKeywordHint"
    @confirm="onMapConfirm"
  />
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type { FormRules } from 'element-plus'

import ProTable from '@/components/ProTable/index.vue'
import { useTable, useForm, useRemove } from '@/composables'
import MapPicker from '@/components/biz/MapPicker.vue'
import { gcj02ToWgs84, wgs84ToGcj02 } from '@/utils/coord'

import {
  addCommunity,
  delCommunity,
  geoReverse,
  getCommunity,
  getRegionOptions,
  listCommunity,
  updateCommunity
} from '@/api/bizSetting'
import type { CommunityForm, CommunityItem, CommunityQuery, RegionOption } from '@/api/bizSetting'

defineOptions({ name: 'BizCommunityPanel' })

const { t } = useI18n()

/** 弹窗表单模型：一行站点档案，字段与后端 dto.BizCommunityControl 对齐。 */
interface StationForm {
  id?: number
  name: string
  type: number
  code: string
  provinceId: string
  cityId: string
  countyId: string
  townId: string
  address: string
  lng?: number
  lat?: number
  contactName: string
  contactPhone: string
  status: number
  remark: string
}

const table = useTable<CommunityItem, CommunityQuery>({
  api: listCommunity,
  idKey: 'id',
  defaultQuery: () => ({
    name: undefined,
    type: undefined,
    provinceId: undefined,
    cityId: undefined,
    countyId: undefined,
    townId: undefined,
    status: undefined
  })
})

/**
 * 一级区域的下拉选项与加载方法。
 *
 * 返回 reactive 而不是普通对象：模板里绑定的是 level.list，只有 reactive
 * 才会在属性访问时把内部的 ref 解包；普通对象里的 ref 在模板中拿到的是 Ref
 * 本身，v-for 会去遍历一个 ref 对象而不是它的数组。
 */
const createRegionLevel = (level: number) => {
  const list = ref<RegionOption[]>([])
  const load = async(parentId: number) => {
    try {
      const res = await getRegionOptions({ level, parentId })
      list.value = res.data ?? []
    } catch {
      // 加载失败时置空：留着上一级的旧选项比空着更容易选错站点
      list.value = []
    }
  }
  return reactive({ list, load })
}

// 筛选区与弹窗各有一套：两者互不影响，筛选条件不该被打开弹窗清掉
const searchProvinces = createRegionLevel(1)
const searchCities = createRegionLevel(2)
const searchCounties = createRegionLevel(3)
const searchTowns = createRegionLevel(4)

const formProvinces = createRegionLevel(1)
const formCities = createRegionLevel(2)
const formCounties = createRegionLevel(3)
const formTowns = createRegionLevel(4)

/** 下拉里显示的名字：区域 id 存的是编号，名字要从选项里取。 */
const nameOf = (list: RegionOption[], id: string) =>
  list.find(item => String(item.id) === id)?.name ?? ''

// 站点类型：1 流动回收站 / 2 分拣站 / 3 回收站。
// 2 与 3 的口径对齐官方接口文档 {2:分拣站; 3:回收站}，1 是本系统自有的流动回收站。
const typeLabel = (type?: number) => {
  if (type === 1) return t('biz.setting.stationTypeMobile')
  if (type === 2) return t('biz.setting.stationTypeSort')
  return t('biz.setting.stationTypeRecycle')
}

const typeTag = (type?: number) => {
  if (type === 1) return 'info'
  if (type === 2) return 'warning'
  return 'success'
}

// ── 筛选区的级联 ────────────────────────────────────────────────
// 上一级变了，下级指向的就不是原来那片区域了：条件与选项一起清掉。

const onSearchProvinceChange = async() => {
  table.query.cityId = undefined
  table.query.countyId = undefined
  table.query.townId = undefined
  searchCities.list = []
  searchCounties.list = []
  searchTowns.list = []
  const id = Number(table.query.provinceId)
  if (id) await searchCities.load(id)
}

const onSearchCityChange = async() => {
  table.query.countyId = undefined
  table.query.townId = undefined
  searchCounties.list = []
  searchTowns.list = []
  const id = Number(table.query.cityId)
  if (id) await searchCounties.load(id)
}

const onSearchCountyChange = async() => {
  table.query.townId = undefined
  searchTowns.list = []
  const id = Number(table.query.countyId)
  if (id) await searchTowns.load(id)
}

// ── 弹窗的级联 ──────────────────────────────────────────────────

const onFormProvinceChange = async() => {
  form.model.cityId = ''
  form.model.countyId = ''
  form.model.townId = ''
  formCities.list = []
  formCounties.list = []
  formTowns.list = []
  const id = Number(form.model.provinceId)
  if (id) await formCities.load(id)
}

const onFormCityChange = async() => {
  form.model.countyId = ''
  form.model.townId = ''
  formCounties.list = []
  formTowns.list = []
  const id = Number(form.model.cityId)
  if (id) await formCounties.load(id)
}

const onFormCountyChange = async() => {
  form.model.townId = ''
  formTowns.list = []
  const id = Number(form.model.countyId)
  if (id) await formTowns.load(id)
}

const rules = computed<FormRules>(() => ({
  name: [{ required: true, message: t('biz.setting.stationNameRequired'), trigger: 'blur' }]
}))

/** 后端返回的一行 -> 表单模型。空值一律补成表单能用的初值。 */
const toForm = (row?: CommunityItem): StationForm => ({
  id: row?.id,
  name: row?.name ?? '',
  type: row?.type ?? 3,
  code: row?.code ?? '',
  provinceId: row?.provinceId ?? '',
  cityId: row?.cityId ?? '',
  countyId: row?.countyId ?? '',
  townId: row?.townId ?? '',
  address: row?.address ?? '',
  lng: row?.lng ?? undefined,
  lat: row?.lat ?? undefined,
  contactName: row?.contactName ?? '',
  contactPhone: row?.contactPhone ?? '',
  status: row?.status ?? 1,
  remark: row?.remark ?? ''
})

/**
 * 表单模型 -> 提交体。
 *
 * 区域名与区域全称在这里现算：下拉只存了编号，存的是名字就没法再筛。
 * district 另存一份区县名，录单页的小区下拉用的就是它。
 */
const buildPayload = (): CommunityForm => {
  const provinceName = nameOf(formProvinces.list, form.model.provinceId)
  const cityName = nameOf(formCities.list, form.model.cityId)
  const countyName = nameOf(formCounties.list, form.model.countyId)
  const townName = nameOf(formTowns.list, form.model.townId)
  return {
    id: form.model.id,
    name: form.model.name.trim(),
    type: form.model.type,
    code: form.model.code.trim(),
    // 积分不再由表单维护：提交体不带 points，后端指针字段编辑时保持原值、新增落 0
    provinceId: form.model.provinceId,
    cityId: form.model.cityId,
    countyId: form.model.countyId,
    townId: form.model.townId,
    provinceName,
    cityName,
    countyName,
    townName,
    region: [provinceName, cityName, countyName, townName].filter(Boolean).join(''),
    district: countyName,
    address: form.model.address.trim(),
    lng: form.model.lng,
    lat: form.model.lat,
    contactName: form.model.contactName.trim(),
    contactPhone: form.model.contactPhone.trim(),
    status: form.model.status,
    remark: form.model.remark.trim()
  }
}

const form = useForm<StationForm, number>({
  defaultModel: () => ({
    id: undefined,
    name: '',
    // 默认回收站（3），与后端 DTO 的兜底一致
    type: 3,
    code: '',
    provinceId: '',
    cityId: '',
    countyId: '',
    townId: '',
    address: '',
    lng: undefined,
    lat: undefined,
    contactName: '',
    contactPhone: '',
    status: 1,
    remark: ''
  }),
  idKey: 'id',
  rules,
  api: {
    get: async(id: number) => {
      const res = await getCommunity(id)
      return { ...res, data: toForm(res.data) }
    },
    add: () => addCommunity(buildPayload()),
    // id 必须在 body 里：泛型 Update 是从请求体取主键的，路径参数不参与
    update: (model: StationForm) => updateCommunity(model.id as number, buildPayload())
  },
  title: {
    create: computed(() => t('biz.setting.stationCreate')),
    edit: computed(() => t('biz.setting.stationEdit'))
  },
  successMessage: (_model, isEdit) =>
    isEdit ? t('biz.setting.updateSuccess') : t('biz.setting.createSuccess'),
  onSuccess: () => table.getList()
})

/* ---------------- 地图选点 ---------------- */

const mapVisible = ref(false)
/** 传给地图的初始中心，必须是天地图坐标系（由库里的 GCJ-02 转来） */
const mapCenter = ref<{ lng: number, lat: number } | null>(null)
/** 坐标落在别的乡镇/区县时的提示 */
const geoWarn = ref('')

/**
 * 搜索上下文：只拼到区县，不拼乡镇。
 *
 * 实测过：搜「阳光海岸 奉贤区」第一条就是目标；再加一个乡镇变成
 * 「阳光海岸 奉贤区 海湾旅游区」，天地图会按多词匹配，第一条反而跳到
 * 奉城镇一个带「奉贤旅游」字样的 POI。关键词不是越多越准。
 */
const mapKeywordHint = computed(() => nameOf(formCounties.list, form.model.countyId))

/**
 * 比较两个行政区名是否指同一个地方。
 *
 * 不能直接用 ===：站点档案按行政区维护（「海湾旅游区」），天地图逆编码返回的
 * 是它自己的命名（「海湾镇」），同一个地点两种叫法，直接比会天天误报。
 * 去掉「街道/镇/乡/旅游区/开发区/区/县」这类后缀后，再判断是否互相包含。
 */
const stripAdminSuffix = (name: string) =>
  name.replace(/(旅游区|开发区|新区|街道|镇|乡|区|县)$/, '')

const sameAdminName = (a: string, b: string) => {
  if (!a || !b) return true
  if (a === b) return true
  const x = stripAdminSuffix(a)
  const y = stripAdminSuffix(b)
  return !!x && !!y && (x.includes(y) || y.includes(x))
}

const openMapPicker = () => {
  geoWarn.value = ''
  if (form.model.lng != null && form.model.lat != null) {
    const [lng, lat] = gcj02ToWgs84(Number(form.model.lng), Number(form.model.lat))
    mapCenter.value = { lng, lat }
  } else {
    // 没有坐标时交给组件用默认中心，避免从 (0,0) 开始找
    mapCenter.value = null
  }
  mapVisible.value = true
}

/**
 * 地图确认回调。
 *
 * 入参是天地图坐标系，入库前必须转 GCJ-02；反查地址用的是**原始坐标**，
 * 后端那边也按 WGS84 处理，一来一回不重复转换。
 */
const onMapConfirm = async(p: { lng: number, lat: number }) => {
  const [lng, lat] = wgs84ToGcj02(p.lng, p.lat)
  form.model.lng = Number(lng.toFixed(7))
  form.model.lat = Number(lat.toFixed(7))
  geoWarn.value = ''
  try {
    const res = await geoReverse(p.lng, p.lat)
    const addr = res.data
    // 只在地址为空时回填：已有地址往往是人工核过的门牌号（如「海马路1号」），
    // 用天地图的 POI 名覆盖掉反而是退步，用户想换可以手动改。
    if (addr?.address && !form.model.address.trim()) {
      form.model.address = addr.address
    }
    // 只有表单已选区域时才比对：没选区域就不该硬塞一个提示
    const town = nameOf(formTowns.list, form.model.townId)
    const county = nameOf(formCounties.list, form.model.countyId)
    if (town && addr?.town && !sameAdminName(addr.town, town)) {
      geoWarn.value = `该坐标落在「${addr.town}」，与所选乡镇「${town}」不一致，请确认是否选错点`
    } else if (!town && county && addr?.district && !sameAdminName(addr.district, county)) {
      geoWarn.value = `该坐标落在「${addr.district}」，与所选区县「${county}」不一致，请确认是否选错点`
    }
  } catch {
    // 反查地址只是便利功能，失败不影响坐标回填
  }
}

/**
 * 弹窗打开后补齐区域选项。
 *
 * 编辑时记录里存的是区域编号，不加载选项的话下拉框会显示成空白编号，
 * 看着像没有区域。
 */
watch(() => form.visible, async(visible) => {
  if (!visible) return
  await formProvinces.load(0)
  const provinceId = Number(form.model.provinceId)
  if (!provinceId) return
  await formCities.load(provinceId)
  const cityId = Number(form.model.cityId)
  if (!cityId) return
  await formCounties.load(cityId)
  const countyId = Number(form.model.countyId)
  if (!countyId) return
  await formTowns.load(countyId)
})

const { remove } = useRemove({
  api: delCommunity,
  onSuccess: () => table.getList()
})

onMounted(() => {
  void searchProvinces.load(0)
})
</script>
