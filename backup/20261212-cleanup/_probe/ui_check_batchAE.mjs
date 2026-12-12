import fs from 'fs'
import { chromium } from 'playwright'

const executablePath = '/home/hp/.cache/ms-playwright/chromium_headless_shell-1254/chrome-headless-shell-linux64/chrome-headless-shell'
const token = fs.readFileSync('/tmp/wb-batchAE-appoint-time/admin_token.txt', 'utf8').trim()

const browser = await chromium.launch({ executablePath, headless: true })
const ctx = await browser.newContext({ viewport: { width: 1600, height: 1000 } })
await ctx.addCookies([{ name: 'Admin-Token', value: token, domain: '127.0.0.1', path: '/' }])
const page = await ctx.newPage()
await page.goto('http://127.0.0.1:18000/#/biz/order', { waitUntil: 'domcontentloaded' })
await page.waitForSelector('.el-table__body', { timeout: 30000 })
await page.waitForTimeout(1200)

const addBtn = page.getByRole('button', { name: /新\s*增|后台录单/ }).first()
console.log('新增按钮 count:', await page.getByRole('button', { name: /新\s*增|后台录单/ }).count())
await addBtn.click()
await page.locator('.el-dialog').waitFor({ state: 'visible' })
await page.waitForTimeout(500)

const item = page.locator('.el-dialog .el-form-item').filter({ hasText: '收运时间' })
console.log('收运时间标签 count:', await item.count())
console.log('收运时间预填值:', await item.locator('input').inputValue())
console.log('弹窗内作业时间出现次数:', await page.locator('.el-dialog').getByText('作业时间', { exact: true }).count())
await page.screenshot({ path: '/tmp/wb-batchAE-appoint-time/create-dialog-AE.png', fullPage: true })

await page.goto('http://127.0.0.1:18000/#/biz/trace', { waitUntil: 'domcontentloaded' })
await page.waitForTimeout(1500)
console.log('收运时间线 count:', await page.getByText('收运时间线', { exact: true }).count())
console.log('作业时间线 count:', await page.getByText('作业时间线', { exact: true }).count())
await page.screenshot({ path: '/tmp/wb-batchAE-appoint-time/trace-AE.png', fullPage: true })

await browser.close()
console.log('screenshots saved')
