<template>
  <!-- 三个文字按钮并排，120 放不下，「审核」会被挤成换行 -->
  <ProTable :table="table" selection row-key="userId" :actions-width="200">
    <!--
      搜索项按重要性排序：折叠时保留前面几个。
      姓名最常用，归属站点与状态在后。
    -->
    <template #search>
      <!--
        审核状态放第一位：微信自助注册的账号停在「待审核」，管理员进这个页面
        第一件事就是筛出它们，埋到折叠区里等于让这个功能没人用。
      -->
      <el-form-item :label="$t('biz.staff.auditStatus')">
        <el-select
          v-model="table.query.auditStatus"
          :placeholder="$t('biz.staff.auditStatusPlaceholder')"
          clearable
        >
          <el-option :label="$t('biz.staff.auditPending')" value="0" />
          <el-option :label="$t('biz.staff.auditApproved')" value="1" />
          <el-option :label="$t('biz.staff.auditRejected')" value="2" />
        </el-select>
      </el-form-item>
      <!--
        员工编号放在姓名之前：微信注册的账号没有姓名，管理员手里只有
        申请人报上来的编号，这是唯一能精确定位到某个人的条件。
      -->
      <el-form-item :label="$t('biz.staff.staffNo')">
        <el-input
          v-model="table.query.staffNo"
          :placeholder="$t('biz.staff.staffNoPlaceholder')"
          clearable
        />
      </el-form-item>
      <el-form-item :label="$t('biz.staff.nickName')">
        <el-input
          v-model="table.query.nickName"
          :placeholder="$t('biz.staff.nickNamePlaceholder')"
          clearable
        />
      </el-form-item>
      <el-form-item :label="$t('biz.staff.station')">
        <el-select
          v-model="table.query.stationId"
          :placeholder="$t('biz.staff.stationPlaceholder')"
          clearable
          filterable
        >
          <el-option
            v-for="item in stationOptions"
            :key="item.id"
            :label="item.name"
            :value="item.id"
          />
        </el-select>
      </el-form-item>
      <el-form-item :label="$t('biz.staff.username')">
        <el-input
          v-model="table.query.username"
          :placeholder="$t('biz.staff.usernamePlaceholder')"
          clearable
        />
      </el-form-item>
      <el-form-item :label="$t('biz.staff.status')">
        <el-select
          v-model="table.query.status"
          :placeholder="$t('biz.staff.statusPlaceholder')"
          clearable
        >
          <el-option :label="$t('biz.staff.staffNormal')" value="2" />
          <el-option :label="$t('biz.staff.staffDisabled')" value="1" />
        </el-select>
      </el-form-item>
    </template>

    <template #toolbar>
      <el-button v-permisaction="['admin:bizStaff:add']" type="primary" @click="form.openCreate()">
        {{ $t('common.add') }}
      </el-button>
      <!-- 待审核是「有时效」的事，给个一键入口；纯改筛选条件后搜索，不需要额外接口 -->
      <el-button v-permisaction="['admin:bizStaff:audit']" @click="showPending">
        {{ $t('biz.staff.auditFilterPending') }}
      </el-button>
      <!-- 依赖选中才可用，所以用 plain：禁用填充按钮看起来像渲染坏了 -->
      <el-button
        v-permisaction="['admin:bizStaff:remove']"
        type="danger"
        plain
        :disabled="table.multiple"
        @click="remove(table.selectedIds)"
      >
        {{ $t('common.delete') }}
      </el-button>
    </template>

    <!--
      第一列是员工编号而不是 userId：
      user_id 是自增主键，删号会跳号；姓名又是选填（微信注册的账号没有昵称）。
      编号是唯一一个「短、稳定、人也能念」的标识，审核和派单都靠它对上人。
    -->
    <el-table-column :label="$t('biz.staff.staffNo')" min-width="100">
      <template #default="{ row }">
        <span class="staff-no">{{ row.staffNo || '-' }}</span>
      </template>
    </el-table-column>
    <!--
      微信注册的账号名是「wx_ + 完整 openid」，31 个字符会把整列铺满，
      把姓名和手机号挤到看不见。列表里截断，悬浮看全名。
    -->
    <el-table-column :label="$t('biz.staff.username')" min-width="140">
      <template #default="{ row }">
        <el-tooltip
          :content="row.username || '-'"
          :disabled="!isLongAccount(row.username)"
          placement="top"
        >
          <span>{{ shortAccount(row.username) }}</span>
        </el-tooltip>
      </template>
    </el-table-column>
    <!--
      姓名是选填：微信一键登录拿不到昵称。空值渲染成破折号而不是留白，
      否则一眼看不出是「没填」还是「列渲染坏了」。
    -->
    <el-table-column :label="$t('biz.staff.nickName')" min-width="100">
      <template #default="{ row }">
        <span :class="{ 'staff-empty': !row.nickName }">{{ row.nickName || '—' }}</span>
      </template>
    </el-table-column>
    <el-table-column :label="$t('biz.staff.sex')" prop="sex" min-width="70">
      <template #default="{ row }">{{ sexLabel(row.sex) }}</template>
    </el-table-column>
    <el-table-column :label="$t('biz.staff.role')" prop="roleName" min-width="90" show-overflow-tooltip />
    <el-table-column :label="$t('biz.staff.station')" min-width="170" show-overflow-tooltip>
      <template #default="{ row }">
        <span>{{ (row.stationNames || []).join('、') || '-' }}</span>
      </template>
    </el-table-column>
    <el-table-column :label="$t('biz.staff.phone')" prop="phone" min-width="120" />
    <!--
      审核状态与来源合成一列：微信注册的账号在状态后面挂一个小标记，
      避免为「来源」单独开一列，把本来就不宽的表再挤窄。
      驳回时把原因挂在 tooltip 上，列表里不显示整段文字。
    -->
    <el-table-column :label="$t('biz.staff.auditStatus')" min-width="160">
      <template #default="{ row }">
        <div class="audit-cell">
          <el-tooltip
            :content="row.auditRemark || ''"
            :disabled="row.auditStatus !== 2 || !row.auditRemark"
            placement="top"
          >
            <el-tag :type="auditTag(row.auditStatus)" size="small" effect="plain">
              {{ auditLabel(row.auditStatus) }}
            </el-tag>
          </el-tooltip>
          <el-tag v-if="row.wxBound" class="audit-source" size="small" type="info" effect="plain">
            {{ $t('biz.staff.auditFromWx') }}
          </el-tag>
        </div>
      </template>
    </el-table-column>
    <el-table-column :label="$t('biz.staff.status')" prop="status" min-width="90">
      <template #default="{ row }">
        <el-switch
          :model-value="row.status === '2'"
          :disabled="!canToggleStatus"
          @change="(value: boolean) => onToggleStatus(row, value)"
        />
      </template>
    </el-table-column>
    <el-table-column :label="$t('biz.staff.remark')" prop="remark" min-width="140" show-overflow-tooltip />
    <el-table-column :label="$t('common.createdAt')" min-width="140">
      <template #default="{ row }"><DateCell :value="row.createdAt" /></template>
    </el-table-column>

    <template #actions="{ row }">
      <!--
        已通过的账号不再显示审核入口：后端对重复审核是直接拒绝的，
        留着按钮只会让人点了才发现不行。
      -->
      <el-button
        v-if="row.auditStatus !== 1"
        v-permisaction="['admin:bizStaff:audit']"
        link
        type="warning"
        @click="auditRef?.open(row)"
      >
        {{ $t('biz.staff.audit') }}
      </el-button>
      <el-button
        v-permisaction="['admin:bizStaff:add']"
        link
        type="primary"
        @click="form.openEdit(row)"
      >
        {{ $t('common.edit') }}
      </el-button>
      <el-button
        v-permisaction="['admin:bizStaff:remove']"
        link
        type="danger"
        @click="remove(row.userId)"
      >
        {{ $t('common.delete') }}
      </el-button>
    </template>
  </ProTable>

  <el-dialog
    v-model="form.visible"
    :title="form.title"
    width="620px"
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
          <el-form-item :label="$t('biz.staff.username')" prop="username">
            <el-input
              v-model="form.model.username"
              :disabled="form.isEdit"
              :placeholder="$t('biz.staff.usernamePlaceholder')"
            />
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item :label="$t('biz.staff.nickName')" prop="nickName">
            <el-input
              v-model="form.model.nickName"
              :placeholder="$t('biz.staff.nickNamePlaceholder')"
            />
          </el-form-item>
        </el-col>
      </el-row>

      <el-row :gutter="16">
        <el-col :span="12">
          <el-form-item :label="$t('biz.staff.sex')" prop="sex">
            <el-select v-model="form.model.sex" :placeholder="$t('biz.staff.sexPlaceholder')">
              <el-option :label="$t('biz.staff.sexUnknown')" value="0" />
              <el-option :label="$t('biz.staff.sexMale')" value="1" />
              <el-option :label="$t('biz.staff.sexFemale')" value="2" />
            </el-select>
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item :label="$t('biz.staff.phone')" prop="phone">
            <el-input v-model="form.model.phone" />
          </el-form-item>
        </el-col>
      </el-row>

      <el-form-item :label="$t('biz.staff.password')" prop="password">
        <el-input
          v-model="form.model.password"
          type="password"
          show-password
          :placeholder="form.isEdit ? $t('biz.staff.passwordKeep') : $t('biz.staff.passwordPlaceholder')"
        />
      </el-form-item>

      <!--
        归属站点：一个员工可属于多个站点，空表示不绑定。
        存 id 而不是名字：站点改名时归属关系不该跟着断。
      -->
      <el-form-item :label="$t('biz.staff.station')" prop="stationIds">
        <el-select
          v-model="form.model.stationIds"
          multiple
          filterable
          collapse-tags
          collapse-tags-tooltip
          :placeholder="$t('biz.staff.stationPlaceholder')"
        >
          <el-option
            v-for="item in stationOptions"
            :key="item.id"
            :label="item.name"
            :value="item.id"
          />
        </el-select>
      </el-form-item>

      <el-form-item :label="$t('biz.staff.status')" prop="status">
        <el-radio-group v-model="form.model.status">
          <el-radio value="2">{{ $t('biz.staff.staffNormal') }}</el-radio>
          <el-radio value="1">{{ $t('biz.staff.staffDisabled') }}</el-radio>
        </el-radio-group>
      </el-form-item>

      <el-form-item :label="$t('biz.staff.remark')" prop="remark">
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

  <StaffAuditDialog ref="auditRef" @success="table.getList()" />
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import type { FormRules } from 'element-plus'

