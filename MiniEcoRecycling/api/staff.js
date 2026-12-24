/**
 * 回收人员端（staff）业务 API（独立入口 /app/staff，不走 /api/v1 与后台 JWT）
 * ------------------------------------------------------------------
 * 响应遵循 go-admin 契约：HTTP 恒 200，业务码在 body.code；
 * request.js 已按 body.code 分支，code!==200 会 reject 并带 err.code。
 * 记录类接口必须携带 Idempotency-Key，同一次点击复用同一个 key。
 */
const { request, setToken, clearToken } = require('../utils/request.js');

const PREFIX = '/app/staff';

/** 生成本地唯一幂等键（同一次点击复用，重试换新的） */
function newIdempotencyKey() {
  const s4 = () => Math.floor(Math.random() * 0x10000).toString(16).padStart(4, '0');
  return 'wx-' + Date.now().toString(36) + '-' + s4() + s4() + s4();
}

/**
 * 账号或手机号登录，返回 token 并写入本地（免鉴权）
 *
 * identifier 一个字段装两种标识：后端先按内部账号精确匹配，查不到再按手机号查。
 * 不在这里判断「这是手机号还是账号」——规则只有一处，避免前后端判断不一致。
 */
function login(identifier, password) {
  return request({
    url: PREFIX + '/login',
    method: 'POST',
    absolute: true,
    auth: false,
    raw: true,
    data: { identifier, password },
  }).then((body) => {
    const token = body && (body.token || (body.data && body.data.token));
    if (!token) {
      // 框架 Unauthorized 的文案是「登录已失效」，放在登录失败场景里会让人以为
      // 是会话过期。这里换成与用户动作对应的提示，密码错和账号不存在都走这条。
      const rawMsg = (body && body.msg) || '';
      const message = body && body.code === 401
        ? '员工编号 / 手机号或密码不正确'
        : rawMsg || '登录未返回 token';
      const err = new Error(message);
      err.code = body && body.code;
      throw err;
    }
    setToken(token);
    return token;
  });
}

/**
 * 微信一键登录。code 由 wx.login() 生成，一次性，用完即废。
 *
 * 已绑定微信的账号直接返回 { token, auditStatus, ... }；未注册的微信返回
 * { needProfile: true, token, ... }（待补资料令牌，账号尚未创建）：前端拿
 * token 进入补资料页，首次提交姓名+手机号时后端才建号，避免后台出现空档案。
 */
function wxLogin(code) {
  return request({
    url: PREFIX + '/wx-login',
    method: 'POST',
    absolute: true,
    auth: false,
    data: { code },
  }).then((d) => {
    const data = d || {};
    if (data.token) setToken(data.token);
    return data;
  });
}

/**
 * 当前登录账号自助绑定微信（管理账号 / 后台建号先用账号密码登录，再绑微信）。
 * 绑定成功后即可用微信一键登录本账号。
 */
function bindMyWechat(code) {
  return request({
    url: PREFIX + '/me/wechat',
    method: 'POST',
    absolute: true,
    data: { code },
  });
}

/**
 * 读取绑定码指向的员工，供扫码确认页展示（免鉴权）。
 *
 * 不消费凭证，可以重复读。码无效 / 过期 / 已被使用由后端返回
 * WX_BIND_EXPIRED，页面据此给明确原因，而不是笼统说「失败」。
 */
function bindQRInfo(scene) {
  return request({
    url: PREFIX + '/bind-qr-info',
    method: 'GET',
    absolute: true,
    auth: false,
    data: { scene },
  }).then((d) => d || {});
}

/**
 * 提交扫码绑定：把当前微信绑到码指向的员工（免鉴权，一次性码）。
 *
 * 此时员工还没有可用的微信身份，拿不到 token，所以 auth: false；
 * 授权依据是后台生成的 15 分钟一次性码，不是登录态。
 * 成功也不写 token —— 绑定后由员工自己走微信登录，避免在这里替他登录。
 */
function bindWechatByQR(scene, code) {
  return request({
    url: PREFIX + '/bind-wechat-by-qr',
    method: 'POST',
    absolute: true,
    auth: false,
    data: { scene, code },
  }).then((d) => d || {});
}

/** 自身资料与审核状态。账号被驳回时 auditRemark 是驳回原因。 */
function me() {
  return request({ url: PREFIX + '/me', method: 'GET', absolute: true });
}

/**
 * 保存回收人员自助填写的资料。
 *
 * payload: { realName, phone, wxNickName }，三个字段都可省略：
 *   省略 = 本次不改这一项，传 '' = 按空值提交（服务端据此区分两种意图）。
 *   - realName 姓名：首次登录必填；一旦有值就归后台维护，再传不同的值会被拒。
 *   - phone    手机号：11 位、必须唯一，是登录标识之一。
 *   - wxNickName 用户昵称：选填，写的是 wx_nick_name，不影响姓名。
 *
 * 昵称另外以 nickName 再发一次：线上旧后端只认这个老字段，新后端优先取
 * wxNickName、缺省时才回落 nickName。两个字段同值，部署前后都能写入。
 * 兼容旧的单参数写法 updateProfile('昵称')：等价于只改用户昵称。
 */
