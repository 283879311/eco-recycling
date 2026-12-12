/**
 * 首页：司机登录 + 当前趟次 + 待选作业单
 * 有进行中趟次(status=20) → 置顶卡显示第 N 点位与货物概览，主按钮「装车打卡」+「回场结算」
 * 无趟次 → 「选单开始」（待开始单）与「无单打卡」（司机自建单）
 */
const driver = require('../../api/driver.js');
const { getToken } = require('../../utils/request.js');
const { messageOf } = require('../../utils/errors.js');

const STATUS_TEXT = { 10: '待开始', 20: '作业中', 30: '已结算' };
const SOURCE_TEXT = { 1: '后台派单', 2: '后台录入', 3: '导入', 4: '司机自建' };

function fmtTime(v) {
  if (!v) return '';
  const d = new Date(v);
  if (isNaN(d.getTime())) return String(v);
  const p = (n) => (n < 10 ? '0' + n : '' + n);
  return d.getFullYear() + '-' + p(d.getMonth() + 1) + '-' + p(d.getDate()) + ' ' + p(d.getHours()) + ':' + p(d.getMinutes());
}

Page({
  data: {
    needLogin: true,
    username: '',
    password: '',
    loggingIn: false,
    loading: false,
    active: null,
    activeStatusText: '',
    activeSourceText: '',
    pending: [],
    hasToken: false,
  },

  onLoad() {
    this.setData({ needLogin: !getToken(), hasToken: !!getToken() });
  },

  onShow() {
    if (!getToken()) {
      this.setData({ needLogin: true, active: null, pending: [] });
      return;
    }
    this.setData({ needLogin: false, hasToken: true });
    this.refresh();
  },

  onPullDownRefresh() {
    this.refresh().then(() => wx.stopPullDownRefresh(), () => wx.stopPullDownRefresh());
  },

  /** 拉取进行中趟次与待开始作业单 */
  refresh() {
    this.setData({ loading: true });
    const activeP = driver.listOrders({ status: 20, page: 1, pageSize: 1 });
    const pendingP = driver.listOrders({ status: 10, page: 1, pageSize: 20 });
    return Promise.all([activeP, pendingP]).then(([activeRes, pendingRes]) => {
      const activeList = (activeRes && activeRes.list) || [];
      let active = activeList[0] || null;
      const pending = (pendingRes && pendingRes.list) || [];
      const next = active
        ? driver.getOrder(active.id).then((detail) => {
            const loads = (detail && detail.loadRecords) || [];
            active = Object.assign({}, active, {
              pointCount: loads.length,
              nextPointSeq: loads.length + 1,
              goodsSummary: loads.length
                ? loads.reduce((acc, r) => acc.concat((r.goodsList || []).map((g) => g.goodsName)), []).join('、')
                : '',
              lastAddress: loads.length ? loads[loads.length - 1].address || '' : '',
            });
          })
        : Promise.resolve();
      return next.then(() => {
        this.setData({
          active,
          activeStatusText: active ? STATUS_TEXT[active.status] || '' : '',
          activeSourceText: active ? SOURCE_TEXT[active.source] || '' : '',
          pending: pending.map((o) => Object.assign({}, o, {
            statusText: STATUS_TEXT[o.status] || '',
            sourceText: SOURCE_TEXT[o.source] || '',
            appointTimeText: fmtTime(o.appointTime),
          })),
          loading: false,
        });
      });
    }).catch((err) => {
      this.setData({ loading: false });
      wx.showToast({ icon: 'none', title: messageOf(err) });
      throw err;
    });
  },

  onUsernameInput(e) { this.setData({ username: e.detail.value }); },
  onPasswordInput(e) { this.setData({ password: e.detail.value }); },

  doLogin() {
    const { username, password } = this.data;
    if (!username || !password) {
      wx.showToast({ icon: 'none', title: '请输入账号和密码' });
      return;
    }
    if (this.data.loggingIn) return;
    this.setData({ loggingIn: true });
    driver.login(username.trim(), password).then(() => {
      this.setData({ loggingIn: false, needLogin: false, hasToken: true });
      wx.showToast({ title: '登录成功' });
      this.refresh();
    }, (err) => {
      this.setData({ loggingIn: false });
      wx.showToast({ icon: 'none', title: messageOf(err) });
    });
  },

  doLogout() {
    driver.logout();
    this.setData({ needLogin: true, hasToken: false, active: null, pending: [] });
  },

  goLoad() {
    const id = this.data.active && this.data.active.id;
    wx.navigateTo({ url: '/pages/load/load' + (id ? '?orderId=' + id : '') });
  },

  goSettle() {
    const id = this.data.active && this.data.active.id;
    if (!id) return;
    wx.navigateTo({ url: '/pages/settle/settle?orderId=' + id });
  },

  goHistory() {
    wx.navigateTo({ url: '/pages/history/history' });
  },

  /** 选择待开始作业单 → 进入装车页（无单打卡不传 orderId，由后端自建单） */
  pickOrder(e) {
    const id = e.currentTarget.dataset.id;
    wx.navigateTo({ url: '/pages/load/load?orderId=' + id });
  },
});
