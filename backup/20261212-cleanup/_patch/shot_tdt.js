const { chromium } = require('playwright');
const EXEC = '/home/hp/.cache/ms-playwright/chromium_headless_shell-1254/chrome-headless-shell-linux64/chrome-headless-shell';
const TK = '<TIANDITU_BROWSER_TK>';

(async () => {
  const browser = await chromium.launch({ executablePath: EXEC, args: ['--no-sandbox'] });
  const page = await browser.newPage({ viewport: { width: 960, height: 640 } });
  const logs = [];
  page.on('console', (m) => logs.push('[' + m.type() + '] ' + m.text()));
  page.on('requestfailed', (r) => logs.push('[reqfail] ' + r.url().slice(0, 120)));

  await page.goto('http://127.0.0.1:18000/', { waitUntil: 'domcontentloaded' });

  await page
    .setContent(
      `<!doctype html><html><head><meta charset="utf-8">
      <style>html,body{margin:0}#map{width:960px;height:600px}</style></head>
      <body><div id="map"></div>
      <script src="https://api.tianditu.gov.cn/api?v=4.0&tk=${TK}"></script>
      <script>
        window.__err = null; window.__ready = false; window.__lastClick = null;
        try {
          window.map = new T.Map('map');
          window.map.centerAndZoom(new T.LngLat(121.5112, 30.82281), 15);
          window.map.addEventListener('click', function (e) {
            window.__lastClick = [e.lnglat.getLng(), e.lnglat.getLat()];
          });
          window.__ready = true;
        } catch (e) { window.__err = String(e); }
      </script></body></html>`,
      { waitUntil: 'networkidle' }
    )
    .catch((e) => logs.push('[setContent] ' + e));

  await page.waitForTimeout(6000);

  const state = await page.evaluate(() => ({
    hasT: typeof window.T !== 'undefined',
    ready: window.__ready,
    err: window.__err,
    imgCount: document.querySelectorAll('img').length,
    firstTiles: Array.from(document.querySelectorAll('img'))
      .map((i) => i.src.slice(0, 90))
      .slice(0, 3),
  }));
  console.log('STATE ' + JSON.stringify(state, null, 2));

  await page.mouse.click(480, 300);
  await page.waitForTimeout(600);
  console.log('CLICK ' + JSON.stringify(await page.evaluate(() => window.__lastClick)));

  await page.screenshot({ path: '/tmp/tdt_map.png' });
  console.log('LOGS ' + JSON.stringify(logs.slice(0, 15), null, 2));
  await browser.close();
})();
