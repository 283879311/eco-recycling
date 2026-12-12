const { chromium } = require('playwright');

(async () => {
  const browser = await chromium.launch({
    executablePath: '/home/hp/.cache/ms-playwright/chromium_headless_shell-1254/chrome-headless-shell-linux64/chrome-headless-shell',
  });
  const ctx = await browser.newContext({ viewport: { width: 1600, height: 900 } });
  await ctx.addCookies([{ name: 'Admin-Token', value: process.env.TOKEN, domain: '127.0.0.1', path: '/' }]);
  const page = await ctx.newPage();
  await page.goto('http://127.0.0.1:18000/#/biz/setting', { waitUntil: 'networkidle' });
  await page.waitForTimeout(1800);

  const info = await page.evaluate(() => {
    const wrap = document.querySelector('.el-table__body-wrapper');
    const table = document.querySelector('.el-table__body');
    const ths = [...document.querySelectorAll('.el-table__header th')].map((th) => ({
      text: th.innerText.replace(/\s+/g, ''),
      w: Math.round(th.getBoundingClientRect().width),
      x: Math.round(th.getBoundingClientRect().x),
    }));
    return {
      wrapWidth: wrap ? Math.round(wrap.clientWidth) : null,
      tableWidth: table ? Math.round(table.scrollWidth) : null,
      colsWidth: ths.reduce((a, b) => a + b.w, 0),
      ths,
    };
  });
  console.log(JSON.stringify(info, null, 1));
  await page.screenshot({ path: '/home/hp/_probe/points-removed-1600.png' });
  await browser.close();
})().catch((e) => {
  console.error('ERR', e.message);
  process.exit(1);
});
