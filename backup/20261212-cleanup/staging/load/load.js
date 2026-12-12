/** 装车打卡：拍照 + 定位 + 货物清单；先传图后打卡，带幂等键 */
const driver = require('../../api/driver.js');
const upload = require('../../utils/upload.js');
const location = require('../../utils/location.js');
const { messageOf, isReplay } = require('../../utils/errors.js');

function emptyGoods() { return { goodsName: '', categoryIndex: -1, categoryId: null }; }

// 站点类型文案，与后台/官方文档口径一致：1流动回收站 2分拣站 3回收站
const STATION_TYPE_TEXT = { 1: '流动回收站', 2: '分拣站', 3: '回收站' };

// 附近站点搜索半径（米），与官方接口文档 distance 缺省值一致
const NEARBY_DISTANCE = 5000;

// 自动选中最近站点的距离上限（米）：更远说明司机大概率不在站点旁，不自动填，
// 仍由司机在列表里手点（列表本身仍展示 5000 米内的全部候选）
const AUTO_SELECT_MAX_M = 3000;

// 距离展示：1 公里内按米，超过按公里
function formatDistance(meters) {
  const v = Number(meters);
  if (!isFinite(v) || v < 0) return '';
  if (v < 1000) return Math.round(v) + ' 米';
  return (v / 1000).toFixed(1) + ' 公里';
}

