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
          remote
          reserve-keyword
          :remote-method="remoteDriver"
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
        <el-input v-model="form.model.goodsDesc" type="textarea" :rows="3" />
      </el-form-item>
      <el-form-item :label="$t('biz.order.remark')" prop="remark">
        <el-input v-model="form.model.remark" type="textarea" :rows="2" />
      </el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="form.close">{{ $t('common.dialogCancel') }}</el-button>
      <el-button type="primary" :loading="form.submitting" @click="form.submit">
        {{ $t('biz.order.save') }}
      </el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import type { FormRules } from 'element-plus'

import { useForm } from '@/composables'
import { addBizOrder, listDriverOptions } from '@/api/bizOrder'
import type { BizOrderForm, DriverOption } from '@/api/bizOrder'

defineOptions({ name: 'BizOrderForm' })

const emit = defineEmits<{ success: [] }>()
const { t } = useI18n()
const driverOptions = ref<DriverOption[]>([])

const rules = computed<FormRules>(() => ({
  driverId: [{ required: true, message: t('biz.order.ruleDriver'), trigger: 'change' }],
  source: [{ required: true, message: t('biz.order.ruleSource'), trigger: 'change' }]
}))

const form = useForm<BizOrderForm, number>({
  defaultModel: () => ({
    driverId: undefined,
    source: undefined,
    planAddress: undefined,
    appointTime: undefined,
    goodsDesc: undefined,
    remark: undefined
  }),
  rules,
  api: { add: addBizOrder },
  title: { create: computed(() => t('biz.order.createTitle')) },
  onSuccess: () => emit('success')
})

const remoteDriver = (query: string) => {
  if (!query) {
    driverOptions.value = []
    return
  }
  listDriverOptions(query).then((res) => { driverOptions.value = res.data || [] }, () => {
    driverOptions.value = []
  })
}

defineExpose({ open: () => form.openCreate() })
</script>
