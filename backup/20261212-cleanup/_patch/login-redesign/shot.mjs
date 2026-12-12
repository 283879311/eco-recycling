import { chromium } from 'playwright'

const EXEC = '/home/hp/.cache/ms-playwright/chromium_headless_shell-1254/chrome-headless-shell-linux64/chrome-headless-shell'
const BASE = 'http://127.0.0.1:18000/#/login'

const browser = await chromium.launch({ executablePath: EXEC, args: ['--no-sandbox'] })
const errs = []

// ── 桌面 ──
let ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } })
let page = await ctx.newPage()
page.on('pageerror', (e) => errs.push('PAGEERROR ' + e.message))
page.on('console', (m) => { if (m.type() === 'error') errs.push('CONSOLE ' + m.text().slice(0, 160)) })
await page.goto(BASE, { waitUntil: 'networkidle' })
await page.waitForTimeout(1200)
await page.screenshot({ path: '/tmp/login-hero-desktop.png' })

console.log('--- 桌面 1440x900 ---')
console.log('品牌:', await page.locator('.brand').innerText())
console.log('徽标:', await page.locator('.brand-badge').innerText())
console.log('眉标:', await page.locator('.hero-eyebrow').innerText())
console.log('标题:', (await page.locator('.hero-title').innerText()).replace(/\n/g, ' / '))
console.log('要点数:', await page.locator('.point').count())
console.log('要点:', (await page.locator('.points').innerText()).replace(/\n/g, ' | '))
console.log('页脚:', await page.locator('.foot-note').innerText())
console.log('账号提示:', await page.locator('.panel-hint').innerText())
console.log('副标题(须与旧版一致):', await page.locator('.panel-sub').innerText())
const stageBg = await page.locator('.stage').evaluate((el) => getComputedStyle(el).backgroundImage)
console.log('左侧背景:', stageBg.slice(0, 80))

// ── 平板 1024 宽：三列应变单列 ──
await page.setViewportSize({ width: 1024, height: 800 })
await page.waitForTimeout(600)
const cols = await page.locator('.points').evaluate((el) => getComputedStyle(el).gridTemplateColumns)
console.log('\n--- 1024 宽要点列数:', cols, '(应为单列) ---')
await page.screenshot({ path: '/tmp/login-hero-tablet.png' })

// ── 手机 375x667 ──
const mctx = await browser.newContext({ viewport: { width: 375, height: 667 }, isMobile: true, hasTouch: true, deviceScaleFactor: 2 })
const mpage = await mctx.newPage()
await mpage.goto(BASE, { waitUntil: 'networkidle' })
await mpage.waitForTimeout(1000)
const btn = await mpage.locator('.submit-btn').boundingBox()
const scrollH = await mpage.evaluate(() => document.documentElement.scrollHeight)
const stageVisible = await mpage.locator('.stage').isVisible()
const heroVisible = await mpage.locator('.mobile-hero').isVisible()
console.log('\n--- 手机 375x667 ---')
console.log('左侧主视觉隐藏:', !stageVisible)
console.log('紧凑版可见:', heroVisible)
console.log('紧凑版文字:', (await mpage.locator('.mobile-hero').innerText()).replace(/\n/g, ' / '))
console.log('登录按钮底边 y:', btn ? Math.round(btn.y + btn.height) : 'n/a', '/ 视口 667')
console.log('页面总高:', scrollH, '(<=667 表示不滚动)')
await mpage.screenshot({ path: '/tmp/login-hero-mobile.png' })

console.log('\n--- 报错 ---')
console.log(errs.join('\n') || '(none)')

await browser.close()
