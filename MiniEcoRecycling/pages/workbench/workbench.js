/**
 * 工作台：回收员的现场收运首页
 * ------------------------------------------------------------------
 * 2026-12 从 pages/index 拆出来：index 现在只做登录与角色分流，
 * 业务界面整体搬到这里，逻辑一行未改（差旅回归风险最小）。
 *
 * 一个回收单可以有多个收运现场：每次记录 = 一个现场，point_seq 自增。
 * 因此「进行中趟次」卡片要展示已收现场列表，回收人员才知道收了几处、下一处该去哪。
 *
 * 有进行中趟次(status=20) → 置顶卡显示已收现场 + 「继续添加收运现场」+「回场结算」
 * 无趟次 → 「选单开始」（待开始单）与「拍照记录」（回收员自建单）
 *
 * 回场结算非必经：回收人员未做结算时回收单保持收运中，由后台补录完成结单。
 */
const staff = require('../../api/staff.js');
const { getToken } = require('../../utils/request.js');
const { messageOf } = require('../../utils/errors.js');

// 与后台口径一致：状态 10待装车 20收运中 30已完成 90已取消
const STATUS_TEXT = { 10: '待装车', 20: '收运中', 30: '已完成', 90: '已取消' };
// 与后台口径一致：来源 1物业 2街道 3公司计划 4回收员自建
const SOURCE_TEXT = { 1: '物业', 2: '街道', 3: '公司计划', 4: '回收员自建' };

/** 工作台只展示最近 3 个现场，其余用「还有 N 个」折叠，避免卡片过长 */
const SITE_PREVIEW = 3;

function fmtTime(v) {
  if (!v) return '';
  const d = new Date(v);
  if (isNaN(d.getTime())) return String(v);
  const p = (n) => (n < 10 ? '0' + n : '' + n);
  return d.getFullYear() + '-' + p(d.getMonth() + 1) + '-' + p(d.getDate()) + ' ' + p(d.getHours()) + ':' + p(d.getMinutes());
}

/** 把装车记录整理成工作台可渲染的现场条目 */
function toSite(r, i) {
  const goods = (r.goodsList || []).map((g) => g.goodsName).join('、');
  return {
    key: 'site-' + (r.id || i),
    seq: r.pointSeq || i + 1,
    stationName: r.stationName || '',
    // 有站点 = 站点记录；没有站点 = 外勤记录（只记定位地址）
    modeText: r.stationName ? '站点记录' : '外勤记录',
    address: r.address || '未记录地址',
    goods: goods || '无货物',
    photoCount: (r.photos || []).length,
  };
}

Page({
  data: {
    me: null,
    roleText: '',
    displayName: '',
    // 站长是双身份：他能从管理台切过来干活，也需要能切回去
    isManager: false,
    loading: false,
    active: null,
    activeStatusText: '',
    activeSourceText: '',
    siteList: [],
    siteMore: 0,
    pending: [],
  },

  onShow() {
    if (!getToken()) {
      wx.reLaunch({ url: '/pages/index/index' });
      return;
    }
    // 有 token 不代表能用：后台可能刚把审核撤回或把账号停用。
    // 每次进工作台先问一次 /me，比让它去撞业务接口的 403 更早、提示更准。
    staff.me().then(
      (me) => {
        if (!this.enterIfApproved(me)) return;
        this.setData({
          me: me || null,
          roleText: (me && me.roleName) || '回收员',
          displayName: (me && (me.nickName || me.wxNickName || me.staffNo)) || '回收员',
          isManager: !!(me && me.roleKey && me.roleKey !== 'recycler'),
        });
        this.refresh();
      },
      (err) => {
        // 401 已由 request.js 清掉 token，回登录页；其它错误不拦人，
        // 让业务接口自己报，避免网络抖动把已登录的回收人员赶出去。
        if (err && err.code === 401) {
          wx.reLaunch({ url: '/pages/index/index' });
          return;
        }
        this.refresh();
      }
    );
  },

  // 审核不是「已通过」就送去审核页，返回 false 表示别渲染业务界面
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

  /** 拉取进行中趟次与待开始回收单 */
  refresh() {
    this.setData({ loading: true });
    const activeP = staff.listOrders({ status: 20, page: 1, pageSize: 1 });
    const pendingP = staff.listOrders({ status: 10, page: 1, pageSize: 20 });
    return Promise.all([activeP, pendingP]).then(([activeRes, pendingRes]) => {
      const activeList = (activeRes && activeRes.list) || [];
      let active = activeList[0] || null;
      const pending = (pendingRes && pendingRes.list) || [];
      let sites = [];
      const next = active
        ? staff.getOrder(active.id).then((detail) => {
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
      // 403 是审核中间件拦下的：直接把回收人员送到审核页，比只弹一句提示有用
      if (err && err.code === 403) {
        wx.redirectTo({ url: '/pages/audit/audit?status=0&remark=' });
        return;
      }
      wx.showToast({ icon: 'none', title: messageOf(err) });
      throw err;
    });
  },

  doLogout() {
    staff.logout();
    wx.reLaunch({ url: '/pages/index/index' });
  },

  /** 站长从工作台切回管理台 */
  goManager() {
    wx.reLaunch({ url: '/pages/manager/home/home' });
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

  /** 个人中心：查看资料 / 填微信昵称。昵称会被后台当作「回收人员」显示 */
  goProfile() {
    wx.navigateTo({ url: '/pages/profile/profile' });
  },

  /**
   * 选择待开始回收单 → 进入装车页（拍照记录不传 orderId，由后端自建单）。
   *
   * 管理角色在工作台看到的是数据范围内全量待装车单；非本人名下的单先调用
   * 认领接口改到自己名下，再进入装车页（后续打卡/结算按归属校验）。本人
   * 名下的单与回收员直接进入。
   */
  pickOrder(e) {
    const id = e.currentTarget.dataset.id;
    const staffId = Number(e.currentTarget.dataset.staffid || 0);
    const me = this.data.me || {};
    const mine = staffId > 0 && Number(me.userId) === staffId;
    if (!this.data.isManager || mine) {
      wx.navigateTo({ url: '/pages/load/load?orderId=' + id });
      return;
    }
    wx.showModal({
      title: '认领回收单',
      content: '认领后该回收单将归到你的名下，确定认领并开始收运吗？',
      success: (res) => {
        if (!res.confirm) return;
        staff.claimOrder(id).then(() => {
          wx.showToast({ icon: 'success', title: '已认领' });
          wx.navigateTo({ url: '/pages/load/load?orderId=' + id });
        }, (err) => {
          wx.showToast({ icon: 'none', title: messageOf(err) });
          this.refresh();
        });
      },
    });
  },
});
