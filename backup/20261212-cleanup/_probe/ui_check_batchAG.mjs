import fs from 'fs'
import { chromium } from 'playwright'

const executablePath = '/home/hp/.cache/ms-playwright/chromium_headless_shell-1254/chrome-headless-shell-linux64/chrome-headless-shell'
const token = fs.readFileSync('/tmp/wb-batchAF-status-text/admin_token.txt', 'utf8').trim()

const browser = await chromium.launch({ executablePath, headless: true })
const ctx = await browser.newContext({ viewport: { width: 1600, height: 1000 } })
await ctx.addCookies([{ name: 'Admin-Token', value: token, domain: '127.0.0.1', path: '/' }])
const page = await ctx.newPage()
await page.goto('http://127.0.0.1:18000/#/biz/order', { waitUntil: 'domcontentloaded' })
await page.waitForSelector('.el-table__body', { timeout: 30000 })
await page.waitForTimeout(1200)

const heads = await page.locator('.el-table__header th').evaluateAll((els) => els.map((e) => e.textContent.trim()))
console.log('列表表头:', JSON.stringify(heads))
console.log('「收运地址」计数:', await page.getByText('收运地址', { exact: true }).count())
console.log('「计划地址」计数:', await page.getByText('计划地址', { exact: true }).count())
console.log('「收货地址」计数:', await page.getByText('收货地址', { exact: true }).count())
await page.screenshot({ path: '/tmp/wb-batchAG-address-text/order-list-AG.png', fullPage: true })

const addBtn = page.getByRole('button', { name: /新\s*增|后台录单/ }).first()
await addBtn.click()
await page.locator('.el-dialog').waitFor({ state: 'visible' })
await page.waitForTimeout(400)
console.log('录单表单「收运地址」:', await page.locator('.el-dialog').getByText('收运地址', { exact: true }).count())
console.log('录单表单「计划地址」:', await page.locator('.el-dialog').getByText('计划地址', { exact: true }).count())
await page.screenshot({ path: '/tmp/wb-batchAG-address-text/form-AG.png', fullPage: true })
await page.locator('.el-dialog__footer .el-button').first().click()
await page.waitForTimeout(400)

await page.goto('http://127.0.0.1:18000/#/biz/trace', { waitUntil: 'domcontentloaded' })
await page.waitForTimeout(1500)
console.log('回溯页「收运地址」:', await page.getByText('收运地址', { exact: true }).count())
console.log('回溯页「计划地址」:', await page.getByText('计划地址', { exact: true }).count())
await page.screenshot({ path: '/tmp/wb-batchAG-address-text/trace-AG.png', fullPage: true })

await browser.close()
console.log('done')
