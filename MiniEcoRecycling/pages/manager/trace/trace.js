/**
 * 回收明细（管理视图，只读）
 * ------------------------------------------------------------------
 * 数据来自 /app/staff/manage/orders/:id（复用后台 AdminService.Trace）。
 * 范围校验在服务端：越权单直接 403「该回收单不在你管理的站点范围内」，
 * 前端不做任何范围推断，只负责展示与错误提示。
 *
 * 展示顺序按业务时序：单据概要 → 各次收运现场 → 回场结算。
 * 与后台的「时间线」相比这里按点位分组，现场照片与货物不会串到别的点位。
 */
const staff = require('../../../api/staff.js');
const { getToken } = require('../../../utils/request.js');
const { messageOf } = require('../../../utils/errors.js');
const { fmtKg, fmtTime, fmtFullTime } = require('../../../utils/format.js');
const { parseImageList } = require('../../../utils/media.js');

const STATUS_TEXT = { 10: '待装车', 20: '收运中', 30: '已完成', 90: '已取消' };
const STATUS_CLASS = { 30: 'tag-done', 20: 'tag-active', 10: 'tag-wait', 90: 'tag-off' };
const SOURCE_TEXT = { 1: '站点记录', 2: '外勤记录' };

/** 货物名去重（同一现场重复录入同一货名没有展示意义，还会撞 wx:key） */
function uniqGoods(list) {
  const out = [];
  (list || []).forEach((g) => {
    const name = g && g.goodsName;
    if (name && out.indexOf(name) === -1) out.push(name);
  });
  return out;
}

