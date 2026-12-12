<template>
  <ProTable :table="table" row-key="userId">
    <template #search>
      <el-form-item :label="$t('biz.setting.username')">
        <el-input v-model="table.query.username" :placeholder="$t('biz.setting.usernamePlaceholder')" clearable />
      </el-form-item>
      <el-form-item :label="$t('biz.setting.nickName')">
        <el-input v-model="table.query.nickName" :placeholder="$t('biz.setting.nickNamePlaceholder')" clearable />
      </el-form-item>
      <el-form-item :label="$t('biz.setting.phone')">
        <el-input v-model="table.query.phone" clearable />
      </el-form-item>
      <el-form-item :label="$t('biz.setting.status')">
        <el-select v-model="table.query.status" :placeholder="$t('biz.setting.statusPlaceholder')" clearable>
          <el-option :label="$t('biz.setting.staffNormal')" value="2" />
          <el-option :label="$t('biz.setting.staffDisabled')" value="1" />
        </el-select>
      </el-form-item>
    </template>

    <template #toolbar>
      <el-button v-permisaction="['admin:bizStaff:add']" type="primary" @click="openCreate">
        {{ $t('common.add') }}
      </el-button>
    </template>

    <el-table-column :label="$t('biz.setting.username')" prop="username" min-width="140" />
    <el-table-column :label="$t('biz.setting.nickName')" prop="nickName" min-width="120" />
    <el-table-column :label="$t('biz.setting.phone')" prop="phone" min-width="130" />
    <el-table-column :label="$t('biz.setting.status')" min-width="90">
      <template #default="{ row }">
        <el-tag :type="row.status === '2' ? 'success' : 'info'">
          {{ row.status === '2' ? $t('biz.setting.staffNormal') : $t('biz.setting.staffDisabled') }}
        </el-tag>
      </template>
    </el-table-column>
    <el-table-column :label="$t('biz.setting.remark')" prop="remark" min-width="180" show-overflow-tooltip />
    <el-table-column :label="$t('common.createdAt')" min-width="140">
      <template #default="{ row }"><DateCell :value="row.createdAt" /></template>
    </el-table-column>

    <template #actions="{ row }">
      <el-button v-permisaction="['admin:bizStaff:add']" link type="primary" @click="openEdit(row)">
        {{ $t('common.edit') }}
      </el-button>
      <el-button v-permisaction="['admin:bizStaff:remove']" link type="danger" @click="onDelete(row)">
        {{ $t('common.delete') }}
      </el-button>
    </template>
  </ProTable>

  <el-dialog
    v-model="visible"
    :title="editing ? $t('biz.setting.staffEdit') : $t('biz.setting.staffCreate')"
    width="580px"
    :close-on-click-modal="false"
  >
    <el-form :model="model" label-width="96px">
      <el-form-item :label="$t('biz.setting.username')" required>
        <el-input v-model="model.username" :disabled="editing" :placeholder="$t('biz.setting.usernamePlaceholder')" />
      </el-form-item>
      <el-form-item :label="$t('biz.setting.nickName')" required>
        <el-input v-model="model.nickName" :placeholder="$t('biz.setting.nickNamePlaceholder')" />
      </el-form-item>
      <el-form-item :label="$t('biz.setting.phone')">
        <el-input v-model="model.phone" />
      </el-form-item>
      <el-form-item :label="$t('biz.setting.password')">
        <el-input
          v-model="model.password"
          type="password"
          show-password
          :placeholder="editing ? $t('biz.setting.passwordKeep') : $t('biz.setting.passwordPlaceholder')"
        />
      </el-form-item>
      <el-form-item :label="$t('biz.setting.status')">
        <el-radio-group v-model="model.status">
          <el-radio value="2">{{ $t('biz.setting.staffNormal') }}</el-radio>
          <el-radio value="1">{{ $t('biz.setting.staffDisabled') }}</el-radio>
        </el-radio-group>
      </el-form-item>
      <el-form-item :label="$t('biz.setting.remark')">
        <el-input v-model="remark" type="textarea" :rows="2" />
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
import { useI18n } from 'vue-i18n'
import { ElMessageBox } from 'element-plus'

import ProTable from '@/components/ProTable/index.vue'
import DateCell from '@/components/DateCell/index.vue'
import { useTable } from '@/composables'
import { msgError, msgSuccess } from '@/utils/message'

import { addStaff, delStaff, listStaff, updateStaff } from '@/api/bizSetting'
import type { StaffForm, StaffItem, StaffQuery } from '@/api/bizSetting'

defineOptions({ name: 'BizStaffPanel' })

const { t } = useI18n()

const table = useTable<StaffItem, StaffQuery>({
  api: listStaff,
  idKey: 'userId',
  defaultQuery: () => ({
    username: undefined,
    nickName: undefined,
    phone: undefined,
    status: undefined
  })
})

const visible = ref(false)
const submitting = ref(false)
const editing = ref(false)
const editingId = ref<number>()
const remark = ref('')

const model = reactive({
  username: '',
  nickName: '',
  phone: '',
  password: '',
  status: '2'
})

const reset = () => {
  model.username = ''
  model.nickName = ''
  model.phone = ''
  model.password = ''
  model.status = '2'
  remark.value = ''
}

const openCreate = () => {
  reset()
  editing.value = false
  editingId.value = undefined
  visible.value = true
}

const openEdit = (row: StaffItem) => {
  reset()
  editing.value = true
  editingId.value = row.userId
  model.username = row.username ?? ''
  model.nickName = row.nickName ?? ''
  model.phone = row.phone ?? ''
  model.status = row.status ?? '2'
  remark.value = row.remark ?? ''
  visible.value = true
}

const submit = async () => {
  if (!editing.value && !model.username.trim()) {
    msgError(t('biz.setting.usernameRequired'))
    return
  }
  if (!model.nickName.trim()) {
    msgError(t('biz.setting.nickNameRequired'))
    return
  }
  if (!editing.value && model.password.length < 6) {
    msgError(t('biz.setting.passwordRule'))
    return
  }
  if (editing.value && model.password && model.password.length < 6) {
    msgError(t('biz.setting.passwordRule'))
    return
  }

  const payload: StaffForm = {
    username: model.username.trim(),
    nickName: model.nickName.trim(),
    phone: model.phone.trim(),
    password: model.password,
    status: model.status,
    remark: remark.value
  }

  submitting.value = true
  try {
    if (editing.value && editingId.value) {
      await updateStaff(editingId.value, payload)
      msgSuccess(t('biz.setting.updateSuccess'))
    } else {
      await addStaff(payload)
      msgSuccess(t('biz.setting.createSuccess'))
    }
    visible.value = false
    table.getList()
  } catch (err) {
    msgError(err instanceof Error ? err.message : t('common.unknownError'))
  } finally {
    submitting.value = false
  }
}

const onDelete = async (row: StaffItem) => {
  try {
    await ElMessageBox.confirm(
      t('biz.setting.staffDeleteConfirm', { name: row.nickName || row.username || '' }),
      t('common.notice'),
      { type: 'warning', confirmButtonText: t('common.confirm'), cancelButtonText: t('common.cancel') }
    )
  } catch {
    return
  }

  try {
    await delStaff(row.userId as number)
    msgSuccess(t('biz.setting.deleteSuccess'))
    table.getList()
  } catch (err) {
    // 有未完成作业单时后端返回 400，这里直接把原因显示出来，提示改用停用。
    msgError(err instanceof Error ? err.message : t('common.unknownError'))
  }
}
</script>
