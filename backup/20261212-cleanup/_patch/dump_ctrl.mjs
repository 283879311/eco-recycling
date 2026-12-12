import { chromium } from 'playwright';
import fs from 'fs';

const token = fs.readFileSync('/tmp/token.txt', 'utf8').trim();
const exe = '/home/hp/.cache/ms-playwright/chromium_headless_shell-1254/chrome-headless-shell-linux64/chrome-headless-shell';
const orderId = process.argv[2] || '9040';

const browser = await chromium.launch({ executablePath: exe, args: ['--no-sandbox'] });
const context = await browser.newContext({ viewport: { width: 1500, height: 1000 } });
await context.addCookies([{ name: 'Admin-Token', value: token, url: 'http://127.0.0.1:18000' }]);
const page = await context.newPage();

await page.goto(`http://127.0.0.1:18000/#/biz/trace?id=${orderId}`, { waitUntil: 'networkidle' });
await page.waitForTimeout(4000);

const dump = await page.evaluate(() => {
  const canvas = document.querySelector('.track-map__canvas');
  const walk = (el, depth = 0, out = []) => {
    [...el.children].forEach((c) => {
      const r = c.getBoundingClientRect();
      if (r.width > 4 && r.height > 4 && depth < 6) {
        out.push(`${'  '.repeat(depth)}${c.tagName}.${String(c.className).trim().split(/\s+/).join('.')} ${Math.round(r.width)}x${Math.round(r.height)} @${Math.round(r.left - canvas.getBoundingClientRect().left)},${Math.round(r.top - canvas.getBoundingClientRect().top)}`);
      }
      walk(c, depth + 1, out);
    });
    return out;
  };
  return walk(canvas).slice(0, 40);
});
console.log(dump.join('\n'));
await browser.close();
