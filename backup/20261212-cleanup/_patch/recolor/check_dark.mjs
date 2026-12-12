import fs from 'node:fs'
import { chromium } from 'playwright'
const EXEC = '/home/hp/.cache/ms-playwright/chromium_headless_shell-1254/chrome-headless-shell-linux64/chrome-headless-shell'
const TOKEN = fs.readFileSync('/tmp/admin_token.txt', 'utf8').trim()
const browser = await chromium.launch({ executablePath: EXEC, args: ['--no-sandbox'] })
const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } })
await ctx.addInitScript(() => localStorage.setItem('color-scheme', 'dark'))
await ctx.addCookies([{ name: 'Admin-Token', value: TOKEN, domain: '127.0.0.1', path: '/' }])
const page = await ctx.newPage()
await page.goto('http://127.0.0.1:18000/#/biz/order', { waitUntil: 'networkidle' })
await page.waitForTimeout(1800)
const b = await page.locator('.el-button--primary').first().evaluate((el) => {
  const s = getComputedStyle(el)
  return { bg: s.backgroundColor, color: s.color }
})
console.log('暗色 primary 按钮:', b)
const pager = await page.locator('.el-pager li.is-active').first().evaluate((el) => {
  const s = getComputedStyle(el)
  return { bg: s.backgroundColor, color: s.color }
}).catch(() => 'n/a')
console.log('暗色当前页码:', pager)
await page.screenshot({ path: '/tmp/rc-admin-dark.png' })
await browser.close()
