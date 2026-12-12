import { chromium } from '/home/hp/go-admin/web/node_modules/playwright/index.mjs';
import fs from 'fs';

const exe = '/home/hp/.cache/ms-playwright/chromium_headless_shell-1254/chrome-headless-shell-linux64/chrome-headless-shell';
const token = fs.readFileSync('/tmp/token.txt', 'utf8').trim();
const browser = await chromium.launch({ executablePath: exe });
const ctx = await browser.newContext({ viewport: { width: 1600, height: 900 } });
await ctx.addCookies([{ name: 'Admin-Token', value: token, url: 'http://127.0.0.1:18000' }]);
const page = await ctx.newPage();
await page.goto('http://127.0.0.1:18000/#/biz/order', { waitUntil: 'networkidle' });
await page.waitForTimeout(1500);

const expandBtn = page.locator('button').filter({ hasText: /展\s*开/ });
if (await expandBtn.count()) { await expandBtn.first().click(); await page.waitForTimeout(800); }

// 第 5 个搜索项是站点（0省 1市 2区 3镇 4站点）
const stationItem = page.locator('.el-form .el-form-item').nth(4);
console.log('第5项label:', JSON.stringify((await stationItem.locator('.el-form-item__label').innerText()).trim()));
await stationItem.locator('.el-select__wrapper').first().click();
await page.waitForTimeout(800);

const ddCount = await page.locator('.el-select-dropdown').count();
console.log('下拉实例总数:', ddCount);
for (let i = 0; i < ddCount; i++) {
  const vis = await page.locator('.el-select-dropdown').nth(i).isVisible().catch(() => false);
  if (vis) {
    const txt = await page.locator('.el-select-dropdown').nth(i).innerText().catch(() => '');
    console.log('可见下拉#', i, '文本:', JSON.stringify(txt.slice(0, 150)));
  }
}
const opts = await page.locator('.el-select-dropdown:visible .el-select-dropdown__item').allInnerTexts();
console.log('站点选项:', JSON.stringify(opts));
await page.screenshot({ path: '/tmp/batchI-station.png' });
console.log('shot ok');
await browser.close();
