/**
 * pick-location 页打桩测试：验证搜索参数、关键词处理、选中回传
 */
const path = require('path');

let pageDef = null;
global.Page = function (def) { pageDef = def; };

const reqs = [];
let serverData = [
  { name: '强恕小区', address: '求仁路388弄1~80号临', lng: 121.32077, lat: 30.94547, distance: 282, keyword: '小区' },
  { name: '叶榭汽摩配市场停车场', address: '叶新公路90号附近', lng: 121.321, lat: 30.948, distance: 80, keyword: '停车场' },
];
let navBack = null;
let emitted = null;

global.wx = {
  getStorageSync() { return ''; },
  setStorageSync() {},
  navigateBack(o) { navBack = o; },
  request(opts) {
    reqs.push({ url: opts.url, data: opts.data });
    opts.success({ statusCode: 200, data: { code: 200, data: serverData } });
  },
};

require(path.join(__dirname, '..', 'miniprogram', 'pages', 'pick-location', 'pick-location.js'));

function makePage(extra) {
  const page = Object.assign({}, pageDef, extra || {});
  page.data = JSON.parse(JSON.stringify(pageDef.data));
  page.setData = function (patch) { Object.keys(patch).forEach((k) => { page.data[k] = patch[k]; }); };
  return page;
}

let pass = 0, fail = 0;
function check(name, cond, extra) {
  if (cond) { pass++; console.log('  ✅ ' + name); }
  else { fail++; console.log('  ❌ ' + name + (extra !== undefined ? '  → ' + JSON.stringify(extra) : '')); }
}

(async () => {
  console.log('\n【用例1】正常进入：解析圆心并自动搜索');
  reqs.length = 0;
  const p = makePage();
  p.onLoad({ lng: '121.3208', lat: '30.948', address: encodeURIComponent('叶榭站停车场') });
  await new Promise((r) => setTimeout(r, 30));
  check('圆心解析正确', p.data.lng === 121.3208 && p.data.lat === 30.948, { lng: p.data.lng, lat: p.data.lat });
  check('当前地址已解码', p.data.originText === '叶榭站停车场', p.data.originText);
  check('自动搜了一次', reqs.length === 1, reqs.length);
  check('radius=3000', String(reqs[0].data.radius) === '3000', reqs[0].data);
  check('无关键词时不传 keyword', reqs[0].data.keyword === undefined, reqs[0].data);
  check('列表已渲染 2 条', p.data.list.length === 2, p.data.list.length);
  check('条目带显示地址标记', p.data.list[0].showAddress === true, p.data.list[0]);
  check('距离文本：米', p.data.list[0].distanceText === '282 米', p.data.list[0].distanceText);
  check('不对列表按类型分组（原始顺序保留）', p.data.list[0].name === '强恕小区', p.data.list[0].name);

  console.log('\n【用例2】无坐标进入：不发请求，给出明确提示');
  reqs.length = 0;
  const p2 = makePage();
  p2.onLoad({});
  await new Promise((r) => setTimeout(r, 20));
  check('未发起请求', reqs.length === 0, reqs.length);
  check('有错误提示', !!p2.data.error, p2.data.error);

  console.log('\n【用例3】关键词搜索走同一个接口并带 keyword');
  reqs.length = 0;
  const p3 = makePage();
  p3.onLoad({ lng: '121.3208', lat: '30.948' });
  await new Promise((r) => setTimeout(r, 20));
  reqs.length = 0;
  p3.onKeywordInput({ detail: { value: ' 强恕 ' } });
  p3.onConfirmSearch();
  await new Promise((r) => setTimeout(r, 20));
  check('带了 trim 后的关键词', reqs[0].data.keyword === '强恕', reqs[0].data);

  console.log('\n【用例4】防抖：连续输入只发一次请求');
  reqs.length = 0;
  const p4 = makePage();
  p4.onLoad({ lng: '121.3208', lat: '30.948' });
  await new Promise((r) => setTimeout(r, 20));
  reqs.length = 0;
  p4.onKeywordInput({ detail: { value: '强' } });
  p4.onKeywordInput({ detail: { value: '强恕' } });
  p4.onKeywordInput({ detail: { value: '强恕小' } });
  await new Promise((r) => setTimeout(r, 900));
  check('只发 1 次', reqs.length === 1, reqs.length);
  check('用的是最后一次输入', reqs[0].data.keyword === '强恕小', reqs[0].data);

  console.log('\n【用例5】选中回传 + 返回');
  const p5 = makePage({
    getOpenerEventChannel() {
      return { emit(name, payload) { emitted = { name, payload }; } };
    },
  });
  p5.onLoad({ lng: '121.3208', lat: '30.948' });
  await new Promise((r) => setTimeout(r, 20));
  p5.pick({ currentTarget: { dataset: { index: 0 } } });
  check('通过事件通道回传', emitted && emitted.name === 'picked', emitted && emitted.name);
  check('回传含坐标', emitted && emitted.payload.lng === 121.32077, emitted && emitted.payload);
  check('触发了返回', !!navBack, navBack);

  console.log('\n【用例6】没有 opener 时不崩');
  const p6 = makePage({
    getOpenerEventChannel() { throw new Error('no opener'); },
  });
  p6.onLoad({ lng: '121.3208', lat: '30.948' });
  await new Promise((r) => setTimeout(r, 20));
  let crashed = false;
  try { p6.pick({ currentTarget: { dataset: { index: 0 } } }); } catch (e) { crashed = true; }
  check('异常被吞掉，不崩溃', crashed === false);

  console.log(`\n===== 结果：${pass} 通过 / ${fail} 失败 =====`);
  process.exit(fail ? 1 : 0);
})();
