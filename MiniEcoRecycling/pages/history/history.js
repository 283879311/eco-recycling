/**
 * 记录历史：按回收单分组的手风琴明细。
 * 每单一卡：默认展开最近一单，其余折叠；展开后是完整收运现场 + 回场结算，
 * 卡片最底部放一张该单的总收运轨迹图（按点位顺序连线）。
 * 数据来自 /app/staff/check-records；同单点位靠接口返回的 orderId 聚合。
 */
const staff = require('../../api/staff.js');
const { messageOf } = require('../../utils/errors.js');
const { parseImageList } = require('../../utils/media.js');

const SOURCE_TEXT = { 1: '站点记录', 2: '外勤记录' };
const SOURCE_CLASS = { 1: 'tag-admin', 2: 'tag-active' };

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

function ts(iso) {
  const t = new Date(iso).getTime();
  return isNaN(t) ? 0 : t;
}

/** 单条装车点位 → 展示用对象（完整字段，照片转绝对 URL） */
function shapePoint(r) {
  const goodsNames = (r.goodsList || []).map((g) => g && g.goodsName).filter(Boolean);
  return {
    key: 'load-' + r.id,
    id: r.id,
    pointSeq: r.pointSeq || 0,
    at: r.serverTime,
    timeText: timeOf(r.serverTime),
    address: r.address || r.locationText || '未填写地址',
    stationName: r.stationName || '',
    goods: goodsNames,
    goodsText: goodsNames.join('、'),
    photos: parseImageList(r.photos),
    remark: r.remark || '',
    sourceText: SOURCE_TEXT[r.dataSource] || '外勤记录',
    sourceClass: SOURCE_CLASS[r.dataSource] || SOURCE_CLASS[2],
    lng: r.lng || 0,
    lat: r.lat || 0,
  };
}

/** 单条回场 → 展示用对象 */
function shapeSettle(r) {
  const net = r.netWeight != null ? r.netWeight : r.totalWeight;
  const grossText = r.grossWeight != null ? r.grossWeight + ' kg' : '—';
  const plateTareText = r.plateNo
    ? r.plateNo + (r.tareWeight != null ? '（自重 ' + r.tareWeight + ' kg）' : '')
    : '—';
  return {
    key: 'settle-' + r.id,
    id: r.id,
    at: r.serverTime,
    timeText: timeOf(r.serverTime),
    stationName: r.stationName || '',
    totalWeight: r.totalWeight,
    grossWeightText: grossText,
    plateTareText,
    netWeightText: net == null ? '—' : net + ' kg',
    address: r.address || '回场',
    photos: parseImageList(r.photos),
    remark: r.remark || '',
    sourceText: SOURCE_TEXT[r.dataSource] || '外勤记录',
    sourceClass: SOURCE_CLASS[r.dataSource] || SOURCE_CLASS[2],
    lng: r.lng || 0,
    lat: r.lat || 0,
  };
}

/** 汇总一个订单：点位数、最新时间、总收运轨迹图（GCJ-02 直接用，不转换） */
function refreshOrder(o) {
  o.points.sort((a, b) => (a.pointSeq || 0) - (b.pointSeq || 0));
  const times = o.points.map((p) => ts(p.at));
  if (o.settle) times.push(ts(o.settle.at));
  o.latestAt = times.length ? Math.max.apply(null, times) : 0;
  o.latestText = o.latestAt ? dayOf(new Date(o.latestAt).toISOString()) + ' ' + timeOf(new Date(o.latestAt).toISOString()) : '';
  o.pointCount = o.points.length;

  const coords = [];
  o.points.forEach((p) => {
    if (p.lng && p.lat) coords.push({ lng: p.lng, lat: p.lat, label: String(p.pointSeq || coords.length + 1), settle: false });
  });
  if (o.settle && o.settle.lng && o.settle.lat) {
    coords.push({ lng: o.settle.lng, lat: o.settle.lat, label: '回', settle: true });
  }
  const points = coords.map((p) => ({ longitude: p.lng, latitude: p.lat }));
  const markers = coords.map((p, i) => ({
    id: i + 1,
    longitude: p.lng,
    latitude: p.lat,
    callout: {
      content: p.label,
      color: '#ffffff',
      bgColor: p.settle ? '#b45309' : '#0f766e',
      padding: 6,
      borderRadius: 8,
      display: 'ALWAYS',
    },
  }));
  o.trace = {
    hasPoints: coords.length > 0,
    first: points[0] || null,
    markers,
    points,
    polyline: points.length > 1 ? [{ points, color: '#0f766ecc', width: 4 }] : [],
  };
  return o;
}

