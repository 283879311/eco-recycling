import fs from 'node:fs'
import { chromium } from 'playwright'

const EXEC = '/home/hp/.cache/ms-playwright/chromium_headless_shell-1254/chrome-headless-shell-linux64/chrome-headless-shell'
const TOKEN = fs.readFileSync('/tmp/admin_token.txt', 'utf8').trim()
const BASE = 'http://127.0.0.1:18000'

const browser = await chromium.launch({ executablePath: EXEC, args: ['--no-sandbox'] })
const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } })
await ctx.addCookies([{ name: 'Admin-Token', value: TOKEN, domain: '127.0.0.1', path: '/' }])
const page = await ctx.newPage()
const errs = []
page.on('pageerror', (e) => errs.push('PAGEERROR ' + e.message))
page.on('console', (m) => { if (m.type() === 'error') errs.push('CONSOLE ' + m.text().slice(0, 200)) })

await page.goto(BASE + '/#/biz/staff', { waitUntil: 'networkidle' })
await page.waitForTimeout(1500)

const row = page.locator('tr', { hasText: 'YG909' }).first()
await row.waitFor({ timeout: 15000 })
console.log('row found')

await row.getByRole('button', { name: /审\s*核/ }).click()
const dlg = page.locator('.el-dialog').first()
await dlg.waitFor({ timeout: 10000 })
await page.waitForTimeout(1200)

await page.screenshot({ path: '/tmp/audit_nick.png', fullPage: false })

// 把弹窗资料区文本抓出来做断言
const text = await dlg.locator('.audit__profile').innerText()
console.log('--- profile text ---')
console.log(text)
console.log('--- errors ---')
console.log(errs.filter((e) => !e.includes('military')).join('\n') || '(none)')

await browser.close()
