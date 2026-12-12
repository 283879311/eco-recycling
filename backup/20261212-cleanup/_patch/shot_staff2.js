const { chromium } = require('playwright')
const fs = require('fs')

const TOKEN = fs.readFileSync('/tmp/admin_token.txt', 'utf8').trim()
const EXE = '/home/hp/.cache/ms-playwright/chromium_headless_shell-1254/chrome-headless-shell-linux64/chrome-headless-shell'
const BASE = 'http://127.0.0.1:18000'

;(async () => {
  const browser = await chromium.launch({ executablePath: EXE })
  const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } })
  await ctx.addCookies([
    { name: 'Admin-Token', value: TOKEN, domain: '127.0.0.1', path: '/' },
  ])
  const page = await ctx.newPage()
  await page.goto(BASE + '/#/biz/staff', { waitUntil: 'domcontentloaded' })
  await page.waitForSelector('.el-table__row', { timeout: 30000 })
  await page.waitForTimeout(1500)
  await page.screenshot({ path: '/tmp/staff_list.png' })
  console.log('list ok')

  // 新增弹窗
  await page.locator('button:has-text("新 增")').first().click()
  await page.waitForTimeout(1000)
  await page.screenshot({ path: '/tmp/staff_add.png' })
  console.log('add ok')

  // 用「取 消」关闭，别用 Escape（可能被挂在别处）
  const cancel = page.locator('.el-dialog__footer button:has-text("取 消")')
  if (await cancel.count()) {
    await cancel.first().click()
  } else {
    await page.locator('.el-dialog__headerbtn').first().click()
  }
  await page.waitForTimeout(1200)

  // 编辑弹窗
  const edit = page.locator('.el-table__row button:has-text("修 改")').first()
  await edit.waitFor({ state: 'visible', timeout: 15000 })
  await edit.click()
  await page.waitForTimeout(1500)
  await page.screenshot({ path: '/tmp/staff_edit.png' })

  // 顺带确认编号输入框可用（可编辑）
  const inputs = page.locator('.el-dialog input')
  const n = await inputs.count()
  let staffNoVal = null
  for (let i = 0; i < n; i++) {
    const v = await inputs.nth(i).inputValue()
    if (/^YG\d+/.test(v)) { staffNoVal = v; break }
  }
  console.log('edit ok, staffNo input value =', staffNoVal)
  await browser.close()
})().catch((e) => { console.error('FAILED:', e.message); process.exit(1) })
