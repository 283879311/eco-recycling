/**
 * The sign-in page.
 *
 * Every Chinese value is byte-for-byte what the interface renders today (PRD
 * R5), down to the punctuation -- the e2e suite asserts on these strings and is
 * not being touched.
 *
 * The ICP filing number in the page footer is deliberately absent: it is a legal
 * registration identifier, not interface copy, so it stays in the template.
 */
export default {
  subtitle: '使用管理员账号登录控制台',
  /** 账号归属：这一页只发管理方，居民拿不到账号 */
  accountHint: '街道 / 物业 / 回收企业账号',

  /**
   * 左侧主视觉：政策公益叙事。
   *
   * 表述只到「响应……有关新规」这一层，不点具体文号、不写「官方平台」、
   * 不放政府徽标。政策全称与文号未核实前，模糊表述是唯一不会出错的写法。
   */
  hero: {
    brand: '大件垃圾清运',
    badge: '公益服务平台',
    eyebrow: '上海市大件垃圾管理 · 定点交投 · 统一清运',
    eyebrowShort: '上海大件垃圾清运 · 公益服务平台',
    titleLine1: '大件垃圾',
    titleLine2: '小区里就能交',
    subtitle: '响应上海市绿化和市容管理局大件垃圾管理有关新规，以小区指定投放点为收运起点，旧家具、旧家电从交投到资源化处置全程可追溯。',
    points: {
      spotTitle: '指定投放点',
      spotDesc: '小区内定点交投，不占楼道、不堵消防通道',
      haulTitle: '统一清运',
      haulDesc: '按点位定时收运，不落地、不堆积',
      recycleTitle: '资源化处置',
      recycleDesc: '拆解分拣，可回收物进入再生渠道'
    },
    footNote: '本平台为运营管理端 · 居民请使用微信小程序'
  },

  username: '账号',
  usernamePlaceholder: '请输入账号 / 员工编号',
  password: '密码',
  passwordPlaceholder: '请输入密码',
  captcha: '验证码',
  captchaPlaceholder: '请输入验证码',
  captchaRefresh: '点击刷新验证码',
  submit: '登录',
  submitting: '登录中',
  forgotPassword: '忘记密码请联系系统管理员重置',
  rememberDevice: '记住本机（下次免验证码）',
  trustedTip: '本机已受信，无需输入验证码',
  forgetDevice: '不再记住',
  forgetDeviceDone: '已取消本机信任',
  rules: {
    username: '用户名不能为空',
    password: '密码不能为空',
    captcha: '验证码不能为空'
  }
}
