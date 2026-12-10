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
      编号是唯一一个「短、稳定、人也能念」的标识，审核和选取员工都靠它对上人。
    -->
    <el-table-column :label="$t('biz.staff.staffNo')" min-width="90">
      <template #default="{ row }">
        <span class="staff-no">{{ row.staffNo || '-' }}</span>
      </template>
    </el-table-column>
    <!--
      姓名是选填：微信一键登录拿不到昵称。空值渲染成破折号而不是留白，
      否则一眼看不出是「没填」还是「列渲染坏了」。
    -->
    <el-table-column :label="$t('biz.staff.nickName')" min-width="90">
      <template #default="{ row }">
        <span :class="{ 'staff-empty': !row.nickName }">{{ row.nickName || '—' }}</span>
      </template>
    </el-table-column>
    <!--
      微信昵称单独一列，不并进姓名：两者是并存字段，姓名由管理员维护、
      昵称由回收人员自助填写。列宽小一些，它是辅助信息，不承担认人的职责。
    -->
    <el-table-column :label="$t('biz.staff.wxNickName')" min-width="100" show-overflow-tooltip>
      <template #default="{ row }">
        <span :class="{ 'staff-empty': !row.wxNickName }">{{ row.wxNickName || '—' }}</span>
      </template>
    </el-table-column>
    <el-table-column :label="$t('biz.staff.sex')" prop="sex" min-width="60">
      <template #default="{ row }">{{ sexLabel(row.sex) }}</template>
    </el-table-column>
    <el-table-column :label="$t('biz.staff.role')" min-width="100">
      <template #default="{ row }">
        <el-tag
          v-if="!row.needStation"
          size="small"
          type="warning"
          effect="plain"
        >{{ row.roleName }}</el-tag>
        <span v-else>{{ row.roleName || '—' }}</span>
      </template>
    </el-table-column>
    <el-table-column :label="$t('biz.staff.station')" min-width="150" show-overflow-tooltip>
      <template #default="{ row }">
        <!--
          站点管理员没有归属记录（范围就是全站），展示 stationNames 会是空的，
          看起来像漏配。这里直接写明「全部站点」，避免被当成配置错误。
        -->
        <el-tag
          v-if="!row.needStation"
          size="small"
          type="info"
          effect="plain"
        >{{ $t('biz.staff.stationAll') }}</el-tag>
        <span v-else>{{ (row.stationNames || []).join('、') || '-' }}</span>
      </template>
    </el-table-column>
    <el-table-column :label="$t('biz.staff.phone')" prop="phone" min-width="115" />
    <!--
      审核状态与来源合成一列：微信注册的账号在状态后面挂一个小标记，
      避免为「来源」单独开一列，把本来就不宽的表再挤窄。
      驳回时把原因挂在 tooltip 上，列表里不显示整段文字。
    -->
    <el-table-column :label="$t('biz.staff.auditStatus')" min-width="140">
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
    <el-table-column :label="$t('biz.staff.status')" prop="status" min-width="80">
      <template #default="{ row }">
        <el-switch
          :model-value="row.status === '2'"
          :disabled="!canToggleStatus"
          @change="(value: boolean) => onToggleStatus(row, value)"
        />
      </template>
    </el-table-column>
    <el-table-column :label="$t('common.createdAt')" min-width="110">
      <template #default="{ row }"><DateCell :value="row.createdAt" /></template>
    </el-table-column>

    <template #actions="{ row }">
      <!--
        微信绑定：未绑定的出码给员工扫；已绑定的先解绑才能重绑。
        绑定解决的是「后台建的员工账号没有 openid」——openid 只能由员工本人
        微信扫码产生，后台既拿不到也不该存。
      -->
      <el-button
        v-if="!row.wxBound"
        v-permisaction="['admin:bizStaff:add']"
        link
        type="success"
        @click="openWxBind(row)"
      >
        {{ $t('biz.staff.wxBindAction') }}
      </el-button>
      <el-button
        v-else
        v-permisaction="['admin:bizStaff:add']"
        link
        type="warning"
        @click="unbindWx(row)"
      >
        {{ $t('biz.staff.wxUnbind') }}
      </el-button>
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

  <!--
    绑定弹窗：二维码由后端调微信小程序码接口生成，15 分钟一次有效。
    轮询绑定状态，员工在小程序确认后这里自动变成「已绑定」，不用手动刷新。
  -->
  <el-dialog
    v-model="wxBindVisible"
    :title="$t('biz.staff.wxBindTitle')"
    width="420px"
    :close-on-click-modal="false"
    @closed="closeWxBind"
  >
    <div v-loading="wxBindLoading" class="wx-bind">
      <div v-if="wxBindTarget" class="wx-bind-who">
        {{ wxBindTarget.staffNo || '—' }} ·
        {{ wxBindTarget.nickName || wxBindTarget.wxNickName || $t('biz.staff.auditNoName') }}
      </div>
      <p class="wx-bind-tip">{{ $t('biz.staff.wxBindTip') }}</p>
      <img v-if="wxBindQR" :src="wxBindQR" class="wx-bind-qr" alt="WeChat bind QR code" />
      <p class="wx-bind-expire">{{ $t('biz.staff.wxBindExpireTip') }}</p>
      <el-alert
        v-if="wxBindDone"
        :title="$t('biz.staff.wxBindDone')"
        type="success"
        :closable="false"
        show-icon
      />
    </div>
    <template #footer>
      <el-button @click="closeWxBind">{{ $t('common.dialogCancel') }}</el-button>
      <el-button type="primary" :loading="wxBindLoading" @click="regenWxBind">
        {{ $t('biz.staff.wxBindRegen') }}
      </el-button>
    </template>
  </el-dialog>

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
      autocomplete="off"
    >
      <el-row :gutter="16">
        <el-col :span="12">
          <el-form-item :label="$t('biz.staff.staffNo')" prop="staffNo">
            <!-- 编号由系统分配且不可修改：台账里永久占用，改号等于凭空作废一个号 -->
            <div class="staff-no-auto">
              {{ form.isEdit ? form.model.staffNo || '—' : $t('biz.staff.staffNoAuto') }}
            </div>
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <!--
            登录账号新增、编辑都能改：账号写错了要能修正，员工也是靠它登录。
            新增时留空就用系统分配的编号，编辑时必填（清空等于夺走登录凭据）。
          -->
          <el-form-item :label="$t('biz.staff.username')" prop="username">
            <el-input
              v-model="form.model.username"
              :placeholder="form.isEdit ? $t('biz.staff.usernamePlaceholder') : $t('biz.staff.usernameOptional')"
              autocomplete="off"
              name="username"
            />
          </el-form-item>
        </el-col>
      </el-row>

      <el-row :gutter="16">
        <el-col :span="12">
          <el-form-item :label="$t('biz.staff.nickName')" prop="nickName">
            <el-input
              v-model="form.model.nickName"
              :placeholder="$t('biz.staff.nickNamePlaceholder')"
              autocomplete="off"
              name="nickName"
            />
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <!-- 正常由回收人员在小程序个人中心自己填，这里是管理员代填的入口 -->
          <el-form-item :label="$t('biz.staff.wxNickName')" prop="wxNickName">
            <el-input
              v-model="form.model.wxNickName"
              :placeholder="$t('biz.staff.wxNickNamePlaceholder')"
              maxlength="32"
              show-word-limit
              autocomplete="off"
              name="wxNickName"
            />
          </el-form-item>
        </el-col>
      </el-row>

      <el-row :gutter="16">
        <el-col :span="12">
          <!--
            角色决定站点范围：站点管理员默认管全部站点，不需要绑站点，
            也进不了小程序（回收端只放行回收员，这是刻意设计）。
            切换角色只在保存时生效，不会立刻改掉已绑定的站点——后端在
            角色变化时会重算归属，这里不必分两步提交。
          -->
          <el-form-item :label="$t('biz.staff.role')" prop="roleKey">
            <el-select v-model="form.model.roleKey">
              <el-option
                v-for="r in roleOptions"
                :key="r.roleKey"
                :label="r.roleName"
                :value="r.roleKey"
              />
              <!--
                当前账号的角色已停用或已取消「员工角色」标记时，单列一项把它显示
                出来并禁用：选项直接消失会让用户以为角色丢了。
              -->
              <el-option
                v-if="staleRoleKey"
                :key="staleRoleKey"
                :label="staleRoleLabel"
                :value="staleRoleKey"
                disabled
              />
            </el-select>
          </el-form-item>
        </el-col>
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
          <!--
            autocomplete="tel" 是给浏览器的明确语义。表单里有密码框时 Chrome 会把
            保存过的后台账号填进「密码框前最后一个文本框」，也就是这一格，看起来
            像是手机号默认带了个人名。
          -->
          <el-form-item :label="$t('biz.staff.phone')" prop="phone">
            <el-input
              v-model="form.model.phone"
              autocomplete="tel"
              name="phone"
            />
          </el-form-item>
        </el-col>
        <el-col :span="12">
          <el-form-item :label="$t('biz.staff.password')" prop="password">
            <el-input
              v-model="form.model.password"
              type="password"
              show-password
              autocomplete="new-password"
              name="password"
              :placeholder="form.isEdit ? $t('biz.staff.passwordKeep') : $t('biz.staff.passwordPlaceholder')"
            />
          </el-form-item>
        </el-col>
      </el-row>

      <!--
        归属站点：一个员工可属于多个站点，空表示不绑定。
        存 id 而不是名字：站点改名时归属关系不该跟着断。
        站点管理员的范围是全站，不写归属，这里换成一行说明。
      -->
      <el-form-item
        v-if="selectedRoleNeedsStation"
        :label="$t('biz.staff.station')"
        prop="stationIds"
      >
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
      <el-form-item v-else-if="form.model.roleKey" :label="$t('biz.staff.station')">
        <div class="station-all">
          <el-tag size="small" type="info" effect="plain">{{ $t('biz.staff.stationAll') }}</el-tag>
          <span class="station-all__hint">{{ $t('biz.staff.stationAllHint') }}</span>
        </div>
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
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessageBox } from 'element-plus'
import type { FormRules } from 'element-plus'

