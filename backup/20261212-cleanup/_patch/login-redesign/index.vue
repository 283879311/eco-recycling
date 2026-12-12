<template>
  <div class="login-page">

    <!--
      左侧主视觉：政策公益叙事。

      这一页面向街道、物业、回收企业的管理者（居民走小程序），所以文案只讲
      「平台在做什么、依据什么」，不写劝居民投放的话。
      图形全部用 CSS + 内联 SVG 绘制，不引入图片：社区实景照片涉及场地与
      肖像授权，未经许可不能拿来做登录页背景。
    -->
    <div class="stage">
      <div class="stage-glow" />

      <header class="stage-head">
        <span class="brand">{{ $t('login.hero.brand') }}</span>
        <span class="brand-badge">{{ $t('login.hero.badge') }}</span>
        <span class="stage-ver">v{{ version }}</span>
      </header>

      <div class="stage-main">
        <p class="hero-eyebrow">{{ $t('login.hero.eyebrow') }}</p>
        <h2 class="hero-title">
          {{ $t('login.hero.titleLine1') }}<br>
          <span class="hero-accent">{{ $t('login.hero.titleLine2') }}</span>
        </h2>
        <p class="hero-sub">{{ $t('login.hero.subtitle') }}</p>

        <!-- 三个要点对应平台的三件事：在哪投、谁来运、运去哪 -->
        <ul class="points">
          <li class="point">
            <span class="point-icon" aria-hidden="true">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round">
                <path d="M12 21s7-5.6 7-11a7 7 0 1 0-14 0c0 5.4 7 11 7 11z" />
                <circle cx="12" cy="10" r="2.6" />
              </svg>
            </span>
            <span class="point-body">
              <span class="point-title">{{ $t('login.hero.points.spotTitle') }}</span>
              <span class="point-desc">{{ $t('login.hero.points.spotDesc') }}</span>
            </span>
          </li>
          <li class="point">
            <span class="point-icon" aria-hidden="true">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round">
                <path d="M3 16V6h11v10" />
                <path d="M14 9h4l3 3.2V16h-3" />
                <circle cx="7" cy="18" r="1.9" />
                <circle cx="17.5" cy="18" r="1.9" />
              </svg>
            </span>
            <span class="point-body">
              <span class="point-title">{{ $t('login.hero.points.haulTitle') }}</span>
              <span class="point-desc">{{ $t('login.hero.points.haulDesc') }}</span>
            </span>
          </li>
          <li class="point">
            <span class="point-icon" aria-hidden="true">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round">
                <path d="M20 11A8 8 0 0 0 6.4 6.4L4 9" />
                <path d="M4 4v5h5" />
                <path d="M4 13a8 8 0 0 0 13.6 4.6L20 15" />
                <path d="M20 20v-5h-5" />
              </svg>
            </span>
            <span class="point-body">
              <span class="point-title">{{ $t('login.hero.points.recycleTitle') }}</span>
              <span class="point-desc">{{ $t('login.hero.points.recycleDesc') }}</span>
            </span>
          </li>
        </ul>
      </div>

      <footer class="stage-foot">
        <p class="foot-note">{{ $t('login.hero.footNote') }}</p>
        <a v-if="icp" href="https://beian.miit.gov.cn" target="_blank" class="icp">{{ icp }}</a>
      </footer>
    </div>

    <!-- 右侧：登录表单 -->
    <div class="panel">
      <div class="form-box">
        <!-- 767px 以下左侧主视觉整体隐藏，这里补一条紧凑版：
             只留一行定性文字，不再放第二个大标题——否则会和下面的系统名
             抢主标题位置，四行字堆在一起反而什么都没说清 -->
        <div class="mobile-hero">
          <p class="mobile-hero__eyebrow">{{ $t('login.hero.eyebrowShort') }}</p>
        </div>
        <h1 class="panel-title">{{ sysInfo && sysInfo.sys_app_name || 'go-admin' }}</h1>
        <p class="panel-sub">{{ $t('login.subtitle') }}</p>
        <p class="panel-hint">{{ $t('login.accountHint') }}</p>

        <el-form
          ref="loginForm"
          :model="loginForm"
          :rules="loginRules"
          label-position="top"
          class="login-form"
          autocomplete="on"
          @submit.prevent="handleLogin"
        >
          <el-form-item :label="$t('login.username')" prop="username">
            <el-input
              ref="username"
              v-model="loginForm.username"
              :placeholder="$t('login.usernamePlaceholder')"
              name="username"
              type="text"
              tabindex="1"
              autocomplete="on"
              size="large"
              :prefix-icon="User"
            />
          </el-form-item>

          <el-form-item :label="$t('login.password')" prop="password">
            <el-input
              :key="passwordType"
              ref="password"
              v-model="loginForm.password"
              :type="passwordType"
              :placeholder="$t('login.passwordPlaceholder')"
              name="password"
              tabindex="2"
              autocomplete="on"
              size="large"
              :prefix-icon="Lock"
              @keyup="checkCapslock"
              @blur="capsTooltip = false"
              @keyup.enter="handleLogin"
            >
              <template #suffix>
                <el-icon class="pwd-eye" @click="showPwd">
                  <View v-if="passwordType === 'password'" />
                  <Hide v-else />
                </el-icon>
              </template>
            </el-input>
          </el-form-item>

          <!--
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
                  :validate-event="false"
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
          </div>

          <el-button
            :loading="loading"
            size="large"
            class="submit-btn"
            @click.prevent="handleLogin"
          >
            {{ loading ? $t('login.submitting') : $t('login.submit') }}
          </el-button>
        </el-form>

        <p class="panel-tip">{{ $t('login.forgotPassword') }}</p>
      </div>
    </div>

    <!--
      Anchored to the page rather than to either half: the hero is hidden below
      768px and its footer below 860px, so a switcher living there disappears on
      exactly the screens where a visitor has no other way to change language.
    -->
    <lang-select id="lang-select" class="lang-switch" />

  </div>
