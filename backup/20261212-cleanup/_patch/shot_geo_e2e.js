const { chromium } = require('playwright');
const EXEC = '/home/hp/.cache/ms-playwright/chromium_headless_shell-1254/chrome-headless-shell-linux64/chrome-headless-shell';
const TOKEN = require('fs').readFileSync('/tmp/admin_token.txt', 'utf8').trim();

(async () => {
  const browser = await chromium.launch({ executablePath: EXEC, args: ['--no-sandbox'] });
  const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } });
  await ctx.addCookies([
    { name: 'Admin-Token', value: TOKEN, domain: '127.0.0.1', path: '/' },
  ]);
  const page = await ctx.newPage();
  const errors = [];
  page.on('console', (m) => {
    if (m.type() === 'error') errors.push(m.text().slice(0, 160));
  });

  await page.goto('http://127.0.0.1:18000/#/biz/setting', { waitUntil: 'domcontentloaded' });
  await page.waitForTimeout(3500);

  // 打开第一行的编辑弹窗
  const editBtn = page.locator('.el-table__row').getByRole('button', { name: /修\s*改|编\s*辑/ }).first();
  await editBtn.click();
  await page.waitForTimeout(1200);
  await page.screenshot({ path: '/tmp/geo_form.png' });
  console.log('STEP1 表单已打开');

  const before = await page.evaluate(() => {
    const inputs = Array.from(document.querySelectorAll('.el-dialog .el-input-number input'));
    return inputs.map((i) => i.value);
  });
  console.log('BEFORE coords = ' + JSON.stringify(before));

  // 点「地图选点」
  await page.getByRole('button', { name: /地图选点/ }).first().click();
  await page.waitForTimeout(7000);
  await page.screenshot({ path: '/tmp/geo_map.png' });
  console.log('STEP2 地图弹窗已打开');

  const mapState = await page.evaluate(() => ({
    hasT: typeof window.T !== 'undefined',
    tiles: document.querySelectorAll('.map-picker__map img').length,
    mask: document.querySelector('.map-picker__mask')?.textContent?.trim() || null,
  }));
  console.log('MAP = ' + JSON.stringify(mapState));

  // 搜索
  const searchInput = page.locator('.map-picker__bar input').first();
  await searchInput.fill('阳光海岸');
  await page.locator('.map-picker__bar').getByRole('button', { name: /搜\s*索/ }).click();
  await page.waitForTimeout(2500);
  await page.screenshot({ path: '/tmp/geo_search.png' });

  const items = await page.locator('.map-picker__item').count();
  console.log('RESULTS = ' + items);

  if (items > 0) {
    console.log('FIRST = ' + (await page.locator('.map-picker__item').first().innerText()).replace(/\n/g, ' | '));
    await page.locator('.map-picker__item').first().click();
    await page.waitForTimeout(1500);
    console.log('PICKED = ' + (await page.locator('.map-picker__coord').innerText()).replace(/\n/g, ' '));
    await page.screenshot({ path: '/tmp/geo_picked.png' });

    // 确定
    await page.locator('.map-picker').locator('xpath=ancestor::div[contains(@class,"el-dialog")]')
      .getByRole('button', { name: /确\s*定/ }).click();
    await page.waitForTimeout(2500);

    const after = await page.evaluate(() => {
      const inputs = Array.from(document.querySelectorAll('.el-dialog .el-input-number input'));
      const addr = document.querySelectorAll('.el-dialog input')[0]?.value;
      return { coords: inputs.map((i) => i.value), firstName: addr };
    });
    console.log('AFTER coords = ' + JSON.stringify(after.coords));
    console.log('WARN = ' + JSON.stringify(await page.locator('.geo-hint').count()));
    const warn = await page.evaluate(() =>
      Array.from(document.querySelectorAll('.el-dialog span')).find((s) =>
        s.textContent.includes('不一致')
      )?.textContent || null
    );
    console.log('REGION_WARN = ' + JSON.stringify(warn));

    // 地址是否被反查回填
    const addressVal = await page.evaluate(() => {
      const labels = Array.from(document.querySelectorAll('.el-dialog .el-form-item'));
      const hit = labels.find((l) => l.textContent.includes('详细地址'));
      return hit?.querySelector('input')?.value || null;
    });
    console.log('ADDRESS = ' + JSON.stringify(addressVal));
    await page.screenshot({ path: '/tmp/geo_after.png' });
  }

  console.log('CONSOLE_ERRORS = ' + JSON.stringify(errors.slice(0, 6)));
  await browser.close();
})();