import ProTable from '@/components/ProTable/index.vue'
import DateCell from '@/components/DateCell/index.vue'
import StaffAuditDialog from './audit.vue'
import { useTable, useForm, useRemove } from '@/composables'
import { msgError, msgSuccess } from '@/utils/message'

import {
  addStaff,
  communityOptions,
  delStaffBatch,
  getStaff,
  listStaff,
  updateStaff,
  updateStaffStatus
} from '@/api/bizSetting'
import type { CommunityOption, StaffForm, StaffItem, StaffQuery } from '@/api/bizSetting'

defineOptions({ name: 'BizStaff' })

const { t } = useI18n()

/** 弹窗表单模型，字段与后端 dto.BizStaffControl 对齐。 */
interface StaffFormModel {
  userId?: number
  username: string
  nickName: string
  phone: string
  sex: string
  password: string
  status: string
  remark: string
  stationIds: number[]
}

const table = useTable<StaffItem, StaffQuery>({
  api: listStaff,
  idKey: 'userId',
  defaultQuery: () => ({
    staffNo: undefined,
    nickName: undefined,
    stationId: undefined,
    username: undefined,
    status: undefined,
    auditStatus: undefined
  })
})

/** 审核弹窗：通过/驳回都在里面，成功后刷新列表。 */
const auditRef = ref<InstanceType<typeof StaffAuditDialog>>()

