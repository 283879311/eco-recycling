// 批次 M 验证：分类设置两级——造 木材→家具/桌子，确认二级行「添加」被禁用
import { chromium } from "/home/hp/go-admin/web/node_modules/playwright/index.mjs";
import fs from "fs";
const exe = "/home/hp/.cache/ms-playwright/chromium_headless_shell-1254/chrome-headless-shell-linux64/chrome-headless-shell";
const token = fs.readFileSync("/tmp/token.txt", "utf8").trim();
const browser = await chromium.launch({ executablePath: exe });
const ctx = await browser.newContext({ viewport: { width: 1600, height: 900 } });
await ctx.addCookies([{ name: "Admin-Token", value: token, url: "http://127.0.0.1:18000" }]);
const page = await ctx.newPage();
const errors = [];
page.on("pageerror", (e) => errors.push(String(e).slice(0, 120)));

await page.goto("http://127.0.0.1:18000/#/biz/category", { waitUntil: "networkidle" });
await page.waitForTimeout(2000);

// 1) 新增一级：木材
await page.locator("button").filter({ hasText: /新\s*增/ }).first().click();
await page.waitForTimeout(800);
let dialog = page.locator(".el-dialog:visible");
await dialog.locator(".el-form-item").filter({ hasText: "分类名" }).locator("input").fill("木材");
await dialog.locator("button").filter({ hasText: /确\s*定/ }).click();
await page.waitForTimeout(1200);

// 2) 在 木材 行点「添加」造两个二级
for (const name of ["家具", "桌子"]) {
  const row = page.locator(".el-table__row").filter({ hasText: "木材" }).first();
  await row.locator("button").filter({ hasText: /添\s*加/ }).first().click();
  await page.waitForTimeout(800);
  dialog = page.locator(".el-dialog:visible");
  await dialog.locator(".el-form-item").filter({ hasText: "分类名" }).locator("input").fill(name);
  await dialog.locator("button").filter({ hasText: /确\s*定/ }).click();
  await page.waitForTimeout(1200);
}

// 3) 二级行的「添加」按钮应禁用（不能建第三级）
const sub = page.locator(".el-table__row").filter({ hasText: "家具" }).first();
const addBtn = sub.locator("button").filter({ hasText: /添\s*加/ }).first();
console.log("二级行「添加」禁用:", await addBtn.isDisabled());

// 4) 上级下拉：二级节点应禁用不可选（编辑 家具 看上级下拉）
await sub.locator("button").filter({ hasText: /修\s*改/ }).first().click();
await page.waitForTimeout(800);
dialog = page.locator(".el-dialog:visible");
await dialog.locator(".el-form-item").filter({ hasText: "上级分类" }).locator(".el-select__wrapper").first().click({ force: true });
await page.waitForTimeout(800);
const opts = await page.locator(".el-select-dropdown:visible .el-select-dropdown__item").allInnerTexts();
console.log("上级下拉项:", JSON.stringify(opts.map(o => o.trim())));
const disabledOpts = await page.locator(".el-select-dropdown:visible .el-select-dropdown__item.is-disabled").allInnerTexts();
console.log("禁用项:", JSON.stringify(disabledOpts.map(o => o.trim())));
await page.keyboard.press("Escape");
await dialog.locator("button").filter({ hasText: /取\s*消/ }).click();
await page.waitForTimeout(500);

await page.screenshot({ path: "/tmp/batchM-category.png" });
console.log("JS错误数:", errors.length);
await browser.close();
