/**
 * 全局配置
 * ------------------------------------------------------------------
 * 对接自建 go-admin 后端时，只需改这里，不要在业务代码里散落地址。
 *
 * baseURL 说明：
 *   1. 微信小程序要求 request 域名是 HTTPS 且已在微信公众平台配置为
 *      request 合法域名；模拟器里可勾选「不校验合法域名」临时调试。
 *   2. 后端默认监听 8000，且当前没有对外暴露。上线前需要用 Nginx
 *      做反向代理 + HTTPS，例如把 https://api.example.com/ 指向
 *      http://127.0.0.1:8000/。
 *   3. 本地联调可用局域网 IP，但真机预览仍受合法域名校验限制。
 */
const config = {
  // 后端服务根地址（结尾不要带斜杠）。
  // 留空时 request.js 会给出明确报错，避免请求发到错误地址。
  baseURL: 'http://<SERVER_IP>:18000',

  // go-admin 的 API 统一前缀
  apiPrefix: '/api/v1',

  // token 在本地缓存中的键名
  tokenKey: 'go_admin_token',

  // 请求超时（毫秒）
  timeout: 15000,

  // 腾讯位置服务 WebServiceAPI Key（逆地址解析用；需在公众平台配置 request 合法域名）
  tencentLbsKey: '',

  // 是否打印请求日志（dev 开启，prod 关闭）
  debug: true,
};

module.exports = config;
