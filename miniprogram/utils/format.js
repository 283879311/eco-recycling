/**
 * 展示层格式化（时间 / 重量）
 * ------------------------------------------------------------------
 * 重量口径复用 utils/chart.js 的 fmtKg（≥1000kg 转吨），
 * 这里只做再导出，不重复实现——两份实现一定会漂移。
 */
const { fmtKg } = require('./chart.js');

function pad(n) {
  return n < 10 ? '0' + n : '' + n;
}

function toDate(v) {
  if (!v) return null;
  const d = new Date(v);
  return isNaN(d.getTime()) ? null : d;
}

/** 12-01 22:54（列表、时间线用） */
function fmtTime(v) {
  const d = toDate(v);
  if (!d) return '';
  return pad(d.getMonth() + 1) + '-' + pad(d.getDate()) + ' ' + pad(d.getHours()) + ':' + pad(d.getMinutes());
}

/** 2026-12-01 22:54（单据详情用，年份不能省） */
function fmtFullTime(v) {
  const d = toDate(v);
  if (!d) return '';
  return d.getFullYear() + '-' + pad(d.getMonth() + 1) + '-' + pad(d.getDate()) + ' ' + pad(d.getHours()) + ':' + pad(d.getMinutes());
}

/** 2026-12-01（日期筛选参数用） */
function fmtDate(d) {
  if (!d) return '';
  return d.getFullYear() + '-' + pad(d.getMonth() + 1) + '-' + pad(d.getDate());
}

module.exports = { fmtKg, fmtTime, fmtFullTime, fmtDate };
