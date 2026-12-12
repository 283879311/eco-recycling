# -*- coding: utf-8 -*-
"""给后台员工页加「绑定微信 / 解绑微信」，改动前每处都做断言。"""
import io

BASE = "/home/hp/go-admin/web/src"


def read(p):
    return io.open(p, encoding="utf-8").read()


def write(p, s):
    io.open(p, "w", encoding="utf-8").write(s)


def patch(path, pairs):
    s = read(path)
    for old, new in pairs:
        assert old in s, "anchor not found in %s:\n%s" % (path, old[:120])
        assert s.count(old) == 1, "anchor not unique in %s: %s" % (path, old[:80])
        s = s.replace(old, new, 1)
    write(path, s)
    print("patched", path)


# ---------------- 1. API ----------------
api_add = """

/** 绑定码（对应 Go service.StaffBindQR） */
export interface StaffBindQR {
  /** 一次性凭证，写在小程序码里 */
  scene: string
  /** PNG 的 base64，不含 data URI 前缀 */
  imageBase64: string
  /** 过期时间（ISO） */
  expireAt: string
}

/** 生成微信绑定码：15 分钟内一次有效，员工扫码完成绑定 */
export function createStaffBindQR(id: Id) {
  return request<ApiResponse<StaffBindQR>>({
    url: '/api/v1/biz-staff/' + id + '/bind-qrcode',
    method: 'post'
  })
}

/** 解绑微信：清空 openid，员工改回账号 / 手机号 + 密码登录 */
export function unbindStaffWechat(id: Id) {
  return request<ApiResponse<null>>({
    url: '/api/v1/biz-staff/' + id + '/unbind-wechat',
    method: 'post'
  })
}

/** 查询微信绑定状态：绑定弹窗轮询用 */
export function getStaffWxBindStatus(id: Id) {
  return request<ApiResponse<{ bound: boolean }>>({
    url: '/api/v1/biz-staff/' + id + '/wx-bind-status',
    method: 'get'
  })
}
"""
p = BASE + "/api/bizSetting.ts"
s = read(p)
assert "createStaffBindQR" not in s
write(p, s.rstrip() + api_add + "\n")
print("patched", p)

# ---------------- 2. 语言包 ----------------
patch(BASE + "/lang/zh-CN/biz.ts", [(
    "    auditFromWxNick: '微信昵称',",
    """    auditFromWxNick: '微信昵称',
    wxBindTitle: '绑定微信',
    wxBindAction: '绑定微信',
    wxUnbind: '解绑微信',
    wxBindTip: '请让员工用微信扫描下方二维码，扫码后在小程序里确认绑定。',
    wxBindExpireTip: '二维码 15 分钟内有效；过期或已被使用请重新生成。',
    wxBindDone: '员工已完成绑定，可直接用微信一键登录',
    wxUnbindConfirm: '解绑后该员工只能用账号 / 手机号 + 密码登录，确定解绑吗？',
    wxUnbindDone: '已解绑微信',""",
)])

patch(BASE + "/lang/en-US/biz.ts", [(
    "    auditFromWxNick: 'WeChat nickname',",
    """    auditFromWxNick: 'WeChat nickname',
    wxBindTitle: 'Bind WeChat',
    wxBindAction: 'Bind WeChat',
    wxUnbind: 'Unbind WeChat',
    wxBindTip: 'Ask the staff member to scan the QR code below with WeChat, then confirm in the Mini Program.',
    wxBindExpireTip: 'Valid for 15 minutes. Regenerate it if expired or already used.',
    wxBindDone: 'Binding completed. WeChat sign-in is now available.',
    wxUnbindConfirm: 'After unbinding, the staff member can only sign in with account / phone and password. Continue?',
    wxUnbindDone: 'WeChat unbound',""",
)])

# ---------------- 3. 页面 ----------------
VUE = BASE + "/views/biz/staff/index.vue"

action_buttons = """    <template #actions="{ row }">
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
"""

dialog = """  </ProTable>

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
        {{ $t('biz.staff.wxBindAction') }}
      </el-button>
    </template>
  </el-dialog>
"""

script_block = """/**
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
    wxBindQR.value = 'data:image/png;base64,' + res.data.imageBase64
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
      type: 'warning'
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

"""

style_add = """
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
"""

patch(VUE, [
    ("import { computed, onMounted, ref } from 'vue'",
     "import { computed, onMounted, onUnmounted, ref } from 'vue'"),
    ("import type { FormRules } from 'element-plus'",
     "import { ElMessageBox } from 'element-plus'\nimport type { FormRules } from 'element-plus'"),
    ("  addStaff,\n  communityOptions,",
     "  addStaff,\n  communityOptions,\n  createStaffBindQR,\n  getStaffWxBindStatus,\n  unbindStaffWechat,"),
    ('    <template #actions="{ row }">\n', action_buttons),
    ("  </ProTable>\n", dialog),
    ("/** 一键筛出待审核申请。 */", script_block + "/** 一键筛出待审核申请。 */"),
    ("</style>\n", style_add),
])

print("all done")
