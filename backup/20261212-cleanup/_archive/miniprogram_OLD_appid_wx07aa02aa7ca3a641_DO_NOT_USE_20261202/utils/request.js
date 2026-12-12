/**
 * 统一网络请求封装（原生 wx.request + Promise）
 * ------------------------------------------------------------------
 * - 自动拼接 config.baseURL + config.apiPrefix（传 absolute:true 则不拼前缀，用于 /app/driver）
 * - 自动附带 Bearer token
 * - 统一解析 go-admin 响应体 { code, data, msg }，HTTP 恒 200、业务码只认 body.code
 * - code === 401 时清除本地 token 并抛出可识别错误；其余 code（含 409）携带 err.code
 */
const config = require('../config.js');

/** 读取本地 token */
function getToken() {
  try {
    return wx.getStorageSync(config.tokenKey) || '';
  } catch (e) {
    return '';
  }
}

/** 保存 token */
function setToken(token) {
  try {
    wx.setStorageSync(config.tokenKey, token || '');
  } catch (e) {
    // 存储不可用时静默失败，登录态仅保留在内存中
  }
}

/** 清除 token */
function clearToken() {
  setToken('');
}

/**
 * 发起请求
 * @param {Object} options
 * @param {String} options.url      接口路径，如 '/health' 或完整 '/api/v1/login'
 * @param {String} options.method   HTTP 方法，默认 GET
 * @param {Object} options.data     请求参数
 * @param {Boolean} options.auth    是否附带 token，默认 true
 * @param {Boolean} options.raw     为 true 时返回原始响应，不校验业务 code
 * @returns {Promise<any>} resolve 业务 data，reject Error
 */
function request(options) {
  const {
    url = '',
    method = 'GET',
    data = {},
    auth = true,
    raw = false,
    absolute = false,
    header: extraHeader = {},
  } = options || {};

  // baseURL 未配置时直接给出可操作的报错
  if (!config.baseURL) {
    return Promise.reject(
      new Error('尚未配置后端地址：请在 miniprogram/config.js 中填写 baseURL')
    );
  }

  // 允许传完整路径（含 /api/v1），避免重复拼接前缀
  const fullUrl = absolute || url.indexOf(config.apiPrefix) === 0
    ? config.baseURL + url
    : config.baseURL + config.apiPrefix + url;

  const header = Object.assign({ 'Content-Type': 'application/json' }, extraHeader);
  if (auth) {
    const token = getToken();
    if (token) {
      header.Authorization = 'Bearer ' + token;
    }
  }

  if (config.debug) {
    console.log('[request]', method, fullUrl, data);
  }

  return new Promise((resolve, reject) => {
    wx.request({
      url: fullUrl,
      method,
      data,
      header,
      timeout: config.timeout,
      success(res) {
        if (config.debug) {
          console.log('[response]', res.statusCode, res.data);
        }

        if (res.statusCode !== 200) {
          if (res.statusCode === 401) {
            clearToken();
          }
          reject(buildError(res.statusCode, res.data));
          return;
        }

        if (raw) {
          resolve(res.data);
          return;
        }

        const body = res.data || {};
        // go-admin 业务状态码 200 表示成功
        if (body.code === 200) {
          resolve(body.data);
          return;
        }
        if (body.code === 401) {
          clearToken();
        }
        const err = new Error(body.msg || '请求失败');
        err.code = body.code;
        reject(err);
      },
      fail(err) {
        // wx.request 的 fail 多为网络层错误（域名未配置、HTTPS 问题、服务未启动）
        // 把微信原始 errMsg 透出来，否则「网络请求失败」这句话无法定位问题
        const raw = (err && err.errMsg) || '';
        let hint = '请检查后端地址、HTTPS 合法域名配置及服务是否运行';
        if (raw.indexOf('domain list') > -1 || raw.indexOf('-1') > -1) {
          hint = '域名校验未通过：开发者工具需勾选「不校验合法域名」，真机需配置 HTTPS 合法域名';
        } else if (raw.indexOf('timeout') > -1) {
          hint = '请求超时：检查手机网络与服务器端口是否放通';
        } else if (raw.indexOf('fail') > -1 && raw.indexOf('ssl') > -1) {
          hint = 'TLS 握手失败：证书域名不匹配或证书不受信任';
        }
        const wrapped = new Error('网络请求失败（' + (raw || '未知原因') + '）：' + hint);
        wrapped.detail = err;
        if (config.debug) {
          console.error('[request fail]', fullUrl, raw);
        }
        reject(wrapped);
      },
    });
  });
}

function buildError(status, body) {
  let message = '请求失败（HTTP ' + status + '）';
  if (body && body.msg) {
    message = body.msg;
  } else if (status === 401) {
    message = '登录已过期，请重新登录';
  } else if (status === 404) {
    message = '接口不存在，请检查 baseURL 与 API 前缀';
  } else if (status >= 500) {
    message = '后端服务异常（HTTP ' + status + '）';
  }
  const err = new Error(message);
  err.status = status;
  return err;
}

module.exports = {
  request,
  getToken,
  setToken,
  clearToken,
};