import ProTable from '@/components/ProTable/index.vue'
import DateCell from '@/components/DateCell/index.vue'
import StaffAuditDialog from './audit.vue'
import { useTable, useForm, useRemove } from '@/composables'
import { msgError, msgSuccess } from '@/utils/message'

import {
  addStaff,
  communityOptions,
  createStaffBindQR,
  getStaffWxBindStatus,
  unbindStaffWechat,
  delStaffBatch,
  getStaff,
  listStaff,
  staffRoleOptions,
  updateStaff,
  updateStaffStatus
} from '@/api/bizSetting'
import type { CommunityOption, StaffForm, StaffItem, StaffQuery, StaffRoleOption } from '@/api/bizSetting'

defineOptions({ name: 'BizStaff' })

const { t } = useI18n()

/** 弹窗表单模型，字段与后端 dto.BizStaffControl 对齐。 */
interface StaffFormModel {
  userId?: number
  staffNo: string
  username: string
  nickName: string
  wxNickName: string
  phone: string
  sex: string
  password: string
  status: string
  remark: string
  stationIds: number[]
  /** 角色标识，取值由角色表决定（recycler / station_chief / station_admin …） */
  roleKey: string
  /** 角色显示名，仅用于「当前角色已不可分配」时的兜底展示 */
  roleName?: string
}

