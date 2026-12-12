import { chromium } from 'playwright';
import fs from 'fs';

const token = fs.readFileSync('/tmp/token.txt', 'utf8').trim();
const exe = '/home/hp/.cache/ms-playwright/chromium_headless_shell-1254/chrome-headless-shell-linux64/chrome-headless-shell';

// 先用管理端登录态签发一枚本机令牌，供「已受信」场景使用
const issue = await fetch('http://127.0.0.1:18000/api/v1/login/device', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json', Authorization: 'Bearer ' + token },
  body: '{}',
});
const issueJson = await issue.json();
const deviceToken = issueJson?.data?.token;
console.log('签发令牌:', deviceToken ? deviceToken.slice(0, 12) + '…' : JSON.stringify(issueJson));

const browser = await chromium.launch({ executablePath: exe, args: ['--no-sandbox'] });

// ── 场景 1：全新浏览器（无令牌） ─────────────────────────────────────
{
  const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } });
  const page = await ctx.newPage();
  const errs = [];
  page.on('pageerror', (e) => errs.push(e.message));
  await page.goto('http://127.0.0.1:18000/#/login', { waitUntil: 'networkidle' });
  await page.waitForTimeout(1500);

  const hasCaptcha = await page.locator('.captcha-row').count();
  const hasRemember = await page.locator('.remember-row').count();
  const rememberChecked = await page.locator('.remember-row .el-checkbox').evaluate(
    (el) => el.classList.contains('is-checked'));
  console.log(`[场景1] 验证码行=${hasCaptcha} 记住本机=${hasRemember} 默认勾选=${rememberChecked}`);

  // 输一个错误验证码，看框有没有被清空
  await page.locator('.captcha-row input').fill('00000');
  await page.locator('.submit-btn').click();
  await page.waitForTimeout(2500);
  const codeValue = await page.locator('.captcha-row input').inputValue();
  const toast = await page.evaluate(() => {
    const el = document.querySelector('.el-message');
    return el ? el.innerText.trim() : '';
  });
  const imgChanged = await page.locator('.captcha-row img').count();
  console.log(`[场景1] 失败后验证码框="${codeValue}" 提示="${toast}" 新图已加载=${imgChanged > 0}`);
  await page.screenshot({ path: '/tmp/login-fresh.png' });
  console.log('[场景1] 页面错误:', errs.length ? JSON.stringify(errs.slice(0, 3)) : '无');
  await ctx.close();
}

// ── 场景 2：本机已受信 ───────────────────────────────────────────────
{
  const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } });
  await ctx.addInitScript((tk) => {
    localStorage.setItem('trusted-login-device', tk);
  }, deviceToken);
  const page = await ctx.newPage();
  const errs = [];
  page.on('pageerror', (e) => errs.push(e.message));
  await page.goto('http://127.0.0.1:18000/#/login', { waitUntil: 'networkidle' });
  await page.waitForTimeout(2000);

  const hasCaptcha = await page.locator('.captcha-row').count();
  const hasTrusted = await page.locator('.trusted-row').count();
  const hint = hasTrusted ? await page.locator('.trusted-row__text').innerText() : '';
  console.log(`[场景2] 验证码行=${hasCaptcha}（应为 0） 受信提示=${hasTrusted} 文案="${hint}"`);
  await page.screenshot({ path: '/tmp/login-trusted.png' });

  // 直接点登录（不填验证码）应能进系统
  await page.locator('.submit-btn').click();
  await page.waitForTimeout(3500);
  const url = page.url();
  console.log(`[场景2] 免验证码登录后 URL=${url}`);
  console.log('[场景2] 页面错误:', errs.length ? JSON.stringify(errs.slice(0, 3)) : '无');
  await ctx.close();
}

// ── 场景 3：点「不再记住」应回到验证码模式 ───────────────────────────
{
  const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } });
  await ctx.addInitScript((tk) => {
    localStorage.setItem('trusted-login-device', tk);
  }, deviceToken);
  const page = await ctx.newPage();
  await page.goto('http://127.0.0.1:18000/#/login', { waitUntil: 'networkidle' });
  await page.waitForTimeout(2000);
  await page.locator('.trusted-row__undo').click();
  await page.waitForTimeout(1500);
  const hasCaptcha = await page.locator('.captcha-row').count();
  const left = await page.evaluate(() => localStorage.getItem('trusted-login-device'));
  console.log(`[场景3] 点「不再记住」后 验证码行=${hasCaptcha}（应为 1） localStorage残留=${JSON.stringify(left)}`);
  await page.screenshot({ path: '/tmp/login-after-forget.png' });
  await ctx.close();
}

await browser.close();
