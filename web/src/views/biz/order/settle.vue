<template>
  <el-dialog
    v-model="visible"
    :title="$t('biz.order.settleTitle')"
    width="540px"
    :close-on-click-modal="false"
    @closed="onClosed"
  >
    <el-form v-loading="loading" label-width="auto">
      <el-form-item :label="$t('biz.order.orderNo')">
        <span class="settle-order-no">{{ orderNo || '-' }}</span>
      </el-form-item>
      <el-form-item :label="$t('biz.order.vehicle')">
        <span>{{ plateNo || '-' }}</span>
        <span v-if="tareWeight != null" class="settle-vehicle-meta">
          {{ $t('biz.order.settleTareWeight') }} {{ tareWeight }} kg
        </span>
      </el-form-item>
      <el-form-item :label="$t('biz.order.settleSortingStation')" required>
        <el-select
          v-model="stationId"
          filterable
          clearable
          class="settle-station"
          :placeholder="$t('biz.order.settleSortingStationPlaceholder')"
        >
          <el-option
            v-for="item in sortingStations"
            :key="item.id"
            :label="item.district ? item.name + '（' + item.district + '）' : item.name"
            :value="item.id as number"
          />
        </el-select>
        <div v-if="!sortingStations.length" class="settle-warn">
          {{ $t('biz.order.settleNoStation') }}
        </div>
      </el-form-item>
      <el-form-item :label="$t('biz.order.settleGrossWeight')" required>
        <el-input-number
          v-model="grossWeight"
          :min="0"
          :max="999999"
          :precision="3"
          :controls="false"
          class="settle-weight"
          :placeholder="$t('biz.order.settleGrossWeightPlaceholder')"
        />
        <span class="settle-unit">kg</span>
      </el-form-item>
      <el-form-item :label="$t('biz.order.settleNetWeight')">
        <span v-if="netWeight != null" class="settle-net">{{ netWeight }} kg</span>
        <span v-else>-</span>
      </el-form-item>
      <el-form-item :label="$t('biz.order.settleImages')">
        <div>
          <el-upload
            v-model:file-list="files"
            list-type="picture-card"
            accept="image/*"
            :limit="6"
            :http-request="uploadImage"
            :on-preview="preview"
            :on-exceed="() => msgError(t('biz.order.siteImagesMax'))"
            class="settle-upload"
          >
            <el-icon><Plus /></el-icon>
          </el-upload>
          <div class="settle-tip">{{ $t('biz.order.siteImagesTip') }}</div>
        </div>
      </el-form-item>
      <el-form-item :label="$t('biz.order.remark')">
        <el-input v-model="remark" type="textarea" :rows="2" />
      </el-form-item>
    </el-form>
    <div v-if="hasSettle" class="settle-warn settle-warn--block">
      {{ $t('biz.order.settleExisting') }}
    </div>
    <el-image-viewer v-if="viewerVisible" :url-list="[viewerUrl]" @close="viewerVisible = false" />
    <template #footer>
      <el-button @click="visible = false">{{ $t('common.dialogCancel') }}</el-button>
      <el-button type="primary" :loading="submitting" @click="submit">{{ $t('biz.order.save') }}</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { Plus } from '@element-plus/icons-vue'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import type { UploadFile, UploadRequestOptions } from 'element-plus'

import { getBizOrderTrace, settleBizOrder, uploadOrderImage } from '@/api/bizOrder'
import { communityOptions } from '@/api/bizSetting'
import type { CommunityOption } from '@/api/bizSetting'
import { msgError } from '@/utils/message'

defineOptions({ name: 'BizOrderSettle' })

const emit = defineEmits<{ success: [] }>()
const { t } = useI18n()

const visible = ref(false)
const loading = ref(false)
const submitting = ref(false)
const orderId = ref<number>()
const orderNo = ref('')
const plateNo = ref('')
const tareWeight = ref<number>()
const stationId = ref<number>()
const grossWeight = ref<number>()
const remark = ref('')
const files = ref<UploadFile[]>([])
const hasSettle = ref(false)
const communityList = ref<CommunityOption[]>([])
const viewerUrl = ref('')
const viewerVisible = ref(false)

/** 回场只能回到分拣站（biz_community.type=2） */
const sortingStations = computed(() => communityList.value.filter((item) => item.type === 2))

/** 实时净重 = 总毛重 - 车辆自重（仅展示，后端结算时按库中车辆自重重算） */
const netWeight = computed<number | null>(() => {
  if (grossWeight.value == null || tareWeight.value == null) return null
  const n = Number(grossWeight.value) - Number(tareWeight.value)
  if (!Number.isFinite(n)) return null
  return Math.round(n * 1000) / 1000
})

const reset = () => {
  orderId.value = undefined
  orderNo.value = ''
  plateNo.value = ''
  tareWeight.value = undefined
  stationId.value = undefined
  grossWeight.value = undefined
  remark.value = ''
  files.value = []
  hasSettle.value = false
}

