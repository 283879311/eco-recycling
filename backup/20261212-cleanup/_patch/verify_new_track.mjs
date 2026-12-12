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

await page.goto(`http://127.0.0.1:18000/#/biz/trace?id=${orderId}`, { waitUntil: 'networkidle' });
await page.waitForTimeout(4500);

// 1. 区块顺序
const order = await page.evaluate(() =>
  [...document.querySelectorAll('.el-divider__text')].map((d) => d.innerText.trim())
);
console.log('区块顺序:', JSON.stringify(order));

// 2. 地图尺寸与位置
const geo = await page.evaluate(() => {
  const tm = document.querySelector('.track-map');
  const body = document.querySelector('.track-map__body');
  const canvas = document.querySelector('.track-map__canvas');
  if (!tm || !body || !canvas) return { found: false };
  const cb = canvas.getBoundingClientRect();
  const bb = body.getBoundingClientRect();
  const tb = document.querySelector('.event-timeline, .timeline, .order-timeline');
  return {
    found: true,
    bodyH: Math.round(bb.height),
    bodyW: Math.round(bb.width),
    canvas: `${Math.round(cb.width)}x${Math.round(cb.height)}`,
    mapTop: Math.round(cb.top + window.scrollY),
    timelineBottom: tb ? Math.round(tb.getBoundingClientRect().bottom + window.scrollY) : null,
  };
});
console.log('地图尺寸/位置:', JSON.stringify(geo));

// 3. 瓦片覆盖：canvas 宽 vs 瓦片 span
const cover = () => page.evaluate(() => {
  const c = document.querySelector('.track-map__canvas');
  const cr = c.getBoundingClientRect();
  const pick = [...c.querySelectorAll('img')].map((i) => i.getBoundingClientRect()).filter((r) => r.width > 100);
  if (!pick.length) return { tiles: 0 };
  return {
    canvasW: Math.round(cr.width),
    tileSpanW: Math.round(Math.max(...pick.map((r) => r.right)) - Math.min(...pick.map((r) => r.left))),
    tiles: pick.length,
  };
});
console.log('初始覆盖:', JSON.stringify(await cover()));

// 4. 缩窗口：触发 ResizeObserver → checkResize
await page.setViewportSize({ width: 1100, height: 900 });
await page.waitForTimeout(2500);
console.log('缩到 1100 后覆盖:', JSON.stringify(await cover()));

await page.setViewportSize({ width: 1500, height: 1000 });
await page.waitForTimeout(2500);
console.log('恢复 1500 后覆盖:', JSON.stringify(await cover()));

// 5. 点时间线「定位」：应滚动到地图
const beforeY = await page.evaluate(() => window.scrollY);
const locate = page.locator('.gps-map').first();
if (await locate.count()) {
  await locate.click();
  await page.waitForTimeout(1800);
  const afterY = await page.evaluate(() => window.scrollY);
  const inView = await page.evaluate(() => {
    const b = document.querySelector('.track-map__body').getBoundingClientRect();
    return b.top >= 0 && b.bottom <= window.innerHeight + 2;
  });
  const infoOpen = await page.evaluate(() => !!document.querySelector('.tdt-infoWindow-pane .tdt-infoWindow, .tdt-infoWindow'));
  console.log(`定位: scrollY ${beforeY} → ${afterY}, 地图完整可见=${inView}, 信息窗=${infoOpen}`);
} else {
  console.log('未找到「定位」按钮');
}

await page.screenshot({ path: '/tmp/new-trace-full.png', fullPage: true });
await page.locator('.track-map').screenshot({ path: '/tmp/new-track.png' });
console.log('错误:', errs.length ? JSON.stringify(errs.slice(0, 4)) : '无');
await browser.close();