/**
 * 员工角色下拉。选项来自 /biz-staff/role-options（is_staff=1 且启用），
 * 不再手写：「回收站长」这类角色在角色管理里勾上就能出现在这里。
 *
 * 加载失败时给空数组而不是报错弹窗——选不到角色时保存会被后端拒绝并给出
 * 明确原因，比一个打断填写的错误提示更轻。
 */
const roleOptions = ref<StaffRoleOption[]>([])
const loadRoleOptions = async() => {
  try {
    const res = await staffRoleOptions()
    roleOptions.value = res.data ?? []
  } catch {
    roleOptions.value = []
  }
}
void loadRoleOptions()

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

/**
 * 微信绑定：
 *   - 未绑定 → 生成小程序码，员工用微信扫，小程序里确认后写回 openid；
 *   - 已绑定 → 解绑（清 openid），改回账号密码登录，之后可重新绑定。
 *
 * 弹窗每 3 秒查一次绑定状态：员工扫码是在他自己手机上完成的，
 * 后台这边没有推送通道，只能轮询。
 */
const wxBindVisible = ref(false)
const wxBindLoading = ref(false)
const wxBindQR = ref('')
const wxBindTarget = ref<StaffItem | null>(null)
const wxBindDone = ref(false)
let wxPollTimer: ReturnType<typeof setInterval> | undefined

