import { chromium } from 'playwright';
import fs from 'fs';

const token = fs.readFileSync('/tmp/token.txt', 'utf8').trim();
const exe = '/home/hp/.cache/ms-playwright/chromium_headless_shell-1254/chrome-headless-shell-linux64/chrome-headless-shell';

const browser = await chromium.launch({ executablePath: exe, args: ['--no-sandbox'] });

/** 每个订单用独立 context，避免 SPA 内跳转复用同一个组件实例导致数据不重取 */
async function fresh(orderId) {
  const ctx = await browser.newContext({ viewport: { width: 1500, height: 900 } });
  await ctx.addCookies([{ name: 'Admin-Token', value: token, url: 'http://127.0.0.1:18000' }]);
  const page = await ctx.newPage();
  await page.goto(`http://127.0.0.1:18000/#/biz/trace?id=${orderId}`, { waitUntil: 'networkidle' });
  await page.waitForTimeout(2300);
  return { ctx, page };
}

async function probe(page) {
  return page.evaluate(() => {
    const bar = document.querySelector('.trace-toolbar');
    const txt = bar ? bar.innerText.replace(/\n+/g, ' | ') : '(无)';
    return {
      toolbar: txt,
      polling: txt.indexOf('自动刷新中') > -1,
      status: (document.querySelectorAll('.el-descriptions__cell')[5] || {}).innerText || '?',
      gpsRows: [...document.querySelectorAll('.event-row')]
        .map((el) => el.innerText.replace(/\n+/g, ' ').trim())
        .filter((t) => t.startsWith('GPS')),
    };
  });
}

const a = await fresh(9037);
const ra = await probe(a.page);
console.log('[9037 收运中]', ra.toolbar);
console.log('   GPS:', JSON.stringify(ra.gpsRows));

const b = await fresh(9032);
const rb = await probe(b.page);
console.log('[9032 已结算]', rb.toolbar);
console.log('   GPS:', JSON.stringify(rb.gpsRows));

console.log('');
console.log('收运中 → 显示自动刷新中 :', ra.polling ? '✅' : '❌');
console.log('已结算 → 不显示自动刷新 :', !rb.polling ? '✅' : '❌');
console.log('两单 GPS 都有内容        :', ra.gpsRows.length > 0 && rb.gpsRows.length > 0 ? '✅' : '❌');

await b.page.screenshot({ path: '/tmp/trace-5-settled.png', fullPage: true });

await a.ctx.close();
await b.ctx.close();
await browser.close();
console.log('OK');
