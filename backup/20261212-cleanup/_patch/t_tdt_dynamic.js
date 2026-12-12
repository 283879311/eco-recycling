const { chromium } = require('playwright');
const EXEC = '/home/hp/.cache/ms-playwright/chromium_headless_shell-1254/chrome-headless-shell-linux64/chrome-headless-shell';
const TK = '<TIANDITU_BROWSER_TK>';

(async () => {
  const browser = await chromium.launch({ executablePath: EXEC, args: ['--no-sandbox'] });
  const page = await browser.newPage({ viewport: { width: 1000, height: 700 } });

  // 先打开后台页面，模拟「页面已加载完成后再动态插入天地图脚本」
  await page.goto('http://127.0.0.1:18000/', { waitUntil: 'networkidle' });
  const before = await page.evaluate(() => document.body.innerHTML.length);
  console.log('BEFORE body length = ' + before);

  const loadResult = await page
    .evaluate(
      (tk) =>
        new Promise((res) => {
          const s = document.createElement('script');
          s.src = 'https://api.tianditu.gov.cn/api?v=4.0&tk=' + tk;
          s.onload = () => res('loaded');
          s.onerror = () => res('error');
          document.head.appendChild(s);
          setTimeout(() => res('timeout'), 15000);
        }),
      TK
    )
    .catch((e) => 'exception: ' + e);

  await page.waitForTimeout(3000);
  const after = await page.evaluate(() => ({
    len: document.body.innerHTML.length,
    hasT: typeof window.T !== 'undefined',
  }));
  console.log('LOAD_RESULT = ' + loadResult);
  console.log('AFTER = ' + JSON.stringify(after));

  // 如果脚本没把页面清掉，试着在动态插入后创建地图
  if (after.hasT) {
    const ok = await page.evaluate(() => {
      const d = document.createElement('div');
      d.id = '__probe';
      d.style.cssText = 'width:400px;height:300px';
      document.body.appendChild(d);
      try {
        const m = new T.Map('__probe');
        m.centerAndZoom(new T.LngLat(121.5112, 30.82281), 14);
        window.__m = m;
        return 'map-ok';
      } catch (e) {
        return 'map-fail: ' + e;
      }
    });
    console.log('CREATE = ' + ok);
    await page.waitForTimeout(3000);
    const imgs = await page.evaluate(() => document.querySelectorAll('#__probe img').length);
    console.log('TILES = ' + imgs);
    await page.screenshot({ path: '/tmp/tdt_dynamic.png' });
  }
  await browser.close();
})();