/** 把一批记录聚成订单卡（未排序、未设展开态） */
function ordersFrom(loads, settles) {
  const map = {};
  const pick = (r) => {
    const id = r.orderId || 0;
    const key = id ? 'o' + id : 'x-' + (r.orderNo || r.id);
    if (!map[key]) {
      map[key] = {
        key,
        orderId: id,
        orderNo: r.orderNo || '',
        staffName: r.staffName || '',
        goodsDesc: r.goodsDesc || '',
        selfBuilt: !!r.selfBuilt,
        points: [],
        settle: null,
        expanded: false,
      };
    }
    return map[key];
  };
  loads.forEach((r) => pick(r).points.push(shapePoint(r)));
  settles.forEach((r) => {
    const o = pick(r);
    if (!o.settle) o.settle = shapeSettle(r);
  });
  return Object.keys(map).map((k) => refreshOrder(map[k]));
}

Page({
  data: {
    orders: [],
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

  /** 点订单卡头：展开/折叠 */
  toggleOrder(e) {
    const key = e.currentTarget.dataset.key;
    const orders = this.data.orders.slice();
    const o = orders.find((x) => x.key === key);
    if (!o) return;
    o.expanded = !o.expanded;
    this.setData({ orders });
  },

  /** 现场/回场照片预览 */
  previewPhoto(e) {
    const { key, pi, idx } = e.currentTarget.dataset;
    const o = this.data.orders.find((x) => x.key === key);
    if (!o) return;
    const pics = String(pi) === 's'
      ? (o.settle ? o.settle.photos : [])
      : (o.points[Number(pi)] ? o.points[Number(pi)].photos : []);
    if (!pics || !pics.length) return;
    wx.previewImage({ urls: pics, current: pics[Number(idx)] || pics[0] });
  },

  noop() {},

  setFilter(e) {
    this.setData({ filter: e.currentTarget.dataset.filter, page: 1 });
    this.load();
  },

  load(append) {
    if (this.data.loading) return Promise.resolve();
    this.setData({ loading: true });
    return staff.checkRecords({
      page: this.data.page,
      pageSize: this.data.pageSize,
      type: this.data.filter === 'all' ? '' : this.data.filter,
    }).then((data) => {
      const loads = (data && data.loadRecords) || [];
      const settles = (data && data.settleRecords) || [];
      const fresh = ordersFrom(loads, settles);
      let orders;

      if (append && this.data.orders.length) {
        // 追加：合并到已有订单（同单可能跨页），保留展开态
        orders = this.data.orders.slice();
        fresh.forEach((f) => {
          const exist = orders.find((o) => o.key === f.key);
          if (!exist) {
            orders.push(f);
            return;
          }
          const seen = {};
          exist.points.forEach((p) => { seen[p.key] = 1; });
          f.points.forEach((p) => { if (!seen[p.key]) exist.points.push(p); });
          if (!exist.settle && f.settle) exist.settle = f.settle;
          if (!exist.orderNo && f.orderNo) exist.orderNo = f.orderNo;
          if (!exist.staffName && f.staffName) exist.staffName = f.staffName;
          if (!exist.goodsDesc && f.goodsDesc) exist.goodsDesc = f.goodsDesc;
          refreshOrder(exist);
        });
        orders.sort((a, b) => b.latestAt - a.latestAt);
      } else {
        orders = fresh;
        orders.sort((a, b) => b.latestAt - a.latestAt);
        // 最近一单默认展开
        if (orders.length) orders[0].expanded = true;
      }

      const count = Math.max(loads.length, settles.length);
      this.setData({
        orders,
        loading: false,
        hasMore: count >= this.data.pageSize,
      });
    }, (err) => {
      this.setData({ loading: false });
      wx.showToast({ icon: 'none', title: messageOf(err) });
    });
  },
});
