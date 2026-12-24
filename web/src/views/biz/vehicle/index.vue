<template>
  <ProTable :table="table" row-key="id" :actions-width="110">
    <template #search>
      <el-form-item :label="$t('biz.vehicle.plateNo')">
        <el-input
          v-model="table.query.plateNo"
          :placeholder="$t('biz.vehicle.plateNoPlaceholder')"
          clearable
        />
      </el-form-item>
      <el-form-item :label="$t('biz.vehicle.status')">
        <el-select
          v-model="table.query.status"
          :placeholder="$t('biz.vehicle.statusPlaceholder')"
          clearable
        >
          <el-option :label="$t('biz.vehicle.statusEnabled')" :value="1" />
          <el-option :label="$t('biz.vehicle.statusDisabled')" :value="0" />
        </el-select>
      </el-form-item>
    </template>

    <template #toolbar>
      <el-button type="primary" @click="vehicleDialogRef?.open()">
        {{ $t('biz.vehicle.createTitle') }}
      </el-button>
      <span class="vehicle-hint">{{ $t('biz.vehicle.noEditHint') }}</span>
    </template>

    <el-table-column :label="$t('biz.vehicle.id')" prop="id" width="80" />
    <el-table-column :label="$t('biz.vehicle.plateNo')" prop="plateNo" min-width="130">
      <template #default="{ row }">
        <span class="vehicle-plate">{{ row.plateNo || '-' }}</span>
      </template>
    </el-table-column>
    <el-table-column :label="$t('biz.vehicle.tareWeight')" prop="tareWeight" min-width="120" align="right">
      <template #default="{ row }">
        <span v-if="row.tareWeight != null">{{ row.tareWeight }} kg</span>
        <span v-else>-</span>
      </template>
    </el-table-column>
    <el-table-column :label="$t('biz.vehicle.photos')" min-width="150">
      <template #default="{ row }">
        <div v-if="row.photos && row.photos.length" class="vehicle-photos">
          <el-image
            v-for="(img, i) in row.photos"
            :key="i"
            :src="img"
            :preview-src-list="row.photos"
            :initial-index="i"
            fit="cover"
            preview-teleported
            lazy
          />
        </div>
        <span v-else>{{ $t('biz.vehicle.photosEmpty') }}</span>
      </template>
    </el-table-column>
    <el-table-column :label="$t('biz.vehicle.status')" prop="status" width="100">
      <template #default="{ row }">
        <el-switch
          :model-value="row.status === 1"
          :loading="togglingId === row.id"
          @change="(value: string | number | boolean) => onToggleStatus(row, value)"
        />
      </template>
    </el-table-column>
    <el-table-column :label="$t('biz.vehicle.remark')" prop="remark" min-width="150" show-overflow-tooltip>
      <template #default="{ row }">{{ row.remark || '-' }}</template>
    </el-table-column>
    <el-table-column :label="$t('biz.vehicle.createdAt')" min-width="150">
      <template #default="{ row }"><DateCell :value="row.createdAt" /></template>
    </el-table-column>

    <template #actions="{ row }">
      <el-button
        link
        type="danger"
        :loading="removing === true"
        @click="remove(row.id)"
      >
        {{ $t('common.delete') }}
      </el-button>
    </template>
  </ProTable>
  <VehicleCreateDialog ref="vehicleDialogRef" @created="onVehicleCreated" />
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessageBox } from 'element-plus'

import ProTable from '@/components/ProTable/index.vue'
import DateCell from '@/components/DateCell/index.vue'
import VehicleCreateDialog from '@/components/biz/VehicleCreateDialog.vue'
import { useTable, useRemove } from '@/composables'
import { msgSuccess } from '@/utils/message'

import {
  listVehicles,
  deleteVehicle,
  updateVehicleStatus
} from '@/api/bizVehicle'
import type { VehicleItem, VehicleQuery } from '@/api/bizVehicle'

// name 必须与 sys_menu.menu_name 一致（9048 BizVehicleManage），否则 keep-alive 缓存失效。
defineOptions({ name: 'BizVehicleManage' })

const { t } = useI18n()

const table = useTable<VehicleItem, VehicleQuery>({
  api: listVehicles,
  idKey: 'id',
  defaultQuery: () => ({
    plateNo: undefined,
    status: undefined
  })
})

const { remove, removing } = useRemove({
  // 后端按单个 id 删除，这里把数组的第一个元素传过去
  api: ids => deleteVehicle(ids[0]),
  confirmText: () => t('biz.vehicle.deleteConfirm'),
  successMessage: t('biz.vehicle.deleteDone'),
  onSuccess: () => table.getList()
})

const vehicleDialogRef = ref<InstanceType<typeof VehicleCreateDialog>>()

const onVehicleCreated = () => {
  void table.getList()
}

const togglingId = ref<number | undefined>()

const onToggleStatus = async(row: VehicleItem, value: string | number | boolean) => {
  if (!row.id) return
  const enabled = Boolean(value)
  const next = enabled ? 1 : 0
  const prev = row.status
  const question = enabled ? t('biz.vehicle.enableConfirm') : t('biz.vehicle.disableConfirm')
  try {
    await ElMessageBox.confirm(question, t('common.notice'), {
      type: 'warning',
      confirmButtonText: t('common.confirm'),
      cancelButtonText: t('common.cancel')
    })
  } catch {
    return
  }
  togglingId.value = row.id
  try {
    await updateVehicleStatus(row.id, next)
    row.status = next
    msgSuccess(enabled ? t('biz.vehicle.enabledDone') : t('biz.vehicle.disabledDone'))
  } catch {
    // 拦截器已提示，恢复开关到原状态
    row.status = prev
  } finally {
    togglingId.value = undefined
  }
}
</script>

<style scoped>
.vehicle-hint {
  font-size: 12px;
  color: var(--el-text-color-secondary);
}
.vehicle-plate {
  font-family: Consolas, Menlo, monospace;
  font-weight: 600;
  letter-spacing: 0.3px;
}
.vehicle-photos {
  display: flex;
  align-items: center;
  gap: 6px;
}
.vehicle-photos .el-image {
  width: 44px;
  height: 44px;
  border-radius: 4px;
  cursor: pointer;
}
</style>
