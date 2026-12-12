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

const tags = await page.locator('.el-table__body .el-tag').evaluateAll((els) => els.map((e) => e.textContent.trim()))
console.log('列表状态标签:', JSON.stringify(tags))
console.log('「收运中」出现次数:', await page.getByText('收运中', { exact: true }).count())
console.log('「作业中」出现次数:', await page.getByText('作业中', { exact: true }).count())
await page.screenshot({ path: '/tmp/wb-batchAF-status-text/order-list-AF.png', fullPage: true })

const editBtn = page.getByRole('button', { name: '修改', exact: true }).first()
await editBtn.click()
await page.locator('.el-dialog').waitFor({ state: 'visible' })
await page.waitForTimeout(500)
console.log('编辑弹窗「收运中」:', await page.locator('.el-dialog').getByText('收运中', { exact: true }).count())
console.log('编辑弹窗「作业中」:', await page.locator('.el-dialog').getByText('作业中', { exact: true }).count())
await page.screenshot({ path: '/tmp/wb-batchAF-status-text/edit-dialog-AF.png', fullPage: true })

await browser.close()
console.log('done')