const loadCommunities = async() => {
  try {
    const res = await communityOptions()
    communityList.value = res.data || []
  } catch {
    communityList.value = []
  }
}

/** 已有回场记录时回填，方便后台纠错而不是重复录入 */
const loadExisting = async(id: number) => {
  try {
    const res = await getBizOrderTrace(id)
    const order = res.data?.order
    if (order) {
      plateNo.value = order.plateNoSnapshot || ''
      tareWeight.value = order.tareWeightSnapshot != null ? Number(order.tareWeightSnapshot) : undefined
    }
    const settle = res.data?.settle
    if (!settle) return
    hasSettle.value = true
    stationId.value = settle.stationId
    if (settle.plateNo) plateNo.value = settle.plateNo
    if (settle.tareWeight != null) tareWeight.value = Number(settle.tareWeight)
    if (settle.grossWeight != null) {
      grossWeight.value = Number(settle.grossWeight)
    } else if (settle.totalWeight) {
      grossWeight.value = Number(settle.totalWeight)
    }
    remark.value = settle.remark || ''
    files.value = (settle.photos || []).map((url) => ({
      name: url.split('/').pop() || 'photo',
      url
    })) as UploadFile[]
  } catch {
    // 回填失败不阻断录入，用户可直接填
  }
}

const open = async(row: {
  id?: number
  orderNo?: string
  plateNoSnapshot?: string | null
  tareWeightSnapshot?: number | null
}) => {
  reset()
  orderId.value = row.id
  orderNo.value = row.orderNo || ''
  plateNo.value = row.plateNoSnapshot || ''
  tareWeight.value = row.tareWeightSnapshot != null ? Number(row.tareWeightSnapshot) : undefined
  visible.value = true
  loading.value = true
  await loadCommunities()
  if (row.id !== undefined) await loadExisting(row.id)
  loading.value = false
}

/**
 * 压缩到 200KB 以内：最大边 1600px 起步，quality 从 0.85 递减；
 * 原图小于 100KB 不压。与录单弹窗同一口径。
 */
const compressImage = (file: File): Promise<Blob> => {
  const MAX_BYTES = 200 * 1024
  if (file.size <= 100 * 1024) return Promise.resolve(file)
  return new Promise((resolve, reject) => {
    const url = URL.createObjectURL(file)
    const img = new Image()
    img.onload = () => {
      URL.revokeObjectURL(url)
      let maxSide = 1600
      let quality = 0.85
      const attempt = () => {
        const scale = Math.min(1, maxSide / Math.max(img.width, img.height))
        const w = Math.round(img.width * scale)
        const h = Math.round(img.height * scale)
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

const uploadImage = async(opts: UploadRequestOptions) => {
  try {
    const blob = await compressImage(opts.file as File)
    const res = await uploadOrderImage(blob)
    const path = res.data?.path
    if (!path) throw new Error('upload failed')
    const item = files.value[files.value.length - 1]
    if (item) item.url = path
  } catch {
    msgError(t('biz.order.imagesUploadFail'))
    files.value.pop()
  }
}

const preview = (file: UploadFile) => {
  viewerUrl.value = file.url || ''
  viewerVisible.value = true
}

const submit = async() => {
  if (orderId.value === undefined) return
  if (!stationId.value) {
    msgError(t('biz.order.settleStationRequired'))
    return
  }
  if (!grossWeight.value || grossWeight.value <= 0) {
    msgError(t('biz.order.settleGrossWeightRequired'))
    return
  }
  if (netWeight.value == null || netWeight.value <= 0) {
    msgError(t('biz.order.settleNetWeightRequired'))
    return
  }
  submitting.value = true
  try {
    await settleBizOrder(orderId.value, {
      stationId: stationId.value,
      images: files.value.map((f) => f.url).filter((u): u is string => !!u),
      grossWeight: Number(grossWeight.value),
      remark: remark.value || undefined
    })
    ElMessage.success(t('biz.order.settleDone'))
    visible.value = false
    emit('success')
  } finally {
    submitting.value = false
  }
}

const onClosed = () => reset()

defineExpose({ open })
</script>

<style scoped>
.settle-order-no {
  font-weight: 500;
}
.settle-station {
  width: 100%;
}
.settle-weight {
  width: 150px;
}
.settle-vehicle-meta {
  margin-left: 12px;
  color: var(--el-text-color-secondary);
}
.settle-net {
  font-weight: 600;
}
.settle-unit {
  margin-left: 8px;
  color: var(--el-text-color-secondary);
}
.settle-tip {
  font-size: 12px;
  color: var(--el-text-color-secondary);
  line-height: 1.4;
}
.settle-warn {
  font-size: 12px;
  color: var(--el-color-warning);
  line-height: 1.5;
}
.settle-warn--block {
  padding: 0 0 8px 12px;
}
.settle-upload :deep(.el-upload--picture-card),
.settle-upload :deep(.el-upload-list--picture-card .el-upload-list__item) {
  width: 64px;
  height: 64px;
}
</style>
