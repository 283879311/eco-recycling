/** 记录历史：装车项（货名摘要 + 归属单号 + 自建单标签）/ 回场项（总重），按日期分组 */
const driver = require('../../api/driver.js');
const { messageOf } = require('../../utils/errors.js');

function dayOf(iso) {
  if (!iso) return '未知日期';
  const d = new Date(iso);
  if (isNaN(d.getTime())) return String(iso).slice(0, 10);
  const p = (n) => (n < 10 ? '0' + n : '' + n);
  return d.getFullYear() + '-' + p(d.getMonth() + 1) + '-' + p(d.getDate());
}

function timeOf(iso) {
  if (!iso) return '';
  const d = new Date(iso);
  if (isNaN(d.getTime())) return '';
  const p = (n) => (n < 10 ? '0' + n : '' + n);
  return p(d.getHours()) + ':' + p(d.getMinutes());
}

Page({
  data: {
    groups: [],
    loading: false,
    page: 1,
    pageSize: 50,
    filter: 'all',
    hasMore: false,
  },

  onLoad() { this.load(); },
  onPullDownRefresh() {
    this.setData({ page: 1 });
    this.load().then(() => wx.stopPullDownRefresh(), () => wx.stopPullDownRefresh());
  },
  onReachBottom() {
    if (!this.data.hasMore || this.data.loading) return;
    this.setData({ page: this.data.page + 1 });
    this.load(true);
  },

  setFilter(e) {
    this.setData({ filter: e.currentTarget.dataset.filter, page: 1 });
    this.load();
  },

  load(append) {
    if (this.data.loading) return Promise.resolve();
    this.setData({ loading: true });
    return driver.checkRecords({
      page: this.data.page,
      pageSize: this.data.pageSize,
      type: this.data.filter === 'all' ? '' : this.data.filter,
    }).then((data) => {
      const loads = (data && data.loadRecords) || [];
      const settles = (data && data.settleRecords) || [];
      const items = [];
      loads.forEach((r) => items.push({
        key: 'load-' + r.id,
        kind: 'load',
        id: r.id,
        at: r.serverTime,
        day: dayOf(r.serverTime),
        time: timeOf(r.serverTime),
        orderNo: r.orderNo || '',
        selfBuilt: !!r.selfBuilt,
        address: r.address || r.locationText || '未填写地址',
        goods: (r.goodsList || []).map((g) => g.goodsName).join('、') || '无货物',
        pointSeq: r.pointSeq,
        // 站点记录会带站点名，没站点就是外勤记录（只记定位地址）
        stationName: r.stationName || '',
        modeLabel: r.stationName ? '站点记录 · ' + r.stationName : '外勤记录',
      }));
      settles.forEach((r) => items.push({
        key: 'settle-' + r.id,
        kind: 'settle',
        id: r.id,
        at: r.serverTime,
        day: dayOf(r.serverTime),
        time: timeOf(r.serverTime),
        orderNo: r.orderNo || '',
        totalWeight: r.totalWeight,
        address: r.address || '回场',
        stationName: r.stationName || '',
        stationLabel: r.stationName || '未记录（后台可补录）',
      }));
      items.sort((a, b) => new Date(b.at).getTime() - new Date(a.at).getTime());

      const merged = append ? this.data.groups.slice() : [];
      items.forEach((it) => {
        let g = merged.find((x) => x.day === it.day);
        if (!g) { g = { day: it.day, items: [] }; merged.push(g); }
        g.items.push(it);
      });

      const count = Math.max(loads.length, settles.length);
      this.setData({
        groups: merged,
        loading: false,
        hasMore: count >= this.data.pageSize,
      });
    }, (err) => {
      this.setData({ loading: false });
      wx.showToast({ icon: 'none', title: messageOf(err) });
    });
  },
});
