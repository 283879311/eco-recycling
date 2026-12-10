/**
 * 扫码绑定微信
 * ------------------------------------------------------------------
 * 入口：管理员在后台给某个员工生成小程序码，员工用微信扫 → 打开本页。
 *
 * 页面必须自己扛住三种情况：
 *   1. 码有效 → 展示「绑定到谁」，等本人点确认（强制二次确认，
 *      防止码被转发后别人扫了就把微信绑进去）；
 *   2. 码过期 / 已被使用 / 员工已绑定 → 明确说是哪一种，别只说「失败」；
 *   3. 确认后 wx.login 拿 code 提交，成功即可改用微信一键登录。
 *
 * 全程不需要登录态：员工此时还没有可用的微信身份，授权靠这张一次性码。
 */
const staffApi = require('../../api/staff.js');

const STATUS = {
  LOADING: 'loading',
  CONFIRM: 'confirm',
  DONE: 'done',
  ERROR: 'error',
};

Page({
  data: {
    status: STATUS.LOADING,
    target: null,
    done: null,
    errMsg: '',
    binding: false,
  },

  onLoad(options) {
    let scene = (options && options.scene) || '';
    // 小程序码的 scene 会被 URL 编码一次；解不开就按原样用，交给后端判断
    try {
      scene = decodeURIComponent(scene);
    } catch (e) {
      // 保留原值
    }
    this.scene = scene;

    if (!scene) {
      this.setData({
        status: STATUS.ERROR,
        errMsg: '没有读到绑定码，请让管理员在后台重新生成二维码',
      });
      return;
    }
    this.loadInfo();
  },

  loadInfo() {
    this.setData({ status: STATUS.LOADING, errMsg: '' });
    staffApi
      .bindQRInfo(this.scene)
      .then((d) => {
        if (d && d.bound) {
          this.setData({
            status: STATUS.ERROR,
            errMsg: '该员工已绑定过微信，如需更换请让管理员先解绑',
          });
          return;
        }
        this.setData({ status: STATUS.CONFIRM, target: d || {} });
      })
      .catch((e) => {
        this.setData({
          status: STATUS.ERROR,
          errMsg: (e && e.message) || '绑定码无效或已过期，请让管理员重新生成',
        });
      });
  },

  onConfirm() {
    if (this.data.binding) {
      return;
    }
    this.setData({ binding: true });
    wx.login({
      success: (res) => {
        if (!res.code) {
          this.setData({ binding: false });
          wx.showToast({ title: '微信登录失败，请重试', icon: 'none' });
          return;
        }
        staffApi
          .bindWechatByQR(this.scene, res.code)
          .then((d) => {
            this.setData({ status: STATUS.DONE, done: d || {}, binding: false });
          })
          .catch((e) => {
            this.setData({ binding: false });
            wx.showModal({
              title: '绑定失败',
              content: (e && e.message) || '请稍后重试，或让管理员重新生成二维码',
              showCancel: false,
            });
          });
      },
      fail: () => {
        this.setData({ binding: false });
        wx.showToast({ title: '微信登录失败，请重试', icon: 'none' });
      },
    });
  },

  goLogin() {
    wx.reLaunch({ url: '/pages/index/index' });
  },
});
