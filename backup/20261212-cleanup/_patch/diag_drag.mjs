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
page.on('pageerror', (e) => errs.push((e.stack || e.message).split('\n').slice(0, 10).join('\n')));

await page.goto(`http://127.0.0.1:18000/#/biz/trace?id=${orderId}`, { waitUntil: 'networkidle' });
await page.waitForTimeout(5000);
console.log('=== 初始报错 ===');
console.log(errs.join('\n---\n') || '无');

// 拖动地图：从中心往左上拖 300px
const box = await page.locator('.track-map__canvas').boundingBox();
const cx = box.x + box.width / 2;
const cy = box.y + box.height / 2;
let tileCount = 0;
page.on('response', (r) => { if (/wmts/.test(r.url())) tileCount += 1; });

await page.mouse.move(cx, cy);
await page.mouse.down();
for (let i = 1; i <= 10; i++) {
  await page.mouse.move(cx - i * 30, cy - i * 15);
  await page.waitForTimeout(30);
}
await page.mouse.up();
await page.waitForTimeout(3000);
console.log('拖动后新增瓦片请求:', tileCount);
console.log('拖动后报错:', errs.length, JSON.stringify(errs.slice(-2)));

const state = await page.evaluate(() => {
  const c = document.querySelector('.track-map__canvas');
  const imgs = [...c.querySelectorAll('img')];
  const vis = imgs.filter((i) => { const r = i.getBoundingClientRect(); return r.right > 0 && r.bottom > 0; });

  // 用 4 个点取样：画布四角里最靠外的瓦片是否覆盖
  const cr = c.getBoundingClientRect();
  const corners = [[cr.left + 5, cr.top + 5], [cr.right - 5, cr.top + 5], [cr.left + 5, cr.bottom - 5], [cr.right - 5, cr.bottom - 5]];
  const covered = corners.map(([x, y]) => {
    const el = document.elementFromPoint(x, y);
    return el ? `${el.tagName}${el.className ? '.' + String(el.className).split(' ')[0] : ''}` : 'null';
  });
  return { imgs: imgs.length, visible: vis.length, corners: covered };
});
console.log('拖动后地图状态:', JSON.stringify(state));
await page.screenshot({ path: '/tmp/diag-after-drag.png' });
await page.locator('.track-map').screenshot({ path: '/tmp/diag-track-after-drag.png' });
await browser.close();