</template>

<script>
import { ElMessage } from 'element-plus'
import { getCodeImg, checkTrustedDevice, issueTrustedDevice, revokeTrustedDevice } from '@/api/login'
import storage from '@/utils/storage'
import { prefetchOnIdle } from '@/utils/prefetch'
import { useSystemStore } from '@/stores/system'
import { useUserStore } from '@/stores/user'
import { User, Lock, Key, View, Hide, Loading, CircleCheck } from '@element-plus/icons-vue'
import LangSelect from '@/components/LangSelect'
import { version } from '../../../package.json'

/**
 * 本机信任令牌在 localStorage 里的键。
 *
 * 刻意不复用 token 的键：那一个是会话令牌，退出登录会被清掉；本机信任
 * 要跨退出登录存活，两者生命周期不同。
 */
const DEVICE_STORAGE_KEY = 'trusted-login-device'

export default {
  name: 'LoginPage',
  components: { LangSelect },
  setup() {
    return { User, Lock, Key, View, Hide, Loading, CircleCheck }
  },
  data() {
    return {
      version,
      codeUrl: '',
      loginForm: {
        username: 'admin',
        password: \"<PASSWORD>\",
        code: '',
        uuid: ''
      },
      passwordType: 'password',
      capsTooltip: false,
      loading: false,
      /** 本机是否持有有效信任令牌；为 true 时验证码整块不显示 */
      trusted: false,
      /** 「记住本机」默认勾上：长期在本机办公的人不必每次输验证码 */
      remember: true,
      deviceToken: '',
      redirect: undefined,
      otherQuery: {},
      sysInfo: ''
    }
  },
  computed: {
    /** The ICP filing number, from VUE_APP_ICP. Empty in every .env here. */
    icp() {
      return process.env.VUE_APP_ICP || ''
    },
    /**
     * Computed rather than part of data(): data() is evaluated once, so the
     * messages would keep the language the page was created in.
     */
    loginRules() {
      const rules = {
        username: [{ required: true, trigger: 'blur', message: this.$t('login.rules.username') }],
        password: [{ required: true, trigger: 'blur', message: this.$t('login.rules.password') }]
      }
      // 验证码行隐藏时若仍要求必填，表单会被一个看不见的字段挡住。
      if (!this.trusted) {
        rules.code = [{ required: true, trigger: 'change', message: this.$t('login.rules.captcha') }]
      }
      return rules
    }
  },
  watch: {
    $route: {
      handler(route) {
        const query = route.query
        if (query) {
          this.redirect = query.redirect
          this.otherQuery = this.getOtherQuery(query)
        }
      },
      immediate: true
    }
  },
  created() {
    this.deviceToken = storage.get(DEVICE_STORAGE_KEY) || ''
    this.getCode()
    this.refreshTrust()
    this.getSystemSetting()
    // Everyone who signs in lands on the dashboard, and it is the heaviest
    // route in the app. Fetching it while the captcha is being read removes
    // the pause that would otherwise follow the login button.
    prefetchOnIdle(() => import('@/views/dashboard/index'))
  },
  mounted() {
    if (!this.loginForm.username) {
      this.$refs.username.focus()
    } else if (!this.loginForm.password) {
      this.$refs.password.focus()
    }
  },
  methods: {
    getSystemSetting() {
      useSystemStore().settingDetail().then((ret) => {
        this.sysInfo = ret
        document.title = ret.sys_app_name
      })
    },
    getCode() {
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
      ElMessage.success(this.$t('login.forgetDeviceDone'))
    },
    checkCapslock({ shiftKey, key } = {}) {
      if (key && key.length === 1) {
        if ((shiftKey && key >= 'a' && key <= 'z') || (!shiftKey && key >= 'A' && key <= 'Z')) {
          this.capsTooltip = true
        } else {
          this.capsTooltip = false
        }
      }
      if (key === 'CapsLock' && this.capsTooltip === true) {
        this.capsTooltip = false
      }
    },
    showPwd() {
      this.passwordType = this.passwordType === 'password' ? '' : 'password'
      this.$nextTick(() => this.$refs.password.focus())
    },
    handleLogin() {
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
            // 关掉该字段的即时校验后，清空不会再冒出一条「验证码不能为空」——
            // 那条红字与顶上的「验证码错误」重复，且不是用户需要处理的动作。
            this.loginForm.code = ''
            this.getCode()
            this.$nextTick(() => {
              if (this.$refs.code) this.$refs.code.focus()
            })
            // 可能是本机令牌失效（过期 / 改过密码 / 被撤销），重新确认一次。
            if (this.trusted) this.refreshTrust()
          })
      })
    },
    getOtherQuery(query) {
      return Object.keys(query).reduce((acc, cur) => {
        if (cur !== 'redirect') acc[cur] = query[cur]
        return acc
      }, {})
    }
  }
}
</script>

