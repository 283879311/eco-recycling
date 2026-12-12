import { chromium } from 'playwright';
import fs from 'fs';
import { execSync } from 'child_process';

const token = fs.readFileSync('/tmp/token.txt', 'utf8').trim();
const exe = '/home/hp/.cache/ms-playwright/chromium_headless_shell-1254/chrome-headless-shell-linux64/chrome-headless-shell';
const MYSQL = `mysql -h127.0.0.1 -P33068 -ugoadmin -p<DB_PASSWORD> goadmin -N -e`;

const browser = await chromium.launch({ executablePath: exe, args: ['--no-sandbox'] });
const context = await browser.newContext({ viewport: { width: 1500, height: 980 } });
await context.addCookies([{ name: 'Admin-Token', value: token, url: 'http://127.0.0.1:18000' }]);
const page = await context.newPage();

let traceCalls = 0;
page.on('request', (r) => { if (/\/biz-order\/\d+\/trace/.test(r.url())) traceCalls++; });

const bar = () => page.evaluate(() => {
  const el = document.querySelector('.trace-toolbar');
  return el ? el.innerText.replace(/\n+/g, ' | ') : '(无)';
});
const itemCount = () => page.locator('.order-timeline .el-timeline-item').count();

console.log('=== 已结算单（9032）静默探测 ===');
await page.goto('http://127.0.0.1:18000/#/biz/trace?id=9032', { waitUntil: 'networkidle' });
await page.waitForTimeout(3000);

const before = await itemCount();
console.log('进入时工具条:', await bar());
console.log('时间线条数:', before, '（2 条装车 + 1 条回场结算）');
console.log('轨迹卡片:', (await page.locator('.track-map__mask').first().innerText()).trim());
console.log('初始 trace 请求数:', traceCalls);

execSync(`${MYSQL} "INSERT INTO biz_order_load_record (order_id,point_seq,server_time,data_source,address,district,remark) VALUES (9032,9,NOW(3),1,'静默探测测试地址','松江区','静默探测测试');"`);
const t0 = Date.now();
console.log('已插入一条后台补录记录，开始计时…');

// 30 秒不是结算单的节奏：等 40 秒应当仍无「有更新」，内容也不能被替换
await page.waitForTimeout(40000);
const bar40 = await bar();
const count40 = await itemCount();
console.log(`\n[+40s] 工具条: ${bar40}`);
console.log(`[+40s] 时间线条数: ${count40}  ${count40 === before ? '✅ 未被替换' : '❌ 被替换了'}`);
console.log(`[+40s] 「有更新」: ${bar40.includes('有更新') ? '❌ 提前出现（说明还在按 30 秒刷）' : '✅ 尚未出现（低频探测生效）'}`);

// 等到 2 分钟那一轮
let appeared = false;
for (let i = 0; i < 24; i++) {
  await page.waitForTimeout(5000);
  const b = await bar();
  if (b.includes('有更新')) {
    appeared = true;
    console.log(`\n[+${Math.round((Date.now() - t0) / 1000)}s] 出现「有更新」 ✅`);
    break;
  }
}
if (!appeared) console.log(`\n[+${Math.round((Date.now() - t0) / 1000)}s] ❌ 150 秒内未出现「有更新」`);

const countAfterProbe = await itemCount();
console.log(`探测命中后时间线条数: ${countAfterProbe}  ${countAfterProbe === before ? '✅ 内容仍未被替换' : '❌ 被自动替换了'}`);
await page.screenshot({ path: '/tmp/track-b1.png' });

// 点「有更新」应用
const tag = page.locator('.trace-toolbar__clickable').first();
if (await tag.count()) {
  await tag.click();
  await page.waitForTimeout(3000);
  const afterCount = await itemCount();
  const barD = await bar();
  console.log('\n点击「有更新」后:');
  console.log(`  时间线条数: ${afterCount}  ${afterCount === before + 1 ? '✅ 新记录已应用' : '❌ 未应用'}`);
  console.log(`  工具条: ${barD}`);
  console.log(`  「有更新」: ${barD.includes('有更新') ? '❌ 仍挂着' : '✅ 已收掉'}`);
  await page.screenshot({ path: '/tmp/track-b2.png' });
} else {
  console.log('❌ 没找到「有更新」标签');
}

execSync(`${MYSQL} "DELETE FROM biz_order_load_record WHERE order_id=9032 AND remark='静默探测测试';"`);
console.log('测试数据已清理，残留:',
  execSync(`${MYSQL} "SELECT COUNT(*) FROM biz_order_load_record WHERE remark='静默探测测试';"`).toString().trim());

await browser.close();
console.log('DONE');
