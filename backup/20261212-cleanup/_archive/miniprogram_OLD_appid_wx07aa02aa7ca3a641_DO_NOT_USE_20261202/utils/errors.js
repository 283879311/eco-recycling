/**
 * 后端业务码 → 用户可读提示（方案 §5.3）
 * 说明：HTTP 恒 200，err.code 来自 body.code；未知码回退 err.message。
 */
const MESSAGES = {
  GOODS_LIST_REQUIRED: '请至少填写一项货物',
  ACTIVE_TRIP_EXISTS: '已有进行中的趟次，请先完成或联系后台',
  ORDER_STATUS_INVALID: '该作业单状态已变化，请刷新首页',
  EMPTY_TRIP_CANNOT_SETTLE: '没有装车记录，不能回场结算',
  WEIGHT_INVALID: '总重必须大于 0',
  IDEM_IN_PROGRESS: '上一次提交仍在处理中，请稍后重试',
  IDEMPOTENT_REPLAY: '', // 静默成功：用首次结果更新本地状态
  401: '登录已失效，请重新登录',
};

function messageOf(err) {
  if (!err) return '操作失败';
  const code = err.code;
  if (code != null && Object.prototype.hasOwnProperty.call(MESSAGES, code)) {
    return MESSAGES[code] || err.message || '操作失败';
  }
  return err.message || '操作失败';
}

/** 是否幂等重放（静默成功，不弹错误提示） */
function isReplay(err) {
  return !!err && String(err.code) === 'IDEMPOTENT_REPLAY';
}

module.exports = { messageOf, isReplay, MESSAGES };
