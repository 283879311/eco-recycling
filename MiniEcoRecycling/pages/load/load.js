/**
 * 装车记录：一个收运现场 = 一次记录
 * ------------------------------------------------------------------
 * 一单多现场：每次提交新增一条点位记录（point_seq 自增），回收人员可对同一回收单
 * 反复进入本页，逐处补充现场信息。
 *
 * 记录方式对齐「钉钉考勤」口径：
 *   - 附近有站点且回收人员选中 → 站点记录，记录带 stationId；
 *   - 没匹配到站点 → 外勤记录，只记定位地址与坐标。
 *   站点选填，不选也能提交，后台按员工归属站点兜底。
 *
 * 流程：拍照 → 定位（自动一次，可手动刷新）→ 确认/选择站点 → 填货物 → 提交（带幂等键）
 */
const staff = require('../../api/staff.js');
const upload = require('../../utils/upload.js');
const location = require('../../utils/location.js');
const { messageOf, isReplay } = require('../../utils/errors.js');

// 上次选中的车辆：跨趟次记住，下次进装车页自动预选，省去每次重选
const LAST_VEHICLE_KEY = 'lastVehicleId';

function emptyGoods() { return { goodsName: '', categoryIndex: -1, categoryId: null }; }

/**
 * 把扁平分类列表按 pid/lev 组装成「父级分组 + 子项选项」：
 * 组标题即父级名，组内只列子项（无子项时父级自身作为唯一选项），选项文字显示纯子名。
 * 每项带 ci（categoryOptions 下标），点选时直接按 ci 回填，不再二次查找。
 */
function buildCategoryGroups(options) {
  const byPid = {};
  const parents = [];
  options.forEach((o, ci) => {
    const item = Object.assign({}, o, { ci });
    if (Number(o.lev) > 1 && Number(o.pid) > 0) {
      const key = String(Number(o.pid));
      (byPid[key] = byPid[key] || []).push(item);
    } else {
      parents.push(item);
    }
  });
  const toOption = (o) => ({
    ci: o.ci,
    value: o.value,
    name: o.name,
    label: o.label,
    lev: Number(o.lev) || 1,
    selected: false,
  });
  const groups = parents.map((p) => {
    const children = byPid[String(p.value)] || [];
    return {
      id: String(p.value),
      name: p.name,
      // 组标题已是父级名，组内只列子项，避免出现「电器 → 电器」的重复；
      // 没有子项的父级本身作为唯一可选值保留，避免漏选
      items: (children.length ? children : [p]).map(toOption),
    };
  });
  // 父级不在启用列表里的孤立子项兜底一个分组，避免漏选
  const known = {};
  parents.forEach((p) => { known[String(p.value)] = true; });
  const orphans = [];
  Object.keys(byPid).forEach((pid) => { if (!known[pid]) orphans.push.apply(orphans, byPid[pid]); });
  if (orphans.length) groups.push({ id: '__other__', name: '其他分类', items: orphans.map(toOption) });
  return groups;
}

// 站点类型文案，与后台/官方文档口径一致：1流动回收站 2分拣站 3回收站
const STATION_TYPE_TEXT = { 1: '流动回收站', 2: '分拣站', 3: '回收站' };

// 分拣站是回场点，不作为收运现场，装车时从候选里排除
const SORT_STATION_TYPE = '2';

// 附近站点搜索半径（米），与官方接口文档 distance 缺省值一致
const NEARBY_DISTANCE = 5000;

