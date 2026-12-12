import { chromium } from 'playwright';
import fs from 'fs';

const token = fs.readFileSync('/tmp/token.txt', 'utf8').trim();
const exe = '/home/hp/.cache/ms-playwright/chromium_headless_shell-1254/chrome-headless-shell-linux64/chrome-headless-shell';
const orderId = process.argv[2] || '9040';

const browser = await chromium.launch({ executablePath: exe, args: ['--no-sandbox'] });
const context = await browser.newContext({ viewport: { width: 1500, height: 1000 } });
await context.addCookies([{ name: 'Admin-Token', value: token, url: 'http://127.0.0.1:18000' }]);
const page = await context.newPage();
const errs = [];
page.on('pageerror', (e) => { if (!/military\.js/.test(e.stack || '')) errs.push(e.message); });

const tiles = {};
page.on('response', (r) => {
  const m = r.url().match(/\/?(vec|img|cva|cia|cta)_w\/wmts/);
  if (m) tiles[m[1]] = (tiles[m[1]] || 0) + 1;
});

await page.goto(`http://127.0.0.1:18000/#/biz/trace?id=${orderId}`, { waitUntil: 'networkidle' });
await page.waitForTimeout(4000);

const markers = () => page.evaluate(() => ({
  markers: document.querySelectorAll('.tdt-marker-icon').length,
  polyline: document.querySelectorAll('.track-map__canvas svg path').length,
  radios: [...document.querySelectorAll('.track-map__base .el-radio-button__inner')].map((el) => el.innerText.trim()),
}));
console.log('初始:', JSON.stringify(await markers()), JSON.stringify(tiles));
await page.locator('.track-map').screenshot({ path: '/tmp/track-vec.png' });

// 切影像
await page.getByText('影像', { exact: true }).click();
await page.waitForTimeout(3500);
console.log('切影像后:', JSON.stringify(await markers()), JSON.stringify(tiles));
await page.locator('.track-map').screenshot({ path: '/tmp/track-img.png' });

// 切回矢量
await page.getByText('矢量', { exact: true }).click();
await page.waitForTimeout(2500);
console.log('切回矢量:', JSON.stringify(await markers()), JSON.stringify(tiles));

console.log('错误:', errs.length ? JSON.stringify(errs.slice(0, 3)) : '无');
await browser.close();
