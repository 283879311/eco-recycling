import { chromium } from 'playwright';
import fs from 'fs';

const token = fs.readFileSync('/tmp/token.txt', 'utf8').trim();
const exe = '/home/hp/.cache/ms-playwright/chromium_headless_shell-1254/chrome-headless-shell-linux64/chrome-headless-shell';
const API = 'http://127.0.0.1:8000';

async function driverLogin() {
  const r = await fetch(API + '/app/driver/login', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ username: 'YG001', password: '<TEST_PASSWORD>' }),
  });
  const d = await r.json();
  return d.token || (d.data && d.data.token);
}

async function addLoadRecord() {
  const t = await driverLogin();
  const body = {
    orderId: 9037,
    photos: ['/static/upload/e2e-autorefresh.jpg'],
    goodsList: [{ goodsName: '旧家电', categoryId: null }],
    clientTime: new Date().toISOString(),
    remark: '【自动刷新测试·待清理】',
    lng: 121.320772,
    lat: 30.945465,
    accuracy: 180,
    address: '强恕小区（求仁路388弄1~80号临）',
  };
  const r = await fetch(API + '/app/driver/load', {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      'Idempotency-Key': 'autorefresh-' + Date.now(),
      'Authorization': 'Bearer ' + t,
    },
    body: JSON.stringify(body),
  });
  const d = await r.json();
  console.log('  插入记录:', d.code, d.msg, JSON.stringify(d.data || {}));
}

const browser = await chromium.launch({ executablePath: exe, args: ['--no-sandbox'] });
const context = await browser.newContext({ viewport: { width: 1500, height: 1000 } });
await context.addCookies([{ name: 'Admin-Token', value: token, url: 'http://127.0.0.1:18000' }]);
const page = await context.newPage();

await page.goto('http://127.0.0.1:18000/#/biz/trace?id=9037', { waitUntil: 'networkidle' });
await page.waitForTimeout(2500);

const countItems = () => page.evaluate(() => document.querySelectorAll('.el-timeline-item').length);
const toolbarText = () => page.evaluate(() => {
  const el = document.querySelector('.trace-toolbar');
  return el ? el.innerText.replace(/\n+/g, ' | ') : '(无)';
});

const before = await countItems();
console.log('打开时时间线:', before, '条');
console.log('工具条:', await toolbarText());

console.log('→ 从后端插入一条新记录（页面全程不操作）');
await addLoadRecord();

// 轮询间隔 30 秒，等够一轮多，看页面会不会自己更新
for (let i = 1; i <= 8; i++) {
  await page.waitForTimeout(5000);
  const n = await countItems();
  if (n > before) {
    console.log(`  第 ${i * 5} 秒：时间线变为 ${n} 条 ✅ 自动刷新生效`);
    console.log('  工具条:', await toolbarText());
    break;
  }
  if (i === 8) console.log(`  ${i * 5} 秒后仍是 ${n} 条 ❌ 未自动更新`);
}

// GPS 行与新增提示
const gpsRows = await page.evaluate(() =>
  [...document.querySelectorAll('.event-row')]
    .map((el) => el.innerText.replace(/\n+/g, ' ').trim())
    .filter((t) => t.startsWith('GPS'))
);
console.log('GPS 行数:', gpsRows.length);
gpsRows.forEach((t) => console.log('  -', t));

const newTag = await page.evaluate(() => {
  const el = document.querySelector('.trace-toolbar__new');
  return el ? el.innerText.trim() : null;
});
console.log('新增提示标签:', newTag || '（已自动消失或未出现）');

await page.screenshot({ path: '/tmp/trace-3-after.png', fullPage: true });

// 再开地图弹窗确认坐标不被截断
const mapBtn = page.locator('.gps-map').last();
if (await mapBtn.count()) {
  await mapBtn.click();
  await page.waitForTimeout(3500);
  const metaRow = await page.evaluate(() => {
    const el = document.querySelector('.map-preview__meta .meta-row');
    return el ? el.innerText.replace(/\n+/g, ' | ') : '(无)';
  });
  console.log('弹窗系统坐标行:', metaRow);
  await page.screenshot({ path: '/tmp/trace-4-map2.png' });
}

await browser.close();
console.log('OK');
