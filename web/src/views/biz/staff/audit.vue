<template>
  <el-dialog
    v-model="visible"
    :title="$t('biz.staff.auditTitle')"
    width="600px"
    :close-on-click-modal="false"
    @closed="onClosed"
  >
    <div v-loading="loading">
      <!--
        申请人资料：审核时最先看的就是这几项，平铺比塞进表格更直观。
        手机号为空要标出来——小程序端注册时它是选填，空号意味着将来派回收单时联系不上人。
      -->
      <div class="audit__profile">
        <!--
          员工编号排第一行：微信一键登录不收集姓名，申请人本人只能报出
          系统分配的这个号（小程序审核页上显示的就是它）。没有这一行，
          管理员面对一条无名的待审核申请无法确认该通过谁。
        -->
        <div class="audit__row">
          <span class="audit__label">{{ $t('biz.staff.staffNo') }}</span>
          <span class="audit__value audit__value--no">{{ row.staffNo || '-' }}</span>
        </div>
        <div class="audit__row">
          <span class="audit__label">{{ $t('biz.staff.nickName') }}</span>
          <span v-if="row.nickName" class="audit__value">{{ row.nickName }}</span>
          <!--
            姓名由管理员维护，微信注册的账号一定为空；此时回落回收人员自助填写的
            微信昵称，否则审核员面对一条待审申请只能看到工号，认不出是谁。
            昵称后挂浅色小标，避免被当成已经核实过的真实姓名。
          -->
          <span v-else-if="row.wxNickName" class="audit__value">
            {{ row.wxNickName }}<span class="audit__tag">{{ $t('biz.staff.auditFromWxNick') }}</span>
          </span>
          <span v-else class="audit__value audit__value--empty">{{ $t('biz.staff.auditNoName') }}</span>
        </div>
        <div class="audit__row">
          <span class="audit__label">{{ $t('biz.staff.username') }}</span>
          <!--
            微信注册的 username 是 wx_+openid（近 30 位乱码），管理员既认不出
            也用不上；只留尾号做区分，完整值放 tooltip，需要排查时再复制。
          -->
          <el-tooltip v-if="isWxAccount" :content="row.username" placement="top">
            <span class="audit__value audit__value--wx">{{ wxAccountLabel }}</span>
          </el-tooltip>
          <span v-else class="audit__value">{{ row.username || '-' }}</span>
        </div>
        <div class="audit__row">
          <span class="audit__label">{{ $t('biz.staff.phone') }}</span>
          <span v-if="row.phone" class="audit__value">{{ row.phone }}</span>
          <span v-else class="audit__value audit__value--empty">{{ $t('biz.staff.auditNoPhone') }}</span>
        </div>
        <div class="audit__row">
          <span class="audit__label">{{ $t('biz.staff.auditSource') }}</span>
          <span class="audit__value">
            <el-tag size="small" :type="row.wxBound ? 'success' : 'info'" effect="plain">
              {{ row.wxBound ? $t('biz.staff.auditFromWx') : $t('biz.staff.auditFromManual') }}
            </el-tag>
          </span>
        </div>
        <div class="audit__row">
          <span class="audit__label">{{ $t('biz.staff.auditApplyAt') }}</span>
          <span class="audit__value"><DateCell :value="row.createdAt" /></span>
        </div>
        <div v-if="row.auditStatus === 2 && row.auditRemark" class="audit__row">
          <span class="audit__label">{{ $t('biz.staff.auditLastReject') }}</span>
          <span class="audit__value audit__value--warn">{{ row.auditRemark }}</span>
        </div>
      </div>

      <!-- label-width 固定：auto 会按最长的标签算，导致「归属站点」这类短标签
           被挤成两行、radio 间距被压到一起 -->
      <el-form label-width="96px">
        <el-form-item :label="$t('biz.staff.auditResult')">
          <el-radio-group v-model="approve">
            <el-radio :value="true">{{ $t('biz.staff.auditApprove') }}</el-radio>
            <el-radio :value="false">{{ $t('biz.staff.auditReject') }}</el-radio>
          </el-radio-group>
        </el-form-item>

        <!--
          通过：归属站点必选。
          员工下拉（staff-options）只从 biz_staff_station 取人，没绑站点的
          员工审核通过后也永远接不到回收单，所以这条不能是选填。
        -->
        <template v-if="approve">
          <el-form-item :label="$t('biz.staff.station')" required>
            <div v-if="businessStations.length" class="audit__station-all">
              <el-checkbox v-model="allStations">
                {{ $t('biz.staff.auditAllStations') }}
              </el-checkbox>
            </div>
            <el-select
              v-model="stationIds"
              multiple
              filterable
              collapse-tags
              collapse-tags-tooltip
              class="audit__stations"
              :placeholder="$t('biz.staff.auditStationPlaceholder')"
            >
              <el-option
                v-for="item in businessStations"
                :key="item.id"
                :label="item.district ? item.name + '（' + item.district + '）' : item.name"
                :value="item.id as number"
              />
            </el-select>
          </el-form-item>
          <div class="audit__hint">{{ $t('biz.staff.auditApproveHint') }}</div>
          <div v-if="!businessStations.length" class="audit__hint audit__hint--warn">
            {{ $t('biz.staff.auditNoStation') }}
          </div>
        </template>

        <!-- 驳回：原因必填，小程序端会原样展示给申请人 -->
        <template v-else>
          <el-form-item :label="$t('biz.staff.auditRemark')" required>
            <el-input
              v-model="remark"
              type="textarea"
              :rows="3"
              maxlength="255"
              show-word-limit
              :placeholder="$t('biz.staff.auditRemarkPlaceholder')"
            />
          </el-form-item>
          <div class="audit__hint">{{ $t('biz.staff.auditRejectHint') }}</div>
        </template>
      </el-form>
    </div>

    <template #footer>
      <el-button @click="visible = false">{{ $t('common.dialogCancel') }}</el-button>
      <el-button type="primary" :loading="submitting" :disabled="loading" @click="submit">
        {{ $t('common.dialogConfirm') }}
      </el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'

