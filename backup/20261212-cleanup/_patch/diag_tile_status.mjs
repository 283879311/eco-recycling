import { chromium } from 'playwright';
import fs from 'fs';

const token = fs.readFileSync('/tmp/token.txt', 'utf8').trim();
const exe = '/home/hp/.cache/ms-playwright/chromium_headless_shell-1254/chrome-headless-shell-linux64/chrome-headless-shell';
const orderId = process.argv[2] || '9040';

const browser = await chromium.launch({ executablePath: exe, args: ['--no-sandbox'] });
const context = await browser.newContext({ viewport: { width: 1500, height: 1000 } });
await context.addCookies([{ name: 'Admin-Token', value: token, url: 'http://127.0.0.1:18000' }]);
const page = await context.newPage();

const fails = [];
const stats = {};
page.on('response', (r) => {
  const u = r.url();
  const m = u.match(/\/?(vec|img|cva|cia|cta)_w\/wmts/);
  if (!m) return;
  const kind = m[1];
  const st = r.status();
  stats[`${kind}:${st}`] = (stats[`${kind}:${st}`] || 0) + 1;
  if (st !== 200) fails.push(`${st} ${u.slice(0, 130)}`);
});
page.on('requestfailed', (r) => {
  if (r.url().includes('wmts')) fails.push(`FAILED ${r.failure()?.errorText} ${r.url().slice(0, 110)}`);
});

await page.goto(`http://127.0.0.1:18000/#/biz/trace?id=${orderId}`, { waitUntil: 'networkidle' });
await page.waitForTimeout(5000);

console.log('瓦片状态统计:', JSON.stringify(stats));
console.log('失败瓦片:', fails.length);
console.log(fails.slice(0, 10).join('\n'));

// 逐个检查已渲染瓦片图片的 naturalWidth，0 表示图裂
const broken = await page.evaluate(() =>
  [...document.querySelectorAll('.track-map__canvas img')]
    .filter((i) => i.naturalWidth === 0)
    .map((i) => i.src.slice(0, 90))
);
console.log('图裂瓦片:', broken.length, JSON.stringify(broken.slice(0, 5)));

await browser.close();
