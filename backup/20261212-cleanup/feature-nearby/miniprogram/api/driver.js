/**
 * 司机端业务 API（独立入口 /app/driver，不走 /api/v1 与后台 JWT）
 * ------------------------------------------------------------------
 * 响应遵循 go-admin 契约：HTTP 恒 200，业务码在 body.code；
 * request.js 已按 body.code 分支，code!==200 会 reject 并带 err.code。
 * 打卡类接口必须携带 Idempotency-Key，同一次点击复用同一个 key。
 */
const { request, setToken, clearToken } = require('../utils/request.js');

const PREFIX = '/app/driver';

/** 生成本地唯一幂等键（同一次点击复用，重试换新的） */
function newIdempotencyKey() {
  const s4 = () => Math.floor(Math.random() * 0x10000).toString(16).padStart(4, '0');
  return 'wx-' + Date.now().toString(36) + '-' + s4() + s4() + s4();
}

/** 司机登录，返回 token 并写入本地（免鉴权） */
function login(username, password) {
  return request({
    url: PREFIX + '/login',
    method: 'POST',
    absolute: true,
    auth: false,
    raw: true,
    data: { username, password },
  }).then((body) => {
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

/** 我的作业单列表：status 20 进行中 / 10 待开始；由后端强制按 driverId 过滤 */
function listOrders(params) {
  return request({
    url: PREFIX + '/orders',
    method: 'GET',
    absolute: true,
    data: params || {},
  });
}

/** 作业单详情（含点位、货物、回场） */
function getOrder(id) {
  return request({
    url: PREFIX + '/orders/' + id,
    method: 'GET',
    absolute: true,
  });
}

/** 品类字典 */
function goodsCategories() {
  return request({ url: PREFIX + '/dict/goods-category', method: 'GET', absolute: true });
}

/** 附近站点（按经纬度查）
 * 参数名与官方接口文档一致：latitude / longitude / distance（单位米，缺省 5000）。
 * 返回 [{id, name, type, distance}]，四个字段都是字符串，distance 单位米。
 */
function nearbyStations(params) {
  return request({
    url: PREFIX + '/stations/nearby',
    method: 'GET',
    absolute: true,
    data: params || {},
  });
}

/** 我的打卡记录（历史页按日期分组用） */
function checkRecords(params) {
  return request({
    url: PREFIX + '/check-records',
    method: 'GET',
    absolute: true,
    data: params || {},
  });
}

/** 装车打卡；idempotencyKey 必填，重复提交同 key 由服务端幂等返回首次结果 */
function load(data, idempotencyKey) {
  return request({
    url: PREFIX + '/load',
    method: 'POST',
    absolute: true,
    data,
    header: { 'Idempotency-Key': idempotencyKey },
  });
}

/** 回场结算；idempotencyKey 必填 */
function settle(orderId, data, idempotencyKey) {
  return request({
    url: PREFIX + '/orders/' + orderId + '/settle',
    method: 'POST',
    absolute: true,
    data,
    header: { 'Idempotency-Key': idempotencyKey },
  });
}

/** 退出登录（仅清本地 token） */
function logout() {
  clearToken();
}

module.exports = {
  login,
  logout,
  listOrders,
  getOrder,
  goodsCategories,
  nearbyStations,
  checkRecords,
  load,
  settle,
  newIdempotencyKey,
};
