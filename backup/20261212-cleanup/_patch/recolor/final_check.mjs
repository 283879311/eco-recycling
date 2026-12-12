import fs from 'node:fs'
import { chromium } from 'playwright'
const EXEC = '/home/hp/.cache/ms-playwright/chromium_headless_shell-1254/chrome-headless-shell-linux64/chrome-headless-shell'
const TOKEN = fs.readFileSync('/tmp/admin_token.txt', 'utf8').trim()
const browser = await chromium.launch({ executablePath: EXEC, args: ['--no-sandbox'] })
const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } })
await ctx.addCookies([{ name: 'Admin-Token', value: TOKEN, domain: '127.0.0.1', path: '/' }])
const page = await ctx.newPage()
await page.goto('http://127.0.0.1:18000/#/biz/order', { waitUntil: 'networkidle' })
await page.waitForTimeout(1800)

console.log('--ga-sidebar-bg :', await page.evaluate(() => getComputedStyle(document.documentElement).getPropertyValue('--ga-sidebar-bg').trim()))
console.log('--ga-sidebar-hover:', await page.evaluate(() => getComputedStyle(document.documentElement).getPropertyValue('--ga-sidebar-hover').trim()))

const tag = await page.locator('.el-tag').first().evaluate((el) => {
  const s = getComputedStyle(el)
  return { bg: s.backgroundColor, color: s.color }
}).catch(() => 'n/a')
console.log('首个 tag:', tag)

// 表格行 hover 高亮
const rowBg = await page.evaluate(() => {
  const td = document.querySelector('.el-table__body td')
  return td ? getComputedStyle(td).backgroundColor : 'n/a'
})
console.log('表格单元格底色:', rowBg)

// 强制切深色侧栏，验证深青
await page.evaluate(() => {
  const el = document.querySelector('.sidebar-container, .has-logo, aside')
  if (el) { el.classList.remove('rail-light'); el.classList.add('rail-dark') }
})
await page.waitForTimeout(400)
const railBg = await page.evaluate(() => {
  const el = document.querySelector('.rail-dark')
  return el ? getComputedStyle(el).backgroundColor : 'n/a'
})
console.log('深色侧栏底色:', railBg)
await page.screenshot({ path: '/tmp/rc-rail-dark.png' })
await browser.close()
