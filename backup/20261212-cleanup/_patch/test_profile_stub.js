/**
 * 个人中心页打桩测试
 * ------------------------------------------------------------------
 * 覆盖：资料回填、后台显示名口径（姓名→昵称→工号）、昵称保存、清空回退、
 *       超长拦截、未登录跳转。
 * 不给真机就用这个兜底——昵称采集是纯前端+一个接口，逻辑可以在这里跑干净。
 */
const path = require('path');

let pageDef = null;
global.Page = function (def) { pageDef = def; };

const MINI = path.join(__dirname, '..', 'miniprogram');

let meData = {};
let postBody = null;
let postSeq = 0;
const toasts = [];
let relaunched = null;
let navigatedBack = false;

global.wx = {
  getStorageSync() { return 'tok-test'; },
  setStorageSync() {},
  showToast(o) { toasts.push(o.title); },
  showModal(o) { if (o.success) o.success({ confirm: true }); },
  reLaunch(o) { relaunched = o.url; },
  navigateBack() { navigatedBack = true; },
  getCurrentPages() { return [{}, {}]; },
  request(opts) {
    if (opts.url.indexOf('/me') >= 0) {
      opts.success({ statusCode: 200, data: { code: 200, data: meData } });
      return;
    }
    if (opts.url.indexOf('/profile') >= 0) {
      postSeq += 1;
      postBody = opts.data;
      const next = Object.assign({}, meData, { wxNickName: (opts.data.nickName || '').trim() });
      meData = next;
      opts.success({ statusCode: 200, data: { code: 200, data: next, msg: '已保存' } });
      return;
    }
    opts.success({ statusCode: 200, data: { code: 200, data: {} } });
  },
};

require(path.join(MINI, 'pages', 'profile', 'profile.js'));

function makePage() {
  const page = Object.assign({}, pageDef);
  page.data = JSON.parse(JSON.stringify(pageDef.data));
  page.setData = function (patch) { Object.keys(patch).forEach((k) => { page.data[k] = patch[k]; }); };
  return page;
}

let pass = 0, fail = 0;
function check(name, cond, extra) {
  if (cond) { pass++; console.log('  ✅ ' + name); }
  else { fail++; console.log('  ❌ ' + name + (extra !== undefined ? '  → ' + JSON.stringify(extra) : '')); }
}

const tick = (ms) => new Promise((r) => setTimeout(r, ms || 20));

(async () => {
  console.log('\n【用例1】有姓名：后台显示名用姓名，不用昵称');
  meData = { userId: 2, nickName: '周星星', wxNickName: '星星的微信', phone: '13900000001', staffNo: 'YG001', auditStatus: 1 };
  let p = makePage();
  p.onLoad();
  await tick();
  check('回填姓名', p.data.nickName === '周星星', p.data.nickName);
  check('回填微信昵称', p.data.wxNickName === '星星的微信', p.data.wxNickName);
  check('后台显示名=姓名', p.data.displayName === '周星星', p.data.displayName);
  check('审核态文案', p.data.auditText === '已通过', p.data.auditText);
  check('初始不可保存', p.data.dirty === false, p.data.dirty);

  console.log('\n【用例2】姓名为空、有昵称：显示昵称');
  meData = { userId: 26, nickName: '', wxNickName: '叶榭小张', phone: '', staffNo: 'YG003', auditStatus: 0 };
  p = makePage();
  p.onLoad();
  await tick();
  check('后台显示名=昵称', p.data.displayName === '叶榭小张', p.data.displayName);
  check('姓名为空态', p.data.nickName === '', p.data.nickName);
  check('待审核文案', p.data.auditText === '待审核', p.data.auditText);

  console.log('\n【用例3】姓名与昵称都空：显示员工编号');
  meData = { userId: 26, nickName: '', wxNickName: '', phone: '', staffNo: 'YG003', auditStatus: 1 };
  p = makePage();
  p.onLoad();
  await tick();
  check('后台显示名=工号', p.data.displayName === 'YG003', p.data.displayName);

  console.log('\n【用例4】输入昵称 → 保存');
  const before = postSeq;
  p.onNickInput({ detail: { value: '  张三丰 ' } });
  check('输入后有改动', p.data.dirty === true, p.data.dirty);
  p.saveNick();
  await tick(40);
  check('发了一次请求', postSeq === before + 1, postSeq - before);
  check('请求体已去空格', postBody && postBody.nickName === '张三丰', postBody);
  check('返回后显示名=昵称', p.data.displayName === '张三丰', p.data.displayName);
  check('保存后 dirty 复位', p.data.dirty === false, p.data.dirty);
  check('提示语', toasts[toasts.length - 1] === '昵称已保存', toasts[toasts.length - 1]);

  console.log('\n【用例5】清空昵称 → 回退工号');
  const before2 = postSeq;
  p.onNickInput({ detail: { value: '' } });
  check('清空算改动', p.data.dirty === true, p.data.dirty);
  p.saveNick();
  await tick(40);
  check('发了一次清空请求', postSeq === before2 + 1, postSeq - before2);
  check('请求体为空串', postBody && postBody.nickName === '', postBody);
  check('显示名回退工号', p.data.displayName === 'YG003', p.data.displayName);
  check('提示语=已清空', toasts[toasts.length - 1] === '昵称已清空', toasts[toasts.length - 1]);

  console.log('\n【用例6】超长昵称拦截（不发请求）');
  const before3 = postSeq;
  p.onNickInput({ detail: { value: '昵称'.repeat(20) } });
  p.saveNick();
  await tick(40);
  check('未发请求', postSeq === before3, postSeq - before3);
  check('提示超长', /32/.test(toasts[toasts.length - 1]), toasts[toasts.length - 1]);

  console.log('\n【用例7】驳回态展示驳回原因');
  meData = { userId: 26, nickName: '', wxNickName: '', phone: '', staffNo: 'YG003', auditStatus: 2, auditRemark: '照片不清' };
  p = makePage();
  p.onLoad();
  await tick();
  check('驳回文案', p.data.auditText === '已驳回', p.data.auditText);
  check('驳回原因回填', p.data.auditRemark === '照片不清', p.data.auditRemark);

  console.log('\n【用例8】未登录直接跳首页');
  global.wx.getStorageSync = () => '';
  p = makePage();
  p.onLoad();
  await tick();
  check('reLaunch 到首页', relaunched === '/pages/index/index', relaunched);

  console.log(`\n结果：${pass} 通过 / ${fail} 失败`);
  process.exit(fail ? 1 : 0);
})();