/** 一键筛出待审核申请。 */
const showPending = () => {
  table.query.auditStatus = '0'
  void table.search()
}

/** 微信注册账号（wx_ + 完整 openid）在列表里截断显示，完整值走 tooltip。 */
const ACCOUNT_DISPLAY_MAX = 14

const isLongAccount = (account?: string) => (account ?? '').length > ACCOUNT_DISPLAY_MAX

const shortAccount = (account?: string) => {
  const value = account ?? ''
  if (!value) return '-'
  return isLongAccount(value) ? value.slice(0, ACCOUNT_DISPLAY_MAX) + '…' : value
}

/**
 * 审核状态取值。
 *
 * 老数据没有 audit_status 列时为 0，但迁移已把存量账号置 1，
 * 所以 undefined 按「已通过」兜底，避免老记录在列表里显示成待审核。
 */
const auditStatusOf = (status?: number): number => status ?? 1

const auditLabel = (status?: number) => {
  switch (auditStatusOf(status)) {
    case 0:
      return t('biz.staff.auditPending')
    case 2:
      return t('biz.staff.auditRejected')
    default:
      return t('biz.staff.auditApproved')
  }
}

const auditTag = (status?: number) => {
  switch (auditStatusOf(status)) {
    case 0:
      return 'warning'
    case 2:
      return 'danger'
    default:
      return 'success'
  }
}

/** 归属站点下拉：复用录单联动的小区下拉。 */
const stationOptions = ref<CommunityOption[]>([])

