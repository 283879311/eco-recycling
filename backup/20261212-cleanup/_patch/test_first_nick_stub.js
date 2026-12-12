/**
 * 首次微信登录补昵称（?first=1）打桩测试
 * ------------------------------------------------------------------
 * 覆盖：登录后昵称为空→跳补昵称页；已有昵称→直接走审核页；
 *       补昵称页 autoFocus；填入→防抖自动保存→自动跳转；
 *       空格子不提交；first 态禁止空昵称提交。
 */
const path = require('path');

const MINI = path.join(__dirname, '..', 'miniprogram');

const defs = [];
global.Page = function (def) { defs.push(def); };

let storage = { go_admin_token: 'tok-test' };
let wxLoginResp = {};
let meResp = {};
let redirectTo = null;
let reLaunchTo = null;
let toasts = [];
let postBodies = [];

global.wx = {
  getStorageSync(k) { return storage[k] === undefined ? '' : storage[k]; },
  setStorageSync(k, v) { storage[k] = v; },
  removeStorageSync(k) { delete storage[k]; },
  showToast(o) { toasts.push(o.title); },
  showModal(o) { if (o.success) o.success({ confirm: true }); },
  redirectTo(o) { redirectTo = o.url; },
  reLaunch(o) { reLaunchTo = o.url; },
  navigateBack() {},
  switchTab() {},
  stopPullDownRefresh() {},
  showLoading() {},
  hideLoading() {},
  login(o) { o.success({ code: 'test-code' }); },
  getCurrentPages() { return [{}, {}]; },
  request(opts) {
    const url = String(opts.url || '');
    if (url.indexOf('/wx-login') >= 0) {
      opts.success({ statusCode: 200, data: { code: 200, data: wxLoginResp, msg: '登录成功' } });
      return;
    }
    if (url.indexOf('/profile') >= 0) {
      postBodies.push(opts.data);
      const next = Object.assign({}, meResp, { wxNickName: String(opts.data.nickName || '').trim() });
      meResp = next;
      opts.success({ statusCode: 200, data: { code: 200, data: next, msg: '已保存' } });
      return;
    }
    if (url.indexOf('/me') >= 0) {
      opts.success({ statusCode: 200, data: { code: 200, data: meResp } });
      return;
    }
    // 列表类接口统一返回空
    opts.success({ statusCode: 200, data: { code: 200, data: { list: [], count: 0 } } });
  },
};

require(path.join(MINI, 'pages', 'index', 'index.js'));
require(path.join(MINI, 'pages', 'profile', 'profile.js'));

const indexDef = defs[0];
const profileDef = defs[1];

function makePage(def) {
  const page = Object.assign({}, def);
  page.data = JSON.parse(JSON.stringify(def.data));
  page.setData = function (patch) {
    Object.keys(patch).forEach((k) => { page.data[k] = patch[k]; });
  };
  return page;
}

let pass = 0;
let fail = 0;
function check(name, cond, extra) {
  if (cond) { pass++; console.log('  ✅ ' + name); }
  else { fail++; console.log('  ❌ ' + name + (extra !== undefined ? '  → ' + JSON.stringify(extra) : '')); }
}
const tick = (ms) => new Promise((r) => setTimeout(r, ms || 20));

