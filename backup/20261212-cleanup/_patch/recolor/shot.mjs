import fs from 'node:fs'
import { chromium } from 'playwright'

const EXEC = '/home/hp/.cache/ms-playwright/chromium_headless_shell-1254/chrome-headless-shell-linux64/chrome-headless-shell'
const TOKEN = fs.readFileSync('/tmp/admin_token.txt', 'utf8').trim()
const BASE = 'http://127.0.0.1:18000'

const browser = await chromium.launch({ executablePath: EXEC, args: ['--no-sandbox'] })
const errs = []
const keep = (e) => !e.includes('military') && !e.includes('Reading \'extend\'')

// ── 1. 登录页（浅色）──
let ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } })
let page = await ctx.newPage()
page.on('pageerror', (e) => errs.push('LOGIN PAGEERROR ' + e.message))
page.on('console', (m) => { if (m.type() === 'error') errs.push('LOGIN CONSOLE ' + m.text().slice(0, 160)) })
await page.goto(BASE + '/#/login', { waitUntil: 'networkidle' })
await page.waitForTimeout(1200)
await page.screenshot({ path: '/tmp/rc-login-light.png' })

console.log('=== 登录页（浅色）===')
console.log('stage 背景:', (await page.locator('.stage').evaluate((el) => getComputedStyle(el).backgroundImage)).slice(0, 90))
console.log('高亮文字色:', await page.locator('.hero-accent').evaluate((el) => getComputedStyle(el).color))
console.log('要点图标色:', await page.locator('.point-icon').first().evaluate((el) => getComputedStyle(el).color))
const btnStyle = await page.locator('.submit-btn').evaluate((el) => {
  const s = getComputedStyle(el)
  return { bg: s.backgroundImage, color: s.color }
})
console.log('登录按钮:', btnStyle)

// ── 2. 登录页（暗色）──
const dctx = await browser.newContext({ viewport: { width: 1440, height: 900 } })
await dctx.addInitScript(() => localStorage.setItem('color-scheme', 'dark'))
const dpage = await dctx.newPage()
await dpage.goto(BASE + '/#/login', { waitUntil: 'networkidle' })
await dpage.waitForTimeout(1000)
const darkOk = await dpage.evaluate(() => document.documentElement.classList.contains('dark'))
console.log('\n=== 登录页（暗色）=== dark class =', darkOk)
console.log('--ga-brand:', await dpage.evaluate(() => getComputedStyle(document.documentElement).getPropertyValue('--ga-brand').trim()))
await dpage.screenshot({ path: '/tmp/rc-login-dark.png' })

// ── 3. 后台（浅色）──
const actx = await browser.newContext({ viewport: { width: 1440, height: 900 } })
await actx.addCookies([{ name: 'Admin-Token', value: TOKEN, domain: '127.0.0.1', path: '/' }])
const apage = await actx.newPage()
apage.on('pageerror', (e) => errs.push('ADMIN PAGEERROR ' + e.message))
apage.on('console', (m) => { if (m.type() === 'error') errs.push('ADMIN CONSOLE ' + m.text().slice(0, 160)) })

await apage.goto(BASE + '/#/dashboard', { waitUntil: 'networkidle' })
await apage.waitForTimeout(2000)
await apage.screenshot({ path: '/tmp/rc-admin-dash.png' })
console.log('\n=== 后台首页 ===')
console.log('--ga-brand:', await apage.evaluate(() => getComputedStyle(document.documentElement).getPropertyValue('--ga-brand').trim()))
console.log('--el-color-primary:', await apage.evaluate(() => getComputedStyle(document.documentElement).getPropertyValue('--el-color-primary').trim()))
const navActive = await apage.locator('.el-menu-item.is-active').first().evaluate((el) => {
  const s = getComputedStyle(el)
  return { color: s.color, bg: s.backgroundColor }
}).catch(() => 'n/a')
console.log('侧栏选中项:', navActive)

await apage.goto(BASE + '/#/biz/order', { waitUntil: 'networkidle' })
await apage.waitForTimeout(1800)
await apage.screenshot({ path: '/tmp/rc-admin-order.png' })
const primaryBtn = await apage.locator('.el-button--primary').first().evaluate((el) => {
  const s = getComputedStyle(el)
  return { bg: s.backgroundColor, color: s.color }
}).catch(() => 'n/a')
console.log('订单页主按钮:', primaryBtn)
const linkColor = await apage.locator('.el-link--primary, .el-button--primary.is-link').first().evaluate((el) => getComputedStyle(el).color).catch(() => 'n/a')
console.log('链接色:', linkColor)

await apage.goto(BASE + '/#/biz/staff', { waitUntil: 'networkidle' })
await apage.waitForTimeout(1500)
await apage.screenshot({ path: '/tmp/rc-admin-staff.png' })

// ── 4. 后台（暗色）──
const adctx = await browser.newContext({ viewport: { width: 1440, height: 900 } })
await adctx.addInitScript(() => localStorage.setItem('color-scheme', 'dark'))
await adctx.addCookies([{ name: 'Admin-Token', value: TOKEN, domain: '127.0.0.1', path: '/' }])
const adpage = await adctx.newPage()
await adpage.goto(BASE + '/#/biz/order', { waitUntil: 'networkidle' })
await adpage.waitForTimeout(1800)
await adpage.screenshot({ path: '/tmp/rc-admin-dark.png' })
console.log('\n=== 后台暗色 ===')
console.log('--ga-brand:', await adpage.evaluate(() => getComputedStyle(document.documentElement).getPropertyValue('--ga-brand').trim()))
const darkBtn = await adpage.locator('.el-button--primary').first().evaluate((el) => getComputedStyle(el).backgroundColor).catch(() => 'n/a')
console.log('主按钮底色:', darkBtn)

console.log('\n=== 报错 ===')
console.log(errs.filter(keep).join('\n') || '(none)')

await browser.close()
