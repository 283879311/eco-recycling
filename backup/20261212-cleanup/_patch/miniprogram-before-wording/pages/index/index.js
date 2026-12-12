/**
 * 首页：司机登录 + 当前趟次 + 待选作业单
 * ------------------------------------------------------------------
 * 一个作业单可以有多个收运现场：每打卡一次 = 一个现场，point_seq 自增。
 * 因此「进行中趟次」卡片要展示已收现场列表，司机才知道收了几处、下一处该去哪。
 *
 * 有进行中趟次(status=20) → 置顶卡显示已收现场 + 「继续添加收运现场」+「回场结算」
 * 无趟次 → 「选单开始」（待开始单）与「拍照记录」（司机自建单）
 *
 * 回场结算非必经：司机未做结算时订单保持收运中，由后台补录完成结单。
 */
const driver = require('../../api/driver.js');
const { getToken } = require('../../utils/request.js');
const { messageOf } = require('../../utils/errors.js');

// 与后台口径一致：状态 10待装车 20收运中 30已完成 90已取消
const STATUS_TEXT = { 10: '待装车', 20: '收运中', 30: '已完成', 90: '已取消' };
// 与后台口径一致：来源 1物业 2街道 3公司计划 4回收员自建
const SOURCE_TEXT = { 1: '物业', 2: '街道', 3: '公司计划', 4: '回收员自建' };

/** 首页只展示最近 3 个现场，其余用「还有 N 个」折叠，避免卡片过长 */
const SITE_PREVIEW = 3;

function fmtTime(v) {
  if (!v) return '';
  const d = new Date(v);
  if (isNaN(d.getTime())) return String(v);
  const p = (n) => (n < 10 ? '0' + n : '' + n);
  return d.getFullYear() + '-' + p(d.getMonth() + 1) + '-' + p(d.getDate()) + ' ' + p(d.getHours()) + ':' + p(d.getMinutes());
}

/** 把装车记录整理成首页可渲染的现场条目 */
function toSite(r, i) {
  const goods = (r.goodsList || []).map((g) => g.goodsName).join('、');
  return {
    key: 'site-' + (r.id || i),
    seq: r.pointSeq || i + 1,
    stationName: r.stationName || '',
    // 有站点 = 站点打卡；没有站点 = 外勤打卡（只记定位地址）
    modeText: r.stationName ? '站点打卡' : '外勤打卡',
    address: r.address || '未记录地址',
    goods: goods || '无货物',
    photoCount: (r.photos || []).length,
  };
}

Page({
  data: {
    needLogin: true,
    // 登录方式：wx 微信一键登录（默认）/ pwd 账号或手机号 + 密码
    loginMode: 'wx',
    identifier: '',
    password: '',
    loggingIn: false,
    wxLoggingIn: false,
    loading: false,
    active: null,
    activeStatusText: '',
    activeSourceText: '',
    siteList: [],
    siteMore: 0,
    pending: [],
    hasToken: false,
  },

  onLoad() {
    this.setData({ needLogin: !getToken(), hasToken: !!getToken() });
  },

  onShow() {
    if (!getToken()) {
      this.setData({ needLogin: true, active: null, pending: [], siteList: [], siteMore: 0 });
      return;
    }
    // 有 token 不代表能用：后台可能刚把审核撤回或把账号停用。
    // 每次进首页先问一次 /me，比让它去撞业务接口的 403 更早、提示更准。
    driver.me().then(
      (me) => {
        if (!this.enterIfApproved(me)) return;
        this.setData({ needLogin: false, hasToken: true });
        this.refresh();
      },
      (err) => {
        // 401 已由 request.js 清掉 token，回登录页；其它错误不拦人，
        // 让业务接口自己报，避免网络抖动把已登录的司机赶出去。
        if (err && err.code === 401) {
          this.setData({ needLogin: true, hasToken: false });
          return;
        }
        this.setData({ needLogin: false, hasToken: true });
        this.refresh();
      }
    );
  },

  // 登录成功后的统一出口：审核不是「已通过」就送去审核页，返回 false 表示别渲染业务界面
  enterIfApproved(me) {
    const status = me && typeof me.auditStatus === 'number' ? me.auditStatus : 1;
    if (status === 1) return true;
    const remark = encodeURIComponent((me && me.auditRemark) || '');
    wx.redirectTo({ url: '/pages/audit/audit?status=' + status + '&remark=' + remark });
    return false;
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
      let sites = [];
      const next = active
        ? driver.getOrder(active.id).then((detail) => {
            const loads = (detail && detail.loadRecords) || [];
            sites = loads.map(toSite);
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
          siteList: sites.slice(0, SITE_PREVIEW),
          siteMore: Math.max(0, sites.length - SITE_PREVIEW),
          pending: (pending || []).map((o) => Object.assign({}, o, {
            statusText: STATUS_TEXT[o.status] || '',
            sourceText: SOURCE_TEXT[o.source] || '',
            appointTimeText: fmtTime(o.appointTime),
          })),
          loading: false,
        });
      });
    }).catch((err) => {
      this.setData({ loading: false });
      // 403 是审核中间件拦下的：直接把司机送到审核页，比只弹一句提示有用
      if (err && err.code === 403) {
        wx.redirectTo({ url: '/pages/audit/audit?status=0&remark=' });
        return;
      }
      wx.showToast({ icon: 'none', title: messageOf(err) });
      throw err;
    });
  },

  onIdentifierInput(e) { this.setData({ identifier: e.detail.value }); },
  onPasswordInput(e) { this.setData({ password: e.detail.value }); },

  switchLoginMode(e) {
    const mode = (e.currentTarget.dataset.mode) || 'pwd';
    this.setData({ loginMode: mode === 'pwd' ? 'pwd' : 'wx' });
  },

  /** 账号 / 手机号 + 密码登录。后端按 username → phone 的顺序识别这个值。 */
  doLogin() {
    const identifier = (this.data.identifier || '').trim();
    const password = this.data.password || '';
    if (!identifier || !password) {
      wx.showToast({ icon: 'none', title: '请输入账号（或手机号）和密码' });
      return;
    }
    if (this.data.loggingIn) return;
    this.setData({ loggingIn: true });
    driver.login(identifier, password).then((token) => {
      this.setData({ loggingIn: false });
      // 账号密码登录的响应里没有审核状态，补一次 /me 再决定进哪个页面
      return driver.me().then((me) => {
        if (!this.enterIfApproved(me)) return;
        this.setData({ needLogin: false, hasToken: true });
        wx.showToast({ title: '登录成功' });
        this.refresh();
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
          // 首次登录不再收集姓名和手机号：后端直接建号并返回 auditStatus=0，
          // enterIfApproved 会把司机送到审核等待页，全程只有一次点击。
          if (!this.enterIfApproved(d)) return;
          this.setData({ needLogin: false, hasToken: true });
          wx.showToast({ title: '登录成功' });
          this.refresh();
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

  doLogout() {
    driver.logout();
    this.setData({
      needLogin: true,
      hasToken: false,
      loginMode: 'wx',
      identifier: '',
      password: '',
      active: null,
      pending: [],
      siteList: [],
      siteMore: 0,
    });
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

  /** 选择待开始作业单 → 进入装车页（拍照记录不传 orderId，由后端自建单） */
  pickOrder(e) {
    const id = e.currentTarget.dataset.id;
    wx.navigateTo({ url: '/pages/load/load?orderId=' + id });
  },
});
