/**
 * 个人中心：查看自身资料 + 填写微信昵称
 * ------------------------------------------------------------------
 * 为什么要有这一页：微信自 2022-10-25 起不再允许静默获取昵称
 * （wx.getUserInfo / getUserProfile 统一返回匿名数据），司机首次登录
 * 又不填任何资料，结果后台「回收人员」一列只能显示 wx_+openid。
 *
 * 唯一还能拿到真实微信昵称的是官方「头像昵称填写能力」：
 * input type="nickname"，用户点一下输入框，微信会提示「使用微信昵称」。
 * 所以这里放一个输入框，由司机自己确认一次，存到 sys_user.wx_nick_name。
 *
 * 昵称与姓名是两个字段：姓名由后台维护（审核、派单以它为准），昵称由
 * 司机自助填写。展示时姓名优先，姓名空才用昵称，都空再退员工编号。
 */
const driver = require('../../api/driver.js');
const { messageOf } = require('../../utils/errors.js');
const { getToken, clearToken } = require('../../utils/request.js');

const AUDIT_TEXT = { 0: '待审核', 1: '已通过', 2: '已驳回' };
const AUDIT_TAG = { 0: 'tag-self', 1: 'tag-active', 2: 'tag-reject' };

Page({
  data: {
    loading: true,
    saving: false,
    /** 输入框里的值；dirty 为 false 时保存按钮禁用，避免无意义请求 */
    wxNickName: '',
    dirty: false,
    /**
     * 首次微信登录的补昵称态（?first=1）。
     * 微信不给昵称，只能请司机点一次输入框；给一个「先跳过」出口，
     * 免得填不出来的人被卡在登录流程里进不了系统。
     */
    first: false,
    /** first 态下输入框自动聚焦，微信会立刻弹出「使用微信昵称」 */
    autoFocus: false,

    nickName: '',
    phone: '',
    staffNo: '',
    auditStatus: 1,
    auditRemark: '',
    auditText: '',
    auditTagClass: '',
    /** 后台此刻会显示的名字，给司机一个直观确认 */
    displayName: '',
  },

  onLoad(options) {
    // first=1 表示这是首次微信登录后的「补昵称」环节，不是司机自己点进来的
    const first = !!(options && options.first === '1');
    this._first = first;
    if (!getToken()) {
      wx.reLaunch({ url: '/pages/index/index' });
      return;
    }
    this.setData({ first, autoFocus: false });
    this.loadProfile();
  },

  onReady() {
    // 自动聚焦不能在 onLoad 里给：那时首帧还没渲染，部分机型不会弹键盘，
    // 也就看不到「使用微信昵称」。等渲染完再触发一次。
    if (!this._first) return;
    setTimeout(() => this.setData({ autoFocus: true }), 250);
  },

  onShow() {
    // 从别处返回时刷新一次：管理员可能刚在后台补了姓名
    if (!this.data.loading) this.loadProfile();
  },

  loadProfile() {
    this.setData({ loading: true });
    driver.me()
      .then((d) => {
        // request.js 对非 raw 请求直接 resolve body.data，这里拿到的就是资料本体
        const data = d || {};
        const auditStatus = typeof data.auditStatus === 'number' ? data.auditStatus : 1;
        // 记下服务端的原值，「保存」按钮是否可点靠它判断
        this._savedNick = data.wxNickName || '';
        this.setData({
          loading: false,
          nickName: data.nickName || '',
          wxNickName: data.wxNickName || '',
          phone: data.phone || '',
          staffNo: data.staffNo || '',
          auditStatus,
          auditRemark: data.auditRemark || '',
          auditText: AUDIT_TEXT[auditStatus] || '',
          auditTagClass: AUDIT_TAG[auditStatus] || '',
          displayName: this.pickDisplayName(data),
          dirty: false,
        });
      })
      .catch((err) => {
        this.setData({ loading: false });
        wx.showToast({ title: messageOf(err, '资料加载失败'), icon: 'none' });
      });
  },

  /**
   * 后台展示名口径，与后端 personNameExpr 保持一致：
   * 姓名 → 微信昵称 → 员工编号 → 未填姓名。
   * 三处都必须同口径，否则司机会看到「我这里填了昵称，后台还是编号」。
   */
  pickDisplayName(d) {
    return d.nickName || d.wxNickName || d.staffNo || '未填姓名';
  },

  onNickInput(e) {
    const value = e.detail.value || '';
    this.setData({ wxNickName: value, dirty: value !== this.savedNick() });
    // first 态不让人再点一次保存：值一变就排队落库
    if (this._first) this.scheduleAutoSave();
  },

  onNickBlur() {
    // 微信「使用微信昵称」是在失焦之后才把建议值塞进输入框的，
    // 这里按当前值再同步一次，保证「保存」按钮的可用状态跟得上
    const value = this.data.wxNickName || '';
    this.setData({ dirty: value !== this.savedNick() });
    if (this._first) this.scheduleAutoSave();
  },

  /** 服务端已保存的值，用于判断是否有改动 */
  savedNick() {
    return this._savedNick || '';
  },

  saveNick() {
    this.persist((this.data.wxNickName || '').trim());
  },

  /**
   * first 态的防抖：微信昵称是「选」进来的，不是逐字敲的，
   * 600ms 足够避开输入过程中的中间值，又不会让司机等。
   */
  scheduleAutoSave() {
    if (this._autoTimer) clearTimeout(this._autoTimer);
    this._autoTimer = setTimeout(() => this.autoSave(), 600);
  },

  autoSave() {
    const nickName = (this.data.wxNickName || '').trim();
    // first 态下空值等于「还没填」，绝不能当成「清空昵称」提交
    if (!nickName) return;
    if (nickName === this.savedNick()) return;
    // 上一次请求还在飞：等它回来再存最终值，否则后一次输入会丢
    if (this.data.saving) {
      this.scheduleAutoSave();
      return;
    }
    this.persist(nickName);
  },

  persist(nickName) {
    if (this.data.saving) return;
    if (this._first && !nickName) {
      wx.showToast({ title: '昵称不能为空', icon: 'none' });
      return;
    }
    if (nickName.length > 32) {
      wx.showToast({ title: '昵称最长 32 个字', icon: 'none' });
      return;
    }

    this.setData({ saving: true });
    driver.updateProfile(nickName)
      .then((d) => {
        const data = d || {};
        this._savedNick = data.wxNickName || '';
        this.setData({
          saving: false,
          wxNickName: data.wxNickName || '',
          displayName: this.pickDisplayName(data),
          dirty: false,
        });
        if (this._first) {
          wx.showToast({ title: '昵称已保存', icon: 'success', duration: 900 });
          // 留一点时间让提示看得见，再接着走审核页或首页
          setTimeout(() => this.finishFirst(), 900);
          return;
        }
        wx.showToast({ title: nickName ? '昵称已保存' : '昵称已清空', icon: 'success' });
      })
      .catch((err) => {
        this.setData({ saving: false });
        wx.showToast({ title: messageOf(err, '保存失败'), icon: 'none' });
      });
  },

  /** 补完昵称后接回正常流程：已通过回首页，未通过去审核等待页 */
  finishFirst() {
    const status = typeof this.data.auditStatus === 'number' ? this.data.auditStatus : 1;
    if (status === 1) {
      wx.reLaunch({ url: '/pages/index/index' });
      return;
    }
    const remark = encodeURIComponent(this.data.auditRemark || '');
    wx.redirectTo({ url: '/pages/audit/audit?status=' + status + '&remark=' + remark });
  },

  /**
   * 「先跳过」：记一笔到本地，之后微信登录不再弹这一页。
   * 刻意不存服务端——这是端上的打扰频率控制，不是账号资料；
   * 换手机或清缓存后重新提示一次，也不算负担。
   */
  skipFirst() {
    wx.setStorageSync('nickPromptSkipped', 1);
    this.finishFirst();
  },

  onUnload() {
    if (this._autoTimer) clearTimeout(this._autoTimer);
  },

  goHome() {
    const pages = getCurrentPages();
    if (pages.length > 1) {
      wx.navigateBack();
      return;
    }
    wx.reLaunch({ url: '/pages/index/index' });
  },

  doLogout() {
    wx.showModal({
      title: '退出登录',
      content: '退出后需要重新微信登录，确定吗？',
      success: (res) => {
        if (!res.confirm) return;
        driver.logout();
        clearToken();
        wx.reLaunch({ url: '/pages/index/index' });
      },
    });
  },
});
