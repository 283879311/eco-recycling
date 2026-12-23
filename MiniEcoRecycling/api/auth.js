/**
 * 认证相关 API
 * ------------------------------------------------------------------
 * 严格对齐 go-admin 后端：
 *   GET  /api/v1/captcha -> { code:200, data: base64图片, id: uuid, msg }
 *   POST /api/v1/login   -> { code:200, token: '...', expire: '...' }
 *                           请求体 { username, password, code, uuid }
 *   GET  /api/v1/health  -> 裸 200，免鉴权，用于连通性探测
 */
const { request, setToken, clearToken } = require('../utils/request.js');

/** 连通性探测：后端存活则 resolve(true) */
function checkHealth() {
  return request({ url: '/health', method: 'GET', auth: false }).then(
    () => true,
    () => false
  );
}

/** 获取验证码，返回 { uuid, image }，image 为 base64（不含 data: 前缀） */
function getCaptcha() {
  return request({
    url: '/captcha',
    method: 'GET',
    auth: false,
    raw: true,
  }).then((body) => {
    if (!body || body.code !== 200) {
      const err = new Error((body && body.msg) || '验证码获取失败');
      err.code = body && body.code;
      throw err;
    }
    // Eco-Recycling 的 DriverDigitFunc 返回的 b64s 通常已带 data:image/...;base64, 前缀
    return {
      uuid: body.id,
      image: body.data,
    };
  });
}

/**
 * 登录
 * @param {Object} params { username, password, code, uuid }
 * @returns {Promise<String>} token
 */
function login(params) {
  const { username, password, code, uuid } = params || {};
  return request({
    url: '/login',
    method: 'POST',
    data: { username, password, code, uuid },
    auth: false,
    raw: true,
  }).then((body) => {
    // 兼容两种响应：token 在顶层，或包在 data 里
    const token = body && (body.token || (body.data && body.data.token));
    if (!token) {
      const err = new Error((body && body.msg) || '登录未返回 token');
      err.code = body && body.code;
      throw err;
    }
    setToken(token);
    return token;
  });
}

/** 退出登录（仅清本地 token；go-admin 当前未提供 logout 接口） */
function logout() {
  clearToken();
}

module.exports = {
  checkHealth,
  getCaptcha,
  login,
  logout,
};
