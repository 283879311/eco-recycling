import { chromium } from 'playwright';
import fs from 'fs';

const token = fs.readFileSync('/tmp/token.txt', 'utf8').trim();
const exe = '/home/hp/.cache/ms-playwright/chromium_headless_shell-1254/chrome-headless-shell-linux64/chrome-headless-shell';

const browser = await chromium.launch({ executablePath: exe, args: ['--no-sandbox'] });
const context = await browser.newContext({ viewport: { width: 1500, height: 900 } });
await context.addCookies([{ name: 'Admin-Token', value: token, url: 'http://127.0.0.1:18000' }]);
const page = await context.newPage();

// 统计回溯接口的请求次数
let traceCalls = 0;
page.on('request', (r) => { if (/\/biz-order\/\d+\/trace/.test(r.url())) traceCalls++; });

await page.goto('http://127.0.0.1:18000/#/biz/trace?id=9037', { waitUntil: 'networkidle' });
await page.waitForTimeout(2500);
console.log('首次进入，trace 请求次数:', traceCalls);

// 探测顶部标签页的 DOM
const tabSel = await page.evaluate(() => {
  const cands = ['.tags-view-item', '.tags-view__item', '.tags-view .router-link-active', '.el-tabs__item'];
  for (const s of cands) if (document.querySelectorAll(s).length) return s;
  return null;
});
console.log('顶部标签选择器:', tabSel || '(未找到)');

const tabs = tabSel ? await page.locator(tabSel).allInnerTexts() : [];
console.log('标签列表:', JSON.stringify(tabs));

// 点「首页」切走
const homeTab = page.locator(tabSel, { hasText: '首页' }).first();
if (await homeTab.count()) {
  await homeTab.click();
  await page.waitForTimeout(1500);

  const before = traceCalls;
  console.log('\n已切到首页，静置 35 秒观察是否还在偷偷轮询…');
  await page.waitForTimeout(35000);
  const during = traceCalls - before;
  console.log(`切走后 35 秒内 trace 请求: ${during} 次  ${during === 0 ? '✅ 已停止轮询' : '❌ 仍在轮询'}`);

  // 切回
  const back = page.locator(tabSel, { hasText: '作业回溯' }).first();
  const beforeBack = traceCalls;
  await back.click();
  await page.waitForTimeout(2500);
  const afterBack = traceCalls - beforeBack;
  console.log(`切回后 trace 请求: ${afterBack} 次  ${afterBack >= 1 ? '✅ 已立即补刷新' : '❌ 没有刷新'}`);

  const bar = await page.evaluate(() => {
    const el = document.querySelector('.trace-toolbar');
    return el ? el.innerText.replace(/\n+/g, ' | ') : '(无)';
  });
  console.log('切回后工具条:', bar);
} else {
  console.log('没找到「首页」标签，跳过');
}

await browser.close();
console.log('OK');
