import fs from 'fs'
import { chromium } from 'playwright'

const executablePath = '/home/hp/.cache/ms-playwright/chromium_headless_shell-1254/chrome-headless-shell-linux64/chrome-headless-shell'

async function openAs(tokenFile) {
  const token = fs.readFileSync(tokenFile, 'utf8').trim()
  const browser = await chromium.launch({ executablePath, headless: true })
  const ctx = await browser.newContext({ viewport: { width: 1600, height: 1000 } })
  await ctx.addCookies([{ name: 'Admin-Token', value: token, domain: '127.0.0.1', path: '/' }])
  const page = await ctx.newPage()
  await page.goto('http://127.0.0.1:18000/#/biz/order', { waitUntil: 'domcontentloaded' })
  await page.waitForTimeout(2500)
  return { browser, page }
}

{
  const { browser, page } = await openAs('/tmp/wb-batchAB-role/chief_token.txt')
  console.log('CHIEF sidebar 回收单列表:', await page.getByText('回收单列表', { exact: true }).count())
  console.log('CHIEF sidebar 作业回溯:', await page.getByText('作业回溯', { exact: true }).count())
  console.log('CHIEF sidebar 清运统计:', await page.getByText('清运统计', { exact: true }).count())
  console.log('CHIEF sidebar 站点员工:', await page.getByText('站点员工', { exact: true }).count())
  console.log('CHIEF add buttons:', await page.getByRole('button', { name: '新增', exact: true }).count())
  console.log('CHIEF edit buttons:', await page.getByRole('button', { name: '修改', exact: true }).count())
  console.log('CHIEF delete buttons:', await page.getByRole('button', { name: '删除', exact: true }).count())
  await page.screenshot({ path: '/tmp/wb-batchAB-role/chief-order-list.png', fullPage: true })
  await browser.close()
}

{
  const { browser, page } = await openAs('/tmp/wb-batchAB-role/recycler_token.txt')
  console.log('RECYCLER sidebar 回收单列表:', await page.getByText('回收单列表', { exact: true }).count())
  console.log('RECYCLER edit buttons:', await page.getByRole('button', { name: '修改', exact: true }).count())
  await page.screenshot({ path: '/tmp/wb-batchAB-role/recycler-view.png', fullPage: true })
  await browser.close()
}
console.log('screenshots saved')
