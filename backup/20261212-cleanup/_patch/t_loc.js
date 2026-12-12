/* 打桩验证：定位失败原因映射 + load 页面分支（仅本地验证，不进小程序包） */
const ROOT = 'C:/Users/tcmag/WorkBuddy/2026-11-27-13-53-29/miniprogram';

let pageCfg = null;
global.Page = (cfg) => { pageCfg = cfg; };

let locFail = null;
let modals = [];
let toasts = [];
let requests = [];
let settingGranted = true;
let autoConfirm = true;

global.wx = {
  getStorageSync: () => 'TOKEN',
  setStorageSync() {},
  getLocation(opt) {
    if (locFail) { opt.fail(locFail); return; }
    opt.success({ longitude: 116.397128, latitude: 39.916527, accuracy: 30 });
  },
  request(opt) {
    requests.push({ url: opt.url, data: opt.data, method: opt.method });
    if ((opt.url || '').indexOf('location/reverse') >= 0) {
      opt.success({ statusCode: 200, data: { code: 200, data: { address: '北京市东城区东华门街道东长安街', district: '东城区', adcode: '110101', source: 'tianditu' } } });
      return;
    }
    if ((opt.url || '').indexOf('/driver/load') >= 0) {
      opt.success({ statusCode: 200, data: { code: 200, data: { pointSeq: 1 } } });
      return;
    }
    opt.success({ statusCode: 200, data: { code: 200, data: {} } });
  },
  showModal(o) { modals.push(o); if (autoConfirm && o.success) o.success({ confirm: true, cancel: false }); },
  showToast(o) { toasts.push(o); },
  openSetting(o) { if (o.success) o.success({ authSetting: { 'scope.userLocation': settingGranted } }); },
  chooseMedia() {}, navigateBack() {}, reLaunch() {}, previewImage() {},
};

const loc = require(ROOT + '/utils/location.js');
require(ROOT + '/pages/load/load.js');

function makePage() {
  const p = Object.assign({}, pageCfg);
  p.data = JSON.parse(JSON.stringify(pageCfg.data));
  p.setData = (patch) => {
    Object.keys(patch).forEach((k) => {
      const m = k.match(/^([\w$]+)((?:\[\d+\])*)$/);
      if (!m) { p.data[k] = patch[k]; return; }
      const base = m[1];
      const idxs = (m[2].match(/\d+/g) || []).map(Number);
      if (!idxs.length) { p.data[base] = patch[k]; return; }
      let ref = p.data[base];
      for (let i = 0; i < idxs.length - 1; i++) ref = ref[idxs[i]];
      ref[idxs[idxs.length - 1]] = patch[k];
    });
  };
  return p;
}

const results = [];
function ok(name, cond, extra) {
  results.push((cond ? 'PASS  ' : 'FAIL  ') + name + (extra ? '  → ' + extra : ''));
}

