const { chromium } = require('playwright');

(async () => {
  const browser = await chromium.launch({
    executablePath: '/home/hp/.cache/ms-playwright/chromium_headless_shell-1254/chrome-headless-shell-linux64/chrome-headless-shell',
  });
  const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } });
  await ctx.addCookies([{ name: 'Admin-Token', value: process.env.TOKEN, domain: '127.0.0.1', path: '/' }]);
  const page = await ctx.newPage();
  const errors = [];
  page.on('pageerror', (e) => errors.push(e.message));

  await page.goto('http://127.0.0.1:18000/#/biz/setting', { waitUntil: 'networkidle' });
  await page.waitForTimeout(1800);

  const headers = await page.locator('.el-table__header th').allInnerTexts();
  const bodyText = await page.innerText('body');
  console.log('表头:', JSON.stringify(headers.map((h) => h.replace(/\s+/g, ' ').trim())));
  console.log('表头含积分:', headers.some((h) => h.includes('积分')));
  console.log('页面出现「积分」字样:', bodyText.includes('积分'));
  console.log('原始key泄漏:', /biz\.[a-z]+\.[a-zA-Z]+/.test(bodyText));
  console.log('行数:', await page.locator('.el-table__body tbody tr').count());
  await page.screenshot({ path: '/home/hp/_probe/points-removed-list.png' });
  await page.screenshot({ path: '/home/hp/_probe/points-removed-list-full.png', fullPage: true });

  // 打开「新增」弹窗，确认表单里没有积分输入
  const addBtn = page.locator('button:has-text("新增")').first();
  if (await addBtn.count()) {
    await addBtn.click();
    await page.waitForTimeout(1200);
    const labels = await page.locator('.el-dialog .el-form-item__label').allInnerTexts();
    console.log('弹窗字段:', JSON.stringify(labels.map((l) => l.replace(/\s+/g, '').trim())));
    console.log('弹窗含积分:', labels.some((l) => l.includes('积分')));
    await page.screenshot({ path: '/home/hp/_probe/points-removed-form.png' });
  } else {
    console.log('未找到新增按钮');
  }

  console.log('JS 异常:', errors.length ? JSON.stringify(errors) : '无');
  await browser.close();
})().catch((e) => {
  console.error('ERR', e.message);
  process.exit(1);
});
