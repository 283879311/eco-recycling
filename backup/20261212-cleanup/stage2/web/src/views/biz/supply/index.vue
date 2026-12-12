<template>
  <el-dialog
    v-model="visible"
    :title="$t('biz.supply.title')"
    width="640px"
    :close-on-click-modal="false"
  >
    <el-form :model="model" label-width="110px">
      <el-form-item :label="$t('biz.supply.load')">
        <el-radio-group v-model="mode">
          <el-radio value="load">{{ $t('biz.supply.load') }}</el-radio>
          <el-radio value="settle">{{ $t('biz.supply.settle') }}</el-radio>
        </el-radio-group>
      </el-form-item>
      <el-form-item :label="$t('biz.supply.driverId')">
        <el-select v-model="model.driverId" filterable remote reserve-keyword :remote-method="remoteDriver">
          <el-option
            v-for="item in driverOptions"
            :key="item.userId"
            :label="item.nickName ? item.username + ' / ' + item.nickName : item.username"
            :value="item.userId"
          />
        </el-select>
      </el-form-item>
      <el-form-item :label="$t('biz.supply.orderId')">
        <el-input-number v-model="model.orderId" :min="1" controls-position="right" />
      </el-form-item>
      <el-form-item v-if="mode === 'load'" :label="$t('biz.supply.goodsName')">
        <el-input v-model="model.goodsNames" :placeholder="$t('biz.supply.ruleGoods')" />
      </el-form-item>
      <el-form-item v-if="mode === 'settle'" :label="$t('biz.supply.totalWeight')">
        <el-input v-model="model.totalWeight" placeholder="123.456" />
      </el-form-item>
      <el-form-item :label="$t('biz.supply.address')">
        <el-input v-model="model.address" />
      </el-form-item>
      <el-form-item :label="$t('biz.supply.photos')">
        <el-input v-model="photosText" type="textarea" :rows="2" placeholder="https://..., https://..." />
      </el-form-item>
      <el-form-item :label="$t('biz.supply.remark')">
        <el-input v-model="remark" type="textarea" :rows="2" />
      </el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="visible = false">{{ $t('common.dialogCancel') }}</el-button>
      <el-button type="primary" :loading="submitting" @click="submit">{{ $t('biz.supply.save') }}</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { msgSuccess, msgError } from '@/utils/message'

import { addBizSupplyLoad, addBizSupplySettle, listDriverOptions } from '@/api/bizOrder'
import type { BizOrderItem, DriverOption } from '@/api/bizOrder'

defineOptions({ name: 'BizSupplyDialog' })

const emit = defineEmits<{ success: [] }>()
const { t } = useI18n()

const visible = ref(false)
const submitting = ref(false)
const mode = ref<'load' | 'settle'>('load')
const driverOptions = ref<DriverOption[]>([])
const model = reactive({
  driverId: undefined as number | undefined,
  orderId: undefined as number | undefined,
  goodsNames: '' as string,
  totalWeight: '' as string,
  address: '' as string
})

const photosText = ref('')
const remark = ref('')

const toPhotos = (text: string) => text.split(/[,，\n]/).map((s) => s.trim()).filter(Boolean)

const remoteDriver = (query: string) => {
  if (!query) { driverOptions.value = []; return }
  listDriverOptions(query).then((res) => { driverOptions.value = res.data || [] }, () => { driverOptions.value = [] })
}

const submit = async() => {
  if (submitting.value) return
  if (!model.driverId) {
    msgError(t('biz.supply.ruleDriver'))
    return
  }
  if (!model.orderId) {
    msgError(t('biz.supply.ruleOrder'))
    return
  }
  const common = {
    driverId: model.driverId,
    orderId: model.orderId,
    photos: toPhotos(photosText.value),
    address: model.address,
    remark: remark.value,
    clientTime: new Date().toISOString()
  }
  submitting.value = true
  try {
    if (mode.value === 'load') {
      const goodsList = model.goodsNames.split(/[,，\n]/).map((s) => s.trim()).filter(Boolean)
        .map((goodsName) => ({ goodsName }))
      if (!goodsList.length) { msgError(t('biz.supply.ruleGoods')); return }
      await addBizSupplyLoad(Object.assign({}, common, { goodsList }))
    } else {
      if (!model.totalWeight || Number(model.totalWeight) <= 0) { msgError(t('biz.supply.ruleWeight')); return }
      await addBizSupplySettle(Object.assign({}, common, { totalWeight: model.totalWeight }))
    }
    msgSuccess(t('biz.supply.saveOk'))
    visible.value = false
    emit('success')
  } catch {
    // 拦截器已提示，这里只恢复状态
  } finally {
    submitting.value = false
  }
}

const open = (row: BizOrderItem) => {
  mode.value = 'load'
  model.driverId = row.driverId
  model.orderId = row.id
  model.goodsNames = ''
  model.totalWeight = ''
  model.address = ''
  photosText.value = ''
  remark.value = ''
  visible.value = true
}

defineExpose({ open })
</script>
