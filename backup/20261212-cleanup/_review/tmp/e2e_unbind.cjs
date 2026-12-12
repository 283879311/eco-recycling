/**
 * 复现用户场景：在后台员工页点「解绑微信」，看是否还出现
 * Request aborted / timeout of 10000ms exceeded。
 * 只做解绑（幂等），不改其他数据。
 */
const crypto = require('crypto')
const { chromium } = require('playwright')

const BASE = 'http://127.0.0.1:18000'
const EXEC = '/home/hp/.cache/ms-playwright/chromium_headless_shell-1254/chrome-headless-shell-linux64/chrome-headless-shell'

const b64url = (buf) => buf.toString('base64').replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '')

function adminToken() {
  const secret = '<ADMIN_JWT_SECRET>'
  const hdr = b64url(Buffer.from(JSON.stringify({ alg: 'HS256', typ: 'JWT' })))
  const now = Math.floor(Date.now() / 1000)
  const pl = b64url(Buffer.from(JSON.stringify({
    identity: 1, roleid: 1, rolekey: 'admin', nice: 'admin', datascope: '1',
    rolename: '系统管理员', deptid: 0, exp: now + 3600, orig_iat: now
  })))
  const msg = hdr + '.' + pl
  return msg + '.' + b64url(crypto.createHmac('sha256', secret).update(msg).digest())
}

;(async () => {
  const token = adminToken()
  const browser = await chromium.launch({ executablePath: EXEC, args: ['--no-sandbox'] })
  const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } })
  await ctx.addCookies([{ name: 'Admin-Token', value: token, url: BASE }])
  const page = await ctx.newPage()

  const failed = []
  const httpErr = []
  const consoleErr = []

  page.on('requestfailed', (r) => {
    failed.push({ url: r.url().replace(BASE, ''), method: r.method(), error: r.failure()?.errorText })
  })
  page.on('response', (r) => {
    if (r.status() >= 400) httpErr.push({ url: r.url().replace(BASE, ''), status: r.status() })
  })
  page.on('console', (m) => {
    if (m.type() === 'error') consoleErr.push(m.text().slice(0, 200))
  })

  await page.goto(BASE + '/#/biz/staff', { waitUntil: 'domcontentloaded' })
  await page.waitForSelector('.el-table__row', { timeout: 20000 })
  await page.waitForTimeout(1200)

  console.log('行数 =', await page.$$eval('.el-table__row', (els) => els.length))
  console.log('行内按钮 =', JSON.stringify(await page.$$eval('.el-table__row button', (els) => els.map((e) => e.innerText.trim()))))

  const unbind = page.locator('.el-table__row button', { hasText: /解绑微信/ }).first()
  if (await unbind.count() === 0) {
    console.log('没有可解绑的行，跳过')
    await browser.close()
    return
  }
  await unbind.click()
  await page.waitForTimeout(1500)

  // 先看清确认框长什么样
  const boxCount = await page.locator('.el-message-box').count()
  console.log('确认框数量 =', boxCount)
  if (boxCount > 0) {
    console.log('确认框文本 =', JSON.stringify(await page.locator('.el-message-box').innerText()))
    const btnTexts = await page.$$eval('.el-message-box button', (els) =>
      els.map((e) => ({ text: e.innerText.trim(), cls: e.className })))
    console.log('确认框按钮 =', JSON.stringify(btnTexts))
  }
  await page.screenshot({ path: '/tmp/e2e-unbind-confirm.png' })

  // 用主按钮定位，不依赖文案
  const okBtn = page.locator('.el-message-box__btns .el-button--primary').last()
  if (await okBtn.count() === 0) {
    console.log('找不到确认按钮，放弃')
    await browser.close()
    return
  }
  await okBtn.click()

  // 等解绑 + 列表刷新，并留足 12 秒观察是否出现 10 秒级超时
  await page.waitForTimeout(12000)

  const toasts = await page.$$eval('.el-message', (els) => els.map((e) => e.innerText.trim()))

  console.log('\n=== 结果 ===')
  console.log('失败请求 :', JSON.stringify(failed))
  console.log('HTTP>=400:', JSON.stringify(httpErr))
  console.log('控制台错误:', JSON.stringify(consoleErr))
  console.log('页面提示  :', JSON.stringify(toasts))
  console.log('解绑后行内按钮 =', JSON.stringify(await page.$$eval('.el-table__row button', (els) => els.map((e) => e.innerText.trim()))))

  await page.screenshot({ path: '/tmp/e2e-unbind.png', fullPage: true })
  await browser.close()

  const bad = failed.length > 0 || httpErr.length > 0 || consoleErr.length > 0
  console.log('\n结论: ' + (bad ? '存在异常，见上' : '无失败请求、无 4xx/5xx、无控制台错误'))
})().catch((e) => {
  console.error('E2E_ERROR', e.message)
  process.exit(1)
})
