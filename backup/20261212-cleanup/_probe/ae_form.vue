<template>
  <el-dialog
    v-model="form.visible"
    :title="form.title"
    width="560px"
    :close-on-click-modal="false"
    @closed="form.reset"
  >
    <el-form
      :ref="form.bindFormRef"
      v-loading="form.loading"
      :model="form.model"
      :rules="form.rules"
      label-width="auto"
    >
      <el-form-item :label="$t('biz.order.driver')" prop="driverId">
        <el-select
          v-model="form.model.driverId"
          filterable
          clearable
          :placeholder="$t('biz.order.ruleDriver')"
        >
          <el-option
            v-for="item in driverOptions"
            :key="item.userId"
            :label="item.nickName ? item.username + ' / ' + item.nickName : item.username"
            :value="item.userId"
          />
        </el-select>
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
      <el-form-item :label="$t('biz.order.community')">
        <el-select
          v-model="communityId"
          filterable
          clearable
          :placeholder="$t('biz.order.communityPlaceholder')"
          @change="onCommunityChange"
        >
          <el-option
            v-for="item in communityList"
            :key="item.id"
            :label="item.district ? item.district + ' / ' + item.name : item.name"
            :value="item.id"
          />
        </el-select>
      </el-form-item>
      <el-form-item :label="$t('biz.order.planAddress')" prop="planAddress">
        <el-input v-model="form.model.planAddress" clearable />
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
      <el-form-item :label="$t('biz.order.totalWeight')" prop="totalWeight">
        <el-input-number
          v-model="form.model.totalWeight"
          :min="0"
          :max="999999"
          :precision="2"
          :controls="false"
          :placeholder="$t('biz.order.totalWeightPlaceholder')"
          class="order-weight-input"
        />
        <span class="order-weight-unit">kg</span>
      </el-form-item>
      <el-form-item :label="$t('biz.order.images')" prop="images">
        <div class="order-images">
          <el-upload
            v-model:file-list="imageFileList"
            list-type="picture-card"
            accept="image/*"
            :limit="6"
            :http-request="uploadImage"
            :on-preview="previewImage"
            :on-exceed="() => msgError(t('biz.order.imagesMax'))"
          >
            <el-icon><Plus /></el-icon>
          </el-upload>
          <div class="order-images__tip">{{ $t('biz.order.imagesTip') }}</div>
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
      <el-button type="primary" :loading="form.submitting" @click="form.submit">
        {{ $t('biz.order.save') }}
      </el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { Plus } from '@element-plus/icons-vue'
import { useI18n } from 'vue-i18n'
import type { FormRules } from 'element-plus'

import { useForm } from '@/composables'
import { addBizOrder, getBizOrder, listDriverOptions, updateBizOrder, uploadOrderImage } from '@/api/bizOrder'
import { msgError } from '@/utils/message'
import type { UploadFile, UploadRequestOptions } from 'element-plus'
import { listGoodsCategoryTree } from '@/api/bizCategory'
import { communityOptions } from '@/api/bizSetting'
import type { BizOrderForm, BizOrderItem, DriverOption } from '@/api/bizOrder'
import type { CommunityOption } from '@/api/bizSetting'
import type { GoodsCategoryNode } from '@/api/bizCategory'
import type { ApiResponse } from '@/types/api'

defineOptions({ name: 'BizOrderForm' })

const emit = defineEmits<{ success: [] }>()
const { t } = useI18n()
const driverOptions = ref<DriverOption[]>([])
const communityList = ref<CommunityOption[]>([])
const communityId = ref<number>()
const categoryTree = ref<GoodsCategoryNode[]>([])
const imageFileList = ref<UploadFile[]>([])
const viewerUrl = ref('')
const viewerVisible = ref(false)
const goodsIds = ref<number[]>([])
// 编辑回填期间禁止把 goodsIds 反写回 goodsDesc，否则未匹配到分类树的文本会丢失。
let hydrating = false

// 货物描述存的是文本：把选中的分类名用「、」串接后写回 goodsDesc，
// 提交链路和后端字段都不用动。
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

const rules = computed<FormRules>(() => ({
  driverId: [{ required: true, message: t('biz.order.ruleDriver'), trigger: 'change' }],
  source: [{ required: true, message: t('biz.order.ruleSource'), trigger: 'change' }]
}))

const form = useForm<BizOrderForm, number>({
  defaultModel: () => ({
    driverId: undefined,
    source: undefined,
    status: 10,
    planAddress: undefined,
    planLng: undefined,
    planLat: undefined,
    appointTime: undefined,
    goodsDesc: undefined,
    remark: undefined,
    totalWeight: undefined
  }),
  rules,
  idKey: 'id',
  api: {
    get: async(id: number) => {
      const res = await getBizOrder(id)
      return { data: toForm((res.data?.order || {}) as Record<string, unknown>) } as unknown as ApiResponse<BizOrderForm>
    },
    add: addBizOrder,
    update: (model: BizOrderForm) => updateBizOrder(model.id as number, model)
  },
  title: {
    create: computed(() => t('biz.order.createTitle')),
    edit: computed(() => t('biz.order.editTitle'))
  },
  onSuccess: () => emit('success')
})

