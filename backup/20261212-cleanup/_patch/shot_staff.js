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
    { name: 'Admin-Token', value: TOKEN, domain: '<SERVER_IP>', path: '/' },
  ])
  const page = await ctx.newPage()
  const errors = []
  page.on('console', (m) => { if (m.type() === 'error') errors.push(m.text()) })
  page.on('pageerror', (e) => errors.push('pageerror: ' + e.message))

  await page.goto(BASE + '/#/biz/staff', { waitUntil: 'networkidle' })
  await page.waitForTimeout(2500)
  await page.screenshot({ path: '/tmp/staff_list.png' })

  // 打开新增弹窗
  const addBtn = page.locator('button:has-text("新 增"), button:has-text("新增")').first()
  if (await addBtn.count()) {
    await addBtn.click()
    await page.waitForTimeout(1200)
    await page.screenshot({ path: '/tmp/staff_add.png' })
    await page.keyboard.press('Escape')
    await page.waitForTimeout(600)
  } else {
    console.log('ADD_BUTTON_NOT_FOUND')
  }

  // 打开编辑弹窗（第一行编辑按钮）
  const editBtn = page.locator('button:has-text("编 辑"), button:has-text("编辑")').first()
  if (await editBtn.count()) {
    await editBtn.click()
    await page.waitForTimeout(1200)
    await page.screenshot({ path: '/tmp/staff_edit.png' })
  } else {
    console.log('EDIT_BUTTON_NOT_FOUND')
  }

  console.log('console errors:', errors.length ? errors.slice(0, 5) : 'none')
  await browser.close()
})()
