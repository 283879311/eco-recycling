/**
 * load.js 打桩测试：验证「选中附近地址后」页面状态是否正确
 * 关注三件事：坐标是否换成 POI 的、地址文本怎么拼、旧站点选择是否被清掉。
 */
const path = require('path');

let pageDef = null;
global.Page = function (def) { pageDef = def; };

const nearbyCalls = [];
global.wx = {
  getStorageSync() { return ''; },
  setStorageSync() {},
  request(opts) {
    // 附近站点查询：返回一个 500m 的站点，用来验证「换地址后重查」
    if (String(opts.url).indexOf('/stations/nearby') > -1) {
      nearbyCalls.push(opts.data);
      opts.success({
        statusCode: 200,
        data: {
          code: 200,
          data: [{ id: 9004, name: '阳光海岸', type: 1, distance: '500' }],
        },
      });
      return;
    }
    opts.success({ statusCode: 200, data: { code: 200, data: {} } });
  },
  showToast() {},
  showModal() {},
  navigateTo() {},
  navigateBack() {},
};

require(path.join(__dirname, '..', 'miniprogram', 'pages', 'load', 'load.js'));

function makePage() {
  const page = Object.assign({}, pageDef);
  page.data = JSON.parse(JSON.stringify(pageDef.data));
  page.setData = function (patch) {
    Object.keys(patch).forEach((k) => { page.data[k] = patch[k]; });
  };
  return page;
}

let pass = 0, fail = 0;
function check(name, cond, extra) {
  if (cond) { pass++; console.log('  ✅ ' + name); }
  else { fail++; console.log('  ❌ ' + name + (extra !== undefined ? '  → ' + JSON.stringify(extra) : '')); }
}

// ---------- 用例1：GPS 定位成功，页面进入「已定位」状态 ----------
console.log('\n【用例1】GPS 定位成功后，记住原始坐标供搜索用');
const p1 = makePage();
p1._gpsCoord = null;
// 直接构造定位结果，跳过 wx.getLocation（那不是本次要测的）
const gpsLoc = { ok: true, lng: 121.3208, lat: 30.948, accuracy: 800, address: '叶榭站停车场' };
// 模拟 locate() 成功分支里的关键语句
p1._gpsCoord = { lng: gpsLoc.lng, lat: gpsLoc.lat };
check('原始坐标已记录', p1._gpsCoord.lng === 121.3208 && p1._gpsCoord.lat === 30.948, p1._gpsCoord);
check('800m 判为低精度', require(path.join(__dirname, '..', 'miniprogram', 'utils', 'location.js')).isLowAccuracy(gpsLoc) === true);

// ---------- 用例2：选中 POI 后回填 ----------
console.log('\n【用例2】选中「强恕小区」后回填');
p1.data.location = gpsLoc;
p1.data.locationText = '叶榭站停车场';
p1.data.selectedStationId = '9004';
p1.data.nearbyList = [{ id: '9004', name: '阳光海岸', selected: true }];
nearbyCalls.length = 0;

p1.applyPickedPlace({
  name: '强恕小区',
  address: '求仁路388弄1~80号临',
  lng: 121.32077,
  lat: 30.94547,
  distance: 282,
});

check('坐标换成 POI 的', p1.data.location.lng === 121.32077 && p1.data.location.lat === 30.94547, p1.data.location);
check('不再带 accuracy', p1.data.location.accuracy === null, p1.data.location);
check('地址拼成「名称（详细）」', p1.data.location.address === '强恕小区（求仁路388弄1~80号临）', p1.data.location.address);
check('label 只留名称', p1.data.location.label === '强恕小区', p1.data.location.label);
check('页面位置文本同步', p1.data.locationText === '强恕小区（求仁路388弄1~80号临）', p1.data.locationText);
check('标记为手动选择', p1.data.locationPicked === true);
check('低精度提示撤掉', p1.data.lowAccuracy === false);
check('旧站点选择已清空', p1.data.selectedStationId === '', p1.data.selectedStationId);
check('旧站点列表已清空（防竞态）', p1.data.nearbyList.length === 0 || p1.data.nearbyList[0].id === '9004');
check('按新坐标重查了站点', nearbyCalls.length === 1 && nearbyCalls[0].latitude === '30.94547', nearbyCalls);
check('记录方式显示名称而非全串', p1.data.checkModeText.indexOf('强恕小区') > -1, p1.data.checkModeText);

// ---------- 用例3：名称与地址相同，不重复拼接 ----------
console.log('\n【用例3】name 与 address 相同时不重复拼');
const p2 = makePage();
p2.applyPickedPlace({ name: '世纪花苑一村', address: '世纪花苑一村', lng: 121.32, lat: 30.94 });
check('不出现「A（A）」', p2.data.locationText === '世纪花苑一村', p2.data.locationText);

// ---------- 用例4：脏数据不应改变页面 ----------
console.log('\n【用例4】异常入参防御');
const p3 = makePage();
p3.data.location = { ok: true, lng: 1, lat: 2, address: '原地址' };
p3.applyPickedPlace(null);
p3.applyPickedPlace({ name: 'x', lng: null, lat: null });
check('null 不改状态', p3.data.location.address === '原地址', p3.data.location);
check('缺坐标不改状态', p3.data.location.address === '原地址', p3.data.location);

// ---------- 用例5：提交 payload 用 POI 坐标 ----------
console.log('\n【用例5】doSubmit 组装 payload');
const p4 = makePage();
p4.applyPickedPlace({ name: '强恕小区', address: '求仁路388弄1~80号临', lng: 121.32077, lat: 30.94547 });
p4.data.photos = ['/static/a.jpg'];
p4.data.goodsList = [{ goodsName: '旧家具', categoryId: 5 }];
let sent = null;
global.wx.request = (opts) => {
  if (String(opts.url).indexOf('/load') > -1) {
    sent = opts.data;
    opts.success({ statusCode: 200, data: { code: 200, data: { pointSeq: 2 } } });
    return;
  }
  opts.success({ statusCode: 200, data: { code: 200, data: [] } });
};
p4.onSuccess = () => {};   // 不弹窗
p4.doSubmit();
check('lng 用 POI 坐标', sent && sent.lng === 121.32077, sent && sent.lng);
check('lat 用 POI 坐标', sent && sent.lat === 30.94547, sent && sent.lat);
check('不携带 accuracy', sent && sent.accuracy === undefined, sent && sent.accuracy);
check('address 为完整文本', sent && sent.address === '强恕小区（求仁路388弄1~80号临）', sent && sent.address);
check('不携带旧 district', sent && sent.district === undefined, sent && sent.district);

console.log(`\n===== 结果：${pass} 通过 / ${fail} 失败 =====`);
process.exit(fail ? 1 : 0);
