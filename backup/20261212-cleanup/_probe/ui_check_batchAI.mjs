import { chromium } from 'playwright'
import fs from 'fs'

const token = fs.readFileSync('/tmp/wb-batchAI-staff-menu/admin_token.txt', 'utf8').trim()
const browser = await chromium.launch({
  headless: true,
  executablePath: '/home/hp/.cache/ms-playwright/chromium_headless_shell-1254/chrome-headless-shell-linux64/chrome-headless-shell'
})
const ctx = await browser.newContext({ viewport: { width: 1500, height: 950 } })
await ctx.addCookies([{ name: 'Admin-Token', value: token, domain: '127.0.0.1', path: '/' }])
const page = await ctx.newPage()
await page.goto('http://127.0.0.1:18000/#/biz/staff', { waitUntil: 'networkidle' })
await page.waitForTimeout(3000)
await page.screenshot({ path: '/tmp/wb-batchAI-staff-menu/staff-page.png' })
const menu = await page.evaluate(() => {
  const m = document.querySelector('.el-menu')
  return m ? m.innerText : 'NO MENU :: ' + document.body.innerText.slice(0, 200)
})
console.log('--- 侧边栏文本 ---')
console.log(menu)
console.log('--- 页面标题 ---')
console.log(await page.title())
const body = await page.evaluate(() => document.body.innerText.slice(0, 600))
console.log('--- 页面正文片段 ---')
console.log(body)
await browser.close()
