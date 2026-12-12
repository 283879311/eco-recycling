// 清理测试数据后重截：仅展示员工页列表与「站点管理员」弹窗形态。
import fs from 'node:fs'
import { chromium } from 'playwright'

const EXEC = '/home/hp/.cache/ms-playwright/chromium_headless_shell-1254/chrome-headless-shell-linux64/chrome-headless-shell'
const TOKEN = fs.readFileSync('/tmp/admin_token.txt', 'utf8').trim()

const browser = await chromium.launch({ executablePath: EXEC, args: ['--no-sandbox'] })
const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } })
await ctx.addCookies([{ name: 'Admin-Token', value: TOKEN, domain: '127.0.0.1', path: '/' }])
const page = await ctx.newPage()
const errors = []
page.on('pageerror', (e) => errors.push(e.message))

await page.goto('http://127.0.0.1:18000/#/biz/staff', { waitUntil: 'networkidle' })
await page.waitForTimeout(1600)
await page.screenshot({ path: '/tmp/sa2-list.png' })

await page.getByRole('button', { name: /新\s*增/ }).first().click()
await page.locator('.el-dialog').first().waitFor()
await page.waitForTimeout(700)

const roleItem = page.locator('.el-dialog .el-form-item').filter({ hasText: '角色' }).first()
await roleItem.locator('.el-select').click()
await page.waitForTimeout(350)
await page.locator('.el-select-dropdown__item').filter({ hasText: '站点管理员' }).first().click()
await page.waitForTimeout(450)
await page.screenshot({ path: '/tmp/sa2-dialog.png' })

console.log('页面错误：', errors.length ? errors : '无')
await browser.close()
