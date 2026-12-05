/**
 * 全局配置
 * ------------------------------------------------------------------
 * 对接自建 go-admin 后端时，只需改这里，不要在业务代码里散落地址。
 *
 * baseURL 说明：
 *   1. 当前后端对外入口是 18000 端口（Node 服务 deploy/web-server.mjs，
 *      同域提供 /api、/app、/static），8000 只监听内网，不要用。
 *   2. 微信小程序对 request 域名有硬性要求：必须是 HTTPS、已备案域名、
 *      443 端口，且已在公众平台配置为 request 合法域名。IP + http 在
 *      真机上一定失败，仅开发者工具勾选「不校验合法域名」时可用。
 *   3. 真机联调前必须先上 HTTPS 域名（见 deploy/nginx-gaclean.conf），
 *      届时把本项换成 https://your.domain 并把该域名加到微信公众平台
 *      的 request 合法域名里。
 */
const config = {
  // 后端服务根地址（结尾不要带斜杠）。
  // 留空时 request.js 会给出明确报错，避免请求发到错误地址。
  baseURL: "https://your-domain.example.com",

  // go-admin 的 API 统一前缀
  apiPrefix: '/api/v1',

  // token 在本地缓存中的键名
  tokenKey: 'go_admin_token',

  // 请求超时（毫秒）
  timeout: 15000,

  // 逆地理编码走后端中转（/app/driver/location/reverse），小程序端不持有任何
  // 地图服务密钥：天地图 tk 配在服务端 config/settings.yml 的 extend.tianditu。
  // 包体可被反编译，密钥进包即等于公开（别人能刷你的配额、封的是你的应用），
  // 所以这里刻意不放 key，也不要再把它加回来。

  // 是否打印请求日志（dev 开启，prod 关闭）
  debug: true,
};

module.exports = config;
