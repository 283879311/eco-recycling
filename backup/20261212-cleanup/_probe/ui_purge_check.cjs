const { chromium } = require('playwright');
const TOKEN = process.env.TOKEN;

(async () => {
  const browser = await chromium.launch({
    executablePath: '/home/hp/.cache/ms-playwright/chromium_headless_shell-1254/chrome-headless-shell-linux64/chrome-headless-shell',
  });
  const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } });
  await ctx.addCookies([{ name: 'Admin-Token', value: TOKEN, domain: '127.0.0.1', path: '/' }]);
  const page = await ctx.newPage();

  const errs = [];
  page.on('console', (m) => { if (m.type() === 'error') errs.push('console: ' + m.text().slice(0, 160)); });
  page.on('requestfailed', (r) => errs.push('reqfail: ' + r.url().slice(0, 120)));

  for (const path of ['/#/biz/order', '/#/biz/stat', '/#/biz/staff']) {
    await page.goto('http://127.0.0.1:18000' + path, { waitUntil: 'networkidle' });
    await page.waitForTimeout(1200);
    const text = await page.innerText('body');
    const leak = (text.match(/biz\.[a-z]+\.(staffId|driverId|staffName|driverName)/g) || []).join(',');
    console.log(path, '| rawKey:', leak || 'none', '| len:', text.length);
  }
  await page.goto('http://127.0.0.1:18000/#/biz/stat', { waitUntil: 'networkidle' });
  await page.waitForTimeout(800);
  await page.screenshot({ path: '/home/hp/_probe/purge-stat.png' });
  console.log('errors:', errs.length ? errs.slice(0, 5) : 'none');
  await browser.close();
})().catch((e) => { console.error('ERR', e.message); process.exit(1); });
