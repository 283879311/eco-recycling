import fs from 'fs'
import { chromium } from 'playwright'

const executablePath = '/home/hp/.cache/ms-playwright/chromium_headless_shell-1254/chrome-headless-shell-linux64/chrome-headless-shell'
const token = fs.readFileSync('/tmp/wb-batchAD-remove-supply/admin_token.txt', 'utf8').trim()

const browser = await chromium.launch({ executablePath, headless: true })
const ctx = await browser.newContext({ viewport: { width: 1600, height: 1000 } })
await ctx.addCookies([{ name: 'Admin-Token', value: token, domain: '127.0.0.1', path: '/' }])
const page = await ctx.newPage()
await page.goto('http://127.0.0.1:18000/#/biz/order', { waitUntil: 'domcontentloaded' })
await page.waitForSelector('.el-table__body', { timeout: 30000 })
await page.waitForTimeout(1500)

console.log('已完成 occurrences:', await page.getByText('已完成', { exact: true }).count())
console.log('已回场 occurrences:', await page.getByText('已回场', { exact: true }).count())
console.log('补录 occurrences:', await page.getByText('补录', { exact: true }).count())
console.log('动作按钮(操作) count:', await page.getByRole('button', { name: '操作', exact: true }).count())
console.log('state dropdown options:', await page.evaluate(() => {
  const tags = document.querySelectorAll('.el-table__body .el-tag')
  return Array.from(tags).map((t) => t.textContent.trim()).filter((x) => x)
}))

await page.screenshot({ path: '/tmp/wb-batchAD-remove-supply/order-list-AD.png', fullPage: true })

// 回溯页
await page.goto('http://127.0.0.1:18000/#/biz/trace', { waitUntil: 'domcontentloaded' })
await page.waitForTimeout(1500)
console.log('trace page url:', page.url())
await page.screenshot({ path: '/tmp/wb-batchAD-remove-supply/trace-AD.png', fullPage: true })

await browser.close()
console.log('screenshots saved')
