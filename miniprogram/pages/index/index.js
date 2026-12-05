/**
 * 登录页 + 角色分流
 * ------------------------------------------------------------------
 * 2026-12 拆分：原来 index 同时是「登录页 + 回收员工作台」，站长登录后
 * 就回不到工作台了。现在 index 只负责两件事：
 *   1. 没有 token → 显示登录表单；
 *   2. 有 token → 问一次 /me，按角色 reLaunch 到各自首页。
 *
 * 分流规则：
 *   recycler                          → /pages/workbench/workbench
 *   station_chief / station_admin / admin → /pages/manager/home/home
 *
 * 管理账号必须走「账号 / 手机号 + 密码」：微信一键登录在查不到 openid 时
 * 会当场建一个待审核的回收员号，管理员误点一次就多一个影子账号。
 */
const driver = require('../../api/driver.js');
const { getToken } = require('../../utils/request.js');
const { messageOf } = require('../../utils/errors.js');

/**
 * 登录成功后的目标页。
 *
 * 只认三个明确的管理角色，其余（含 roleKey 缺失、未知角色）一律当回收员：
 * 管理台对回收员有兜底跳回工作台，而工作台对管理员也能正常显示（会多一个
 * 「管理台」入口）。默认往安全的一侧倒，不让一个空字段把人送进管理台。
 */
const MANAGER_ROLES = ['station_chief', 'station_admin', 'admin'];
function homeOf(roleKey) {
  return MANAGER_ROLES.indexOf(roleKey) >= 0
    ? '/pages/manager/home/home'
    : '/pages/workbench/workbench';
}

Page({
  data: {
    // booting：启动时已有 token，先别闪一下登录表单
    booting: true,
    // 默认账号登录：管理账号只能用这种方式，微信登录放次要位置
    loginMode: 'pwd',
    identifier: '',
    password: '',
    loggingIn: false,
    wxLoggingIn: false,
  },

  onLoad() {
    this.bootstrap();
  },

  /** 启动：有 token 直接分流，没有就停在登录表单 */
  bootstrap() {
    if (!getToken()) {
      this.setData({ booting: false });
      return;
    }
    driver.me().then(
      (me) => this.routeAfterLogin(me),
      () => {
        // 401 已由 request.js 清掉 token；其它错误留在登录页让用户手动登录
        this.setData({ booting: false });
      }
    );
  },

  /** 审核状态 + 角色 → 目标页。待审核/已驳回先去审核页。 */
  routeAfterLogin(me) {
    const status = me && typeof me.auditStatus === 'number' ? me.auditStatus : 1;
    if (status !== 1) {
      const remark = encodeURIComponent((me && me.auditRemark) || '');
      wx.reLaunch({ url: '/pages/audit/audit?status=' + status + '&remark=' + remark });
      return;
    }
    wx.reLaunch({ url: homeOf(me && me.roleKey) });
  },

  onIdentifierInput(e) { this.setData({ identifier: e.detail.value }); },
  onPasswordInput(e) { this.setData({ password: e.detail.value }); },

  switchLoginMode(e) {
    const mode = (e.currentTarget.dataset.mode) || 'pwd';
    this.setData({ loginMode: mode === 'wx' ? 'wx' : 'pwd' });
  },

  /** 账号 / 手机号 / 员工编号 + 密码登录 */
  doLogin() {
    const identifier = (this.data.identifier || '').trim();
    const password = this.data.password || '';
    if (!identifier || !password) {
      wx.showToast({ icon: 'none', title: '请输入账号（或手机号）和密码' });
      return;
    }
    if (this.data.loggingIn) return;
    this.setData({ loggingIn: true });
    driver.login(identifier, password).then(() => {
      // 登录接口只回 token，审核状态与角色要再问一次 /me
      return driver.me().then((me) => {
        this.setData({ loggingIn: false });
        this.routeAfterLogin(me);
      });
    }).catch((err) => {
      this.setData({ loggingIn: false });
      wx.showToast({ icon: 'none', title: messageOf(err) });
    });
  },

  /** 微信一键登录：wx.login 拿 code，后端换 openid；首次登录当场建号（待审核） */
  doWxLogin() {
    if (this.data.wxLoggingIn) return;
    this.setData({ wxLoggingIn: true });
    wx.login({
      success: (res) => {
        if (!res || !res.code) {
          this.setData({ wxLoggingIn: false });
          wx.showToast({ icon: 'none', title: '微信授权失败，请重试' });
          return;
        }
        driver.wxLogin(res.code).then((d) => {
          this.setData({ wxLoggingIn: false });
          // 微信不会把昵称交给小程序（2022-10-25 起 getUserProfile 只返回
          // 「微信用户」），昵称只能请司机在输入框里点一次「使用微信昵称」。
          // 姓名和昵称都为空时先去补昵称——待审核的账号尤其需要，否则管理员
          // 在后台只能看到一串 wx_+openid。补完由个人中心页接回正常流程。
          // 司机点过「先跳过」就不再弹，免得每次登录都被同一页拦住。
          if (!d.nickName && !d.wxNickName && !wx.getStorageSync('nickPromptSkipped')) {
            wx.redirectTo({ url: '/pages/profile/profile?first=1' });
            return;
          }
          this.routeAfterLogin(d);
        }, (err) => {
          this.setData({ wxLoggingIn: false });
          wx.showToast({ icon: 'none', title: messageOf(err) });
        });
      },
      fail: () => {
        this.setData({ wxLoggingIn: false });
        wx.showToast({ icon: 'none', title: '微信授权失败，请重试' });
      },
    });
  },
});
