/**
 * 管理台首页（回收站长 / 站点管理员 / 系统管理员）
 * ------------------------------------------------------------------
 * 与工作台的分工：这里只看数，不干活。写操作（拍照、打卡、回场结算）
 * 一律在 workbench，服务端也对这些接口做了角色拦截。
 *
 * 数据范围由服务端决定，前端只负责展示：
 *   站长 → 自己直绑站点
 *   站点管理员 / 系统管理员 → 全部站点
 * 所以页面上不要自己算「看看全部还是自己」，直接信 scope 字段。
 *
 * 站长是双身份：底部给一个「去收运」入口切到工作台，回来时 onShow 会自动刷新。
 */
const driver = require('../../../api/driver.js');
const { getToken } = require('../../../utils/request.js');
const { messageOf } = require('../../../utils/errors.js');
const { drawTrend, fmtKg } = require('../../../utils/chart.js');

// 与后台口径一致：状态 10待装车 20收运中 30已完成 90已取消
const STATUS_TEXT = { 10: '待装车', 20: '收运中', 30: '已完成', 90: '已取消' };
const RANGE_TEXT = { today: '今日', week: '近 7 天', month: '近 30 天' };

function fmtTime(v) {
  if (!v) return '';
  const d = new Date(v);
  if (isNaN(d.getTime())) return String(v);
  const p = (n) => (n < 10 ? '0' + n : '' + n);
  return p(d.getMonth() + 1) + '-' + p(d.getDate()) + ' ' + p(d.getHours()) + ':' + p(d.getMinutes());
}

Page({
  data: {
    me: null,
    displayName: '',
    roleText: '',
    isChief: false,
    loading: true,
    range: 'week',
    rangeText: '近 7 天',
    cards: { orders: 0, points: 0, weight: 0, pending: 0 },
    weightText: '0',
    trend: [],
    hasTrend: false,
    categories: [],
    ranking: [],
    recent: [],
    scope: null,
    scopeText: '',
  },

  onShow() {
    if (!getToken()) {
      wx.reLaunch({ url: '/pages/index/index' });
      return;
    }
    // 角色每次重新取：后台把回收员提成站长后，重开小程序就该进这里。
    driver.me().then(
      (me) => {
        const roleKey = (me && me.roleKey) || '';
        if (roleKey === 'recycler') {
          // 回收员误入管理台：直接送回工作台，不给他看一个空看板
          wx.reLaunch({ url: '/pages/workbench/workbench' });
          return;
        }
        this.setData({
          me: me || null,
          displayName: (me && (me.nickName || me.wxNickName || me.staffNo)) || '管理员',
          roleText: (me && me.roleName) || '',
          isChief: roleKey === 'station_chief',
        });
        this.load(this.data.range);
      },
      (err) => {
        if (err && err.code === 401) {
          wx.reLaunch({ url: '/pages/index/index' });
          return;
        }
        wx.showToast({ icon: 'none', title: messageOf(err) });
      }
    );
  },

  onReady() {
    // onShow 请求可能早于 canvas 就绪，这里补画一次
    if (this.data.trend.length) this.renderChart();
  },

  onPullDownRefresh() {
    this.load(this.data.range).then(
      () => wx.stopPullDownRefresh(),
      () => wx.stopPullDownRefresh()
    );
  },

  /** 拉看板。range: today / week / month */
  load(range) {
    const r = range || 'week';
    this.setData({ loading: true, range: r, rangeText: RANGE_TEXT[r] || '' });
    return driver.dashboard(r).then((d) => {
      const data = d || {};
      const cards = data.cards || {};
      const trend = data.trend || [];
      const scope = data.scope || null;
      const categories = (data.categories || []).map((c) =>
        Object.assign({}, c, { percentText: Math.round((c.ratio || 0) * 100) + '%' })
      );
      const ranking = (data.ranking || []).map((x) =>
        Object.assign({}, x, { kgText: fmtKg(x.kg) })
      );
      const recent = (data.recent || []).map((o) =>
        Object.assign({}, o, {
          statusText: STATUS_TEXT[o.status] || '',
          statusClass:
            o.status === 30 ? 'tag-done' : o.status === 20 ? 'tag-active' : o.status === 10 ? 'tag-wait' : 'tag-off',
          timeText: fmtTime(o.createdAt),
        })
      );

      this.setData(
        {
          cards,
          weightText: fmtKg(cards.weight),
          trend,
          hasTrend: trend.some((t) => (t.kg || 0) > 0),
          categories,
          ranking,
          recent,
          scope,
          scopeText:
            scope && scope.stationNames && scope.stationNames.length
              ? scope.stationNames.join('、')
              : '尚未绑定站点',
          loading: false,
        },
        () => this.renderChart()
      );
    }).catch((err) => {
      this.setData({ loading: false });
      if (err && err.code === 401) {
        wx.reLaunch({ url: '/pages/index/index' });
        return;
      }
      wx.showToast({ icon: 'none', title: messageOf(err) });
      throw err;
    });
  },

  /** Canvas 2D 绘制趋势柱状图 */
  renderChart() {
    if (!this.data.trend.length) return;
    wx.createSelectorQuery()
      .select('#trendCanvas')
      .fields({ node: true, size: true })
      .exec((res) => {
        const info = res && res[0];
        if (!info || !info.node || !info.width) return;
        const canvas = info.node;
        let dpr = 2;
        try {
          dpr = (wx.getWindowInfo ? wx.getWindowInfo() : wx.getSystemInfoSync()).pixelRatio || 2;
        } catch (e) {
          dpr = 2;
        }
        canvas.width = info.width * dpr;
        canvas.height = info.height * dpr;
        const ctx = canvas.getContext('2d');
        ctx.setTransform(1, 0, 0, 1, 0, 0);
        ctx.scale(dpr, dpr);
        drawTrend(ctx, info.width, info.height, this.data.trend);
      });
  },

  switchRange(e) {
    const r = e.currentTarget.dataset.range;
    if (!r || r === this.data.range) return;
    this.load(r).catch(() => {});
  },

  /** 站长切到工作台干活 */
  goWorkbench() {
    wx.reLaunch({ url: '/pages/workbench/workbench' });
  },

  /** 全部回收单（带筛选、分页） */
  goOrders() {
    wx.navigateTo({ url: '/pages/manager/orders/orders' });
  },

  /** 点最近单的某一条 → 只读回溯 */
  goOrder(e) {
    const id = e.currentTarget.dataset.id;
    if (!id) return;
    wx.navigateTo({ url: '/pages/manager/trace/trace?id=' + id });
  },

  doLogout() {
    driver.logout();
    wx.reLaunch({ url: '/pages/index/index' });
  },
});
