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

const errs = [];
page.on('console', (m) => { if (m.type() === 'error') errs.push(m.text().slice(0, 200)); });

const bar = () => page.evaluate(() => {
  const el = document.querySelector('.trace-toolbar');
  return el ? el.innerText.replace(/\n+/g, ' | ') : '(无)';
});
const itemCount = () => page.locator('.order-timeline .el-timeline-item').count();

// ───────────── A. 内嵌轨迹图（9040，2 个定位点） ─────────────
console.log('=== A. 内嵌轨迹图 / 订单 9040 ===');
await page.goto('http://127.0.0.1:18000/#/biz/trace?id=9040', { waitUntil: 'networkidle' });
await page.waitForTimeout(5000);

console.log('工具条:', await bar());
console.log('轨迹卡片标题:', (await page.locator('.track-map__count').first().innerText().catch(() => '(无)')).trim());

const mapInfo = await page.evaluate(() => {
  const canvas = document.querySelector('.track-map__canvas');
  const mask = document.querySelector('.track-map__mask');
  const byClass = (sel) => document.querySelectorAll(sel).length;
  return {
    canvasChildren: canvas ? canvas.children.length : -1,
    canvasHTML: canvas ? canvas.innerHTML.length : -1,
    maskText: mask ? mask.innerText.trim() : null,
    markerImgs: byClass('.track-map__canvas img'),
    svgOrCanvas: byClass('.track-map__canvas svg') + byClass('.track-map__canvas canvas'),
    containerCls: canvas && canvas.firstElementChild ? canvas.firstElementChild.className : null,
  };
});
console.log('地图 DOM:', JSON.stringify(mapInfo));

const h = await page.evaluate(() => document.querySelector('.track-map__body')?.getBoundingClientRect().height);
console.log('地图高度:', h);

// 点时间线上第一条「定位」，应弹出信息窗
const locate = page.locator('.order-timeline button', { hasText: /定位/ }).first();
console.log('时间线上「定位」按钮数:', await page.locator('.order-timeline button', { hasText: /定位/ }).count());
if (await locate.count()) {
  await locate.click();
  await page.waitForTimeout(1800);
  const iw = await page.evaluate(() => {
    const cands = document.querySelectorAll('[class*="info-window"], [class*="InfoWindow"], .tdt-info-window, [class*="infowin"]');
    const arr = [...cands].map((e) => ({ cls: e.className, txt: e.innerText.replace(/\n+/g, ' / ').slice(0, 120) }));
    return arr;
  });
  console.log('信息窗:', JSON.stringify(iw, null, 0));
}
await page.screenshot({ path: '/tmp/track-a.png', fullPage: false });

// ───────────── B. 已结算单的静默探测（9032） ─────────────
console.log('\n=== B. 已结算单静默探测 / 订单 9032 ===');
await page.goto('http://127.0.0.1:18000/#/biz/trace?id=9032', { waitUntil: 'networkidle' });
await page.waitForTimeout(3500);

const barB = await bar();
const beforeCount = await itemCount();
console.log('工具条:', barB);
console.log('时间线条数:', beforeCount);
const emptyHint = await page.locator('.track-map__mask').first().innerText().catch(() => '(无)');
console.log('轨迹卡片空态:', emptyHint.trim());

// 插一条后台补录记录（无坐标），模拟「结算后数据仍在变」
execSync(`${MYSQL} "INSERT INTO biz_order_load_record (order_id,point_seq,server_time,data_source,address,district,remark) VALUES (9032,9,NOW(3),1,'静默探测测试地址','松江区','静默探测测试');"`);
console.log('已插入测试记录（9032, point_seq=9）');

// 切到首页再切回来：onActivated 触发一次探测（与 2 分钟定时器走同一段代码）
const tabSel = await page.evaluate(() => {
  const cands = ['.tags-view-item', '.tags-view__item', '.tags-view .router-link-active', '.el-tabs__item'];
  for (const s of cands) if (document.querySelectorAll(s).length) return s;
  return null;
});
await page.locator(tabSel, { hasText: '首页' }).first().click();
await page.waitForTimeout(1200);
await page.locator(tabSel, { hasText: '作业回溯' }).first().click();
await page.waitForTimeout(4000);

const barC = await bar();
const duringCount = await itemCount();
console.log('切回后工具条:', barC);
console.log(`内容是否被自动替换: 时间线条数 ${beforeCount} -> ${duringCount}  ${duringCount === beforeCount ? '✅ 未替换（等运营确认）' : '❌ 被自动替换了'}`);
console.log('是否出现「有更新」:', barC.includes('有更新') ? '✅' : '❌');
console.log('是否仍显示「静默检测中」/「自动刷新中」:', /静默检测中|自动刷新中/.test(barC) ? '是' : '否');
await page.screenshot({ path: '/tmp/track-b1.png', fullPage: false });

// 点「有更新」应用
const tag = page.locator('.trace-toolbar__clickable').first();
if (await tag.count()) {
  await tag.click();
  await page.waitForTimeout(3000);
  const afterCount = await itemCount();
  const barD = await bar();
  console.log('\n点击「有更新」后:');
  console.log(`  时间线条数: ${afterCount}  ${afterCount === beforeCount + 1 ? '✅ 已应用新记录' : '❌ 未应用'}`);
  console.log(`  工具条: ${barD}`);
  console.log(`  「有更新」是否收掉: ${barD.includes('有更新') ? '❌ 仍在' : '✅ 已收掉'}`);
  await page.screenshot({ path: '/tmp/track-b2.png', fullPage: false });
} else {
  console.log('❌ 没找到「有更新」标签');
}

// 清理
execSync(`${MYSQL} "DELETE FROM biz_order_load_record WHERE order_id=9032 AND remark='静默探测测试';"`);
const left = execSync(`${MYSQL} "SELECT COUNT(*) FROM biz_order_load_record WHERE remark='静默探测测试';"`).toString().trim();
console.log('\n测试数据已清理，残留:', left);

if (errs.length) console.log('\n浏览器控制台错误:', JSON.stringify(errs.slice(0, 6), null, 0));
else console.log('无控制台错误');

await browser.close();
console.log('DONE');
