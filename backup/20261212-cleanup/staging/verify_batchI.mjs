// 批次 I 页面验证：回收单列表（/#/biz/order）
import { chromium } from '/home/hp/go-admin/web/node_modules/playwright/index.mjs';
import fs from 'fs';

const path = '/home/hp/.cache/ms-playwright/chromium_headless_shell-1254/chrome-headless-shell-linux64/chrome-headless-shell';

(async () => {
  const token = fs.readFileSync('/tmp/token.txt', 'utf8').trim();
  const browser = await chromium.launch({ executablePath: path });
  const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } });
  await ctx.addCookies([{ name: 'Admin-Token', value: token, url: 'http://127.0.0.1:18000' }]);
  const page = await ctx.newPage();
  const errors = [];
  page.on('pageerror', (e) => errors.push('pageerror: ' + e.message));
  page.on('console', (m) => { if (m.type() === 'error') errors.push('console: ' + m.text()); });

  const commCalls = [];
  page.on('response', (r) => { if (r.url().includes('/api/v1/biz-community')) commCalls.push(r.url().slice(0, 110) + ' -> ' + r.status()); });

  await page.goto('http://127.0.0.1:18000/#/biz/order', { waitUntil: 'networkidle' });
  await page.waitForTimeout(1500);

  const title = await page.locator('.el-table__header th').allInnerTexts();
  console.log('表头:', JSON.stringify(title.filter(s => s.trim())));

  const filters = await page.locator('.el-form-item__label').allInnerTexts();
  console.log('筛选项:', JSON.stringify(filters));

  const rows = await page.locator('.el-table__body tr').count();
  console.log('行数:', rows);

  const firstRow = await page.locator('.el-table__body tr').first().allInnerTexts();
  console.log('首行:', JSON.stringify(firstRow).slice(0, 400));

  // 省份下拉选项
  await page.locator('.el-form-item').filter({ hasText: '省份' }).locator('.el-select__wrapper').first().click();
  await page.waitForTimeout(600);
  const opts = await page.locator('.el-select-dropdown:visible .el-select-dropdown__item').allInnerTexts();
  console.log('省份选项:', JSON.stringify(opts));

  // 选上海 → 城市联动
  await page.locator('.el-select-dropdown:visible .el-select-dropdown__item').filter({ hasText: '上海市' }).first().click();
  await page.waitForTimeout(600);
  await page.locator('.el-form-item').filter({ hasText: '城市' }).locator('.el-select__wrapper').first().click();
  await page.waitForTimeout(600);
  const cityOpts = await page.locator('.el-select-dropdown:visible .el-select-dropdown__item').allInnerTexts();
  console.log('城市选项:', JSON.stringify(cityOpts));

  // 站点下拉（先展开被折叠的搜索项，再关闭残留下拉）
  try {
    const expandBtn = page.locator('button').filter({ hasText: /展\s*开/ });
    if (await expandBtn.count()) { await expandBtn.first().click(); await page.waitForTimeout(500); }
    await page.keyboard.press('Escape');
    await page.mouse.click(10, 500);
    await page.waitForTimeout(400);
    await page.locator('.el-form-item').filter({ hasText: '站点' }).locator('.el-select__wrapper').first().click({ force: true });
    await page.waitForTimeout(600);
    const stOpts = await page.locator('.el-select-dropdown:visible .el-select-dropdown__item').allInnerTexts();
    console.log('站点选项:', JSON.stringify(stOpts.slice(0, 5)));
    await page.keyboard.press('Escape');
  } catch (e) {
    console.log('站点下拉交互失败(仅脚本问题):', String(e).slice(0, 80));
  }

  console.log('JS错误数:', errors.length);
  errors.slice(0, 5).forEach(e => console.log('ERR:', e.slice(0, 150)));

  await page.screenshot({ path: '/tmp/batchI-order.png', fullPage: false });
  console.log('screenshot saved');
  await browser.close();
})();
