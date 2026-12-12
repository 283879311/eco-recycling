const { chromium } = require('playwright');
const fs = require('fs');

(async () => {
  const token = fs.readFileSync('/tmp/atk.txt', 'utf8').trim();
  const browser = await chromium.launch({
    executablePath: '/home/hp/.cache/ms-playwright/chromium_headless_shell-1254/chrome-headless-shell-linux64/chrome-headless-shell',
  });
  const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } });
  await ctx.addCookies([{ name: 'Admin-Token', value: token, domain: '127.0.0.1', path: '/' }]);
  const page = await ctx.newPage();
  page.on('pageerror', (e) => console.log('PAGEERROR', String(e).slice(0, 200)));

  await page.goto('http://127.0.0.1:8000/#/biz/staff', { waitUntil: 'networkidle', timeout: 30000 });
  await page.waitForTimeout(2500);
  await page.screenshot({ path: '/tmp/e2e-staff.png', fullPage: false });

  const rows = await page.locator('.el-table__row').count();
  console.log('table rows:', rows);

  const bindBtn = page.getByRole('button', { name: '绑定微信' });
  const unbindBtn = page.getByRole('button', { name: '解绑微信' });
  console.log('bind buttons:', await bindBtn.count(), 'unbind buttons:', await unbindBtn.count());

  if ((await bindBtn.count()) > 0) {
    await bindBtn.first().click();
    await page.waitForTimeout(4000);
    await page.screenshot({ path: '/tmp/e2e-bind-dialog.png' });
    const qr = page.locator('.wx-bind-qr');
    console.log('qr elements:', await qr.count());
    if ((await qr.count()) > 0) {
      const src = (await qr.first().getAttribute('src')) || '';
      console.log('qr src prefix:', src.slice(0, 32));
      console.log('qr rendered width:', await qr.first().evaluate((el) => el.naturalWidth));
    }
    const who = page.locator('.wx-bind-who');
    if ((await who.count()) > 0) {
      console.log('dialog target:', (await who.first().innerText()).trim());
    }
  }

  await browser.close();
})();
