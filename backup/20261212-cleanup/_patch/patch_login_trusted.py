# -*- coding: utf-8 -*-
import io
import sys

W = "/home/hp/go-admin/web/src/"


def patch(path, pairs):
    s = io.open(path, encoding="utf-8").read()
    for old, new in pairs:
        if old not in s:
            print("NO MATCH in", path)
            print(old[:150])
            sys.exit(1)
        s = s.replace(old, new, 1)
    io.open(path, "w", encoding="utf-8").write(s)
    print("patched", path)


# ── 1. api/login.ts：三个本机信任接口 ────────────────────────────────────
patch(W + "api/login.ts", [(
    """/** Application branding. Deliberately outside the data-permission checks. */""",
    """/**
 * 本机信任令牌：登录成功后在「记住本机」勾选状态下签发，之后同一台机器
 * 可以跳过验证码。它不免密码，只免验证码。
 */
export function issueTrustedDevice() {
  return request<ApiResponse<{ token: string, expiresAt: string }>>({
    url: '/api/v1/login/device',
    method: 'post'
  })
}

/** 登录页渲染前问一次：这枚令牌还有效吗（决定要不要显示验证码）。 */
export function checkTrustedDevice(token: string) {
  return request<ApiResponse<{ trusted: boolean }>>({
    url: '/api/v1/login/device/trust',
    method: 'get',
    params: { token }
  })
}

/** 撤销本机信任，下次登录重新输验证码。 */
export function revokeTrustedDevice(token: string) {
  return request<ApiResponse<null>>({
    url: '/api/v1/login/device',
    method: 'delete',
    data: { token }
  })
}

/** Application branding. Deliberately outside the data-permission checks. */""",
)])

# ── 2. 登录页：模板 ─────────────────────────────────────────────────────
patch(W + "views/login/index.vue", [(
    """          <el-form-item :label="$t('login.captcha')" prop="code">
            <div class="captcha-row">
              <el-input
                v-model="loginForm.code"
                :placeholder="$t('login.captchaPlaceholder')"
                name="code"
                type="text"
                tabindex="3"
                maxlength="5"
                autocomplete="off"
                size="large"
                :prefix-icon="Key"
                @keyup.enter="handleLogin"
              />
              <button type="button" class="captcha-wrap" :title="$t('login.captchaRefresh')" @click="getCode">
                <img v-if="codeUrl" :src="codeUrl" class="captcha-img" :alt="$t('login.captcha')">
                <el-icon v-else class="is-loading"><Loading /></el-icon>
              </button>
            </div>
          </el-form-item>""",
    """          <!--
            本机已受信时整块隐藏。验证码防的是自动化批量尝试，同一台机器上
            刚登录过的人不构成这种尝试；令牌绑定了 user_id，换账号登录仍然
            会要求验证码。
          -->
          <template v-if="!trusted">
            <el-form-item :label="$t('login.captcha')" prop="code">
              <div class="captcha-row">
                <el-input
                  ref="code"
                  v-model="loginForm.code"
                  :placeholder="$t('login.captchaPlaceholder')"
                  name="code"
                  type="text"
                  tabindex="3"
                  maxlength="5"
                  autocomplete="off"
                  size="large"
                  :prefix-icon="Key"
                  @keyup.enter="handleLogin"
                />
                <button type="button" class="captcha-wrap" :title="$t('login.captchaRefresh')" @click="getCode">
                  <img v-if="codeUrl" :src="codeUrl" class="captcha-img" :alt="$t('login.captcha')">
                  <el-icon v-else class="is-loading"><Loading /></el-icon>
                </button>
              </div>
            </el-form-item>

            <div class="remember-row">
              <el-checkbox v-model="remember">{{ $t('login.rememberDevice') }}</el-checkbox>
            </div>
          </template>

          <div v-else class="trusted-row">
            <el-icon class="trusted-row__icon"><CircleCheck /></el-icon>
            <span class="trusted-row__text">{{ $t('login.trustedTip') }}</span>
            <button type="button" class="trusted-row__undo" @click="forgetDevice">
              {{ $t('login.forgetDevice') }}
            </button>
          </div>""",
), (
    """import { getCodeImg } from '@/api/login'""",
    """import { getCodeImg, checkTrustedDevice, issueTrustedDevice, revokeTrustedDevice } from '@/api/login'
import storage from '@/utils/storage'""",
), (
    """import { User, Lock, Key, View, Hide, Loading } from '@element-plus/icons-vue'""",
    """import { User, Lock, Key, View, Hide, Loading, CircleCheck } from '@element-plus/icons-vue'""",
), (
    """  setup() {
    return { User, Lock, Key, View, Hide, Loading }
  },""",
    """  setup() {
    return { User, Lock, Key, View, Hide, Loading, CircleCheck }
  },""",
)])

