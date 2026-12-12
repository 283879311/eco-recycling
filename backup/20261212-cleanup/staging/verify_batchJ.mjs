// 批次 J 复验：回收单列表搜索面板默认展开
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
await page.goto("http://127.0.0.1:18000/#/biz/order", { waitUntil: "networkidle" });
await page.waitForTimeout(1800);

// 展开按钮是否还显示「展开」（若默认展开，按钮文案应为「收起」）
const toggleTexts = await page.locator("button").filter({ hasText: /展\s*开|收\s*起/ }).allInnerTexts();
console.log("切换按钮文案:", JSON.stringify(toggleTexts.map(t => t.trim())));

// 直接数搜索区可见的表单项
const items = page.locator(".el-form .el-form-item");
const n = await items.count();
for (let i = 0; i < n; i++) {
  const label = (await items.nth(i).locator(".el-form-item__label").innerText().catch(() => "?")).trim();
  const vis = await items.nth(i).isVisible();
  console.log(i, label, vis ? "可见" : "隐藏");
}
await page.screenshot({ path: "/tmp/batchJ-order.png" });
console.log("JS错误数:", errors.length);
await browser.close();
