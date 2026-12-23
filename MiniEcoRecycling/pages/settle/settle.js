/**
 * 回场结算：回到分拣站后补录总重 + 回场照片，回收单置为已完成
 * ------------------------------------------------------------------
 * 一单多现场后，结算承担「收口」职责：把本趟所有现场的货物汇总核对一遍，
 * 填整车总重，选择回场分拣站（选填）。
 *
 * 分拣站不强制：回收人员没回到分拣站就不做结算，回收单保持「收运中」，
 * 由后台补录完成结单（后台回场结算必须选分拣站）。
 */
const staff = require('../../api/staff.js');
const upload = require('../../utils/upload.js');
const location = require('../../utils/location.js');
const { messageOf, isReplay } = require('../../utils/errors.js');

// 回场分拣站：type=2
const SORT_STATION_TYPE = '2';

// 距离展示：1 公里内按米，超过按公里
function formatDistance(meters) {
  const v = Number(meters);
  if (!isFinite(v) || v <= 0) return '';
  if (v < 1000) return Math.round(v) + ' 米';
  return (v / 1000).toFixed(1) + ' 公里';
}

Page({
  data: {
    orderId: '',
    orderNo: '',
    siteCount: 0,
    goodsSummary: '',
    photos: [],
    location: null,
    locationText: '尚未定位',
    locating: false,
    stations: [],
    stationLoading: false,
    stationError: '',
    selectedStationId: '',
    selectedStationName: '',
    totalWeight: '',
    remark: '',
    submitting: false,
    submitFailed: false,
    idempotencyKey: '',
  },

  onLoad(options) {
    if (!options.orderId) {
      wx.showToast({ icon: 'none', title: '未指定回收单，请从首页进入' });
    }
    this.setData({ orderId: options.orderId || '' });
    if (options.orderId) {
      this.loadOrder(options.orderId);
    }
    // 自动定位一次：既用于回场留痕，也用于给分拣站回填距离
    this.locate();
  },

  /** 拉回收单汇总：本趟收了几个现场、货物合计，供回收人员核对后再结算 */
  loadOrder(id) {
    staff.getOrder(id).then((detail) => {
      const order = (detail && detail.order) || {};
      const loads = (detail && detail.loadRecords) || [];
      const goods = loads.reduce(
        (acc, r) => acc.concat((r.goodsList || []).map((g) => g.goodsName)),
        []
      );
      this.setData({
        orderNo: order.orderNo || '',
        siteCount: loads.length,
        goodsSummary: goods.join('、'),
      });
    }, () => {
      // 拉取失败不阻断结算，后端会再校验
    });
  },

  /** 回场分拣站列表：按类型查全量，不受 5km 半径限制 */
  loadStations(loc) {
    const params = { type: SORT_STATION_TYPE };
    if (loc && loc.lat != null && loc.lng != null) {
      params.latitude = String(loc.lat);
      params.longitude = String(loc.lng);
    }
    this.setData({ stationLoading: true, stationError: '' });
    staff.stations(params).then((list) => {
      const items = (list || []).map((s) => ({
        id: String(s.id),
        name: s.name,
        address: s.address || s.region || '',
        distanceText: s.distance ? formatDistance(s.distance) : '',
      }));
      // 只有一个分拣站时自动选中，省一次点击；多个则由回收人员自己点
      let selectedId = this.data.selectedStationId;
      let selectedName = this.data.selectedStationName;
      if (!selectedId && items.length === 1) {
        selectedId = items[0].id;
        selectedName = items[0].name;
      }
      this.setData({
        stationLoading: false,
        stations: this.markSelected(items, selectedId),
        selectedStationId: selectedId,
        selectedStationName: selectedName,
      });
    }, (err) => {
      this.setData({ stationLoading: false, stationError: messageOf(err) });
    });
  },

  markSelected(items, selectedId) {
    return (items || []).map((s) => Object.assign({}, s, { selected: s.id === selectedId }));
  },

  /** 选中/再点取消分拣站（选填，取消后仍可结算） */
  selectStation(e) {
    const id = String(e.currentTarget.dataset.id);
    const next = this.data.selectedStationId === id ? '' : id;
    const hit = (this.data.stations || []).filter((s) => s.id === next)[0];
    this.setData({
      selectedStationId: next,
      selectedStationName: hit ? hit.name : '',
      stations: this.markSelected(this.data.stations, next),
    });
  },

  choosePhotos() {
    const remain = upload.MAX_COUNT - this.data.photos.length;
    upload.chooseAndUpload(remain).then((urls) => {
      if (!urls || !urls.length) return;
      this.setData({ photos: this.data.photos.concat(urls) });
    }, (err) => {
      wx.showToast({ icon: 'none', title: messageOf(err) });
    });
  },

  removePhoto(e) {
    const idx = Number(e.currentTarget.dataset.index);
    const photos = this.data.photos.slice();
    photos.splice(idx, 1);
    this.setData({ photos });
  },

  previewPhoto(e) {
    wx.previewImage({ current: e.currentTarget.dataset.url, urls: this.data.photos });
  },

  locate() {
    if (this.data.locating) return Promise.resolve(this.data.location);
    this.setData({ locating: true });
    return location.getLocationWithAddress().then((loc) => {
      this.setData({ locating: false, location: loc, locationText: location.display(loc) });
      this.loadStations(loc);
      return loc;
    }, () => {
      this.setData({ locating: false });
      return null;
    });
  },

  onWeightInput(e) { this.setData({ totalWeight: e.detail.value }); },
  onRemarkInput(e) { this.setData({ remark: e.detail.value }); },

  submit() {
    if (this.data.submitting) return;
    if (!this.data.orderId) {
      wx.showToast({ icon: 'none', title: '未指定回收单' });
      return;
    }
    const weight = String(this.data.totalWeight || '').trim();
    if (!weight || isNaN(Number(weight)) || Number(weight) <= 0) {
      wx.showToast({ icon: 'none', title: '总重必须大于 0' });
      return;
    }
    if (!this.data.photos.length) {
      wx.showToast({ icon: 'none', title: '请先上传至少一张回场照片' });
      return;
    }

    const locP = this.data.location
      ? Promise.resolve(this.data.location)
      : location.getLocationWithAddress();

    this.setData({ submitting: true });
    locP.then((loc) => {
      const payload = {
        photos: this.data.photos,
        totalWeight: weight,
        clientTime: new Date().toISOString(),
        remark: this.data.remark || undefined,
      };
      // 分拣站选填：选了就带上，站点名由后端按 id 回查
      if (this.data.selectedStationId) {
        const sid = Number(this.data.selectedStationId);
        if (isFinite(sid) && sid > 0) payload.stationId = sid;
      }
      if (loc) {
        payload.lng = loc.lng;
        payload.lat = loc.lat;
        if (loc.accuracy != null) payload.accuracy = loc.accuracy;
        if (loc.address) payload.address = loc.address;
        if (loc.district) payload.district = loc.district;
        if (loc.adcode) payload.adcode = loc.adcode;
        this.setData({ location: loc, locationText: location.display(loc) });
      }
      const key = this.data.idempotencyKey || staff.newIdempotencyKey();
      this.setData({ idempotencyKey: key });
      return staff.settle(Number(this.data.orderId), payload, key).then(
        () => this.onSuccess(),
        (err) => {
          if (isReplay(err)) { this.onSuccess(); return; }
          this.setData({ submitting: false, submitFailed: true });
          wx.showToast({ icon: 'none', title: messageOf(err) });
        }
      );
    }, () => {
      this.setData({ submitting: false });
      wx.showToast({ icon: 'none', title: '定位失败，请重试' });
    });
  },

  onSuccess() {
    this.setData({ submitting: false, submitFailed: false });
    wx.showModal({
      title: '回场结算成功',
      content: '本单已完成。若还有新的收运任务，请回首页选择回收单。',
      showCancel: false,
      confirmText: '知道了',
      success: () => {
        wx.navigateBack({
          delta: 1,
          fail() { wx.reLaunch({ url: '/pages/index/index' }); },
        });
      },
    });
  },
});