const stopWxPoll = () => {
  if (wxPollTimer) {
    clearInterval(wxPollTimer)
    wxPollTimer = undefined
  }
}

const closeWxBind = () => {
  stopWxPoll()
  wxBindVisible.value = false
  wxBindQR.value = ''
  wxBindTarget.value = null
  wxBindDone.value = false
}

const regenWxBind = async() => {
  const id = wxBindTarget.value?.userId
  if (!id) {
    return
  }
  wxBindLoading.value = true
  wxBindDone.value = false
  try {
    const res = await createStaffBindQR(id)
    // 按后端嗅探出的真实类型拼 data URI：微信返回的是 JPEG 不是 PNG
    wxBindQR.value = 'data:' + (res.data.imageMime || 'image/png') + ';base64,' + res.data.imageBase64
  } catch (e: any) {
    msgError(e?.message || '生成绑定码失败')
  } finally {
    wxBindLoading.value = false
  }
}

const startWxPoll = () => {
  stopWxPoll()
  wxPollTimer = setInterval(async() => {
    const id = wxBindTarget.value?.userId
    if (!id) {
      return
    }
    try {
      const res = await getStaffWxBindStatus(id)
      if (res.data.bound) {
        wxBindDone.value = true
        stopWxPoll()
        void table.getList()
      }
    } catch {
      // 轮询失败不打扰管理员，下一轮继续
    }
  }, 3000)
}

const openWxBind = async(row: StaffItem) => {
  wxBindTarget.value = row
  wxBindVisible.value = true
  await regenWxBind()
  startWxPoll()
}

const unbindWx = async(row: StaffItem) => {
  if (!row.userId) {
    return
  }
  try {
    await ElMessageBox.confirm(t('biz.staff.wxUnbindConfirm'), t('biz.staff.wxUnbind'), {
      type: 'warning',
      confirmButtonText: t('common.confirm'),
      cancelButtonText: t('common.cancel')
    })
  } catch {
    return
  }
  try {
    await unbindStaffWechat(row.userId)
    msgSuccess(t('biz.staff.wxUnbindDone'))
    void table.getList()
  } catch (e: any) {
    msgError(e?.message || '解绑失败')
  }
}

onUnmounted(stopWxPoll)

