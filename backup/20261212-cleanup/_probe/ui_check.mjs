import fs from 'fs'
import { chromium } from 'playwright'

const executablePath = '/home/hp/.cache/ms-playwright/chromium_headless_shell-1254/chrome-headless-shell-linux64/chrome-headless-shell'
const token = fs.readFileSync('/tmp/wb-batchAA-order-crud/admin_token.txt', 'utf8').trim()

const browser = await chromium.launch({ executablePath, headless: true })
const ctx = await browser.newContext({ viewport: { width: 1600, height: 1000 } })
await ctx.addCookies([{ name: 'Admin-Token', value: token, domain: '127.0.0.1', path: '/' }])
const page = await ctx.newPage()
await page.goto('http://127.0.0.1:18000/#/biz/order', { waitUntil: 'domcontentloaded' })
await page.waitForSelector('.el-table__body', { timeout: 30000 })
await page.waitForTimeout(1500)

console.log('selection cells:', await page.locator('.el-table-column--selection').count())
console.log('selectAll text:', await page.getByText('全选', { exact: true }).count())
console.log('selectNone text:', await page.getByText('全不选', { exact: true }).count())
console.log('delete buttons:', await page.getByRole('button', { name: '删除', exact: true }).count())
console.log('edit buttons:', await page.getByRole('button', { name: '修改', exact: true }).count())

const selectAll = page.getByText('全选', { exact: true }).first()
if (await selectAll.count()) {
  await selectAll.click()
  await page.waitForTimeout(500)
  console.log('checked after selectAll:', await page.locator('.el-checkbox.is-checked').count())
  await page.getByText('全不选', { exact: true }).first().click()
  await page.waitForTimeout(500)
  console.log('checked after selectNone:', await page.locator('.el-checkbox.is-checked').count())
}

await page.screenshot({ path: '/tmp/wb-batchAA-order-crud/order-list.png', fullPage: true })
await browser.close()
console.log('screenshot saved')
