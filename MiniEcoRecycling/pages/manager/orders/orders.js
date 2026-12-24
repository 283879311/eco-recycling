/**
 * 回收单列表（管理视图，只读）
 * ------------------------------------------------------------------
 * 站长只能看到自己直绑站点的单，站点管理员 / 系统管理员看全部——
 * 这是服务端 applyOrderScope 决定的，前端不做二次判断，只负责展示。
 * 点任意一单进只读回溯页。
 *
 * 筛选状态/时间都走服务端查询（不能在前端过滤：分页只拿到当前页）。
 */
const staff = require('../../../api/staff.js');
const { getToken } = require('../../../utils/request.js');
const { messageOf } = require('../../../utils/errors.js');
const { fmtKg, fmtTime } = require('../../../utils/format.js');
const { parseImageList } = require('../../../utils/media.js');

// 与后台口径一致：10待装车 20收运中 30已完成 90已取消
const STATUS_LIST = [
  { value: '', label: '全部' },
  { value: 10, label: '待装车' },
  { value: 20, label: '收运中' },
  { value: 30, label: '已完成' },
  { value: 90, label: '已取消' },
];
const STATUS_TEXT = { 10: '待装车', 20: '收运中', 30: '已完成', 90: '已取消' };
const STATUS_CLASS = { 30: 'tag-done', 20: 'tag-active', 10: 'tag-wait', 90: 'tag-off' };

const RANGE_LIST = [
  { value: '', label: '全部时间' },
  { value: 'today', label: '今日' },
  { value: 'week', label: '近 7 天' },
  { value: 'month', label: '近 30 天' },
];

/** 时间范围 → beginTime / endTime 查询参数（含当天，闭区间） */
function rangeParams(key) {
  if (!key) return {};
  const now = new Date();
  const start = new Date(now.getFullYear(), now.getMonth(), now.getDate());
  if (key === 'week') start.setDate(start.getDate() - 6);
  if (key === 'month') start.setDate(start.getDate() - 29);
  const p = (n) => (n < 10 ? '0' + n : '' + n);
  const day = (d) => d.getFullYear() + '-' + p(d.getMonth() + 1) + '-' + p(d.getDate());
  return { beginTime: day(start) + ' 00:00:00', endTime: day(now) + ' 23:59:59' };
}

Page({
  data: {
    statusList: STATUS_LIST,
    rangeList: RANGE_LIST,
    statusIdx: 0,
    rangeIdx: 0,
    list: [],
    total: 0,
    page: 1,
    pageSize: 20,
    loading: false,
    hasMore: false,
    inited: false,
    errText: '',
  },

  onLoad() {
    if (!getToken()) {
      wx.reLaunch({ url: '/pages/index/index' });
      return;
    }
    this.load();
  },

  onPullDownRefresh() {
    this.load().then(
      () => wx.stopPullDownRefresh(),
      () => wx.stopPullDownRefresh()
    );
  },

  onReachBottom() {
    if (!this.data.hasMore || this.data.loading) return;
    this.setData({ page: this.data.page + 1 });
    this.load(true);
  },

  pickStatus(e) {
    const idx = Number(e.currentTarget.dataset.idx);
    if (idx === this.data.statusIdx) return;
    this.setData({ statusIdx: idx });
    this.load();
  },

  pickRange(e) {
    const idx = Number(e.currentTarget.dataset.idx);
    if (idx === this.data.rangeIdx) return;
    this.setData({ rangeIdx: idx });
    this.load();
  },

  /** 拉列表。append=true 时追加到末尾（触底加载） */
  load(append) {
    if (this.data.loading) return Promise.resolve();
    const page = append ? this.data.page : 1;
    this.setData({ loading: true, page, errText: '' });

    const params = { pageIndex: page, pageSize: this.data.pageSize };
    const status = STATUS_LIST[this.data.statusIdx].value;
    if (status !== '') params.status = status;
    Object.assign(params, rangeParams((RANGE_LIST[this.data.rangeIdx] || {}).value));

    return staff.manageOrders(params).then(
      (d) => {
        const data = d || {};
        const rows = (data.list || []).map((o) => {
          const images = parseImageList(o.loadImages || o.images);
          return Object.assign({}, o, {
            statusText: STATUS_TEXT[o.status] || '未知',
            statusClass: STATUS_CLASS[o.status] || '',
            weightText: o.grossWeight != null
              ? '毛 ' + fmtKg(o.grossWeight) + ' / 净 ' + fmtKg(o.netWeight != null ? o.netWeight : o.totalWeight)
              : (o.totalWeight == null ? '—' : fmtKg(o.totalWeight)),
            plateText: o.plateNoSnapshot
              ? o.plateNoSnapshot + (o.tareWeightSnapshot != null ? '（自重 ' + o.tareWeightSnapshot + ' kg）' : '')
              : '',
            timeText: fmtTime(o.createdAt),
            addressText: o.planAddress || o.loadAddress || '',
            thumbs: images.slice(0, 3),
            moreCount: images.length > 3 ? images.length - 3 : 0,
          });
        });
        const list = append ? this.data.list.concat(rows) : rows;
        const total = data.count || 0;
        this.setData({
          list,
          total,
          loading: false,
          inited: true,
          hasMore: list.length < total,
        });
      },
      (err) => {
        this.setData({ loading: false, inited: true });
        if (err && (err.code === 401 || err.status === 401)) {
          wx.reLaunch({ url: '/pages/index/index' });
          return;
        }
        // 403：回收员或未授权角色误入管理视图，送回工作台
        if (err && err.code === 403) {
          wx.showToast({ icon: 'none', title: messageOf(err) });
          setTimeout(() => wx.reLaunch({ url: '/pages/workbench/workbench' }), 1200);
          return;
        }
        this.setData({ errText: messageOf(err) });
      }
    );
  },

  openDetail(e) {
    const id = e.currentTarget.dataset.id;
    if (!id) return;
    wx.navigateTo({ url: '/pages/manager/trace/trace?id=' + id });
  },

  /** 错误态重试。不能把 load 直接绑到 bindtap：事件对象会被当成 append 参数 */
  retry() {
    this.load();
  },
});
