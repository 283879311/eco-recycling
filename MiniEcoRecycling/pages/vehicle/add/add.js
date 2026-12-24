/**
 * 新增车辆
 * ------------------------------------------------------------------
 * 所有审核通过的回收员（及管理角色）都可新增车辆；车牌唯一、新增后不可改。
 * 照片最多 2 张，单张压缩到 500KB 以内后走专用上传接口；
 * 保存成功后通过 eventChannel 把新车辆回传给打开本页的页面（装车页选车用）。
 */
const staff = require('../../../api/staff.js');
const vehicleUpload = require('../../../utils/vehicle-upload.js');
const { messageOf } = require('../../../utils/errors.js');

Page({
  data: {
    plateNo: '',
    tareWeight: '',
    remark: '',
    photos: [],
    maxCount: vehicleUpload.MAX_COUNT,
    uploading: false,
    submitting: false,
  },

  onPlateInput(e) {
    this.setData({ plateNo: e.detail.value || '' });
  },

  onTareInput(e) {
    this.setData({ tareWeight: e.detail.value || '' });
  },

  onRemarkInput(e) {
    this.setData({ remark: e.detail.value || '' });
  },

  choosePhotos() {
    if (this.data.uploading) return;
    const remain = this.data.maxCount - this.data.photos.length;
    if (remain <= 0) {
      wx.showToast({ icon: 'none', title: '最多上传 ' + this.data.maxCount + ' 张照片' });
      return;
    }
    this.setData({ uploading: true });
    vehicleUpload.chooseAndUpload(remain).then(
      (urls) => {
        if (urls && urls.length) {
          const photos = this.data.photos.concat(urls).slice(0, this.data.maxCount);
          this.setData({ uploading: false, photos });
          return;
        }
        this.setData({ uploading: false });
      },
      (err) => {
        this.setData({ uploading: false });
        wx.showToast({ icon: 'none', title: messageOf(err, '上传失败') });
      }
    );
  },

  previewPhoto(e) {
    const url = e.currentTarget.dataset.url;
    if (url) {
      wx.previewImage({ current: url, urls: this.data.photos });
    }
  },

  removePhoto(e) {
    const idx = Number(e.currentTarget.dataset.index);
    const photos = this.data.photos.slice();
    photos.splice(idx, 1);
    this.setData({ photos });
  },

  submit() {
    if (this.data.submitting) return;
    if (this.data.uploading) {
      wx.showToast({ icon: 'none', title: '照片上传中，请稍候' });
      return;
    }
    const plateNo = (this.data.plateNo || '').trim();
    const tareRaw = String(this.data.tareWeight || '').trim();
    const tare = Number(tareRaw);
    if (!plateNo) {
      wx.showToast({ icon: 'none', title: '请填写车牌号' });
      return;
    }
    if (!tareRaw || !isFinite(tare) || tare <= 0) {
      wx.showToast({ icon: 'none', title: '请填写正确的车辆自重' });
      return;
    }

    this.setData({ submitting: true });
    staff
      .addVehicle({
        plateNo,
        tareWeight: tare,
        photos: this.data.photos,
        remark: (this.data.remark || '').trim(),
      })
      .then(
        (item) => {
          this.setData({ submitting: false });
          wx.showToast({ icon: 'success', title: '车辆已新增', duration: 800 });
          const channel =
            typeof this.getOpenerEventChannel === 'function' ? this.getOpenerEventChannel() : null;
          if (channel && channel.emit) {
            channel.emit('vehicleAdded', item || {});
          }
          setTimeout(() => {
            const pages = getCurrentPages();
            if (pages.length > 1) {
              wx.navigateBack();
            } else {
              wx.reLaunch({ url: '/pages/workbench/workbench' });
            }
          }, 500);
        },
        (err) => {
          this.setData({ submitting: false });
          wx.showToast({ icon: 'none', title: messageOf(err, '新增车辆失败') });
        }
      );
  },
});
