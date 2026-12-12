import fs from 'node:fs'
import { chromium } from 'playwright'

const EXEC = '/home/hp/.cache/ms-playwright/chromium_headless_shell-1254/chrome-headless-shell-linux64/chrome-headless-shell'
const TOKEN = fs.readFileSync('/tmp/admin_token.txt', 'utf8').trim()

const browser = await chromium.launch({ executablePath: EXEC, args: ['--no-sandbox'] })
const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } })
await ctx.addCookies([{ name: 'Admin-Token', value: TOKEN, domain: '127.0.0.1', path: '/' }])
const page = await ctx.newPage()

await page.goto('http://127.0.0.1:18000/#/biz/staff', { waitUntil: 'networkidle' })
await page.waitForTimeout(1200)
const row = page.locator('tr', { hasText: 'YG909' }).first()
await row.getByRole('button', { name: /审\s*核/ }).click()
await page.locator('.el-dialog').first().waitFor()
await page.waitForTimeout(800)

// 悬停脱敏账号，tooltip 应给出完整 openid（排查时能复制）
await page.locator('.audit__value--wx').hover()
await page.waitForTimeout(900)
const popper = page.locator('.el-popper').filter({ hasText: 'wx_' }).first()
const visible = await popper.isVisible().catch(() => false)
console.log('tooltip visible:', visible)
if (visible) console.log('tooltip text:', (await popper.innerText()).trim())

// 反例：后台创建的账号 username 是编号本身，不该被脱敏
await page.keyboard.press('Escape')
await page.waitForTimeout(600)
const row2 = page.locator('tr', { hasText: 'YG908' }).first()
await row2.getByRole('button', { name: /审\s*核/ }).click()
await page.locator('.el-dialog').first().waitFor()
await page.waitForTimeout(800)
console.log('--- YG908 profile ---')
console.log(await page.locator('.audit__profile').innerText())

await browser.close()
