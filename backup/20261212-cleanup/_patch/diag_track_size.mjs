import { chromium } from 'playwright';
import fs from 'fs';

const token = fs.readFileSync('/tmp/token.txt', 'utf8').trim();
const exe = '/home/hp/.cache/ms-playwright/chromium_headless_shell-1254/chrome-headless-shell-linux64/chrome-headless-shell';
const orderId = process.argv[2] || '9040';

const browser = await chromium.launch({ executablePath: exe, args: ['--no-sandbox'] });
const context = await browser.newContext({ viewport: { width: 1500, height: 1000 } });
await context.addCookies([{ name: 'Admin-Token', value: token, url: 'http://127.0.0.1:18000' }]);
const page = await context.newPage();
const errors = [];
page.on('pageerror', (e) => errors.push('pageerror: ' + e.message));
page.on('console', (m) => { if (m.type() === 'error') errors.push('console: ' + m.text()); });

await page.goto(`http://127.0.0.1:18000/#/biz/trace?id=${orderId}`, { waitUntil: 'networkidle' });
await page.waitForTimeout(4000);

const probe = () => page.evaluate(() => {
  const canvas = document.querySelector('.track-map__canvas');
  if (!canvas) return null;
  const cr = canvas.getBoundingClientRect();
  const imgs = [...canvas.querySelectorAll('img')].map((i) => i.getBoundingClientRect());
  const pick = imgs.filter((r) => r.width > 100);
  const maxRight = pick.length ? Math.max(...pick.map((r) => r.right)) : 0;
  const minLeft = pick.length ? Math.min(...pick.map((r) => r.left)) : 0;
  const minTop = pick.length ? Math.min(...pick.map((r) => r.top)) : 0;
  const maxBottom = pick.length ? Math.max(...pick.map((r) => r.bottom)) : 0;
  const panes = [...canvas.querySelectorAll('.tdt-pane')].map((p) => {
    const r = p.getBoundingClientRect();
    const s = getComputedStyle(p);
    return `${p.className} ${Math.round(r.width)}x${Math.round(r.height)} transform=${s.transform}`;
  });
  const tiles = [...canvas.querySelectorAll('.tdt-tile-layer, .tdt-layer, .tdt-overlay-pane')].map((p) => {
    const r = p.getBoundingClientRect();
    return `${p.className} ${Math.round(r.width)}x${Math.round(r.height)}`;
  });
  return {
    canvas: `${Math.round(cr.width)}x${Math.round(cr.height)} left=${Math.round(cr.left)} right=${Math.round(cr.right)}`,
    tileImgCount: pick.length,
    tileSpan: `x ${Math.round(minLeft)}→${Math.round(maxRight)} (宽 ${Math.round(maxRight - minLeft)}) y ${Math.round(minTop)}→${Math.round(maxBottom)}`,
    gapRight: Math.round(cr.right - maxRight),
    panes,
    layers: tiles,
  };
});

console.log('--- 初始 ---');
console.log(JSON.stringify(await probe(), null, 1));

// 方案 A：手动触发 window resize（天地图会 checkResize）
await page.evaluate(() => window.dispatchEvent(new Event('resize')));
await page.waitForTimeout(2500);
console.log('--- dispatch resize 后 ---');
console.log(JSON.stringify(await probe(), null, 1));
await page.screenshot({ path: '/tmp/diag-after-resize.png' });

console.log('错误:', errors.length ? JSON.stringify(errors.slice(0, 6)) : '无');
await browser.close();
