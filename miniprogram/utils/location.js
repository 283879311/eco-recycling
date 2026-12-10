/**
 * 定位与逆地址解析（GCJ-02 全链路，无坐标转换）
 * ------------------------------------------------------------------
 * 地址解析走后端中转（/app/staff/location/reverse），小程序不直连地图服务。
 * 这么做的三个原因：
 *   1. 地图服务的密钥（天地图 tk）只存在服务端，包体被反编译也拿不到；
 *   2. 真机上不用额外把 apis.map.xx.com 配进 request 合法域名，少一个坑；
 *   3. 同一坐标的解析结果在后端有缓存，回收人员反复点「重新定位」不会白烧配额。
 *
 * 逆编码失败不阻断记录：坐标照常提交，地址留空由后端/后台兜底。
 * 地址是辅助信息，坐标才是业务必需数据——这条底线任何分支都不能破。
 *
 * wx.getLocation 的 fail 以前被静默吞成 null，真机上只能看到「定位失败」，
 * 分不清是权限没申请下来、手机系统没给微信定位、隐私协议没同意、还是室内超时。
 * 现在统一走 describeError 翻成人话，页面据此显示原因并给「去开启」入口。
 */
const { request } = require('./request.js');

/**
 * 失败原因映射：优先按 errMsg 关键字判定（比 errno 稳，微信各端文案不同），
 * errno 只作为排查信息原样带回去。
 */
const FAIL_RULES = [
  { test: /privacy permission is not authorized|privacy.*not authorized/, reason: '还没有同意隐私协议中的位置信息', privacyDenied: true },
  // 接口还没在后台开通，或未写进 requiredPrivateInfos / 隐私协议：开发者工具不校验，真机必现
  { test: /api is not authorized|need to be declared|require permission desc|scope is not declared/i, reason: '小程序定位接口还没开通或未在隐私协议中声明', apiNotReady: true },
  { test: /auth deny|auth denied|authorize no response/, reason: '定位权限被拒绝', denied: true },
  { test: /system permission denied|system deny/, reason: '手机系统未允许微信获取定位', systemDenied: true },
  { test: /LOCATIONSWITCHOFF|location service.*off/, reason: '手机定位总开关未开启', systemDenied: true },
  { test: /time ?out/, reason: '定位超时（室内或信号弱）' },
  { test: /invalid data|WIFI|wifi/, reason: '无法获得有效位置（室内或网络定位不可用）' },
];

/** 把 wx.getLocation 的 fail 参数转成可读、可判断的失败对象 */
function describeError(err) {
  const detail = (err && (err.errMsg || err.message)) || '';
  const errno = err && err.errno != null ? err.errno : null;
  let rule = null;
  for (let i = 0; i < FAIL_RULES.length; i++) {
    if (FAIL_RULES[i].test.test(detail)) { rule = FAIL_RULES[i]; break; }
  }
  return {
    ok: false,
    reason: rule ? rule.reason : '定位失败',
    detail: detail || ('errno ' + errno),
    errno: errno,
    denied: !!(rule && rule.denied),
    systemDenied: !!(rule && rule.systemDenied),
    privacyDenied: !!(rule && rule.privacyDenied),
    apiNotReady: !!(rule && rule.apiNotReady),
  };
}

/** 精度阈值（米）：超过这个值，网络定位的偏差足以把地址解析到隔壁小区 */
const LOW_ACCURACY_M = 100;

/**
 * 发起一次定位。highAccuracy=true 时要求 GPS 收敛，最多等 6 秒。
 *
 * 为什么要开高精度：默认的 wx.getLocation 走网络定位，误差常在 100~500 米，
 * 实测坐标偏 500 米，逆地址解析就会从「强恕小区」变成「叶榭站停车场」。
 * 但这只是"尽量"——室内等不到 GPS 会超时，所以调用方要有降级路径。
 */
function requestLocation(highAccuracy) {
  return new Promise((resolve) => {
    const opts = {
      type: 'gcj02',
      success(loc) {
        resolve({
          ok: true,
          lng: loc.longitude,
          lat: loc.latitude,
          accuracy: loc.accuracy,
          highAccuracy: !!highAccuracy,
        });
      },
      fail(err) {
        resolve(describeError(err));
      },
    };
    if (highAccuracy) {
      opts.isHighAccuracy = true;
      opts.highAccuracyExpireTime = 6000;
    }
    wx.getLocation(opts);
  });
}

