import { chromium } from '/home/hp/go-admin/web/node_modules/playwright/index.mjs';
import fs from 'fs';

const exe = '/home/hp/.cache/ms-playwright/chromium_headless_shell-1254/chrome-headless-shell-linux64/chrome-headless-shell';
const token = fs.readFileSync('/tmp/token.txt', 'utf8').trim();
const browser = await chromium.launch({ executablePath: exe });
const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } });
await ctx.addCookies([{ name: 'Admin-Token', value: token, url: 'http://127.0.0.1:18000' }]);
const page = await ctx.newPage();
await page.goto('http://127.0.0.1:18000/#/biz/order', { waitUntil: 'networkidle' });
await page.waitForTimeout(2000);
await page.screenshot({ path: '/tmp/batchI-order-clean.png' });
console.log('shot ok');
await browser.close();