<style lang="scss" scoped>
/* ══════════════════════════════════════════════════
   设计说明
   主视觉取自开发者启动本项目时的真实终端输出，而非通用的
   企业插画；强调色采用 Go 官方品牌色 #00ADD8，使配色属于
   这个项目本身。左侧承担全部表现力，右侧保持绝对安静。
   ══════════════════════════════════════════════════ */
// 取自终端语法高亮：品牌青为主，绿/琥珀作为语义色，
// 底色带靛蓝倾向而非中性灰，整体比纯深灰更有生气
$ink:      #12233f;   // 左侧底：深靛蓝
$ink-2:    #16305a;   // 渐变亮端
$line:     #2a4574;   // 分隔
$go:       #00c8ff;   // 品牌青（较官方色提亮，暗底上更醒目）
$go-deep:  #00add8;   // Go 官方色，用于实底按钮
$ok:       #5ce68b;   // 成功绿
$amber:    #ffc44d;   // 数字/端口
$dim:      #8ba0bd;

// 右侧面板的中性色走 design token，跟随明暗切换。
// 左侧 hero 刻意维持深色单主题（见上方设计说明），故仍用字面色值；
// 品牌青按钮同理 —— 它是整页唯一的强调实色，两个主题下都该是它。
$field:    var(--ga-bg-container); // 输入框底（抬升面）
$edge:     var(--ga-border-light);