function updateProfile(payload) {
  let data = {};
  if (typeof payload === 'string') {
    data = { wxNickName: payload || '', nickName: payload || '' };
  } else if (payload) {
    if (payload.realName !== undefined) data.realName = payload.realName || '';
    if (payload.phone !== undefined) data.phone = payload.phone || '';
    if (payload.wxNickName !== undefined) {
      data.wxNickName = payload.wxNickName || '';
      data.nickName = data.wxNickName;
    }
  }
  return request({
    url: PREFIX + '/profile',
    method: 'POST',
    absolute: true,
    data,
  });
}

/**
 * 我的回收单列表：status 20 进行中 / 10 待开始。
 * 回收员强制按 staffId 过滤；管理角色查 status=10 时返回数据范围内的全量待装车单。
 */
function listOrders(params) {
  return request({
    url: PREFIX + '/orders',
    method: 'GET',
    absolute: true,
    data: params || {},
  });
}

/** 回收单详情（含点位、货物、回场） */
function getOrder(id) {
  return request({
    url: PREFIX + '/orders/' + id,
    method: 'GET',
    absolute: true,
  });
}

/**
 * 认领待装车回收单（管理角色切到工作台后使用）：
 * 把数据范围内的待装车单改到自己名下，之后即可装车打卡、回场结算。
 */
function claimOrder(id) {
  return request({
    url: PREFIX + '/orders/' + id + '/claim',
    method: 'POST',
    absolute: true,
  });
}

/**
 * 管理台看板（站长 / 站点管理员 / 系统管理员）。
 *
 * range: today 今日 / week 近 7 天 / month 近 30 天。
 * 一次返回卡片、趋势、品类占比、人员排行、最近单与数据范围说明，
 * 避免小程序连着发五六次请求。
 */
function dashboard(range) {
  return request({
    url: PREFIX + '/dashboard',
    method: 'GET',
    absolute: true,
    data: { range: range || 'week' },
  });
}

/**
 * 管理视图的回收单列表（只读）。
 *
 * 与 listOrders 的区别：listOrders 强制只返回自己的单，这里按角色圈站点范围
 * ——站长是自己直绑站点，站点管理员与系统管理员是全部。
 */
function manageOrders(params) {
  return request({
    url: PREFIX + '/manage/orders',
    method: 'GET',
    absolute: true,
    data: params || {},
  });
}

/** 管理视图的单据回溯（只读）。越权单返回 403。 */
function manageOrderDetail(id) {
  return request({
    url: PREFIX + '/manage/orders/' + id,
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

/** 站点列表（按类型查全量，不受 5km 半径限制）
 * 回场结算选分拣站用：type=2 只取分拣站；传经纬度则回填 distance 并按距离升序。
 * 返回 [{id, name, type, region, address, distance}]，字段全是字符串。
 */
function stations(params) {
  return request({
    url: PREFIX + '/stations',
    method: 'GET',
    absolute: true,
    data: params || {},
  });
}

/** 启用中的车辆列表（选车用）；返回 [{id, plateNo, tareWeight, photos}] */
function listVehicles() {
  return request({
    url: PREFIX + '/vehicles',
    method: 'GET',
    absolute: true,
  });
}

/** 新增车辆（所有审核通过的账号均可新增，车牌唯一）；照片走 vehicle-upload.js 专用上传 */
function addVehicle(data) {
  return request({
    url: PREFIX + '/vehicles',
    method: 'POST',
    absolute: true,
    data: data || {},
  });
}

/**
 * 附近地址（小区 / 写字楼 / 停车场等 POI），供「位置不对？选择附近地址」用。
 *
 * 为什么需要它：逆地址解析只返回「最近的那一个点位」，GPS 偏 500 米就把
 * 「强恕小区」翻译成「叶榭站停车场」。这里列出周边候选让回收人员自己点，
 * 人能一眼认出自己在哪，比任何自动解析都准。
 *
 * 参数：lng / lat（GCJ-02 圆心）、radius（米，上限 5000）、keyword（可选）
 * 返回 [{name, address, lng, lat, distance, keyword}]，lng/lat 已是 GCJ-02，
 * 可直接入库；列表严格按距离升序混排，不按类型分组。
 * keyword 传空则后端默认搜「小区 + 停车场」两组后合并。
 */
function nearbyPlaces(params) {
  return request({
    url: PREFIX + '/location/nearby',
    method: 'GET',
    absolute: true,
    data: params || {},
  });
}

/** 我的记录（历史页按日期分组用） */function checkRecords(params) {
  return request({
    url: PREFIX + '/check-records',
    method: 'GET',
    absolute: true,
    data: params || {},
  });
}

/** 装车记录；idempotencyKey 必填，重复提交同 key 由服务端幂等返回首次结果 */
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
  wxLogin,
  bindMyWechat,
  bindQRInfo,
  bindWechatByQR,
  me,
  updateProfile,
  logout,
  listOrders,
  getOrder,
  claimOrder,
  dashboard,
  manageOrders,
  manageOrderDetail,
  goodsCategories,
  nearbyStations,
  nearbyPlaces,
  stations,
  listVehicles,
  addVehicle,
  checkRecords,
  load,
  settle,
  newIdempotencyKey,
};