// 详情里的 order 是完整模型；只挑表单可编辑字段回填，图片从 JSON 数组还原成上传项。
const toForm = (o: Record<string, unknown>): BizOrderForm => {
  let imgs: string[] = []
  if (typeof o.images === 'string' && o.images) {
    try {
      const arr = JSON.parse(o.images)
      if (Array.isArray(arr)) imgs = arr.filter((u): u is string => typeof u === 'string')
    } catch {
      imgs = []
    }
  }
  return {
    id: typeof o.id === 'number' ? o.id : undefined,
    driverId: typeof o.driverId === 'number' ? o.driverId : undefined,
    source: typeof o.source === 'number' ? o.source : undefined,
    status: typeof o.status === 'number' ? o.status : 10,
    planAddress: typeof o.planAddress === 'string' ? o.planAddress : undefined,
    planLng: typeof o.planLng === 'number' ? o.planLng : undefined,
    planLat: typeof o.planLat === 'number' ? o.planLat : undefined,
    appointTime: typeof o.appointTime === 'string' ? o.appointTime : undefined,
    goodsDesc: typeof o.goodsDesc === 'string' ? o.goodsDesc : undefined,
    remark: typeof o.remark === 'string' ? o.remark : undefined,
    images: imgs,
    totalWeight: typeof o.totalWeight === 'number' ? o.totalWeight : undefined
  }
}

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

const openEdit = async(row: BizOrderItem) => {
  if (row.id === undefined) return
  hydrating = true
  await form.openEdit(row.id)
  imageFileList.value = (form.model.images || []).map((url) => ({
    name: url.split('/').pop() || 'photo',
    url
  })) as UploadFile[]
  await nextTick()
  goodsIds.value = findGoodsIds(form.model.goodsDesc)
  await nextTick()
  hydrating = false
}

// 司机名单来自站点员工：打开弹窗拉全量，选了站点后联动过滤该站点；
// 若当前选中的司机不在新名单里则清空，避免提交一个不存在的指派。
const loadDrivers = (stationId?: number) => {
  listDriverOptions('', stationId).then((res) => {
    driverOptions.value = res.data || []
    const hit = driverOptions.value.some((item) => item.userId === form.model.driverId)
    if (form.model.driverId !== undefined && !hit) {
      form.model.driverId = undefined
    }
  }, () => {
    driverOptions.value = []
  })
}

watch(communityId, (id) => {
  loadDrivers(id)
})

// 小区只用于回填计划地址与坐标：选中后写进 planAddress / planLng / planLat，
// 司机仍可在现场改成实际点位，单据语义不变。
const onCommunityChange = (id?: number) => {
  const hit = communityList.value.find((item) => item.id === id)
  if (!hit) return
  form.model.planAddress = [hit.district, hit.address || hit.name].filter(Boolean).join(' ')
  form.model.planLng = hit.lng
  form.model.planLat = hit.lat
}

const loadCommunities = () => {
  communityOptions().then((res) => {
    communityList.value = res.data || []
  }, () => {
    communityList.value = []
  })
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

// http-request：压缩后走通用上传接口，把返回的相对路径挂到文件项上。
const uploadImage = async(opts: UploadRequestOptions) => {
  try {
    const blob = await compressImage(opts.file as File)
    const res = await uploadOrderImage(blob)
    const path = res.data?.path
    if (!path) throw new Error('upload failed')
    const item = imageFileList.value[imageFileList.value.length - 1]
    if (item) item.url = path
  } catch {
    msgError(t('biz.order.imagesUploadFail'))
    imageFileList.value.pop()
  }
}

const previewImage = (file: UploadFile) => {
  viewerUrl.value = file.url || ''
  viewerVisible.value = true
}

// 提交前把已上传的 URL 数组挂进 model；空列表不传，后端落 NULL。
watch(imageFileList, (list) => {
  form.model.images = list
    .map((f) => f.url)
    .filter((u): u is string => !!u)
}, { deep: true })

const loadCategories = () => {
  listGoodsCategoryTree({} as never).then((res) => {
    categoryTree.value = res.data || []
  }, () => {
    categoryTree.value = []
  })
}

defineExpose({
  openEdit,
  open: () => {
    communityId.value = undefined
    goodsIds.value = []
    imageFileList.value = []
    loadCommunities()
    loadCategories()
    loadDrivers()
    form.openCreate()
  }
})
</script>

<style scoped>
.order-images :deep(.el-upload--picture-card),
.order-images :deep(.el-upload-list--picture-card .el-upload-list__item) {
  width: 72px;
  height: 72px;
}
.order-images__tip {
  font-size: 12px;
  color: var(--el-text-color-secondary);
  line-height: 1.4;
}
.order-weight-input {
  width: 200px;
}
.order-weight-unit {
  margin-left: 8px;
  color: var(--el-text-color-secondary);
}
</style>
