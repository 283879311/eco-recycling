import { chromium } from 'playwright';
import fs from 'fs';

const token = fs.readFileSync('/tmp/token.txt', 'utf8').trim();
const exe = '/home/hp/.cache/ms-playwright/chromium_headless_shell-1254/chrome-headless-shell-linux64/chrome-headless-shell';

const browser = await chromium.launch({ executablePath: exe, args: ['--no-sandbox'] });
const context = await browser.newContext({ viewport: { width: 1500, height: 1000 } });
await context.addCookies([{ name: 'Admin-Token', value: token, url: 'http://127.0.0.1:18000' }]);
const page = await context.newPage();

const errors = [];
page.on('pageerror', (e) => errors.push('pageerror: ' + e.message));
page.on('console', (m) => { if (m.type() === 'error') errors.push('console: ' + m.text()); });

await page.goto('http://127.0.0.1:18000/#/biz/trace?id=9037', { waitUntil: 'networkidle' });
await page.waitForTimeout(2500);

// 工具条：最后更新时间 / 自动刷新标识 / 刷新按钮
const toolbar = await page.evaluate(() => {
  const el = document.querySelector('.trace-toolbar');
  return el ? el.innerText.replace(/\n+/g, ' | ') : '(没有工具条)';
});
console.log('工具条:', toolbar);

// 时间线里的 GPS 行
const gpsRows = await page.evaluate(() =>
  [...document.querySelectorAll('.event-row')]
    .map((el) => el.innerText.replace(/\n+/g, ' ').trim())
    .filter((t) => t.startsWith('GPS'))
);
console.log('GPS 行:', JSON.stringify(gpsRows));

await page.screenshot({ path: '/tmp/trace-1-page.png', fullPage: true });

// 点「地图」看预览弹窗
const mapBtn = page.locator('.gps-map').first();
if (await mapBtn.count()) {
  await mapBtn.click();
  await page.waitForTimeout(3500);
  const meta = await page.evaluate(() => {
    const el = document.querySelector('.map-preview');
    return el ? el.innerText.replace(/\n+/g, ' | ') : '(没有弹窗)';
  });
  console.log('地图弹窗:', meta.slice(0, 200));
  const hasCanvas = await page.evaluate(() => !!document.querySelector('.map-preview__map > div'));
  console.log('地图已渲染:', hasCanvas);
  await page.screenshot({ path: '/tmp/trace-2-map.png' });
} else {
  console.log('没找到地图按钮');
}

console.log('页面错误:', errors.length ? JSON.stringify(errors.slice(0, 5)) : '无');
await browser.close();
console.log('OK');
