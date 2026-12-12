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

const tileStats = {};
page.on('response', (r) => {
  const m = r.url().match(/\/?(vec|img|cva|cia|cta)_w\/wmts/);
  if (m) tileStats[`${m[1]}:${r.status()}`] = (tileStats[`${m[1]}:${r.status()}`] || 0) + 1;
});

await page.goto(`http://127.0.0.1:18000/#/biz/trace?id=${orderId}`, { waitUntil: 'networkidle' });
await page.waitForTimeout(4000);

// 控件 DOM
const ctrl = await page.evaluate(() => {
  const canvas = document.querySelector('.track-map__canvas');
  const cand = [...canvas.querySelectorAll('div')]
    .filter((d) => /mapType|maptype|MapType|layer/i.test(String(d.className)))
    .map((d) => ({ cls: String(d.className), html: d.innerHTML.slice(0, 200), rect: d.getBoundingClientRect() }));
  return { count: cand.length, first: cand.slice(0, 3) };
});
console.log('控件:', JSON.stringify(ctrl).slice(0, 700));
console.log('初始瓦片:', JSON.stringify(tileStats));

// 切卫星
const before = JSON.stringify(tileStats);
await page.locator('.track-map__canvas').hover({ position: { x: 1180, y: 40 } });
await page.waitForTimeout(600);
await page.mouse.click(0, 0);
const box = await page.locator('.track-map__canvas').boundingBox();
// 右上角控件大致位置：宽-60，高 30
await page.mouse.move(box.x + box.width - 50, box.y + 32);
await page.waitForTimeout(800);
await page.mouse.click(box.x + box.width - 50, box.y + 32);
await page.waitForTimeout(3000);
console.log('切卫星后瓦片:', JSON.stringify(tileStats));
console.log('有变化:', before !== JSON.stringify(tileStats));
await page.locator('.track-map').screenshot({ path: '/tmp/track-satellite.png' });
console.log('错误:', errs.length ? JSON.stringify(errs.slice(0, 3)) : '无');
await browser.close();
