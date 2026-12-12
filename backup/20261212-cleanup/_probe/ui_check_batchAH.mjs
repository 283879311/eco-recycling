import fs from 'fs'
import { chromium } from 'playwright'

const executablePath = '/home/hp/.cache/ms-playwright/chromium_headless_shell-1254/chrome-headless-shell-linux64/chrome-headless-shell'
const token = fs.readFileSync('/tmp/wb-batchAH-driver-name/admin_token.txt', 'utf8').trim()

const browser = await chromium.launch({ executablePath, headless: true })
const ctx = await browser.newContext({ viewport: { width: 1600, height: 1000 } })
await ctx.addCookies([{ name: 'Admin-Token', value: token, domain: '127.0.0.1', path: '/' }])
const page = await ctx.newPage()
await page.goto('http://127.0.0.1:18000/#/biz/trace?id=9030', { waitUntil: 'domcontentloaded' })
await page.waitForTimeout(2500)

const labels = await page.locator('.el-descriptions__label').evaluateAll((els) => els.map((e) => e.textContent.trim()))
console.log('详情标签:', JSON.stringify(labels))
console.log('「周星驰」出现次数:', await page.getByText('周星驰', { exact: true }).count())
console.log('「回收人员」出现次数:', await page.getByText('回收人员', { exact: true }).count())
console.log('「回收人员ID」出现次数:', await page.getByText('回收人员ID', { exact: true }).count())
await page.screenshot({ path: '/tmp/wb-batchAH-driver-name/trace-AH.png', fullPage: true })

await browser.close()
console.log('done')