.login-page {
  position: relative;
  display: flex;
  width: 100vw;
  height: 100vh;
  overflow: hidden;
}

/*
 * The language switcher, in the corner rather than in the flow.
 *
 * This is the only surface a signed-out visitor has, and it is the most visited
 * page on the deployment -- someone who cannot read the current language has to
 * find the switcher here or not at all. Every other entry point to it lives in
 * the navbar, which is inside the layout this page sits outside of.
 *
 * Absolutely positioned so it costs the form no height: the phone layout is
 * measured on the submit button staying above the fold and on the page not
 * scrolling (tests/e2e/mocked/login.spec.ts). It sits over the form panel,
 * which is the half that survives every breakpoint.
 */
.lang-switch {
  position: absolute;
  top: 16px;
  right: 16px;
  z-index: 2;
  color: var(--ga-text-2);
  transition: color 0.16s ease;

  &:hover { color: $go-deep; }
}

/* ── 左：政策公益主视觉 ─────────────────────── */
.stage {
  position: relative;
  width: 72%;
  display: flex;
  flex-direction: column;
  padding: 44px 56px 40px;
  // 深绿取自绿化市容的行业色；压暗到 #0a3325 一带，高饱和绿会显得廉价
  background: linear-gradient(160deg, #0a3325 0%, #14624a 58%, #092b20 100%);
  overflow: hidden;
}

// 两处青绿光晕给深色块一点纵深；不裁边，所以不设 border-radius
.stage-glow {
  position: absolute;
  inset: 0;
  background:
    radial-gradient(52% 46% at 86% 66%, rgba(74, 222, 155, 0.2) 0%, transparent 70%),
    radial-gradient(46% 42% at 12% 18%, rgba(45, 212, 191, 0.12) 0%, transparent 68%);
  pointer-events: none;
}

.stage-head {
  position: relative;
  display: flex;
  align-items: center;
  gap: 12px;
}

.brand {
  font-size: 18px;
  font-weight: 700;
  letter-spacing: 0.6px;
  color: #fff;
}

// 自我定位用的文字徽标。刻意不放任何政府徽章或局徽——那是冒用。
.brand-badge {
  padding: 2px 8px;
  border: 1px solid rgba(255, 255, 255, 0.28);
  border-radius: 4px;
  font-size: 12px;
  color: rgba(255, 255, 255, 0.82);
}

.stage-ver {
  margin-left: auto;
  font-family: ui-monospace, SFMono-Regular, "SF Mono", Menlo, Consolas, monospace;
  font-size: 12px;
  color: rgba(255, 255, 255, 0.4);
}

/* 主区纵向：眉标 → 标题 → 说明 → 三个要点 */
.stage-main {
  position: relative;
  display: flex;
  flex-direction: column;
  max-width: 640px;
  margin: auto 0;
}

.hero-eyebrow {
  margin: 0 0 18px;
  font-size: 12.5px;
  letter-spacing: 1.4px;
  color: rgba(167, 243, 208, 0.92);
}

.hero-title {
  margin: 0;
  font-size: clamp(30px, 3.2vw, 46px);
  line-height: 1.3;
  font-weight: 700;
  letter-spacing: 0.6px;
  color: #fff;
}

.hero-accent { color: #6ee7b7; }

.hero-sub {
  margin: 20px 0 0;
  max-width: 600px;
  font-size: 14px;
  line-height: 1.95;
  color: rgba(255, 255, 255, 0.72);
  // 中文长句会按字断行，pretty 让浏览器避开「旧家」/「具」这种词内断开
  text-wrap: pretty;
}

.points {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 14px;
  margin: 34px 0 0;
  padding: 0;
  list-style: none;
}

.point {
  display: flex;
  gap: 10px;
  padding: 15px 15px 17px;
  border: 1px solid rgba(255, 255, 255, 0.13);
  border-radius: 10px;
  background: rgba(255, 255, 255, 0.055);
}

.point-icon {
  flex: 0 0 22px;
  color: #6ee7b7;

  svg { display: block; width: 22px; height: 22px; }
}

.point-body {
  display: flex;
  flex-direction: column;
  gap: 6px;
  min-width: 0;
}

.point-title {
  font-size: 14px;
  font-weight: 600;
  color: #fff;
}

.point-desc {
  font-size: 12.5px;
  line-height: 1.65;
  color: rgba(255, 255, 255, 0.62);
}

.stage-foot {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
}

.foot-note {
  margin: 0;
  font-size: 12.5px;
  color: rgba(255, 255, 255, 0.55);
}

.icp {
  font-size: 12px;
  color: rgba(255, 255, 255, 0.36);
  text-decoration: none;

  &:hover { color: rgba(255, 255, 255, 0.6); }
}

/* ── 右：表单 ─────────────────────────────── */
.panel {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 40px 40px;
  background: var(--ga-bg-body);
}

.form-box {
  width: 100%;
  max-width: 300px;
}

.panel-title {
  margin: 0 0 6px;
  font-size: 22px;
  font-weight: 650;
  letter-spacing: -0.2px;
  color: var(--ga-text-1);
}

.panel-sub {
  margin: 0 0 6px;
  font-size: 13px;
  color: var(--ga-text-2);
}

/* 账号归属：这页只给管理方用，居民拿不到账号，先说清楚省得白试 */
.panel-hint {
  margin: 0 0 26px;
  font-size: 12px;
  color: var(--ga-text-2);
}

/* 手机端紧凑定性行，只在 767px 以下出现 */
.mobile-hero { display: none; }
.mobile-hero__eyebrow {
  margin: 0 0 14px;
  font-size: 11px;
  letter-spacing: 0.6px;
  color: #0f7a58;
}

.panel-tip {
  margin: 22px 0 0;
  font-size: 12px;
  color: var(--ga-text-3);
}

.login-form {
  :deep(.el-form-item) { margin-bottom: 18px; }

  :deep(.el-form-item__label) {
    padding-bottom: 6px;
    font-size: 13px;
    font-weight: 500;
    line-height: 1;
    color: var(--ga-text-2);
  }

  // 描边式输入框：白底 + 细边框，聚焦时用 Go 品牌色标识
  :deep(.el-input__wrapper) {
    padding: 1px 12px;
    border-radius: 8px;
    background: $field;
    box-shadow: 0 0 0 1px $edge inset;
    transition: box-shadow 0.16s ease;

    &:hover { box-shadow: 0 0 0 1px var(--ga-border) inset; }

    &.is-focus {
      box-shadow: 0 0 0 1px $go-deep inset, 0 0 0 3px rgba(0, 173, 216, 0.16);
    }
  }

  :deep(.el-input__inner) { height: 40px; font-size: 14px; }
  :deep(.el-input__prefix) { color: var(--ga-text-3); }
}

.pwd-eye {
  cursor: pointer;
  color: var(--ga-text-3);

  &:hover { color: $go-deep; }
}

.captcha-row {
  display: flex;
  gap: 10px;
  width: 100%;

  .el-input { flex: 1; }
}

.captcha-wrap {
  flex-shrink: 0;
  width: 104px;
  height: 42px;
  padding: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  border: 1px solid $edge;
  border-radius: 8px;
  background: $field;
  cursor: pointer;
  overflow: hidden;

  &:hover { border-color: $go-deep; }
  &:focus-visible { outline: 2px solid $go-deep; outline-offset: 2px; }
}

.captcha-img { width: 100%; height: 100%; object-fit: cover; }

// 「记住本机」勾选框。贴住验证码行下方，负边距抵消 el-form-item 的默认间距，
// 免得表单被撑长、登录按钮掉到折线以下。
.remember-row {
  margin: -6px 0 14px;

  :deep(.el-checkbox__label) {
    font-size: 13px;
    color: var(--el-text-color-secondary);
  }
}

// 受信设备提示条：替代整块验证码的位置。
.trusted-row {
  display: flex;
  align-items: center;
  gap: 6px;
  margin: 0 0 14px;
  padding: 9px 12px;
  border: 1px solid var(--el-color-primary-light-7);
  border-radius: 8px;
  background: var(--el-color-primary-light-9);
  font-size: 13px;
  color: var(--el-text-color-secondary);

  &__icon {
    flex-shrink: 0;
    color: var(--el-color-primary);
  }

  &__text {
    flex: 1;
    min-width: 0;
  }

  &__undo {
    flex-shrink: 0;
    padding: 0;
    border: none;
    background: none;
    font-size: 13px;
    color: var(--el-color-primary);
    cursor: pointer;
    text-decoration: underline;

    &:hover { filter: brightness(1.12); }
  }
}

// 品牌青实底按钮：页面唯一的高饱和实色块，作为主操作的落点。
// 刻意不使用 type="primary"，全局 .el-button--primary 以 !important
// 锁定了品牌蓝，无法覆盖
.login-form :deep(.submit-btn) {
  width: 100%;
  height: 42px;
  margin-top: 4px;
  border: none;
  border-radius: 8px;
  font-size: 15px;
  font-weight: 600;
  letter-spacing: 3px;
  color: #04121f;
  background: linear-gradient(135deg, #00c8ff 0%, #00add8 100%);
  box-shadow: 0 4px 14px rgba(0, 173, 216, 0.28);
  transition: filter 0.16s ease, box-shadow 0.16s ease;

  &:hover, &:focus {
    color: #04121f;
    filter: brightness(1.06);
    box-shadow: 0 6px 18px rgba(0, 173, 216, 0.36);
  }
  &:active { filter: brightness(0.96); box-shadow: 0 2px 8px rgba(0, 173, 216, 0.3); }
  &.is-loading { color: rgba(4, 18, 31, 0.7); }
}

/* ── 响应式 ───────────────────────────────── */
// 舞台变窄后三列卡片会被压成竖条，交给 auto-fit 决定 2 列还是 1 列
@media (max-width: 1120px) {
  .hero-title { font-size: 34px; }
  .hero-sub { font-size: 13.5px; }
  .points { grid-template-columns: repeat(auto-fit, minmax(220px, 1fr)); }
  .point { padding: 12px 14px 13px; }
}

@media (max-width: 1100px) {
  .stage { width: 60%; padding: 32px 36px; }
}

@media (max-width: 860px) {
  .login-page { flex-direction: column; }
  .stage { width: 100%; height: auto; padding: 24px; }
  .stage-main { margin: 20px 0; }
  // 全宽堆叠时宽度回来了，三列卡片可以并排
  .points { grid-template-columns: repeat(3, minmax(0, 1fr)); }
  .hero-title { font-size: 30px; }
  .stage-foot { display: none; }
  .panel { flex: 1; padding: 32px 24px; }
  .form-box { max-width: 340px; }
}

/*
 * 手机端把左侧整块让出去。
 *
 * 375px 宽放不下「大件垃圾 / 小区里就能交」两行大标题加三个要点卡片，
 * 硬留会把登录按钮顶出首屏（tests/e2e/mocked/login.spec.ts 量的是这个）。
 * 政策信息压缩成 .mobile-hero 两行放在表单上方，至少让人知道自己在登录
 * 什么平台，而不是面对一个裸登录框。
 */
@media (max-width: 767px) {
  // 手机上左侧主视觉让位给表单：375px 宽塞不下标题和三个要点，
  // 硬留会把登录按钮顶出首屏（tests/e2e/mocked/login.spec.ts 量过）。
  // 政策信息压缩成 .mobile-hero 两行，放在表单上方。
  .stage { display: none; }
  .mobile-hero { display: block; }

  .panel { padding: 26px 24px 32px; }
}

</style>
