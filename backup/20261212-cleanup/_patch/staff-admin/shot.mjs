// 验证两件事：
//   1. 新增员工弹窗里能选「站点管理员」，选中后站点栏变成「全部站点」说明；
//   2. 站点管理员登录后台时，左侧菜单只有业务项，没有系统设置。
import fs from 'node:fs'
import { chromium } from 'playwright'

const EXEC = '/home/hp/.cache/ms-playwright/chromium_headless_shell-1254/chrome-headless-shell-linux64/chrome-headless-shell'
const ADMIN = fs.readFileSync('/tmp/admin_token.txt', 'utf8').trim()
const SA = fs.readFileSync('/tmp/sa_token.txt', 'utf8').trim()

const browser = await chromium.launch({ executablePath: EXEC, args: ['--no-sandbox'] })

// ── 1. 新增员工弹窗 ─────────────────────────────────
{
  const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } })
  await ctx.addCookies([{ name: 'Admin-Token', value: ADMIN, domain: '127.0.0.1', path: '/' }])
  const page = await ctx.newPage()
  const errors = []
  page.on('pageerror', (e) => errors.push(e.message))

  await page.goto('http://127.0.0.1:18000/#/biz/staff', { waitUntil: 'networkidle' })
  await page.waitForTimeout(1500)

  await page.getByRole('button', { name: /新\s*增/ }).first().click()
  await page.locator('.el-dialog').first().waitFor()
  await page.waitForTimeout(700)
  await page.screenshot({ path: '/tmp/sa-dialog-1-recycler.png' })

  // 角色下拉：按 label 定位，避免和站点下拉混淆
  const roleItem = page.locator('.el-dialog .el-form-item').filter({ hasText: '角色' }).first()
  await roleItem.locator('.el-select').click()
  await page.waitForTimeout(400)
  await page.locator('.el-select-dropdown__item').filter({ hasText: '站点管理员' }).first().click()
  await page.waitForTimeout(500)
  await page.screenshot({ path: '/tmp/sa-dialog-2-admin.png' })

  const body = await page.locator('.el-dialog').first().innerText()
  console.log('弹窗含「全部站点」：', body.includes('全部站点'))
  console.log('弹窗含站点下拉：', (await page.locator('.el-dialog .el-form-item').filter({ hasText: '归属站点' }).locator('.el-select').count()) > 0)
  console.log('页面错误：', errors.length ? errors : '无')
  await ctx.close()
}

// ── 2. 站点管理员看到的菜单 ─────────────────────────
{
  const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } })
  await ctx.addCookies([{ name: 'Admin-Token', value: SA, domain: '127.0.0.1', path: '/' }])
  const page = await ctx.newPage()
  await page.goto('http://127.0.0.1:18000/#/biz/staff', { waitUntil: 'networkidle' })
  await page.waitForTimeout(2000)
  await page.screenshot({ path: '/tmp/sa-menu.png' })

  const menu = await page.locator('.sidebar-container, aside').first().innerText().catch(() => '')
  console.log('--- 站点管理员侧栏 ---')
  console.log(menu)
  await ctx.close()
}

await browser.close()
