/** 装车打卡：拍照 + 定位 + 货物清单；先传图后打卡，带幂等键 */
const driver = require('../../api/driver.js');
const upload = require('../../utils/upload.js');
const location = require('../../utils/location.js');
const { messageOf, isReplay } = require('../../utils/errors.js');

function emptyGoods() { return { goodsName: '', categoryIndex: -1, categoryId: null }; }

Page({
  data: {
    orderId: '',
    orderNo: '',
    photos: [],
    location: null,
    locationText: '尚未定位',
    locating: false,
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
