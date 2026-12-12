/** 回场结算：总重置顶且唯一必填数值 + 拍照 + 定位 + 备注，带幂等键 */
const driver = require('../../api/driver.js');
const upload = require('../../utils/upload.js');
const location = require('../../utils/location.js');
const { messageOf, isReplay } = require('../../utils/errors.js');

Page({
  data: {
    orderId: '',
    photos: [],
    location: null,
    locationText: '尚未定位',
    locating: false,
    totalWeight: '',
    remark: '',
    submitting: false,
    submitFailed: false,
    idempotencyKey: '',
  },

  onLoad(options) {
    if (!options.orderId) {
      wx.showToast({ icon: 'none', title: '未指定作业单，请从首页进入' });
    }
    this.setData({ orderId: options.orderId || '' });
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
    if (this.data.locating) return;
    this.setData({ locating: true });
    location.getLocationWithAddress().then((loc) => {
      this.setData({ locating: false, location: loc, locationText: location.display(loc) });
    });
  },

  onWeightInput(e) { this.setData({ totalWeight: e.detail.value }); },
  onRemarkInput(e) { this.setData({ remark: e.detail.value }); },

  submit() {
    if (this.data.submitting) return;
    if (!this.data.orderId) {
      wx.showToast({ icon: 'none', title: '未指定作业单' });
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
      if (loc) {
        payload.lng = loc.lng;
        payload.lat = loc.lat;
        if (loc.accuracy != null) payload.accuracy = loc.accuracy;
        if (loc.address) payload.address = loc.address;
        if (loc.district) payload.district = loc.district;
        if (loc.adcode) payload.adcode = loc.adcode;
        this.setData({ location: loc, locationText: location.display(loc) });
      }
      const key = this.data.idempotencyKey || driver.newIdempotencyKey();
      this.setData({ idempotencyKey: key });
      return driver.settle(Number(this.data.orderId), payload, key).then(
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
    wx.showToast({ title: '回场结算成功' });
    setTimeout(() => {
      wx.navigateBack({
        delta: 1,
        fail() { wx.reLaunch({ url: '/pages/index/index' }); },
      });
    }, 800);
  },
});