/** 一键筛出待审核申请。 */
const showPending = () => {
  table.query.auditStatus = '0'
  void table.search()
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
 * 停用/启用走的是状态接口，与删除不同：员工有未完成回收单时也可以停用
 * （只是不能再登录回收端），所以这里不需要额外的权限判断。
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
const rules = computed<FormRules>(() => ({
  // 角色必选：后端新增时不再把空值兜底成回收员，缺了直接 400。
  roleKey: [{ required: true, message: t('biz.staff.roleRequired'), trigger: 'change' }],
  // 登录账号：新增选填（留空用系统分配的编号），编辑必填——清空等于让他登录不了。
  // 填 YG 编号会被后端拒绝（编号由系统发），在这里先拦一次。
  username: [
    {
      validator: (_rule, value, callback) => {
        const v = String(value ?? '').trim()
        if (!v) {
          if (form.isEdit) {
            callback(new Error(t('biz.staff.usernameRequired')))
            return
          }
          callback()
          return
        }
        if (/^YG\d{3,}$/i.test(v)) {
          callback(new Error(t('biz.staff.usernameIsStaffNo')))
          return
        }
        callback()
      },
      trigger: 'blur'
    }
  ]
}))

/** 后端返回的一行 -> 表单模型。空值一律补成表单能用的初值。 */
const toForm = (row?: StaffItem): StaffFormModel => ({
  userId: row?.userId,
  staffNo: row?.staffNo ?? '',
  username: row?.username ?? '',
  nickName: row?.nickName ?? '',
  wxNickName: row?.wxNickName ?? '',
  phone: row?.phone ?? '',
  sex: row?.sex ?? '0',
  password: '',
  status: row?.status ?? '2',
  remark: row?.remark ?? '',
  stationIds: row?.stationIds ?? [],
  // 不再兜底成 recycler：那会把一个未知角色伪装成回收员，保存时静默改掉他的
  // 角色。留空即可，下拉里补一项「不可分配」显示原角色，保存时后端按「不变」处理。
  roleKey: row?.roleKey ?? '',
  roleName: row?.roleName
})

/**
 * 表单模型 -> 提交体。
 *
 * 编号不提交：由系统分配且不可修改，后端收到改过的编号会直接拒绝。
 * 登录账号新增选填、编辑可改，唯一性由后端校验。角色随表单一起提交：
 * 切到站点管理员时后端会清空归属站点，切回回收员时必须重新选站点，校验在后端做。
 */
const buildPayload = (): StaffForm => ({
  username: form.model.username.trim(),
  nickName: form.model.nickName.trim(),
  wxNickName: form.model.wxNickName.trim(),
  phone: form.model.phone.trim(),
  sex: form.model.sex,
  // 编辑时留空表示不修改密码，后端据此跳过改密
  password: form.model.password,
  status: form.model.status,
  remark: form.model.remark.trim(),
  stationIds: form.model.stationIds,
  roleKey: form.model.roleKey
})

const form = useForm<StaffFormModel, number>({
  defaultModel: () => ({
    userId: undefined,
    staffNo: '',
    username: '',
    nickName: '',
    wxNickName: '',
    phone: '',
    sex: '0',
    password: '',
    status: '2',
    remark: '',
    stationIds: [],
    // 空值 + 必选校验：让用户显式选，不再默认成回收员
    roleKey: ''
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
 * 当前选中角色是否需要绑站点。由 role-options 的 needStation 驱动，
 * 不再写死 roleKey !== 'station_admin'。
 */
const selectedRoleNeedsStation = computed(() =>
  roleOptions.value.find(r => r.roleKey === form.model.roleKey)?.needStation ?? false
)

/**
 * 正在编辑的账号，其角色已不在可分配范围（停用 / 取消员工标记）。
 *
 * 这种情况下下拉里补一项 disabled 把它显示出来：选项直接消失会让用户以为
 * 角色丢了，而保存时又因为「角色为空」被后端拒绝，两个现象互相矛盾。
 */
const staleRoleKey = computed(() => {
  const key = form.model.roleKey
  if (!key) {
    return ''
  }
  return roleOptions.value.some(r => r.roleKey === key) ? '' : key
})

const staleRoleLabel = computed(() =>
  `${form.model.roleName || form.model.roleKey}（已停用或不可分配）`
)

/**
 * 批量删除走的是批量接口。
 *
 * 后端对整批做校验：只要选中的人里有未完成回收单，整批拒绝而不是删掉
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

/* 新增员工时编号由后端分配，这里只做提示，不给输入框 */
.staff-no-auto {
  color: var(--el-text-color-placeholder);
  line-height: 32px;
}

/* 姓名未填写：留白会让人以为是渲染问题，用浅色破折号明确表示「没有」 */
.staff-empty {
  color: var(--el-text-color-placeholder);
}

/* 站点管理员的站点栏：没有归属可选择，用一行说明替代下拉 */
.station-all {
  display: flex;
  align-items: center;
  gap: 8px;
  min-height: 32px;
}

.station-all__hint {
  font-size: 12px;
  color: var(--el-text-color-secondary);
  line-height: 1.5;
}

/* 绑定弹窗：二维码居中、留白足够，方便管理员把手机凑近扫 */
.wx-bind {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12px;
  min-height: 260px;
}

.wx-bind-who {
  font-size: 14px;
  font-weight: 500;
  color: var(--el-text-color-primary);
}

.wx-bind-tip,
.wx-bind-expire {
  margin: 0;
  font-size: 12px;
  line-height: 1.6;
  color: var(--el-text-color-secondary);
  text-align: center;
}

.wx-bind-qr {
  width: 220px;
  height: 220px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 8px;
}
</style>