Page({
  data: {
    id: 0,
    loading: true,
    errText: '',
    detail: null,
    notFound: false,
  },

  onLoad(options) {
    if (!getToken()) {
      wx.reLaunch({ url: '/pages/index/index' });
      return;
    }
    const id = Number((options && options.id) || 0);
    if (!id) {
      this.setData({ loading: false, notFound: true, errText: '缺少单据编号' });
      return;
    }
    this.setData({ id });
    this.load();
  },

  onPullDownRefresh() {
    this.load().then(
      () => wx.stopPullDownRefresh(),
      () => wx.stopPullDownRefresh()
    );
  },

  load() {
    if (!this.data.id) return Promise.resolve();
    this.setData({ loading: true, errText: '' });
    return staff.manageOrderDetail(this.data.id).then(
      (d) => {
        this.setData({ loading: false, detail: this.shape(d || {}) });
      },
      (err) => {
        this.setData({ loading: false });
        if (err && (err.code === 401 || err.status === 401)) {
          wx.reLaunch({ url: '/pages/index/index' });
          return;
        }
        const text = messageOf(err);
        this.setData({ errText: text });
        if (err && err.code === 403) {
          // 越权单：留在本页没有意义，退回列表
          setTimeout(() => {
            const pages = getCurrentPages();
            if (pages.length > 1) wx.navigateBack();
            else wx.redirectTo({ url: '/pages/manager/orders/orders' });
          }, 1500);
        }
      }
    );
  },

  /** 把接口原始结构转成模板直接可用的形态 */
  shape(d) {
    const order = d.order || {};
    const loads = (d.loads || []).slice().sort((a, b) => (a.pointSeq || 0) - (b.pointSeq || 0));

    // 收运轨迹：库里坐标是 GCJ-02，微信 map 组件直接接受，不需要转换。
    // 点位按 pointSeq 连线；回场点单独放到末尾（用「回」标注），避免与收运点位混淆。
    const coords = [];
    loads.forEach((l, i) => {
      if (l.lng && l.lat) {
        coords.push({ lng: l.lng, lat: l.lat, label: String(l.pointSeq || i + 1) });
      }
    });
    if (d.settle && d.settle.lng && d.settle.lat) {
      coords.push({ lng: d.settle.lng, lat: d.settle.lat, label: '回' });
    }
    const mapMarkers = coords.map((p, i) => ({
      id: i + 1,
      longitude: p.lng,
      latitude: p.lat,
      callout: {
        content: p.label,
        color: '#ffffff',
        bgColor: '#0f766e',
        padding: 6,
        borderRadius: 8,
        display: 'ALWAYS',
      },
    }));
    const mapPoints = coords.map((p) => ({ longitude: p.lng, latitude: p.lat }));
    const mapPolyline = coords.length > 1
      ? [{ points: mapPoints, color: '#0f766ecc', width: 4 }]
      : [];
    const mapCenter = coords.length
      ? { longitude: coords[0].lng, latitude: coords[0].lat }
      : null;

    let photoTotal = 0;
    const points = loads.map((l, i) => {
      const photos = parseImageList(l.photos);
      photoTotal += photos.length;
      return {
        id: l.id || 'p' + i,
        seq: l.pointSeq || i + 1,
        stationName: l.stationName || '',
        address: l.address || '',
        timeText: fmtTime(l.serverTime || l.createdAt),
        sourceText: l.dataSource === 1 ? '后台补录' : '回收人员打卡',
        sourceClass: l.dataSource === 1 ? 'tag-admin' : 'tag-active',
        goods: uniqGoods(l.goodsList),
        photos,
        remark: l.remark || '',
      };
    });

    let settle = null;
    if (d.settle) {
      const photos = parseImageList(d.settle.photos);
      photoTotal += photos.length;
      const sNet = d.settle.netWeight != null ? d.settle.netWeight : d.settle.totalWeight;
      settle = {
        stationName: d.settle.stationName || '',
        weightText: sNet == null ? '—' : fmtKg(sNet),
        grossWeightText: d.settle.grossWeight != null ? fmtKg(d.settle.grossWeight) : '—',
        plateTareText: d.settle.plateNo
          ? d.settle.plateNo + (d.settle.tareWeight != null ? '（自重 ' + d.settle.tareWeight + ' kg）' : '')
          : '—',
        timeText: fmtTime(d.settle.serverTime || d.settle.createdAt),
        sourceText: d.settle.dataSource === 1 ? '后台补录' : '回收人员打卡',
        photos,
        remark: d.settle.remark || '',
      };
    }

    // 总毛重 → 车牌号（自重量） → 货物净重；无拆分字段时回退原 total_weight
    const gross = order.grossWeight != null ? order.grossWeight : null;
    const tare = order.tareWeightSnapshot != null ? order.tareWeightSnapshot : null;
    const plate = order.plateNoSnapshot || '';
    const net = order.netWeight != null
      ? order.netWeight
      : (d.settle && d.settle.netWeight != null ? d.settle.netWeight : (d.settle && d.settle.totalWeight != null ? d.settle.totalWeight : order.totalWeight));

    return {
      orderNo: order.orderNo || '',
      statusText: STATUS_TEXT[order.status] || '未知',
      statusClass: STATUS_CLASS[order.status] || '',
      status: order.status,
      sourceText: SOURCE_TEXT[order.source] || '未记录',
      staffName: d.staffName || '',
      createdText: fmtFullTime(order.createdAt),
      appointText: order.appointTime ? fmtFullTime(order.appointTime) : '',
      regionText: order.regionName || '',
      planAddress: order.planAddress || '',
      remark: order.remark || '',
      grossWeightText: gross == null ? '—' : fmtKg(gross),
      plateTareText: plate ? plate + (tare != null ? '（自重 ' + tare + ' kg）' : '') : '—',
      netWeightText: net == null ? '—' : fmtKg(net),
      weightText: net == null ? '—' : fmtKg(net),
      pointCount: points.length,
      photoTotal,
      hasMap: coords.length > 0,
      mapCenter,
      mapMarkers,
      mapPoints,
      mapPolyline,
      points,
      settle,
    };
  },

  /** 图片预览：group 用点位下标（p0/p1…），settle 单独一组 */
  previewPhoto(e) {
    const detail = this.data.detail;
    if (!detail) return;
    const group = String(e.currentTarget.dataset.group || '');
    const idx = Number(e.currentTarget.dataset.idx) || 0;
    let urls = [];
    if (group === 'settle') {
      urls = (detail.settle && detail.settle.photos) || [];
    } else {
      const n = Number(group.replace('p', ''));
      const point = detail.points[n];
      urls = (point && point.photos) || [];
    }
    if (!urls.length) return;
    wx.previewImage({ urls, current: urls[idx] || urls[0] });
  },

  goList() {
    const pages = getCurrentPages();
    if (pages.length > 1) wx.navigateBack();
    else wx.redirectTo({ url: '/pages/manager/orders/orders' });
  },

  retry() {
    this.load();
  },
});
