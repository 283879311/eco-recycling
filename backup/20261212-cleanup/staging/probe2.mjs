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
console.log('展开按钮数:', await expandBtn.count());
if (await expandBtn.count()) { await expandBtn.first().click(); await page.waitForTimeout(800); }

const items = page.locator('.el-form .el-form-item');
const n = await items.count();
console.log('搜索项数:', n);
for (let i = 0; i < n; i++) {
  const label = (await items.nth(i).locator('.el-form-item__label').innerText().catch(() => '?')).trim();
  const cls = await items.nth(i).locator('.el-select__wrapper').first().getAttribute('class').catch(() => '');
  console.log(i, label, cls && cls.includes('is-disabled') ? '[disabled]' : '');
}
const st = page.locator('.el-form .el-form-item').filter({ hasText: /^站点$/ });
console.log('站点表单项数:', await st.count());
await st.locator('.el-select__wrapper').first().click();
await page.waitForTimeout(800);
const dd = page.locator('.el-select-dropdown:visible');
console.log('可见下拉数:', await dd.count());
const ddText = await dd.first().innerText().catch(() => '(无)');
console.log('下拉文本:', JSON.stringify(ddText.slice(0, 120)));
await page.screenshot({ path: '/tmp/batchI-station.png' });
console.log('shot ok');
await browser.close();