const loadStationOptions = async() => {
  try {
    const res = await communityOptions()
    stationOptions.value = res.data ?? []
  } catch {
    stationOptions.value = []
  }
}

const sexLabel = (sex?: string) => {
  if (sex === '1') return t('biz.staff.sexMale')
  if (sex === '2') return t('biz.staff.sexFemale')
  return t('biz.staff.sexUnknown')
}

/**
 * 状态开关是否可用。
 *
 * 停用/启用走的是状态接口，与删除不同：员工有未完成作业单时也可以停用
 * （只是不能再登录司机端），所以这里不需要额外的权限判断。
 */
const canToggleStatus = true

const onToggleStatus = async(row: StaffItem, enabled: boolean) => {
  const id = row.userId
  if (id === undefined) return
  const next = enabled ? '2' : '1'
  try {
    await updateStaffStatus(id, next)
    msgSuccess(t('biz.staff.updateSuccess'))
    table.getList()
  } catch(err) {
    // 失败时回读列表，把开关恢复成后端的真实状态
    msgError(err instanceof Error ? err.message : t('common.unknownError'))
    table.getList()
  }
}

/**
 * 姓名不是必填项。
 *
 * 微信一键登录拿不到昵称，如果这里拦住空姓名，微信注册的账号在后台连
 * 「补手机号 / 调站点」都保存不了——校验会把整张表单一起卡住。识别用
 * 员工编号，它在账号创建时由后端自动分配，不需要人工填。
 */
const rules = computed<FormRules>(() => ({}))

/** 后端返回的一行 -> 表单模型。空值一律补成表单能用的初值。 */
const toForm = (row?: StaffItem): StaffFormModel => ({
  userId: row?.userId,
  username: row?.username ?? '',
  nickName: row?.nickName ?? '',
  phone: row?.phone ?? '',
  sex: row?.sex ?? '0',
  password: '',
  status: row?.status ?? '2',
  remark: row?.remark ?? '',
  stationIds: row?.stationIds ?? []
})

/**
 * 表单模型 -> 提交体。
 *
 * 账号与角色不可改：账号是登录凭据，改了会让该员工手上的 token 与历史
 * 记录对不上；角色由后端固定为「站点员工」。
 */
const buildPayload = (): StaffForm => ({
  username: form.model.username.trim(),
  nickName: form.model.nickName.trim(),
  phone: form.model.phone.trim(),
  sex: form.model.sex,
  // 编辑时留空表示不修改密码，后端据此跳过改密
  password: form.model.password,
  status: form.model.status,
  remark: form.model.remark.trim(),
  stationIds: form.model.stationIds
})

const form = useForm<StaffFormModel, number>({
  defaultModel: () => ({
    userId: undefined,
    username: '',
    nickName: '',
    phone: '',
    sex: '0',
    password: '',
    status: '2',
    remark: '',
    stationIds: []
  }),
  idKey: 'userId',
  rules,
  api: {
    get: async(id: number) => {
      const res = await getStaff(id)
      return { ...res, data: toForm(res.data) }
    },
    add: () => addStaff(buildPayload()),
    update: (model: StaffFormModel) => updateStaff(model.userId as number, buildPayload())
  },
  title: {
    create: computed(() => t('biz.staff.staffCreate')),
    edit: computed(() => t('biz.staff.staffEdit'))
  },
  successMessage: (_model, isEdit) =>
    isEdit ? t('biz.staff.updateSuccess') : t('biz.staff.createSuccess'),
  onSuccess: () => table.getList()
})

/**
 * 批量删除走的是批量接口。
 *
 * 后端对整批做校验：只要选中的人里有未完成作业单，整批拒绝而不是删掉
 * 其余几个——避免用户以为删干净了。
 */
const { remove } = useRemove({
  api: delStaffBatch,
  confirmText: (count) => t('biz.staff.staffDeleteConfirm', { count }),
  onSuccess: () => table.getList()
})

onMounted(() => {
  void loadStationOptions()
})
</script>

<style scoped>
/* 状态与来源并排，不要因为列窄就折成两行（折行会把整行高度撑起来） */
.audit-cell {
  display: flex;
  align-items: center;
  gap: 4px;
  white-space: nowrap;
}

/* 编号是人要照着念的，等宽字体让 YG001 与 YG011 一眼能分清 */
.staff-no {
  font-family: Consolas, Menlo, monospace;
  letter-spacing: 0.3px;
}

/* 姓名未填写：留白会让人以为是渲染问题，用浅色破折号明确表示「没有」 */
.staff-empty {
  color: var(--el-text-color-placeholder);
}
</style>
