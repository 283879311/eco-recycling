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
page.on('pageerror', (e) => errors.push({ msg: e.message, stack: (e.stack || '').split('\n').slice(0, 8).join(' <- ') }));
page.on('console', (m) => {
  if (m.type() === 'error' && !m.text().includes('Permissions policy')) {
    errors.push({ msg: m.text(), stack: (m.location() ? JSON.stringify(m.location()) : '') });
  }
});

// 在天地图 API 加载后包一层，抓到 Polyline / Map 的调用点
await page.addInitScript(() => {
  const wrap = () => {
    const T = window.T;
    if (!T || T.__wrapped) return false;
    T.__wrapped = true;
    ['Map', 'Marker', 'Polyline', 'Icon', 'LngLat', 'InfoWindow'].forEach((k) => {
      const Orig = T[k];
      if (typeof Orig !== 'function') return;
      const Patched = function (...args) {
        try {
          return new.target ? new Orig(...args) : Orig.apply(this, args);
        } catch (err) {
          window.__errs = window.__errs || [];
          window.__errs.push(`${k}: ${err.message} | args=${JSON.stringify(args.map((a) => (a && a.constructor ? a.constructor.name : typeof a)))}`);
          throw err;
        }
      };
      Patched.prototype = Orig.prototype;
      Object.setPrototypeOf(Patched, Orig);
      T[k] = Patched;
    });
    return true;
  };
  const iv = setInterval(() => { if (wrap()) clearInterval(iv); }, 100);
  setTimeout(() => clearInterval(iv), 15000);
});

await page.goto(`http://127.0.0.1:18000/#/biz/trace?id=${orderId}`, { waitUntil: 'networkidle' });
await page.waitForTimeout(5000);

const caught = await page.evaluate(() => window.__errs || []);
console.log('构造期错误:', JSON.stringify(caught, null, 1));
console.log('pageerror:', JSON.stringify(errors, null, 1));

await browser.close();