/**
 * 权限类失败（未开通接口 / 用户拒绝 / 系统关闭 / 隐私未同意）重试也没用，
 * 直接返回原因让页面引导用户去开；其余（超时、无有效位置）值得降级重试。
 */
function canDowngrade(fail) {
  return !fail.denied && !fail.systemDenied && !fail.privacyDenied && !fail.apiNotReady;
}

/**
 * 取坐标：成功 { ok:true, lng, lat, accuracy, highAccuracy }，失败 { ok:false, reason, detail, ... }
 * 页面用 ok 区分，不再靠 null 猜。
 *
 * 先要高精度，失败再退回普通定位：室内高精度 6 秒等不到 GPS 就超时，
 * 而普通网络定位通常还能给一个 ±几百米的坐标。宁可拿一个不精确的坐标
 * 让回收人员手动选附近地址，也不要完全没有位置——坐标是业务必需数据。
 */
function getCoordinateDetailed() {
  return requestLocation(true).then((r) => {
    if (r.ok || !canDowngrade(r)) return r;
    return requestLocation(false);
  });
}

/** 仅取坐标，失败返回 null（保留旧契约，settle 等页面按原样用） */
function getCoordinate() {
  return getCoordinateDetailed().then((r) => (
    r.ok ? { lng: r.lng, lat: r.lat, accuracy: r.accuracy } : null
  ));
}

/** 坐标 → 文字地址；失败（未配置 tk / 限流 / 网络）返回空地址但保留坐标 */
function reverseAddress(base) {
  const fallback = Object.assign({}, base, { address: '', district: '', adcode: '' });
  return new Promise((resolve) => {
    request({
      url: '/app/staff/location/reverse',
      method: 'GET',
      data: { lng: base.lng, lat: base.lat },
      absolute: true,
    }).then((d) => {
      if (!d || !d.address) {
        resolve(fallback);
        return;
      }
      resolve(Object.assign({}, base, {
        address: d.address || '',
        district: d.district || '',
        adcode: d.adcode || '',
      }));
    }, () => {
      // 限流(429)、token 失效、后端未配 tk 都退到这里：不弹错、不阻断提交
      resolve(fallback);
    });
  });
}

/**
 * 取坐标 + 逆编码。
 * 默认（兼容旧调用）：定位失败 resolve(null)，成功 resolve 坐标对象（多带 ok:true）。
 * 传 { detailed: true }：定位失败 resolve 失败对象，调用方能拿到原因去引导用户。
 */
function getLocationWithAddress(opts) {
  const detailed = !!(opts && opts.detailed);
  return getCoordinateDetailed().then((base) => {
    if (!base.ok) return detailed ? base : null;
    const coord = { lng: base.lng, lat: base.lat, accuracy: base.accuracy };
    return reverseAddress(coord).then((loc) => Object.assign({ ok: true }, loc));
  });
}

/** 可读展示：有地址显示地址，有坐标显示坐标，定位失败时带上原因 */
function display(loc, fail) {
  if (loc && loc.address) return loc.address;
  if (loc && loc.lng != null && loc.lat != null) {
    return '未解析出地址（' + Number(loc.lng).toFixed(6) + ', ' + Number(loc.lat).toFixed(6) + '）';
  }
  if (fail && fail.reason) return '定位失败 · ' + fail.reason;
  return '定位失败，请检查定位权限后重试';
}

/**
 * 打开小程序设置页，引导开启 scope.userLocation。
 * resolve(true) 表示回来后位置权限已开，可直接重新定位。
 */
function openSetting() {
  return new Promise((resolve) => {
    wx.openSetting({
      success(res) {
        resolve(!!(res.authSetting && res.authSetting['scope.userLocation']));
      },
      fail() {
        resolve(false);
      },
    });
  });
}

/** 精度是否偏低（超过 100 米），页面据此提示「建议手动选择附近地址」 */
function isLowAccuracy(loc) {
  if (!loc || loc.accuracy == null) return false;
  const v = Number(loc.accuracy);
  return isFinite(v) && v > LOW_ACCURACY_M;
}

module.exports = {
  getCoordinate,
  getCoordinateDetailed,
  getLocationWithAddress,
  display,
  openSetting,
  isLowAccuracy,
  LOW_ACCURACY_M,
};
