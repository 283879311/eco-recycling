/**
 * 微信注册页
 * ------------------------------------------------------------------
 * 入口来自首页 wx-login 的 needProfile 分支：该微信还没有账号，
 * 后端已把 openid 暂存进 Redis 并下发一次性 registerToken（10 分钟有效）。
 *
 * 只收昵称和手机号：
 *   - 昵称必填，站点靠它认人；
 *   - 手机号选填。微信 / 内部账号 / 手机号三种登录标识有一个就能登录，
 *     留空不影响使用，后续管理员可在后台补录。
 * 身份证号一类的敏感信息不在这一步收集，避免没有加密存储方案就先背合规债。
 */
const driver = require('../../api/driver.js');
const { messageOf } = require('../../utils/errors.js');

function toast(title) {
  wx.showToast({ icon: 'none', title });
}

Page({
  data: {
    token: '',
    nickName: '',
    phone: '',
    submitting: false,
  },

  onLoad(options) {
    const token = decodeURIComponent((options && options.token) || '');
    if (!token) {
      wx.showModal({
        title: '注册凭证已失效',
        content: '请返回首页重新点击「微信一键登录」',
        showCancel: false,
        success: () => wx.navigateBack(),
      });
      return;
    }
    this.setData({ token });
  },

  onNickNameInput(e) {
    this.setData({ nickName: e.detail.value });
  },

  onPhoneInput(e) {
    this.setData({ phone: e.detail.value });
  },

  submit() {
    const nickName = (this.data.nickName || '').trim();
    const phone = (this.data.phone || '').trim();

    if (!nickName) {
      toast('请填写姓名或昵称');
      return;
    }
    // 前端先挡一道，避免为了一个格式错误白白消耗掉一次性注册凭证
    if (phone && !/^1[3-9]\d{9}$/.test(phone)) {
      toast('手机号格式不正确，也可以留空');
      return;
    }
    if (this.data.submitting) return;

    this.setData({ submitting: true });
    driver.wxRegister(this.data.token, nickName, phone).then(
      (d) => {
        this.setData({ submitting: false });
        const status = d && typeof d.auditStatus === 'number' ? d.auditStatus : 0;
        // 注册即「待审核」，用 redirectTo 而不是 navigateTo：
        // 注册页已经用完，回退到它没有任何意义。
        wx.redirectTo({ url: '/pages/audit/audit?status=' + status + '&remark=' });
      },
      (err) => {
        this.setData({ submitting: false });
        toast(messageOf(err));
      }
    );
  },
});
