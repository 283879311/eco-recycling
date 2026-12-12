const { chromium } = require('playwright');
const EXEC = '/home/hp/.cache/ms-playwright/chromium_headless_shell-1254/chrome-headless-shell-linux64/chrome-headless-shell';
const TOKEN = require('fs').readFileSync('/tmp/admin_token.txt', 'utf8').trim();

const mainDialog = (page) =>
  page.locator('.el-dialog').filter({ has: page.locator('.el-dialog__title', { hasText: '编辑站点' }) });
const mapDialog = (page) =>
  page.locator('.el-dialog').filter({ has: page.locator('.el-dialog__title', { hasText: '地图选点' }) });

(async () => {
  const browser = await chromium.launch({ executablePath: EXEC, args: ['--no-sandbox'] });
  const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } });
  await ctx.addCookies([{ name: 'Admin-Token', value: TOKEN, domain: '127.0.0.1', path: '/' }]);
  const page = await ctx.newPage();
  const errors = [];
  page.on('console', (m) => {
    if (m.type() === 'error') errors.push(m.text().slice(0, 140));
  });

  await page.goto('http://127.0.0.1:18000/#/biz/setting', { waitUntil: 'domcontentloaded' });
  await page.waitForTimeout(3500);

  await page.locator('.el-table__row').getByRole('button', { name: /修\s*改|编\s*辑/ }).first().click();
  await page.waitForTimeout(1000);
  const addrBefore = await page.evaluate(() => {
    const item = Array.from(document.querySelectorAll('.el-dialog .el-form-item'))
      .find((l) => l.textContent.includes('详细地址'));
    return item?.querySelector('input')?.value || null;
  });
  console.log('ADDR_BEFORE = ' + JSON.stringify(addrBefore));

  // ---- A. 直接在地图上点选 ----
  await mainDialog(page).getByRole('button', { name: /地图选点/ }).click();
  await page.waitForTimeout(6500);
  const box = await page.locator('.map-picker__map').boundingBox();
  await page.mouse.click(box.x + box.width * 0.45, box.y + box.height * 0.55);
  await page.waitForTimeout(1200);
  const clickCoord = await page.locator('.map-picker__coord').innerText();
  console.log('CLICK_PICK = ' + clickCoord.replace(/\n/g, ' '));

  // ---- B. 搜索选点 ----
  await page.locator('.map-picker__bar input').first().fill('阳光海岸');
  await page.locator('.map-picker__bar').getByRole('button', { name: /搜\s*索/ }).click();
  await page.waitForTimeout(2500);
  const n = await page.locator('.map-picker__item').count();
  console.log('RESULTS = ' + n);
  console.log('FIRST = ' + (await page.locator('.map-picker__item').first().innerText()).replace(/\n/g, ' | '));
  await page.locator('.map-picker__item').first().click();
  await page.waitForTimeout(1500);
  console.log('SEARCH_PICK = ' + (await page.locator('.map-picker__coord').innerText()).replace(/\n/g, ' '));
  await page.screenshot({ path: '/tmp/geo_final_map.png' });

  await mapDialog(page).getByRole('button', { name: /确\s*定/ }).click();
  await page.waitForTimeout(2500);

  const after = await page.evaluate(() => {
    const dlg = document.querySelector('.el-dialog');
    const nums = Array.from(dlg.querySelectorAll('.el-input-number input')).map((i) => i.value);
    const addr = Array.from(dlg.querySelectorAll('.el-form-item'))
      .find((l) => l.textContent.includes('详细地址'))
      ?.querySelector('input')?.value;
    const warn = Array.from(dlg.querySelectorAll('span'))
      .find((s) => s.textContent.includes('不一致'))?.textContent || null;
    return { nums, addr, warn };
  });
  console.log('AFTER_NUMS = ' + JSON.stringify(after.nums));
  console.log('ADDR_AFTER = ' + JSON.stringify(after.addr));
  console.log('REGION_WARN = ' + JSON.stringify(after.warn));
  await page.screenshot({ path: '/tmp/geo_final_form.png' });

  // ---- C. 保存入库 ----
  await mainDialog(page).getByRole('button', { name: /确\s*定/ }).click();
  await page.waitForTimeout(3000);
  const toast = await page.evaluate(() =>
    document.querySelector('.el-message')?.textContent?.trim() || null
  );
  console.log('SAVE_TOAST = ' + JSON.stringify(toast));
  await page.screenshot({ path: '/tmp/geo_saved.png' });

  console.log('CONSOLE_ERRORS = ' + JSON.stringify(errors.slice(0, 5)));
  await browser.close();
})();
