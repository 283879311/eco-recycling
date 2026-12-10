/**
 * 后端业务码 → 用户可读提示（方案 §5.3）
 * ------------------------------------------------------------------
 * 两种错误形态都要兼容：
 *   1. HTTP 恒 200、业务码在 body.code（数字，如 400/409），msg 里带「CODE: 中文」前缀；
 *   2. 网络层错误，只有 message。
 * 因此先尝试从 message 的「CODE: 」前缀里取业务码，再回退 err.code。
 * 取不到中文时剥掉英文前缀再显示，避免把 STATION_INVALID 这类内部码弹给回收人员。
 */
const MESSAGES = {
  GOODS_LIST_REQUIRED: '请至少填写一项货物',
  ACTIVE_TRIP_EXISTS: '该回收单状态已变化，请刷新首页后重试',
  ORDER_STATUS_INVALID: '该回收单状态已变化，请刷新首页',
  EMPTY_TRIP_CANNOT_SETTLE: '没有装车记录，不能回场结算',
  WEIGHT_INVALID: '总重必须大于 0',
  STATION_INVALID: '所选站点无效，请重新选择',
  NOT_FOUND: '数据不存在或已被删除，请刷新后重试',
  IDEM_IN_PROGRESS: '上一次提交仍在处理中，请稍后重试',
  IDEMPOTENT_REPLAY: '', // 静默成功：用首次结果更新本地状态
  401: '登录已失效，请重新登录',
};

/** 后端 msg 形如「STATION_INVALID: 回场站点必须是分拣站」，这里拆出业务码与中文说明 */
const CODE_PREFIX = /^([A-Z][A-Z0-9_]{2,}):\s*([\s\S]*)$/;

/** 取业务码：优先 message 前缀（后端统一拼接），其次 err.code 为字符串的情况 */
function bizCodeOf(err) {
  if (!err) return '';
  if (typeof err.code === 'string' && /^[A-Z][A-Z0-9_]{2,}$/.test(err.code)) {
    return err.code;
  }
  const m = String(err.message || '').match(CODE_PREFIX);
  return m ? m[1] : '';
}

function messageOf(err) {
  if (!err) return '操作失败';
  const raw = String(err.message || '');
  const m = raw.match(CODE_PREFIX);
  const text = m ? m[2] : raw;
  const code = bizCodeOf(err);
  if (code && Object.prototype.hasOwnProperty.call(MESSAGES, code)) {
    return MESSAGES[code] || text || '操作失败';
  }
  if (err.code != null && Object.prototype.hasOwnProperty.call(MESSAGES, err.code)) {
    return MESSAGES[err.code] || text || '操作失败';
  }
  return text || '操作失败';
}

/** 是否幂等重放（静默成功，不弹错误提示） */
function isReplay(err) {
  return bizCodeOf(err) === 'IDEMPOTENT_REPLAY';
}

module.exports = { messageOf, isReplay, bizCodeOf, MESSAGES };