(async () => {
  console.log('\n【用例1】昵称为空的微信登录 → 跳补昵称页');
  redirectTo = null;
  wxLoginResp = { userId: 30, nickName: '', wxNickName: '', staffNo: 'YG004', auditStatus: 0, token: 't' };
  let idx = makePage(indexDef);
  idx.doWxLogin();
  await tick(60);
  check('跳转到 first 模式', redirectTo === '/pages/profile/profile?first=1', redirectTo);

  console.log('\n【用例2】已有昵称的微信登录 → 不跳补昵称，直接去审核页');
  redirectTo = null;
  wxLoginResp = { userId: 30, nickName: '', wxNickName: '叶榭小张', staffNo: 'YG004', auditStatus: 0, token: 't' };
  idx = makePage(indexDef);
  idx.doWxLogin();
  await tick(60);
  check('未跳补昵称页', redirectTo !== '/pages/profile/profile?first=1', redirectTo);
  check('按原逻辑去审核页', redirectTo === '/pages/audit/audit?status=0&remark=', redirectTo);

  console.log('\n【用例3】已有姓名 + 已通过 → 直接进首页');
  redirectTo = null;
  wxLoginResp = { userId: 2, nickName: '周星星', wxNickName: '', staffNo: 'YG001', auditStatus: 1, token: 't' };
  idx = makePage(indexDef);
  idx.doWxLogin();
  await tick(80);
  check('不跳补昵称', redirectTo !== '/pages/profile/profile?first=1', redirectTo);
  check('进入首页', idx.data.needLogin === false, idx.data.needLogin);

  console.log('\n【用例4】补昵称页：first=1 时自动聚焦');
  meResp = { userId: 30, nickName: '', wxNickName: '', phone: '', staffNo: 'YG004', auditStatus: 0, auditRemark: '' };
  redirectTo = null;
  let p = makePage(profileDef);
  p.onLoad({ first: '1' });
  await tick(60);
  check('first 态', p.data.first === true, p.data.first);
  check('onLoad 时不抢焦点', p.data.autoFocus === false, p.data.autoFocus);
  p.onReady();
  await tick(350);
  check('渲染后自动聚焦', p.data.autoFocus === true, p.data.autoFocus);
  check('显示名回退工号', p.data.displayName === 'YG004', p.data.displayName);

  console.log('\n【用例5】填入昵称 → 自动保存 → 自动去审核页');
  postBodies = [];
  redirectTo = null;
  toasts = [];
  p.onNickInput({ detail: { value: '叶榭小张' } });
  check('标记有改动', p.data.dirty === true, p.data.dirty);
  await tick(750);   // 越过 600ms 防抖
  check('自动提交一次', postBodies.length === 1, postBodies.length);
  check('请求体正确', postBodies[0] && postBodies[0].nickName === '叶榭小张', postBodies[0]);
  await tick(1000);  // 越过 900ms 跳转延时
  check('跳转到审核页', redirectTo === '/pages/audit/audit?status=0&remark=', redirectTo);

  console.log('\n【用例6】已通过审核的补昵称 → 保存后回首页');
  meResp = { userId: 30, nickName: '', wxNickName: '', phone: '', staffNo: 'YG004', auditStatus: 1, auditRemark: '' };
  reLaunchTo = null;
  postBodies = [];
  p = makePage(profileDef);
  p.onLoad({ first: '1' });
  await tick(60);
  p.onNickInput({ detail: { value: '小张' } });
  await tick(750);
  check('自动提交', postBodies.length === 1, postBodies.length);
  await tick(1000);
  check('reLaunch 到首页', reLaunchTo === '/pages/index/index', reLaunchTo);

  console.log('\n【用例7】空格子不提交（不能把「还没填」当「清空」）');
  meResp = { userId: 30, nickName: '', wxNickName: '旧昵称', phone: '', staffNo: 'YG004', auditStatus: 0 };
  postBodies = [];
  p = makePage(profileDef);
  p.onLoad({ first: '1' });
  await tick(60);
  p.onNickInput({ detail: { value: '   ' } });
  await tick(750);
  check('未发请求', postBodies.length === 0, postBodies.length);

  console.log('\n【用例8】first 态点保存但昵称为空 → 提示且不发请求');
  postBodies = [];
  toasts = [];
  p.onNickInput({ detail: { value: '' } });
  p.saveNick();
  await tick(60);
  check('未发请求', postBodies.length === 0, postBodies.length);
  check('提示不能为空', /不能为空/.test(toasts[toasts.length - 1] || ''), toasts[toasts.length - 1]);

  console.log('\n【用例9】非 first 态（司机自己进个人中心）行为不变：清空仍可提交');
  meResp = { userId: 30, nickName: '', wxNickName: '旧昵称', phone: '', staffNo: 'YG004', auditStatus: 1 };
  postBodies = [];
  p = makePage(profileDef);
  p.onLoad();
  await tick(60);
  check('非 first 态', p.data.first === false, p.data.first);
  p.onReady();
  await tick(350);
  check('非 first 态不自动聚焦', p.data.autoFocus === false, p.data.autoFocus);
  p.onNickInput({ detail: { value: '' } });
  p.saveNick();
  await tick(80);
  check('可以清空', postBodies.length === 1 && postBodies[0].nickName === '', postBodies);

  console.log('\n【用例10】first 态点「先跳过」→ 记标记 + 直接去审核页');
  meResp = { userId: 30, nickName: '', wxNickName: '', phone: '', staffNo: 'YG004', auditStatus: 0, auditRemark: '' };
  redirectTo = null;
  delete storage.nickPromptSkipped;
  postBodies = [];
  p = makePage(profileDef);
  p.onLoad({ first: '1' });
  await tick(60);
  p.skipFirst();
  await tick(60);
  check('写入跳过标记', storage.nickPromptSkipped === 1, storage.nickPromptSkipped);
  check('没发保存请求', postBodies.length === 0, postBodies.length);
  check('跳到审核页', redirectTo === '/pages/audit/audit?status=0&remark=', redirectTo);

  console.log('\n【用例11】已跳过过 → 微信登录不再弹补昵称页');
  redirectTo = null;
  wxLoginResp = { userId: 30, nickName: '', wxNickName: '', staffNo: 'YG004', auditStatus: 0, token: 't' };
  idx = makePage(indexDef);
  idx.doWxLogin();
  await tick(60);
  check('未跳补昵称页', redirectTo !== '/pages/profile/profile?first=1', redirectTo);
  check('按原逻辑去审核页', redirectTo === '/pages/audit/audit?status=0&remark=', redirectTo);

  console.log('\n【用例12】跳过后仍可从个人中心自己填昵称');
  delete storage.nickPromptSkipped;
  meResp = { userId: 30, nickName: '', wxNickName: '', phone: '', staffNo: 'YG004', auditStatus: 1 };
  postBodies = [];
  p = makePage(profileDef);
  p.onLoad();
  await tick(60);
  p.onNickInput({ detail: { value: '自己填的昵称' } });
  p.saveNick();
  await tick(80);
  check('可以保存', postBodies.length === 1 && postBodies[0].nickName === '自己填的昵称', postBodies);

  console.log(`\n结果：${pass} 通过 / ${fail} 失败`);
  process.exit(fail ? 1 : 0);
})();
