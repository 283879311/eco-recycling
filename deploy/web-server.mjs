/**
 * gaclean-web —— 后台前端的静态托管 + API 反向代理（单进程，无需 root）
 *
 * 职责只有两件：
 *   1. 把 web/dist 当静态站点发出去（SPA history 回退到 index.html，支持 .gz 预压缩）
 *   2. 把 /api/、/app/、/static/ 三类请求原样转发到后端 127.0.0.1:8000
 *
 * 为什么不用 nginx：本机 nginx 由宝塔以 root 托管，vhost 目录 hp 不可读，
 * 走用户级 systemd + Node 即可把页面跑起来，且不改变宝塔现有站点。
 *
 * 用法：node web-server.mjs   （环境变量 WEB_ROOT / WEB_PORT / API_HOST / API_PORT）
 */

import http from 'node:http'
import fs from 'node:fs'
import path from 'node:path'
import { pipeline } from 'node:stream/promises'

const ROOT = path.resolve(process.env.WEB_ROOT || '/home/hp/go-admin/web/dist')
const PORT = Number(process.env.WEB_PORT || 18000)
const API_HOST = process.env.API_HOST || '127.0.0.1'
const API_PORT = Number(process.env.API_PORT || 8000)

/** 需要转发到后端的路径前缀：/api 后台接口、/app 司机端接口、/static 上传图片 */
const PROXY_PREFIXES = ['/api/', '/app/', '/static/']

/** 上游单请求最长等待。后端写超时 60s，这里留 10s 余量。 */
const UPSTREAM_TIMEOUT_MS = Number(process.env.UPSTREAM_TIMEOUT_MS || 70_000)

/**
 * 不复用后端连接。
 * Node 的 globalAgent 默认 keepAlive，而与后端的空闲连接会被后端按 IdleTimeout
 * （缺省取 ReadTimeout）关掉；再拿这条死连接发请求就是 ECONNRESET。
 * 回环地址新建连接的成本可以忽略，换来的是不再有这种竞态。
 */
const upstreamAgent = new http.Agent({ keepAlive: false })

const MIME = {
  '.html': 'text/html; charset=utf-8',
  '.js': 'text/javascript; charset=utf-8',
  '.mjs': 'text/javascript; charset=utf-8',
  '.css': 'text/css; charset=utf-8',
  '.json': 'application/json; charset=utf-8',
  '.map': 'application/json; charset=utf-8',
  '.ico': 'image/x-icon',
  '.png': 'image/png',
  '.jpg': 'image/jpeg',
  '.jpeg': 'image/jpeg',
  '.gif': 'image/gif',
  '.svg': 'image/svg+xml',
  '.webp': 'image/webp',
  '.woff': 'font/woff',
  '.woff2': 'font/woff2',
  '.ttf': 'font/ttf',
  '.eot': 'application/vnd.ms-fontobject',
  '.txt': 'text/plain; charset=utf-8',
}

const shouldProxy = (p) => PROXY_PREFIXES.some((prefix) => p.startsWith(prefix))

/** 目录穿越防护：解析后必须仍在 dist 之内 */
function safeJoin(root, urlPath) {
  const decoded = decodeURIComponent(urlPath.split('?')[0])
  const full = path.resolve(root, '.' + path.posix.normalize(decoded))
  return full === root || full.startsWith(root + path.sep) ? full : null
}

function statOrNull(p) {
  try {
    return fs.statSync(p)
  } catch {
    return null
  }
}

