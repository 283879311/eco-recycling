/**
 * 选择附近地址（参考美团/快递的「附近地址」选点）
 * ------------------------------------------------------------------
 * 为什么要人工选：wx.getLocation 走网络定位时误差常在 100~500 米，而逆地址
 * 解析只返回「坐标最近的那一个点位」。实测坐标偏 500 米，「强恕小区」就被
 * 解析成 426 米外的「叶榭站停车场」——回收人员看到的地址对不上眼前的楼。
 *
 * 这个页面列出周边候选，按距离由近到远混排（不按类型分组），回收人员一眼就能
 * 认出自己在哪个小区。选中后**用该 POI 自己的坐标**回填，即使 GPS 偏了
 * 几百米，落库坐标、站点匹配、距离计算都会变准——这是本页除地址之外更重要的价值。
 *
 * 入口只在已定位时出现（周边搜索必须有圆心），回填通过页面事件通道回传。
 */
const staff = require('../../api/staff.js');
const { messageOf } = require('../../utils/errors.js');

// 搜索半径（米）。比后端默认 1500 大一些：GPS 本身可能偏几百米，
// 半径小了会把「真正所在的小区」漏在圈外。后端上限 5000，超过会退回默认值。
const SEARCH_RADIUS = 3000;

// 输入停顿多久自动搜索。太短会在打字过程中连发请求，把天地图 tk 打到限流。
const SEARCH_DEBOUNCE = 600;

/** 距离展示：1 公里内按米，超过按公里 */
function formatDistance(meters) {
  const v = Number(meters);
  if (!isFinite(v) || v < 0) return '';
  if (v < 1000) return Math.round(v) + ' 米';
  return (v / 1000).toFixed(1) + ' 公里';
}

Page({
  data: {
    lng: 0,
    lat: 0,
    originText: '',
    keyword: '',
    list: [],
    loading: false,
    error: '',
    emptyHint: '附近没有找到地址，可输入关键词搜索',
  },

  onLoad(options) {
    const lng = Number(options.lng);
    const lat = Number(options.lat);
    const hasOrigin = isFinite(lng) && isFinite(lat) && lng !== 0 && lat !== 0;

    let originText = '';
    try {
      originText = decodeURIComponent(options.address || '');
    } catch (e) {
      // 地址里带 % 时 decode 会抛，原样用即可，不因为展示文本阻断整个页面
      originText = options.address || '';
    }

    this.setData({
      lng: hasOrigin ? lng : 0,
      lat: hasOrigin ? lat : 0,
      originText,
    });

    if (!hasOrigin) {
      this.setData({
        error: '没有可用的定位，无法搜索附近地址。请返回重新定位后再试。',
      });
      return;
    }
    this.search();
  },

  onUnload() {
    if (this._timer) clearTimeout(this._timer);
  },

  /**
   * 搜索。keyword 为空时后端默认搜「小区 + 停车场」合并后按距离排序，
   * 因为大件清运的回收点大多落在这两类里。
   */
  search() {
    if (!this.data.lng || !this.data.lat) return Promise.resolve();
    const kw = (this.data.keyword || '').trim();
    this.setData({ loading: true, error: '' });

    const params = { lng: this.data.lng, lat: this.data.lat, radius: SEARCH_RADIUS };
    if (kw) params.keyword = kw;

    return staff.nearbyPlaces(params).then((list) => {
      const items = (list || []).map((p, i) => ({
        // wx:key 用稳定字符串：同名不同点是常态（几家「停车场」），拼上序号防重复
        key: (p.name || 'point') + '-' + i,
        name: p.name || '',
        address: p.address || '',
        // 天地图常把 name 和 address 填成一样，这种就不重复展示第二行
        showAddress: !!p.address && p.address !== p.name,
        lng: p.lng,
        lat: p.lat,
        distance: p.distance,
        distanceText: formatDistance(p.distance),
      }));
      this.setData({
        loading: false,
        list: items,
        emptyHint: kw
          ? '附近 ' + SEARCH_RADIUS + ' 米内没有匹配「' + kw + '」的地址，换个词试试（小区名、路名或地标名）'
          : '附近没有找到地址，可输入小区名或路名搜索',
      });
    }, (err) => {
      this.setData({ loading: false, list: [], error: messageOf(err) });
    });
  },

  onKeywordInput(e) {
    this.setData({ keyword: e.detail.value });
    if (this._timer) clearTimeout(this._timer);
    this._timer = setTimeout(() => {
      this._timer = null;
      this.search();
    }, SEARCH_DEBOUNCE);
  },

  /** 键盘「搜索」键：立即搜，不等防抖 */
  onConfirmSearch() {
    if (this._timer) {
      clearTimeout(this._timer);
      this._timer = null;
    }
    this.search();
  },

  clearKeyword() {
    if (this._timer) {
      clearTimeout(this._timer);
      this._timer = null;
    }
    this.setData({ keyword: '' });
    this.search();
  },

  /** 重试（限流或网络问题时） */
  retry() {
    this.search();
  },

  /**
   * 选中一条：把 POI 回传给装车页，然后返回。
   * 回传走页面事件通道（wx.navigateTo 的 events），不用 storage——
   * storage 万一没清干净，下次进装车页会莫名回填一个旧地点。
   */
  pick(e) {
    const idx = Number(e.currentTarget.dataset.index);
    const p = this.data.list[idx];
    if (!p) return;

    try {
      const ec = this.getOpenerEventChannel();
      if (ec && ec.emit) ec.emit('picked', p);
    } catch (err) {
      // 没有 opener（例如以后从别的入口直接进入本页）时只是拿不到回填，不报错
    }

    wx.navigateBack({
      delta: 1,
      fail() {
        // 页面栈只有本页时无法返回，留在原页避免白屏
      },
    });
  },
});
