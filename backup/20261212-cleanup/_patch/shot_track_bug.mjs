import { chromium } from 'playwright';
import fs from 'fs';

const token = fs.readFileSync('/tmp/token.txt', 'utf8').trim();
const exe = '/home/hp/.cache/ms-playwright/chromium_headless_shell-1254/chrome-headless-shell-linux64/chrome-headless-shell';
const orderId = process.argv[2] || '9037';

const browser = await chromium.launch({ executablePath: exe, args: ['--no-sandbox'] });
const context = await browser.newContext({ viewport: { width: 1500, height: 1000 } });
await context.addCookies([{ name: 'Admin-Token', value: token, url: 'http://127.0.0.1:18000' }]);
const page = await context.newPage();

const errors = [];
const tiles = [];
page.on('pageerror', (e) => errors.push('pageerror: ' + e.message));
page.on('console', (m) => { if (m.type() === 'error') errors.push('console: ' + m.text()); });
page.on('response', (r) => {
  const u = r.url();
  if (u.includes('tianditu')) tiles.push(`${r.status()} ${u.slice(0, 110)}`);
});

await page.goto(`http://127.0.0.1:18000/#/biz/trace?id=${orderId}`, { waitUntil: 'networkidle' });
await page.waitForTimeout(4000);

const body = await page.evaluate(() => {
  const el = document.querySelector('.track-map');
  if (!el) return { found: false };
  const box = el.querySelector('.track-map__body');
  const canvas = el.querySelector('.track-map__canvas');
  const r = el.getBoundingClientRect();
  const br = box ? box.getBoundingClientRect() : null;
  const cr = canvas ? canvas.getBoundingClientRect() : null;
  // 天地图内部结构
  const inner = canvas ? [...canvas.children].map((c) => {
    const s = getComputedStyle(c);
    const b = c.getBoundingClientRect();
    return `${c.className || c.tagName} w=${Math.round(b.width)} h=${Math.round(b.height)} pos=${s.position} z=${s.zIndex}`;
  }) : [];
  const imgs = canvas ? canvas.querySelectorAll('img').length : 0;
  const divs = canvas ? canvas.querySelectorAll('div').length : 0;
  return {
    found: true,
    text: el.innerText.replace(/\n+/g, ' | '),
    host: { w: Math.round(r.width), h: Math.round(r.height) },
    body: br ? { w: Math.round(br.width), h: Math.round(br.height) } : null,
    canvas: cr ? { w: Math.round(cr.width), h: Math.round(cr.height) } : null,
    inner: inner.slice(0, 12),
    imgCount: imgs,
    divCount: divs,
  };
});
console.log('track-map:', JSON.stringify(body, null, 1));
console.log('tianditu 请求数:', tiles.length);
console.log(tiles.slice(0, 6).join('\n'));
console.log('错误:', errors.length ? JSON.stringify(errors.slice(0, 6)) : '无');

await page.screenshot({ path: '/tmp/track-bug-full.png', fullPage: true });
const el = await page.$('.track-map');
if (el) await el.screenshot({ path: '/tmp/track-bug-el.png' });
await browser.close();
console.log('OK');
