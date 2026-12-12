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
await page.goto("http://127.0.0.1:18000/#/biz/setting", { waitUntil: "networkidle" });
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
await page.screenshot({ path: "/tmp/batchK-community.png" });
console.log("JS错误数:", errors.length);
await browser.close();