import DateCell from '@/components/DateCell/index.vue'
import { auditStaff, communityOptions } from '@/api/bizSetting'
import type { CommunityOption, StaffItem } from '@/api/bizSetting'
import { msgError, msgSuccess } from '@/utils/message'

defineOptions({ name: 'BizStaffAudit' })

const emit = defineEmits<{ success: [] }>()

const { t } = useI18n()

const visible = ref(false)
const loading = ref(false)
const submitting = ref(false)
const userId = ref<number>()
const row = ref<StaffItem>({})
/** true 通过 / false 驳回，默认通过——待审核列表点进来多半是要批的 */
const approve = ref(true)
const stationIds = ref<number[]>([])
const remark = ref('')
const stationOptions = ref<CommunityOption[]>([])

/**
 * 归属站点只能选业务站（1 流动回收站 / 3 回收站）。
 * 分拣站（type=2）是回场结算的终点，不做员工归属，选中它会让回收单的分派口径变乱。
 */
const businessStations = computed(() => stationOptions.value.filter((item) => item.type !== 2))

/**
 * 「选择全部站点」勾选态：由当前多选值推导，不另存状态。
 * 勾选 = 选满所有业务站点；取消 = 清空；手动在下方增减站点后勾选态自动跟随，
 * 不会出现「勾了全选但实际只选了部分站点」的错位。
 */
const allStations = computed({
  get: () => {
    if (!businessStations.value.length) return false
    const selected = new Set(stationIds.value)
    return businessStations.value.every(
      (item) => typeof item.id === 'number' && selected.has(item.id)
    )
  },
  set: (checked: boolean) => {
    stationIds.value = checked
      ? businessStations.value
        .map((item) => item.id)
        .filter((id): id is number => typeof id === 'number')
      : []
  }
})

/** 微信注册账号的 username 形如 wx_<openid>，原样展示对管理员等于一串乱码 */
const isWxAccount = computed(() => (row.value.username || '').startsWith('wx_'))

/** 只留尾号：同批次申请的前几位往往相同，尾号才有区分度 */
const wxAccountLabel = computed(() =>
  t('biz.staff.auditWxAccount', { tail: (row.value.username || '').slice(-4) })
)

const loadStations = async() => {
  try {
    const res = await communityOptions()
    stationOptions.value = res.data ?? []
  } catch {
    stationOptions.value = []
  }
}

const open = async(target: StaffItem) => {
  row.value = { ...target }
  userId.value = target.userId
  // 已驳回的重新提交，默认仍然走「通过」，但把上次原因留在提示里
  approve.value = true
  stationIds.value = [...(target.stationIds ?? [])]
  remark.value = ''
  visible.value = true
  loading.value = true
  await loadStations()
  loading.value = false
}

const submit = async() => {
  if (userId.value === undefined) return
  if (approve.value) {
    if (!stationIds.value.length) {
      msgError(t('biz.staff.auditStationRequired'))
      return
    }
  } else if (!remark.value.trim()) {
    msgError(t('biz.staff.auditRemarkRequired'))
    return
  }

  submitting.value = true
  try {
    await auditStaff(userId.value, {
      approve: approve.value,
      stationIds: approve.value ? stationIds.value : undefined,
      remark: remark.value.trim() || undefined
    })
    msgSuccess(approve.value ? t('biz.staff.auditApprovedDone') : t('biz.staff.auditRejectedDone'))
    visible.value = false
    emit('success')
  } catch(err) {
    msgError(err instanceof Error ? err.message : t('common.unknownError'))
  } finally {
    submitting.value = false
  }
}

const onClosed = () => {
  userId.value = undefined
  row.value = {}
  approve.value = true
  stationIds.value = []
  remark.value = ''
}

defineExpose({ open })
</script>

<style scoped>
.audit__profile {
  margin-bottom: 16px;
  padding: 12px 16px;
  border-radius: 6px;
  background: var(--el-fill-color-lighter);
}
.audit__row {
  display: flex;
  align-items: baseline;
  gap: 12px;
  line-height: 2;
  font-size: 13px;
}
.audit__label {
  flex: 0 0 88px;
  color: var(--el-text-color-secondary);
}
.audit__value {
  flex: 1;
  word-break: break-all;
}
.audit__value--empty {
  color: var(--el-color-warning);
}
/* 编号要和申请人念出来的字符完全一致，等宽字体避免 1/l、0/O 看混 */
.audit__value--no {
  font-family: Consolas, Menlo, monospace;
  font-weight: 600;
  letter-spacing: 0.3px;
}
.audit__value--warn {
  color: var(--el-color-danger);
}
/* 昵称小标：弱化处理，别让人以为这是核实过的姓名 */
.audit__tag {
  margin-left: 6px;
  padding: 0 5px;
  border-radius: 3px;
  background: var(--el-fill-color);
  color: var(--el-text-color-secondary);
  font-size: 11px;
  vertical-align: 1px;
}
.audit__value--wx {
  font-family: Consolas, Menlo, monospace;
  letter-spacing: 0.3px;
}
.audit__stations {
  width: 100%;
}
.audit__station-all {
  margin-bottom: 6px;
  line-height: 1.4;
}
.audit__hint {
  margin: -6px 0 14px;
  padding-left: 8px;
  font-size: 12px;
  line-height: 1.5;
  color: var(--el-text-color-secondary);
}
.audit__hint--warn {
  color: var(--el-color-warning);
}
</style>
