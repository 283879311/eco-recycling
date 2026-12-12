import fs from 'fs'
import { chromium } from 'playwright'

const executablePath = '/home/hp/.cache/ms-playwright/chromium_headless_shell-1254/chrome-headless-shell-linux64/chrome-headless-shell'
const token = fs.readFileSync('/tmp/wb-batchAE-appoint-time/admin_token.txt', 'utf8').trim()
const oid = fs.readFileSync('/tmp/wb-batchAE-appoint-time/ui_test_order.txt', 'utf8').trim()

const browser = await chromium.launch({ executablePath, headless: true })
const ctx = await browser.newContext({ viewport: { width: 1600, height: 1000 } })
await ctx.addCookies([{ name: 'Admin-Token', value: token, domain: '127.0.0.1', path: '/' }])
const page = await ctx.newPage()
await page.goto('http://127.0.0.1:18000/#/biz/order', { waitUntil: 'domcontentloaded' })
await page.waitForSelector('.el-table__body', { timeout: 30000 })
await page.waitForTimeout(1200)

const editBtn = page.getByRole('button', { name: '修改', exact: true }).first()
console.log('修改按钮 count:', await page.getByRole('button', { name: '修改', exact: true }).count())
await editBtn.click()
await page.locator('.el-dialog').waitFor({ state: 'visible' })
await page.waitForTimeout(500)

const input = page.locator('.el-dialog .el-form-item').filter({ hasText: '收运时间' }).locator('input')
console.log('回填值:', await input.inputValue())
await input.fill('')
await input.press('Tab')
await page.waitForTimeout(300)
console.log('清空后值:', await input.inputValue())

await page.locator('.el-dialog__footer .el-button--primary').click()
await page.waitForTimeout(1000)
console.log('弹窗是否关闭:', await page.locator('.el-dialog').isVisible().catch(() => false))
await page.screenshot({ path: '/tmp/wb-batchAE-appoint-time/ui-clear-save-AE.png', fullPage: true })

await browser.close()
console.log('done, order id =', oid)
