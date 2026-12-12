import { chromium } from 'playwright';
import fs from 'fs';

const token = fs.readFileSync('/tmp/token.txt', 'utf8').trim();
const exe = '/home/hp/.cache/ms-playwright/chromium_headless_shell-1254/chrome-headless-shell-linux64/chrome-headless-shell';

const browser = await chromium.launch({ executablePath: exe, args: ['--no-sandbox'] });
const context = await browser.newContext({ viewport: { width: 1500, height: 950 } });
await context.addCookies([{ name: 'Admin-Token', value: token, url: 'http://127.0.0.1:18000' }]);
const page = await context.newPage();

const errors = [];
page.on('pageerror', (e) => errors.push('pageerror: ' + e.message));
page.on('console', (m) => { if (m.type() === 'error' && !/unload is not allowed/.test(m.text())) errors.push('console: ' + m.text()); });

await page.goto('http://127.0.0.1:18000/#/biz/setting', { waitUntil: 'networkidle' });
await page.waitForTimeout(2500);

// 找到第一行的编辑按钮（页面上有隐藏的重复按钮，必须限定在表格行内）
const editBtn = page.locator('.el-table__row').first().locator('button', { hasText: /编辑|修改/ }).first();
const hasRow = await page.locator('.el-table__row').count();
console.log('站点列表行数:', hasRow);

if (await editBtn.count()) {
  await editBtn.click();
  await page.waitForTimeout(1200);

  const mapBtn = page.locator('.el-dialog button', { hasText: /地图选点/ }).first();
  const hasMapBtn = await mapBtn.count();
  console.log('表单里「地图选点」按钮:', hasMapBtn ? '有' : '没有');

  if (hasMapBtn) {
    await mapBtn.click();
    await page.waitForTimeout(4000);
    const state = await page.evaluate(() => {
      const dlg = document.querySelector('.map-picker');
      if (!dlg) return { open: false };
      return {
        open: true,
        error: (document.querySelector('.map-picker__mask') || {}).innerText || '',
        coord: (document.querySelector('.map-picker__coord') || {}).innerText || '',
        mapRendered: !!document.querySelector('.map-picker__map > div'),
      };
    });
    console.log('选点弹窗:', JSON.stringify(state));
    await page.screenshot({ path: '/tmp/picker-regress.png' });
  }
} else {
  console.log('没有编辑按钮');
}

console.log('页面错误:', errors.length ? JSON.stringify(errors.slice(0, 3)) : '无');
await browser.close();
console.log('OK');
