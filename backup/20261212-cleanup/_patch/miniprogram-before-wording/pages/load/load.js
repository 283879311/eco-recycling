/**
 * 装车打卡：一个收运现场 = 一次打卡
 * ------------------------------------------------------------------
 * 一单多现场：每次提交新增一条点位记录（point_seq 自增），司机可对同一作业单
 * 反复进入本页，逐处补充现场信息。
 *
 * 打卡方式对齐「钉钉打卡」口径：
 *   - 附近有站点且司机选中 → 站点打卡，记录带 stationId；
 *   - 没匹配到站点 → 外勤打卡，只记定位地址与坐标。
 *   站点选填，不选也能提交，后台按员工归属站点兜底。
 *
 * 流程：拍照 → 定位（自动一次，可手动刷新）→ 确认/选择站点 → 填货物 → 提交（带幂等键）
 */
const driver = require('../../api/driver.js');
const upload = require('../../utils/upload.js');
const location = require('../../utils/location.js');
const { messageOf, isReplay } = require('../../utils/errors.js');

function emptyGoods() { return { goodsName: '', categoryIndex: -1, categoryId: null }; }

// 站点类型文案，与后台/官方文档口径一致：1流动回收站 2分拣站 3回收站
const STATION_TYPE_TEXT = { 1: '流动回收站', 2: '分拣站', 3: '回收站' };

// 分拣站是回场点，不作为收运现场，装车时从候选里排除
const SORT_STATION_TYPE = '2';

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

// 坐标文本：逆地址解析不可用时的兜底地址，避免后台「收运地址」列空白
function coordText(loc) {
  if (!loc || loc.lng == null || loc.lat == null) return '';
  return Number(loc.lng).toFixed(6) + ', ' + Number(loc.lat).toFixed(6);
}

Page({
  data: {
    orderId: '',
    orderNo: '',
    sites: [],
    siteCount: 0,
    sitesExpanded: false,
    nextSeq: 1,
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
    checkMode: 'field',
    checkModeText: '外勤打卡 · 尚未定位',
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
    // 订单进度统一放在 onShow 里拉（首次进入 onShow 紧随 onLoad），避免重复请求
    // 进页面先自动定位一次，司机多数情况下已经到了现场，省一次点击
    this.locate();
  },

  onShow() {
    // 从别的页面返回时刷新订单进度（例如刚在后台补录过现场）
    if (this.data.orderId && !this.data.submitting) {
      this.loadOrder(this.data.orderId);
    }
  },

  /** 拉作业单：拿到单号与本趟已收现场，用于展示进度与「第 N 点位」 */
  loadOrder(id) {
    driver.getOrder(id).then((detail) => {
      const order = (detail && detail.order) || {};
      const loads = (detail && detail.loadRecords) || [];
      const sites = loads.map((r, i) => {
        const goods = (r.goodsList || []).map((g) => g.goodsName).join('、');
        return {
          key: 'site-' + (r.id || i),
          seq: r.pointSeq || i + 1,
          stationName: r.stationName || '',
          address: r.address || '未记录地址',
          goods: goods || '无货物',
          photoCount: (r.photos || []).length,
        };
      });
      this.setData({
        orderNo: order.orderNo || '',
        sites,
        siteCount: loads.length,
        nextSeq: loads.length + 1,
      });
    }, () => {
      // 单据拉取失败不阻断打卡：提交时后端还会校验归属与状态
    });
  },

  /** 展开/收起本趟已收现场明细，避免长列表挡住提交按钮 */
  toggleSites() {
    this.setData({ sitesExpanded: !this.data.sitesExpanded });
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
      this.updateCheckMode();
      // 定位成功后才查附近站点：没有坐标就无从查起
      this.fetchNearby(loc);
    }, () => {
      this.setData({ locating: false });
      this.updateCheckMode();
    });
  },

  /** 拉取附近站点（对齐官方接口 /address/get_station_by_latlng），排除分拣站 */
  fetchNearby(loc) {
    if (!loc || loc.lat == null || loc.lng == null) return;
    this.setData({ nearbyLoading: true, nearbyError: '' });
    driver.nearbyStations({
      latitude: String(loc.lat),
      longitude: String(loc.lng),
      distance: String(this.data.nearbyDistance),
    }).then((list) => {
      const items = (list || [])
        .filter((s) => String(s.type) !== SORT_STATION_TYPE)
        .map((s) => {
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
      this.updateCheckMode();
    }, (err) => {
      this.setData({ nearbyLoading: false, nearbyError: messageOf(err) });
      this.updateCheckMode();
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
    this.updateCheckMode();
  },

  /** 打卡方式提示：有站点显示站点打卡，否则显示外勤打卡 + 定位地址 */
  updateCheckMode() {
    const sel = (this.data.nearbyList || []).filter((s) => s.id === this.data.selectedStationId)[0];
    const loc = this.data.location;
    if (sel) {
      this.setData({ checkMode: 'station', checkModeText: '站点打卡 · ' + sel.name });
      return;
    }
    if (loc && loc.address) {
      this.setData({ checkMode: 'field', checkModeText: '外勤打卡 · ' + loc.address });
      return;
    }
    if (loc && loc.lng != null && loc.lat != null) {
      const coord = Number(loc.lng).toFixed(6) + ', ' + Number(loc.lat).toFixed(6);
      this.setData({ checkMode: 'field', checkModeText: '外勤打卡 · ' + coord });
      return;
    }
    this.setData({ checkMode: 'field', checkModeText: '外勤打卡 · 尚未定位' });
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
      // 选中的附近站点随打卡一起提交，站点名由后端按 id 回查写入；
      // 未选站点 = 外勤打卡，只带定位地址
      const sel = (this.data.nearbyList || []).filter((s) => s.id === this.data.selectedStationId)[0];
      if (sel) {
        const sid = Number(sel.id);
        if (isFinite(sid) && sid > 0) payload.stationId = sid;
      }
      if (loc) {
        payload.lng = loc.lng;
        payload.lat = loc.lat;
        if (loc.accuracy != null) payload.accuracy = loc.accuracy;
        // 逆地址解析依赖腾讯 LBS Key：没配置或没返回时依次回退「站点名 → 坐标」，
        // 否则后台「收运地址」列会是空的
        const addrText = loc.address || (sel ? sel.name : '') || coordText(loc);
        if (addrText) payload.address = addrText;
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
      wx.showToast({ icon: 'none', title: '定位失败，请重试' });
    });
  },

  onSuccess(resp) {
    const seq = (resp && resp.pointSeq) || this.data.nextSeq;
    this.setData({ submitting: false, submitFailed: false });
    wx.showModal({
      title: '打卡成功',
      content: '已记录第 ' + seq + ' 个收运现场。还有下一处就回首页点「继续添加收运现场」。',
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
