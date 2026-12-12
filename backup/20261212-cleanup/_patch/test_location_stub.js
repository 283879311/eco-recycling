/**
 * location.js 打桩测试：重点验证「高精度失败 → 降级普通定位」的分支
 * 以及权限类失败不降级的判定。用 node 直接跑，不依赖开发者工具。
 */
const path = require('path');

let calls = [];
let plan = []; // 每次 wx.getLocation 的行为

global.wx = {
  getLocation(opts) {
    calls.push({
      isHighAccuracy: !!opts.isHighAccuracy,
      highAccuracyExpireTime: opts.highAccuracyExpireTime,
    });
    const step = plan.shift() || { ok: true, longitude: 121.3, latitude: 30.9, accuracy: 20 };
    if (step.ok) {
      opts.success({
        longitude: step.longitude,
        latitude: step.latitude,
        accuracy: step.accuracy,
      });
    } else {
      opts.fail({ errMsg: step.errMsg, errno: step.errno });
    }
  },
  openSetting(o) { o.fail && o.fail({}); },
  getStorageSync() { return ''; },
  setStorageSync() {},
  request() {},
};

const loc = require(path.join(__dirname, '..', 'miniprogram', 'utils', 'location.js'));

let pass = 0, fail = 0;
function check(name, cond, extra) {
  if (cond) { pass++; console.log('  ✅ ' + name); }
  else { fail++; console.log('  ❌ ' + name + (extra ? '  → ' + JSON.stringify(extra) : '')); }
}

async function run() {
  console.log('\n【用例1】高精度成功 → 只用一次，不再降级');
  calls = []; plan = [];
  let r = await loc.getCoordinateDetailed();
  check('返回 ok', r.ok === true, r);
  check('标记高精度', r.highAccuracy === true, r);
  check('只调用 1 次', calls.length === 1, calls);
  check('确实传了 isHighAccuracy', calls[0].isHighAccuracy === true, calls[0]);
  check('highAccuracyExpireTime=6000', calls[0].highAccuracyExpireTime === 6000, calls[0]);

  console.log('\n【用例2】高精度超时 → 降级普通定位成功（室内典型场景）');
  calls = [];
  plan = [
    { ok: false, errMsg: 'getLocation:fail timeout' },
    { ok: true, longitude: 121.4, latitude: 31.0, accuracy: 800 },
  ];
  r = await loc.getCoordinateDetailed();
  check('降级后拿到坐标', r.ok === true, r);
  check('共调用 2 次', calls.length === 2, calls);
  check('第二次未要求高精度', calls[1].isHighAccuracy === false, calls[1]);
  check('坐标取自降级结果', r.lng === 121.4 && r.lat === 31.0, r);
  check('精度 800m 判为偏低', loc.isLowAccuracy(r) === true, r);

  console.log('\n【用例3】用户拒绝授权 → 不降级，直接返回原因');
  calls = [];
  plan = [{ ok: false, errMsg: 'getLocation:fail auth deny' }];
  r = await loc.getCoordinateDetailed();
  check('返回失败', r.ok === false, r);
  check('标记 denied', r.denied === true, r);
  check('只调用 1 次（不重试）', calls.length === 1, calls);

  console.log('\n【用例4】接口未开通 → 不降级');
  calls = [];
  plan = [{ ok: false, errMsg: 'getLocation:fail api is not authorized' }];
  r = await loc.getCoordinateDetailed();
  check('标记 apiNotReady', r.apiNotReady === true, r);
  check('只调用 1 次', calls.length === 1, calls);

  console.log('\n【用例5】两次都失败（无有效位置）→ 如实返回失败');
  calls = [];
  plan = [
    { ok: false, errMsg: 'getLocation:fail invalid data' },
    { ok: false, errMsg: 'getLocation:fail invalid data' },
  ];
  r = await loc.getCoordinateDetailed();
  check('返回失败', r.ok === false, r);
  check('共调用 2 次（降级过一次）', calls.length === 2, calls);
  check('带可读原因', !!r.reason && r.reason !== '定位失败', r);

  console.log('\n【用例6】精度阈值边界');
  check('50m 不算偏低', loc.isLowAccuracy({ accuracy: 50 }) === false);
  check('100m 不算偏低（等于阈值）', loc.isLowAccuracy({ accuracy: 100 }) === false);
  check('101m 算偏低', loc.isLowAccuracy({ accuracy: 101 }) === true);
  check('无 accuracy 不算偏低', loc.isLowAccuracy({}) === false);
  check('null 不报错', loc.isLowAccuracy(null) === false);

  console.log(`\n===== 结果：${pass} 通过 / ${fail} 失败 =====`);
  process.exit(fail ? 1 : 0);
}

run();