function sendStatic(req, res) {
  const urlPath = req.url.split('?')[0]

  // 根路径与目录请求都落到 index.html
  let filePath = safeJoin(ROOT, urlPath === '/' ? '/index.html' : urlPath)
  if (!filePath) {
    res.writeHead(400).end('Bad Request')
    return
  }

  let st = statOrNull(filePath)
  if (st?.isDirectory()) {
    filePath = path.join(filePath, 'index.html')
    st = statOrNull(filePath)
  }

  // 不存在：有扩展名视为真 404，无扩展名（前端路由）回退 index.html
  if (!st?.isFile()) {
    if (path.extname(urlPath)) {
      res.writeHead(404, { 'Content-Type': 'text/plain; charset=utf-8' }).end('Not Found')
      return
    }
    filePath = path.join(ROOT, 'index.html')
    st = statOrNull(filePath)
    if (!st?.isFile()) {
      res.writeHead(500, { 'Content-Type': 'text/plain; charset=utf-8' }).end('index.html missing')
      return
    }
  }

  const ext = path.extname(filePath).toLowerCase()
  // rolldown 产物形如 index.bdRsDym2.js / chunk-elementPlus.-h1NnLI4.js：
  // hash 与文件名之间既可能是 "." 也可能是 ".-"，统一按“末段是 8 位以上 hash”判断
  const isHashed = /[.-][A-Za-z0-9_-]{8,}\.(js|css)$/.test(path.basename(filePath))
  const headers = {
    'Content-Type': MIME[ext] || 'application/octet-stream',
    // 带 hash 的产物永不变化，可长缓存；index.html 必须每次校验
    'Cache-Control': isHashed ? 'public, max-age=31536000, immutable' : 'no-cache',
    'X-Content-Type-Options': 'nosniff',
  }

  // 构建产物自带 .gz（vite-plugin-compression），命中就直接发压缩版，省 CPU
  let sendPath = filePath
  if (/\bgzip\b/.test(req.headers['accept-encoding'] || '') && ext !== '.gz') {
    const gz = statOrNull(filePath + '.gz')
    if (gz?.isFile()) {
      sendPath = filePath + '.gz'
      headers['Content-Encoding'] = 'gzip'
      headers['Vary'] = 'Accept-Encoding'
      headers['Content-Length'] = gz.size
    }
  }
  if (!headers['Content-Length']) headers['Content-Length'] = st.size

  res.writeHead(200, headers)
  if (req.method === 'HEAD') {
    res.end()
    return
  }
  pipeline(fs.createReadStream(sendPath), res).catch(() => res.destroy())
}

function proxy(req, res) {
  const headers = { ...req.headers, host: `${API_HOST}:${API_PORT}` }
  headers['x-forwarded-for'] = req.socket.remoteAddress || ''
  headers['x-forwarded-proto'] = 'http'
  headers['x-forwarded-host'] = req.headers.host || ''

  const upstream = http.request(
    { host: API_HOST, port: API_PORT, method: req.method, path: req.url, headers, agent: upstreamAgent },
    (upRes) => {
      res.writeHead(upRes.statusCode || 502, upRes.headers)
      upRes.pipe(res)
    }
  )

  // 后端迟迟不响应时主动放弃，避免请求一直占着句柄
  upstream.setTimeout(UPSTREAM_TIMEOUT_MS, () => {
    upstream.destroy(new Error('upstream timeout'))
  })

  // 浏览器先断开（axios 超时、关页面）时必须释放上游请求。
  // 否则这些请求会挂到后端返回为止，句柄越积越多。
  res.on('close', () => {
    if (!res.writableEnded) upstream.destroy()
  })

  upstream.on('error', (err) => {
    console.error(`[proxy] ${req.method} ${req.url} -> ${err.code || err.message}`)
    if (!res.headersSent) {
      res.writeHead(502, { 'Content-Type': 'application/json; charset=utf-8' })
      res.end(JSON.stringify({ code: 502, msg: `后端不可达（${API_HOST}:${API_PORT}）`, data: null }))
    } else {
      res.destroy()
    }
  })

  req.pipe(upstream)
}

const server = http.createServer((req, res) => {
  const pathname = (req.url || '/').split('?')[0]
  const started = Date.now()

  res.on('finish', () => {
    // 只记录接口调用与异常，静态资源太吵不记
    if (shouldProxy(pathname) || res.statusCode >= 400) {
      console.log(`${req.method} ${pathname} ${res.statusCode} ${Date.now() - started}ms`)
    }
  })

  if (shouldProxy(pathname)) return proxy(req, res)
  if (req.method !== 'GET' && req.method !== 'HEAD') {
    res.writeHead(405, { Allow: 'GET, HEAD' }).end('Method Not Allowed')
    return
  }
  sendStatic(req, res)
})

// 浏览器按 keep-alive 复用连接，而默认 5s 的空闲关闭会和复用撞车：
// 请求写进一条正在关闭的连接，后端收不到，前端只能干等满超时
// （表现为 Request aborted / timeout of ... exceeded）。
// 放宽到 65s；Node 要求 headersTimeout 大于 keepAliveTimeout。
server.keepAliveTimeout = 65_000
server.headersTimeout = 66_000

server.on('error', (err) => {
  console.error('[web-server] listen failed:', err.message)
  process.exit(1)
})

server.listen(PORT, '0.0.0.0', () => {
  console.log(`[web-server] listening on 0.0.0.0:${PORT}`)
  console.log(`[web-server] root=${ROOT}`)
  console.log(`[web-server] proxy ${PROXY_PREFIXES.join(' ')} -> http://${API_HOST}:${API_PORT}`)
})

for (const sig of ['SIGTERM', 'SIGINT']) {
  process.on(sig, () => {
    console.log(`[web-server] ${sig} received, closing`)
    server.close(() => process.exit(0))
  })
}