# ── 3. 登录页：脚本 ─────────────────────────────────────────────────────
patch(W + "views/login/index.vue", [(
    """      passwordType: 'password',
      capsTooltip: false,
      loading: false,""",
    """      passwordType: 'password',
      capsTooltip: false,
      loading: false,
      /** 本机是否持有有效信任令牌；为 true 时验证码整块不显示 */
      trusted: false,
      /** 「记住本机」默认勾上：长期在本机办公的人不必每次输验证码 */
      remember: true,
      deviceToken: '',""",
), (
    """    loginRules() {
      return {
        username: [{ required: true, trigger: 'blur', message: this.$t('login.rules.username') }],
        password: [{ required: true, trigger: 'blur', message: this.$t('login.rules.password') }],
        code: [{ required: true, trigger: 'change', message: this.$t('login.rules.captcha') }]
      }
    }""",
    """    loginRules() {
      const rules = {
        username: [{ required: true, trigger: 'blur', message: this.$t('login.rules.username') }],
        password: [{ required: true, trigger: 'blur', message: this.$t('login.rules.password') }]
      }
      // 验证码行隐藏时若仍要求必填，表单会被一个看不见的字段挡住。
      if (!this.trusted) {
        rules.code = [{ required: true, trigger: 'change', message: this.$t('login.rules.captcha') }]
      }
      return rules
    }""",
), (
    """  created() {
    this.getCode()
    this.getSystemSetting()""",
    """  created() {
    this.deviceToken = storage.get(DEVICE_STORAGE_KEY) || ''
    this.getCode()
    this.refreshTrust()
    this.getSystemSetting()""",
), (
    """    getCode() {
      this.codeUrl = ''
      getCodeImg().then((res) => {
        if (res !== undefined) {
          this.codeUrl = res.data
          this.loginForm.uuid = res.id
        }
      })
    },""",
    """    getCode() {
      this.codeUrl = ''
      getCodeImg().then((res) => {
        if (res !== undefined) {
          this.codeUrl = res.data
          this.loginForm.uuid = res.id
        }
      })
    },
    /**
     * 问后端这枚本机令牌还有效吗。失效时切回验证码模式 ——
     * 通过重新询问判断，而不是去猜登录失败的提示文案。
     */
    refreshTrust() {
      if (!this.deviceToken) {
        this.trusted = false
        return Promise.resolve(false)
      }
      const wasTrusted = this.trusted
      return checkTrustedDevice(this.deviceToken)
        .then((res) => {
          const trusted = !!(res && res.data && res.data.trusted)
          this.trusted = trusted
          if (!trusted) {
            this.clearDevice()
            // 从「免验证码」跌回「要验证码」时手上没有图，补一张。
            if (wasTrusted) this.getCode()
          }
          return trusted
        })
        .catch(() => {
          this.trusted = false
          this.clearDevice()
          return false
        })
    },
    clearDevice() {
      this.trusted = false
      this.deviceToken = ''
      storage.remove(DEVICE_STORAGE_KEY)
    },
    /** 登录成功后签发本机令牌。记不住也不影响这次登录，所以失败静默。 */
    rememberDevice() {
      return issueTrustedDevice()
        .then((res) => {
          const token = res && res.data && res.data.token
          if (!token) return
          this.deviceToken = token
          this.trusted = true
          storage.set(DEVICE_STORAGE_KEY, token)
        })
        .catch(() => {})
    },
    /** 「不再记住本机」：先本地清掉，再尽力通知后端撤销。 */
    forgetDevice() {
      const token = this.deviceToken
      this.clearDevice()
      this.getCode()
      if (token) revokeTrustedDevice(token).catch(() => {})
      this.$message.success(this.$t('login.forgetDeviceDone'))
    },""",
), (
    """    handleLogin() {
      this.$refs.loginForm.validate((valid) => {
        if (valid) {
          this.loading = true
          useUserStore()
            .login(this.loginForm)
            .then(() => {
              this.$router.push({ path: this.redirect || '/', query: this.otherQuery }).catch(() => {})
            })
            .catch(() => {
              this.loading = false
              this.getCode()
            })
        }
      })
    },""",
    """    handleLogin() {
      this.$refs.loginForm.validate((valid) => {
        if (!valid) return
        this.loading = true
        const payload = {
          username: this.loginForm.username,
          password: this.loginForm.password
        }
        if (this.trusted && this.deviceToken) {
          payload.deviceToken = this.deviceToken
        } else {
          payload.code = this.loginForm.code
          payload.uuid = this.loginForm.uuid
        }
        useUserStore()
          .login(payload)
          .then(async() => {
            // 首次（或不受信设备）登录成功后，按勾选状态记住本机。
            if (!this.trusted && this.remember) await this.rememberDevice()
            this.$router.push({ path: this.redirect || '/', query: this.otherQuery }).catch(() => {})
          })
          .catch(() => {
            this.loading = false
            // 验证码是一次性的：这张图已经作废，留着旧码只会让人以为它还
            // 有效 —— 换图不清框，正是「验证码永远不对」的来源。
            this.loginForm.code = ''
            this.getCode()
            this.$nextTick(() => {
              if (this.$refs.code) this.$refs.code.focus()
            })
            // 可能是本机令牌失效（过期 / 改过密码 / 被撤销），重新确认一次。
            if (this.trusted) this.refreshTrust()
          })
      })
    },""",
)])

print("ok")