Page({
  data: {
    orderId: '',
    orderNo: '',
    photos: [],
    location: null,
    locationText: '尚未定位',
    locating: false,
    nearbyList: [],
    nearbyLoading: false,
    nearbyError: '',
    nearbyDistance: NEARBY_DISTANCE,
    selectedStationId: '',
    autoSelected: false,
    goodsList: [emptyGoods()],
    categoryOptions: [],
    categoryLabels: [],
    remark: '',
    submitting: false,
    submitFailed: false,
    idempotencyKey: '',
  },

  onLoad(options) {
    this.setData({ orderId: options.orderId || '' });
    this.loadCategories();
  },

  loadCategories() {
    driver.goodsCategories().then((list) => {
      const options = (list || []).map((c) => ({
        label: c.dictLabel,
        value: Number(c.dictCode),
      }));
      this.setData({
        categoryOptions: options,
        categoryLabels: options.map((o) => o.label),
      });
    }, (err) => {
      wx.showToast({ icon: 'none', title: messageOf(err) });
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
    const url = e.currentTarget.dataset.url;
    wx.previewImage({ current: url, urls: this.data.photos });
  },

  locate() {
    if (this.data.locating) return;
    this.setData({ locating: true });
    location.getLocationWithAddress().then((loc) => {
      this.setData({
        locating: false,
        location: loc,
        locationText: location.display(loc),
      });
      // 定位成功后才查附近站点：没有坐标就无从查起
      this.fetchNearby(loc);
    });
  },

  /** 拉取附近站点（对齐官方接口 /address/get_station_by_latlng） */
  fetchNearby(loc) {
    if (!loc || loc.lat == null || loc.lng == null) return;
    this.setData({ nearbyLoading: true, nearbyError: '' });
    driver.nearbyStations({
      latitude: String(loc.lat),
      longitude: String(loc.lng),
      distance: String(this.data.nearbyDistance),
    }).then((list) => {
      const items = (list || []).map((s) => {
        const type = String(s.type);
        return {
          id: String(s.id),
          name: s.name,
          type: type,
          typeText: STATION_TYPE_TEXT[type] || '站点',
          distance: s.distance,
          distanceText: formatDistance(s.distance),
        };
      });
      // 自动选中最近站点：司机未手动选过、且最近的站点在 3 公里内才自动填；
      // 已手动选中的不覆盖，选中后仍可点击其他站点更换或再点一次取消
      let selectedId = this.data.selectedStationId;
      let auto = false;
      if (!selectedId && items.length > 0) {
        const nearest = Number(items[0].distance);
        if (isFinite(nearest) && nearest <= AUTO_SELECT_MAX_M) {
          selectedId = items[0].id;
          auto = true;
        }
      }
      this.setData({
        nearbyLoading: false,
        nearbyList: this.markSelected(items, selectedId),
        selectedStationId: selectedId,
        autoSelected: auto,
      });
    }, (err) => {
      this.setData({ nearbyLoading: false, nearbyError: messageOf(err) });
    });
  },

  /** 标记选中的站点（列表与选中状态分开存，渲染时不再做表达式比较） */
  markSelected(items, selectedId) {
    return (items || []).map((s) => ({
      id: s.id,
      name: s.name,
      type: s.type,
      typeText: s.typeText,
      distance: s.distance,
      distanceText: s.distanceText,
      selected: s.id === selectedId,
    }));
  },

  /** 选中/取消选中一个附近站点（手动操作后不再算「自动选中」） */
  selectStation(e) {
    const id = String(e.currentTarget.dataset.id);
    const next = this.data.selectedStationId === id ? '' : id;
    this.setData({
      selectedStationId: next,
      autoSelected: false,
      nearbyList: this.markSelected(this.data.nearbyList, next),
    });
  },

  onGoodsNameInput(e) {
    const idx = Number(e.currentTarget.dataset.index);
    const key = 'goodsList[' + idx + '].goodsName';
    this.setData({ [key]: e.detail.value });
  },

  onCategoryChange(e) {
    const idx = Number(e.currentTarget.dataset.index);
    const ci = Number(e.detail.value);
    const opt = this.data.categoryOptions[ci];
    this.setData({
      ['goodsList[' + idx + '].categoryIndex']: ci,
      ['goodsList[' + idx + '].categoryId']: opt ? opt.value : null,
    });
  },

  addGoods() {
    this.setData({ goodsList: this.data.goodsList.concat([emptyGoods()]) });
  },

  removeGoods(e) {
    const idx = Number(e.currentTarget.dataset.index);
    if (this.data.goodsList.length === 1) {
      wx.showToast({ icon: 'none', title: '至少保留一行货物' });
      return;
    }
    const goodsList = this.data.goodsList.slice();
    goodsList.splice(idx, 1);
    this.setData({ goodsList });
  },

  onRemarkInput(e) { this.setData({ remark: e.detail.value }); },

  submit() {
    if (this.data.submitting) return;
    const goods = (this.data.goodsList || []).map((g) => ({
      goodsName: (g.goodsName || '').trim(),
      categoryId: g.categoryId || null,
    }));
    if (!goods.length || goods.some((g) => !g.goodsName)) {
      wx.showToast({ icon: 'none', title: '请至少填写一项货物且货名必填' });
      return;
    }
    if (!this.data.photos.length) {
      wx.showToast({ icon: 'none', title: '请先上传至少一张现场照片' });
      return;
    }
    // 提交时补一次定位（已有定位直接复用）；定位失败仍允许提交，坐标留空
    const locP = this.data.location
      ? Promise.resolve(this.data.location)
      : location.getLocationWithAddress();

    this.setData({ submitting: true });
    locP.then((loc) => {
      const payload = {
        photos: this.data.photos,
        goodsList: goods,
        clientTime: new Date().toISOString(),
        remark: this.data.remark || undefined,
      };
      if (this.data.orderId) payload.orderId = Number(this.data.orderId);
      // 选中的附近站点随打卡一起提交，站点名由后端按 id 回查写入
      const sel = (this.data.nearbyList || []).filter((s) => s.id === this.data.selectedStationId)[0];
      if (sel) {
        const sid = Number(sel.id);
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
      // 同一次点击复用幂等键；失败后点「重试」仍用同一键
      const key = this.data.idempotencyKey || driver.newIdempotencyKey();
      this.setData({ idempotencyKey: key });
      return driver.load(payload, key).then((resp) => this.onSuccess(resp), (err) => {
        if (isReplay(err)) { this.onSuccess({}); return; }
        this.setData({ submitting: false, submitFailed: true });
        wx.showToast({ icon: 'none', title: messageOf(err) });
      });
    }, () => {
      this.setData({ submitting: false });
      wx.showToast({ icon: 'none', title: messageOf(new Error('定位失败，请重试')) });
    });
  },

  onSuccess(resp) {
    this.setData({ submitting: false, submitFailed: false });
    wx.showToast({ title: '装车打卡成功' });
    setTimeout(() => {
      wx.navigateBack({
        delta: 1,
        fail() { wx.reLaunch({ url: '/pages/index/index' }); },
      });
    }, 800);
  },
});
