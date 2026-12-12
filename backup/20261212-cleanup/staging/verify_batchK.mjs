// 批次 K 复验：地址一排 + 时间第二排（order 页），community 页地址第一排
import { chromium } from "/home/hp/go-admin/web/node_modules/playwright/index.mjs";
import fs from "fs";
const exe = "/home/hp/.cache/ms-playwright/chromium_headless_shell-1254/chrome-headless-shell-linux64/chrome-headless-shell";
const token = fs.readFileSync("/tmp/token.txt", "utf8").trim();
const browser = await chromium.launch({ executablePath: exe });
const ctx = await browser.newContext({ viewport: { width: 1600, height: 900 } });
await ctx.addCookies([{ name: "Admin-Token", value: token, url: "http://127.0.0.1:18000" }]);
const page = await ctx.newPage();
const errors = [];
page.on("pageerror", (e) => errors.push(String(e).slice(0, 100)));

async function dumpLabels(hash) {
  await page.goto("http://127.0.0.1:18000/#" + hash, { waitUntil: "networkidle" });
  await page.waitForTimeout(1800);
  const items = page.locator(".el-form .el-form-item");
  const n = await items.count();
  for (let i = 0; i < n; i++) {
    const it = items.nth(i);
    if (!(await it.isVisible())) continue;
    const label = (await it.locator(".el-form-item__label").innerText().catch(() => "?")).trim();
    const box = await it.boundingBox();
    if (box) console.log(`  [y=${Math.round(box.y)} x=${Math.round(box.x)}] ${label}`);
  }
}

console.log("== 回收单列表 /biz/order ==");
await dumpLabels("/biz/order");
await page.screenshot({ path: "/tmp/batchK-order.png" });

// 站点设置页里的小区面板：需要点小区 tab。先看页面结构
console.log("== 站点设置 /biz/setting（小区面板） ==");
await page.goto("http://127.0.0.1:18000/#/biz/setting", { waitUntil: "networkidle" });
await page.waitForTimeout(1500);
const tabs = await page.locator(".el-tabs__item, .el-radio-button, .el-segmented__item").allInnerTexts();
console.log("页面切换项:", JSON.stringify(tabs.map(t => t.trim())));
const cTab = page.locator(".el-tabs__item, .el-radio-button, .el-segmented__item").filter({ hasText: /小区|社区/ });
if (await cTab.count()) {
  await cTab.first().click();
  await page.waitForTimeout(1500);
  await dumpLabels("#/biz/setting");
  await page.screenshot({ path: "/tmp/batchK-community.png" });
} else {
  console.log("未找到小区切换项");
}
console.log("JS错误数:", errors.length);
await browser.close();