// 自动选中最近站点的距离上限（米）：更远说明回收人员大概率不在站点旁，不自动填，
// 仍由回收人员在列表里手点（列表本身仍展示 5000 米内的全部候选）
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
    // 地址是否由回收人员在「选择附近地址」里手动挑选。手动选的用 POI 自带坐标，
    // 比 GPS 准，页面要给一个明确标记，否则回收人员分不清这地址是自动出来的还是自己选的。
    locationPicked: false,
    // 定位精度是否偏低（>100 米）。偏低时提示去手动选地址——
    // 实测坐标偏 100 米地址就开始含糊，偏 500 米直接变成隔壁小区。
    lowAccuracy: false,
    accuracyText: '',
    // 定位失败的结构化原因（{ok:false, reason, detail, denied, systemDenied, privacyDenied}），
    // 用于在页面上显示「为什么没定位到」，并给出「去开启」入口
    locateFail: null,
    nearbyList: [],
    nearbyLoading: false,
    nearbyError: '',
    nearbyDistance: NEARBY_DISTANCE,
    selectedStationId: '',
    autoSelected: false,
    checkMode: 'field',
    checkModeText: '外勤记录 · 尚未定位',
    goodsList: [emptyGoods()],
    categoryOptions: [],
    categoryLabels: [],
    categoryGroups: [],
    filteredGroups: [],
    categoryPickerOpen: false,
    categoryPickerRow: -1,
    categoryKeyword: '',
    remark: '',
    submitting: false,
    submitFailed: false,
    idempotencyKey: '',
    // 车辆（强制选车）：vehicles 为启用列表；已有车辆快照的订单锁定显示，不可更换
    vehicles: [],
    vehicleLabels: [],
    vehicleIndex: -1,
    selectedVehicleId: 0,
    selectedVehicleText: '',
    vehicleLocked: false,
    vehicleText: '',
  },

  onLoad(options) {
    this.setData({ orderId: options.orderId || '' });
    this.loadCategories();
    this.loadVehicles();
    // 回收单进度统一放在 onShow 里拉（首次进入 onShow 紧随 onLoad），避免重复请求
    // 进页面先自动定位一次，回收人员多数情况下已经到了现场，省一次点击。
    // silent：自动定位失败只在页面上写原因，不主动弹窗打扰（用户没主动要定位）
    this.locate(true);
  },

  onShow() {
    // 从别的页面返回时刷新回收单进度（例如刚在后台补录过现场）
    if (this.data.orderId && !this.data.submitting) {
      this.loadOrder(this.data.orderId);
    }
  },

  /** 拉取启用中的车辆列表；preserveId 用于新增车辆后自动选中 */
  loadVehicles(preserveId) {
    staff.listVehicles().then((list) => {
      const vehicles = (list || [])
        .map((v) => ({
          id: Number(v.id),
          plateNo: v.plateNo || '',
          tareWeight: v.tareWeight != null ? Number(v.tareWeight) : 0,
        }))
        .filter((v) => v.id > 0);
      const labels = vehicles.map((v) => (v.plateNo || '') + ' · 自重 ' + v.tareWeight + ' kg');
      // 优先级：刚新增的车辆 > 本页已选 > 上次记住的车辆（订单已锁车时不预选）
      const cachedId = this.data.vehicleLocked ? 0 : wx.getStorageSync(LAST_VEHICLE_KEY);
      const wantId = preserveId || this.data.selectedVehicleId || cachedId;
      const hit = wantId ? vehicles.findIndex((v) => v.id === Number(wantId)) : -1;
      if (hit >= 0) {
        wx.setStorageSync(LAST_VEHICLE_KEY, vehicles[hit].id);
        this.setData({
          vehicles,
          vehicleLabels: labels,
          vehicleIndex: hit,
          selectedVehicleId: vehicles[hit].id,
          selectedVehicleText: labels[hit],
        });
      } else {
        if (cachedId) wx.removeStorageSync(LAST_VEHICLE_KEY);
        this.setData({
          vehicles,
          vehicleLabels: labels,
          vehicleIndex: -1,
          selectedVehicleId: 0,
          selectedVehicleText: '',
        });
      }
    }, () => {
      // 车辆列表拉取失败不阻断页面渲染，提交时后端还会强校验
    });
  },

  onVehicleChange(e) {
    const idx = Number(e.detail.value);
    const v = this.data.vehicles[idx];
    if (!v) return;
    wx.setStorageSync(LAST_VEHICLE_KEY, v.id);
    this.setData({
      vehicleIndex: idx,
      selectedVehicleId: v.id,
      selectedVehicleText: this.data.vehicleLabels[idx],
    });
  },

  goAddVehicle() {
    wx.navigateTo({
      url: '/pages/vehicle/add/add',
      events: {
        vehicleAdded: (item) => {
          this.loadVehicles(item && item.id);
        },
      },
    });
  },

  /** 拉回收单：拿到单号与本趟已收现场，用于展示进度与「第 N 点位」 */
  loadOrder(id) {
    staff.getOrder(id).then((detail) => {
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
      // 订单已有车辆快照（后台录单/上一趟已选定）：锁定展示，本趟延续使用
      if (order.vehicleId) {
        const plate = order.plateNoSnapshot || '';
        const tare = order.tareWeightSnapshot != null ? order.tareWeightSnapshot : '';
        const text = plate + (tare !== '' ? ' · 自重 ' + tare + ' kg' : '');
        this.setData({
          vehicleLocked: true,
          selectedVehicleId: Number(order.vehicleId),
          vehicleText: text || ('车辆 #' + order.vehicleId),
          vehicleIndex: -1,
          selectedVehicleText: '',
        });
      }
    }, () => {
      // 单据拉取失败不阻断记录：提交时后端还会校验归属与状态
    });
  },

  /** 展开/收起本趟已收现场明细，避免长列表挡住提交按钮 */
  toggleSites() {
    this.setData({ sitesExpanded: !this.data.sitesExpanded });
  },

  /**
   * 货物分类：读后台「分类设置」维护的分类树，与运营看到的完全同一份数据。
   * 按 pid/lev 分组供半屏选择弹层使用；保留一级自身可选、二级显示「父 / 子」。
   */
  loadCategories() {
    staff.goodsCategories().then((list) => {
      const options = (list || [])
        .map((c) => ({
          label: c.path || c.dictLabel || '',
          name: c.name || c.dictLabel || '',
          value: Number(c.id || c.dictCode),
          pid: Number(c.pid || 0),
          lev: Number(c.lev || 1),
        }))
        .filter((o) => o.label && isFinite(o.value));
      if (!options.length) {
        wx.showToast({ icon: 'none', title: '后台还没有分类，请联系管理员' });
      }
      this.setData({
        categoryOptions: options,
        categoryLabels: options.map((o) => o.label),
        categoryGroups: buildCategoryGroups(options),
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

  /**
   * 定位：拿坐标 + 逆地址。
   * silent=true 时失败只写页面提示；用户主动点「重新定位」失败才弹引导窗。
   */
  locate(silent) {
    if (this.data.locating) return Promise.resolve(this.data.location);
    this.setData({ locating: true });
    return location.getLocationWithAddress({ detailed: true }).then((loc) => {
      if (!loc || loc.ok === false) {
        const fail = loc || { reason: '定位失败' };
        this.setData({
          locating: false,
          location: null,
          locateFail: fail,
          locationText: location.display(null, fail),
          locationPicked: false,
          lowAccuracy: false,
          accuracyText: '',
          // 定位失败时旧站点是按上一次坐标算的，直接作废，避免外勤单挂到别的站点上
          nearbyList: [],
          selectedStationId: '',
          autoSelected: false,
        });
        this.updateCheckMode();
        // bindtap 会把事件对象当参数传进来，所以只认字面量 true 才是静默
        if (silent !== true) this.promptLocateFail(fail);
        return null;
      }
      // 记下原始 GPS 坐标：手动选地址时要用它做搜索圆心。
      // 不能用 this.data.location——那个可能已经被 POI 坐标覆盖，围着它再搜只会越搜越远。
      this._gpsCoord = { lng: loc.lng, lat: loc.lat };
      const accuracy = loc.accuracy != null ? Number(loc.accuracy) : null;
      const low = location.isLowAccuracy(loc);
      this.setData({
        locating: false,
        location: loc,
        locateFail: null,
        locationText: location.display(loc),
        locationPicked: false,
        lowAccuracy: low,
        accuracyText: isFinite(accuracy) && accuracy > 0 ? Math.round(accuracy) + ' 米' : '',
      });
      this.updateCheckMode();
      // 定位成功后才查附近站点：没有坐标就无从查起。
      // 重新定位等于换了个地方，站点归属要重算，所以清掉之前的手动选择。
      this.fetchNearby(loc, true);
      return loc;
    });
  },

  /** 用户主动定位失败：弹一次引导，位置权限被拒可直接跳设置页 */
  promptLocateFail(fail) {
    if (!fail || this._locatePrompted) return;
    this._locatePrompted = true;
    const canOpen = !!fail.denied;
    let tail = '';
    if (fail.apiNotReady) {
      tail = '需要在微信公众平台「开发管理 → 接口设置」开通 wx.getLocation，并在用户隐私保护指引里声明位置信息。';
    } else if (fail.systemDenied) {
      tail = '请到手机「设置 → 应用 → 微信 → 权限」中允许定位。';
    } else if (fail.privacyDenied) {
      tail = '请点右上角 ··· → 关于 → 隐私保护指引，同意位置信息后重试。';
    }
    wx.showModal({
      title: '定位未成功',
      content: fail.reason + '。' + tail,
      showCancel: canOpen,
      confirmText: canOpen ? '去开启' : '知道了',
      cancelText: '暂不',
      success: (r) => {
        if (r.confirm && canOpen) this.openLocationSetting();
      },
    });
  },

  /** 跳小程序设置页开位置权限，回来若已开则自动重新定位 */
  openLocationSetting() {
    location.openSetting().then((granted) => {
      if (granted) {
        this._locatePrompted = false;
        // 静默重试：页面已显示失败原因和「去开启定位权限」按钮，不再连环弹窗
        this.locate(true);
        return;
      }
      const fail = this.data.locateFail || {};
      if (fail.apiNotReady) {
        wx.showModal({
          title: '定位接口还没开通',
          content: '需要在微信公众平台「开发管理 → 接口设置」开通 wx.getLocation，并在「用户隐私保护指引」中声明位置信息，审核通过后重试。',
          showCancel: false,
          confirmText: '知道了',
        });
        return;
      }
      if (fail.systemDenied) {
        wx.showModal({
          title: '需要在手机设置里开启',
          content: '请到手机「设置 → 应用 → 微信 → 权限」中允许定位，再回到小程序重试。',
          showCancel: false,
          confirmText: '知道了',
        });
        return;
      }
      if (fail.privacyDenied) {
        wx.showModal({
          title: '需要先同意隐私协议',
          content: '请点右上角 ··· → 关于 → 隐私保护指引，同意「位置信息」后重试。',
          showCancel: false,
          confirmText: '知道了',
        });
        return;
      }
      wx.showToast({ icon: 'none', title: '位置权限仍未开启' });
    });
  },

  /** 拉取附近站点（对齐官方接口 /address/get_station_by_latlng），排除分拣站 */
  fetchNearby(loc, resetSelection) {
    if (!loc || loc.lat == null || loc.lng == null) return;
    this.setData({ nearbyLoading: true, nearbyError: '' });
    staff.nearbyStations({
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
      // 自动选中最近站点：回收人员未手动选过、且最近的站点在 3 公里内才自动填；
      // 已手动选中的不覆盖，选中后仍可点击其他站点更换或再点一次取消。
      // resetSelection=true 表示位置变了（重新定位或换地址），旧的站点归属已失效，重新算。
      let selectedId = resetSelection ? '' : this.data.selectedStationId;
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

  /**
   * 打开「选择附近地址」。
   * 圆心用原始 GPS 坐标（this._gpsCoord），不是当前 location——
   * location 可能已经被上一次选中的 POI 覆盖，围着它再搜只会越搜越远。
   */
  openPickLocation() {
    const base = this._gpsCoord || this.data.location;
    if (!base || base.lng == null || base.lat == null) {
      wx.showToast({ icon: 'none', title: '还没有定位，无法搜索附近地址' });
      return;
    }
    const addr = encodeURIComponent(this.data.locationText || '');
    wx.navigateTo({
      url: '/pages/pick-location/pick-location?lng=' + base.lng + '&lat=' + base.lat + '&address=' + addr,
      events: {
        // 选择页选中后通过事件通道回传，不用 storage：
        // storage 万一没清干净，下次进本页会莫名回填一个旧地点。
        picked: (place) => this.applyPickedPlace(place),
      },
    });
  },

  /**
   * 应用手动选择的地址。
   *
   * 关键点：**用 POI 自己的坐标**覆盖 GPS 坐标。天地图返回的 lonlat 是地图库里的
   * 真实位置，即使 GPS 偏了几百米，落库坐标、附近站点匹配、距离计算都会跟着变准。
   * 这是选地址这件事除了「名字对得上」之外更大的价值。
   *
   * accuracy 置空：POI 坐标是地图库坐标，不是 GPS 测量值，硬填 GPS 精度会误导人。
   * district/adcode 也清空：它们对应的是旧坐标的行政区，跟新点位可能不是一个区。
   */
  applyPickedPlace(place) {
    if (!place || place.lng == null || place.lat == null) return;
    const name = place.name || '';
    const detail = place.address || '';
    // 名称与详细地址相同时不重复拼一遍
    const fullText = detail && detail !== name ? name + '（' + detail + '）' : name;
    if (!fullText) return;

    const loc = {
      ok: true,
      lng: place.lng,
      lat: place.lat,
      accuracy: null,
      address: fullText,
      // label 只给「本次记录方式」那一行用：完整文本带详细地址，塞进去会把那行撑成两行
      label: name,
      district: '',
      adcode: '',
    };
    this.setData({
      location: loc,
      locationPicked: true,
      locateFail: null,
      locationText: fullText,
      // 手动选过就不再说「精度低」，回收人员已经用更准的坐标纠正过了
      lowAccuracy: false,
      accuracyText: '',
      // 先清掉旧站点：换位置后按旧坐标选出来的站点已经不对了，
      // 留着会在重查返回前的那几百毫秒里被提交上去
      nearbyList: [],
      selectedStationId: '',
      autoSelected: false,
    });
    this.updateCheckMode();
    // 位置换了，附近站点按新坐标重查，并重新自动选最近站点
    this.fetchNearby(loc, true);
  },

  /** 记录方式提示：有站点显示站点记录，否则显示外勤记录 + 定位地址 */
  updateCheckMode() {
    const sel = (this.data.nearbyList || []).filter((s) => s.id === this.data.selectedStationId)[0];
    const loc = this.data.location;
    if (sel) {
      this.setData({ checkMode: 'station', checkModeText: '站点记录 · ' + sel.name });
      return;
    }
    if (loc && (loc.label || loc.address)) {
      this.setData({ checkMode: 'field', checkModeText: '外勤记录 · ' + (loc.label || loc.address) });
      return;
    }
    if (loc && loc.lng != null && loc.lat != null) {
      const coord = Number(loc.lng).toFixed(6) + ', ' + Number(loc.lat).toFixed(6);
      this.setData({ checkMode: 'field', checkModeText: '外勤记录 · ' + coord });
      return;
    }
    this.setData({ checkMode: 'field', checkModeText: '外勤记录 · 尚未定位' });
  },

  /** 打开半屏分类弹层：记住当前编辑行，打开时清空上次搜索词 */
  openCategoryPicker(e) {
    const idx = Number(e.currentTarget.dataset.index);
    this._categoryRow = idx;
    this.setData({
      categoryPickerRow: idx,
      categoryPickerOpen: true,
      categoryKeyword: '',
    });
    this.applyCategoryFilter('');
  },

  closeCategoryPicker() { this.setData({ categoryPickerOpen: false }); },

  noop() {},

  onCategorySearch(e) {
    const kw = e.detail.value || '';
    this.setData({ categoryKeyword: kw });
    this.applyCategoryFilter(kw);
  },

  /** 按关键词过滤分组并对当前行已选分类打勾；选中态预计算，模板不做表达式比较 */
  applyCategoryFilter(keyword) {
    const kw = String(keyword || '').trim().toLowerCase();
    const row = this.data.categoryPickerRow;
    const cur = row >= 0 ? this.data.goodsList[row] : null;
    const selectedId = cur && cur.categoryId != null ? Number(cur.categoryId) : null;
    const groups = [];
    (this.data.categoryGroups || []).forEach((g) => {
      const items = (kw
        ? g.items.filter((o) => o.label.toLowerCase().indexOf(kw) >= 0 || o.name.toLowerCase().indexOf(kw) >= 0)
        : g.items
      ).map((o) => Object.assign({}, o, { selected: selectedId != null && o.value === selectedId }));
      if (items.length) groups.push(Object.assign({}, g, { items }));
    });
    this.setData({ filteredGroups: groups });
  },

  /**
   * 选分类即确定货物：写入与原下拉完全相同的三个字段，后端提交口径不变。
   * goodsName 仍要写，因为后端把它落成货物名称、后台列表和回收单详情都按它展示。
   */
  onCategoryPick(e) {
    const idx = Number(this.data.categoryPickerRow);
    const ci = Number(e.currentTarget.dataset.ci);
    const opt = this.data.categoryOptions[ci];
    if (!opt || idx < 0) return;
    this.setData({
      ['goodsList[' + idx + '].categoryIndex']: ci,
      ['goodsList[' + idx + '].categoryId']: opt.value,
      ['goodsList[' + idx + '].goodsName']: opt.name,
      categoryPickerOpen: false,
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

  /** 取当前货物行（分类即货名），校验与提交共用 */
  collectGoods() {
    return (this.data.goodsList || []).map((g) => ({
      goodsName: (g.goodsName || '').trim(),
      categoryId: g.categoryId || null,
    }));
  },

  submit() {
    if (this.data.submitting || this._preparing) return Promise.resolve(null);
    if (!this.data.selectedVehicleId) {
      wx.showToast({ icon: 'none', title: '请先选择车辆' });
      return Promise.resolve(null);
    }
    const goods = this.collectGoods();
    if (!goods.length || goods.some((g) => !g.goodsName)) {
      wx.showToast({ icon: 'none', title: '请为每项货物选择分类' });
      return Promise.resolve(null);
    }
    if (!this.data.photos.length) {
      wx.showToast({ icon: 'none', title: '请先上传至少一张现场照片' });
      return Promise.resolve(null);
    }
    // 已有定位直接提交；没有则先补一次定位，补不到再让回收人员确认，不硬拦
    if (this.data.location) {
      return this.doSubmit();
    }
    this._preparing = true;
    this.setData({ locating: true });
    return location.getLocationWithAddress({ detailed: true }).then((loc) => {
      this._preparing = false;
      if (!loc || loc.ok === false) {
        const fail = loc || { reason: '定位失败' };
        this.setData({
          locating: false,
          locateFail: fail,
          locationText: location.display(null, fail),
        });
        this.updateCheckMode();
        this.confirmSubmitWithoutLocation(fail);
        return null;
      }
      this.setData({
        locating: false,
        location: loc,
        locateFail: null,
        locationText: location.display(loc),
      });
      this.updateCheckMode();
      return this.doSubmit();
    });
  },

  /** 没拿到定位时的二次确认：告知会留空，由回收人员决定是否继续（不丢单） */
  confirmSubmitWithoutLocation(fail) {
    wx.showModal({
      title: '未获取到定位',
      content: (fail && fail.reason ? fail.reason + '。' : '') + '本次记录将不含位置信息，坐标和地址都会留空。是否继续提交？',
      confirmText: '继续提交',
      cancelText: '先定位',
      success: (r) => {
        if (r.confirm) {
          this.doSubmit();
          return;
        }
        this._locatePrompted = false;
        // 静默重试：页面已显示失败原因和「去开启定位权限」按钮，不再连环弹窗
        this.locate(true);
      },
    });
  },

  /** 真正提交：payload 组装 + 幂等键 + 成功/失败处理 */
  doSubmit() {
    const goods = this.collectGoods();
    const payload = {
      photos: this.data.photos,
      goodsList: goods,
      vehicleId: Number(this.data.selectedVehicleId),
      clientTime: new Date().toISOString(),
      remark: this.data.remark || undefined,
    };
    if (this.data.orderId) payload.orderId = Number(this.data.orderId);
    // 选中的附近站点随记录一起提交，站点名由后端按 id 回查写入；
    // 未选站点 = 外勤记录，只带定位地址
    const sel = (this.data.nearbyList || []).filter((s) => s.id === this.data.selectedStationId)[0];
    if (sel) {
      const sid = Number(sel.id);
      if (isFinite(sid) && sid > 0) payload.stationId = sid;
    }
    const loc = this.data.location;
    if (loc && loc.lng != null && loc.lat != null) {
      payload.lng = loc.lng;
      payload.lat = loc.lat;
      if (loc.accuracy != null) payload.accuracy = loc.accuracy;
      // 逆地址解析依赖服务端天地图 tk：没返回时依次回退「站点名 → 坐标」，
      // 否则后台「收运地址」列会是空的。
      // 手动选地址时是「名称（详细地址）」，个别 POI 地址很长，按列宽 512 截断，
      // 免得 MySQL 严格模式直接报错、整单提交失败。
      const addrText = loc.address || (sel ? sel.name : '') || coordText(loc);
      if (addrText) payload.address = String(addrText).slice(0, 512);
      if (loc.district) payload.district = loc.district;
      if (loc.adcode) payload.adcode = loc.adcode;
    }
    // 同一次点击复用幂等键；失败后点「重试」仍用同一键
    const key = this.data.idempotencyKey || staff.newIdempotencyKey();
    this.setData({ submitting: true, idempotencyKey: key });
    return staff.load(payload, key).then((resp) => this.onSuccess(resp), (err) => {
      if (isReplay(err)) { this.onSuccess({}); return; }
      this.setData({ submitting: false, submitFailed: true });
      wx.showToast({ icon: 'none', title: messageOf(err) });
    });
  },

  onSuccess(resp) {
    const seq = (resp && resp.pointSeq) || this.data.nextSeq;
    this.setData({ submitting: false, submitFailed: false });
    wx.showModal({
      title: '记录成功',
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
