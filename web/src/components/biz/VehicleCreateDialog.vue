<template>
  <el-dialog
    v-model="visible"
    :title="$t('biz.vehicle.createTitle')"
    width="560px"
    :close-on-click-modal="false"
    @closed="onClosed"
  >
    <el-form
      ref="formRef"
      v-loading="loading"
      :model="model"
      :rules="rules"
      label-width="96px"
    >
      <el-form-item :label="$t('biz.vehicle.plateNo')" prop="plateNo">
        <el-input
          v-model="model.plateNo"
          maxlength="32"
          :placeholder="$t('biz.vehicle.plateNoPlaceholder')"
        />
      </el-form-item>
      <el-form-item :label="$t('biz.vehicle.tareWeight')" prop="tareWeight">
        <el-input-number
          v-model="model.tareWeight"
          :min="0"
          :max="999999"
          :precision="3"
          :controls="false"
          style="width: 180px"
          :placeholder="$t('biz.vehicle.tareWeightPlaceholder')"
        />
        <span class="unit">kg</span>
      </el-form-item>
      <el-form-item :label="$t('biz.vehicle.photos')">
        <el-upload
          v-model:file-list="photoFiles"
          list-type="picture-card"
          accept="image/*"
          :limit="2"
          :http-request="uploadPhoto"
          :on-exceed="() => msgError(t('biz.vehicle.photoLimit'))"
        >
          <el-icon><Plus /></el-icon>
        </el-upload>
        <div class="tip">{{ $t('biz.vehicle.photoTip') }}</div>
      </el-form-item>
      <el-form-item :label="$t('biz.vehicle.remark')">
        <el-input
          v-model="model.remark"
          type="textarea"
          :rows="2"
          maxlength="255"
          show-word-limit
          :placeholder="$t('biz.vehicle.remarkPlaceholder')"
        />
      </el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="visible = false">{{ $t('common.dialogCancel') }}</el-button>
      <el-button type="primary" :loading="submitting" @click="submit">
        {{ $t('common.dialogConfirm') }}
      </el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { reactive, ref } from 'vue'
import { Plus } from '@element-plus/icons-vue'
import { useI18n } from 'vue-i18n'
import type { FormInstance, FormRules, UploadFile, UploadRequestOptions } from 'element-plus'

import { addVehicle, uploadVehiclePhoto } from '@/api/bizVehicle'
import type { VehicleItem } from '@/api/bizVehicle'
import { msgError, msgSuccess } from '@/utils/message'

defineOptions({ name: 'BizVehicleCreate' })

const emit = defineEmits<{ created: [VehicleItem] }>()

const { t } = useI18n()

const MAX_BYTES = 500 * 1024

const visible = ref(false)
const loading = ref(false)
const submitting = ref(false)
const formRef = ref<FormInstance>()
const photoFiles = ref<UploadFile[]>([])
const model = reactive({
  plateNo: '',
  tareWeight: undefined as number | undefined,
  remark: ''
})

const rules: FormRules = {
  plateNo: [{ required: true, message: () => t('biz.vehicle.plateRequired'), trigger: 'blur' }],
  tareWeight: [
    {
      validator: (_rule, value, callback) => {
        if (value === undefined || value === null || Number(value) <= 0) {
          callback(new Error(t('biz.vehicle.tareRequired')))
          return
        }
        callback()
      },
      trigger: 'change'
    }
  ]
}

/** 用 canvas 压缩到 500KB 以内；压不下来直接报错，不允许上传超限图片 */
const compressPhoto = (file: File): Promise<Blob> => {
  if (file.size <= MAX_BYTES) return Promise.resolve(file)
  return new Promise((resolve, reject) => {
    const url = URL.createObjectURL(file)
    const img = new Image()
    img.onload = () => {
      URL.revokeObjectURL(url)
      let maxSide = 1600
      let quality = 0.8
      const attempt = () => {
        const scale = Math.min(1, maxSide / Math.max(img.width, img.height))
        const w = Math.max(1, Math.round(img.width * scale))
        const h = Math.max(1, Math.round(img.height * scale))
        const canvas = document.createElement('canvas')
        canvas.width = w
        canvas.height = h
        canvas.getContext('2d')?.drawImage(img, 0, 0, w, h)
        canvas.toBlob(
          (blob) => {
            if (!blob) {
              reject(new Error('compress failed'))
              return
            }
            if (blob.size <= MAX_BYTES) {
              resolve(blob)
              return
            }
            if (quality > 0.4) {
              quality -= 0.1
              attempt()
              return
            }
            if (maxSide > 800) {
              maxSide = Math.max(800, Math.round(maxSide * 0.75))
              quality = 0.7
              attempt()
              return
            }
            reject(new Error(t('biz.vehicle.photoTooLarge')))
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

const uploadPhoto = async(opts: UploadRequestOptions) => {
  try {
    const blob = await compressPhoto(opts.file as File)
    if (blob.size > MAX_BYTES) throw new Error(t('biz.vehicle.photoTooLarge'))
    const res = await uploadVehiclePhoto(blob)
    const path = res.data?.path
    if (!path) throw new Error('upload failed')
    const item = photoFiles.value[photoFiles.value.length - 1]
    if (item) item.url = path
  } catch {
    msgError(t('biz.vehicle.photoUploadFail'))
    photoFiles.value.pop()
  }
}

const open = () => {
  visible.value = true
}

const submit = async() => {
  if (!formRef.value) return
  try {
    await formRef.value.validate()
  } catch {
    return
  }
  submitting.value = true
  try {
    const photos = photoFiles.value
      .map((f) => f.url)
      .filter((u): u is string => !!u)
    const res = await addVehicle({
      plateNo: (model.plateNo || '').trim(),
      tareWeight: Number(model.tareWeight),
      photos,
      remark: (model.remark || '').trim()
    })
    msgSuccess(t('biz.vehicle.createSuccess'))
    visible.value = false
    if (res.data) emit('created', res.data)
  } catch {
    // 拦截器已提示错误
  } finally {
    submitting.value = false
  }
}

const onClosed = () => {
  model.plateNo = ''
  model.tareWeight = undefined
  model.remark = ''
  photoFiles.value = []
  formRef.value?.clearValidate()
}

defineExpose({ open })
</script>

<style scoped>
.unit {
  margin-left: 8px;
  color: var(--el-text-color-secondary);
}
.tip {
  width: 100%;
  margin-top: 4px;
  font-size: 12px;
  line-height: 1.4;
  color: var(--el-text-color-secondary);
}
</style>
