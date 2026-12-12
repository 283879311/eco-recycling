import { chromium } from 'playwright'
import fs from 'fs'

const token = fs.readFileSync('/tmp/wb-batchAI-staff-menu/chief_token.txt', 'utf8').trim()
const browser = await chromium.launch({
  headless: true,
  executablePath: '/home/hp/.cache/ms-playwright/chromium_headless_shell-1254/chrome-headless-shell-linux64/chrome-headless-shell'
})
const ctx = await browser.newContext({ viewport: { width: 1500, height: 950 } })
await ctx.addCookies([{ name: 'Admin-Token', value: token, domain: '127.0.0.1', path: '/' }])
const page = await ctx.newPage()
await page.goto('http://127.0.0.1:18000/#/biz/staff', { waitUntil: 'networkidle' })
await page.waitForTimeout(3000)
await page.screenshot({ path: '/tmp/wb-batchAI-staff-menu/chief-staff.png' })
const menu = await page.evaluate(() => {
  const m = document.querySelector('.el-menu')
  return m ? m.innerText : 'NO MENU :: ' + document.body.innerText.slice(0, 200)
})
console.log('--- 站长侧边栏 ---')
console.log(menu)
const btns = await page.evaluate(() => {
  const out = []
  document.querySelectorAll('.el-table button, .el-table .el-button, .el-table__fixed-right button').forEach((b) => {
    out.push(b.textContent.trim())
  })
  return Array.from(new Set(out))
})
console.log('--- 表格按钮 ---', JSON.stringify(btns))
const toolbar = await page.evaluate(() => {
  const out = []
  document.querySelectorAll('.el-table__toolbar .el-button, .toolbar .el-button').forEach((b) => out.push(b.textContent.trim()))
  return out
})
console.log('--- 工具栏按钮 ---', JSON.stringify(toolbar))
await browser.close()