(async () => {
  // 1. 权限拒绝（detailed）
  locFail = { errMsg: 'getLocation:fail auth deny', errno: 104 };
  let f = await loc.getLocationWithAddress({ detailed: true });
  ok('权限拒绝 reason', f.reason === '定位权限被拒绝', JSON.stringify(f.reason));
  ok('权限拒绝 denied=true', f.denied === true);

  // 2. 旧契约仍 resolve null
  let n = await loc.getLocationWithAddress();
  ok('旧契约失败返回 null', n === null);

  // 3. display 带原因
  ok('display 失败文案', loc.display(null, f) === '定位失败 · 定位权限被拒绝', loc.display(null, f));

  // 4. 系统层拒绝 / 隐私未同意 / 超时
  const cases = [
    ['getLocation:fail:system permission denied', '手机系统未允许微信获取定位', 'systemDenied'],
    ['getLocation:fail privacy permission is not authorized', '还没有同意隐私协议中的位置信息', 'privacyDenied'],
    ['getLocation:fail time out', '定位超时（室内或信号弱）', null],
    ['getLocation:fail:ERROR_NOCELL&WIFI_LOCATIONSWITCHOFF', '手机定位总开关未开启', 'systemDenied'],
    ['getLocation:fail invalid data', '无法获得有效位置（室内或网络定位不可用）', null],
    ['getLocation:fail api is not authorized', '小程序定位接口还没开通或未在隐私协议中声明', 'apiNotReady'],
    ['getLocation:fail need to be declared in the requiredPrivateInfos field', '小程序定位接口还没开通或未在隐私协议中声明', 'apiNotReady'],
  ];
  for (const [msg, reason, flag] of cases) {
    locFail = { errMsg: msg };
    const r = await loc.getLocationWithAddress({ detailed: true });
    ok('映射 ' + msg.slice(0, 34), r.reason === reason && (!flag || r[flag] === true), r.reason);
  }

  // 5. 自动定位（静默）失败：页面有原因，不弹窗
  modals = []; toasts = [];
  const p1 = makePage();
  locFail = { errMsg: 'getLocation:fail auth deny', errno: 104 };
  await p1.locate(true);
  ok('静默失败不弹窗', modals.length === 0, 'modals=' + modals.length);
  ok('静默失败写原因', p1.data.locateFail && p1.data.locateFail.denied === true, p1.data.locationText);
  ok('静默失败无 location', p1.data.location === null);

  // 6. 手动重新定位（bindtap 传事件对象）：仍然弹引导，confirm 后走 openSetting
  modals = [];
  let settingCalled = false;
  wx.openSetting = (o) => { settingCalled = true; if (o.success) o.success({ authSetting: { 'scope.userLocation': true } }); };
  const p2 = makePage();
  autoConfirm = true;
  await p2.locate({ type: 'tap' });
  ok('手动失败弹引导', modals.length === 1 && modals[0].title === '定位未成功', JSON.stringify(modals.map((m) => m.title)));
  ok('引导按钮=去开启', modals[0] && modals[0].confirmText === '去开启' && modals[0].showCancel === true);
  ok('确认后调 openSetting', settingCalled === true);

  // 7. 定位成功后提交：payload 带地址
  autoConfirm = false;
  modals = []; requests = [];
  locFail = null;
  const p3 = makePage();
  p3.data.goodsList = [{ goodsName: '家具', categoryIndex: 1, categoryId: 10 }];
  p3.data.photos = ['https://x/a.jpg'];
  await p3.locate(true);
  ok('定位成功有地址', p3.data.locationText.indexOf('北京市东城区') === 0, p3.data.locationText);
  await p3.submit();
  const loadReq = requests.filter((r) => (r.url || '').indexOf('/driver/load') >= 0)[0];
  ok('提交带经纬度', !!loadReq && loadReq.data.lng === 116.397128 && loadReq.data.lat === 39.916527);
  ok('提交带地址', !!loadReq && loadReq.data.address === '北京市东城区东华门街道东长安街');
  ok('提交带分类 id', !!loadReq && loadReq.data.goodsList[0].categoryId === 10);
  ok('成功不弹无定位确认', modals.filter((m) => m.title === '未获取到定位').length === 0);

  // 8. 无定位提交：先补定位，补不到弹确认，确认后照常提交（payload 无 lng）
  modals = []; requests = [];
  autoConfirm = true;
  locFail = { errMsg: 'getLocation:fail time out' };
  const p4 = makePage();
  p4.data.goodsList = [{ goodsName: '家具', categoryIndex: 1, categoryId: 10 }];
  p4.data.photos = ['https://x/a.jpg'];
  await p4.submit();
  const confirmModal = modals.filter((m) => m.title === '未获取到定位')[0];
  ok('无定位弹确认', !!confirmModal, JSON.stringify(modals.map((m) => m.title)));
  ok('确认文案含原因', !!confirmModal && confirmModal.content.indexOf('定位超时') === 0, confirmModal && confirmModal.content);
  const loadReq2 = requests.filter((r) => (r.url || '').indexOf('/driver/load') >= 0)[0];
  ok('确认后仍提交', !!loadReq2, 'requests=' + requests.length);
  ok('无定位不传 lng', !!loadReq2 && loadReq2.data.lng === undefined && loadReq2.data.lat === undefined);
  ok('无定位不带 address', !!loadReq2 && loadReq2.data.address === undefined);

  console.log(results.join('\n'));
  const failed = results.filter((r) => r.indexOf('FAIL') === 0);
  console.log('\n共 ' + results.length + ' 项，失败 ' + failed.length + ' 项');
  process.exit(failed.length ? 1 : 0);
})();
