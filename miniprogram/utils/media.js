/**
 * 静态资源地址
 * ------------------------------------------------------------------
 * 后端返回的图片是站内绝对路径（/static/uploadfile/xxx.jpg），
 * 小程序 image / previewImage 需要完整 URL，统一在这里拼 baseURL。
 * 不要在每个页面各写一遍：baseURL 一改就会漏掉某处。
 */
const config = require('../config.js');

/** 单条路径 → 完整 URL；已是 http(s) 的原样返回 */
function absUrl(p) {
  if (!p) return '';
  const s = String(p);
  if (/^https?:\/\//i.test(s)) return s;
  return (config.baseURL || '') + (s.charAt(0) === '/' ? s : '/' + s);
}

/** 数组路径 → 完整 URL 数组，顺手过滤空值 */
function absUrls(list) {
  if (!Array.isArray(list)) return [];
  const out = [];
  for (let i = 0; i < list.length; i++) {
    const u = absUrl(list[i]);
    if (u) out.push(u);
  }
  return out;
}

/**
 * 解析后端返回的图片 JSON 字符串并转绝对地址。
 * 后端有些字段是 JSON 数组字符串（如 loadImages），有些是原生数组（trace 的 photos），
 * 两种都吃；解析失败一律当空数组，不让脏数据把整个页面打挂。
 */
function parseImageList(raw) {
  if (!raw) return [];
  if (Array.isArray(raw)) return absUrls(raw);
  if (typeof raw !== 'string') return [];
  try {
    const arr = JSON.parse(raw);
    return Array.isArray(arr) ? absUrls(arr) : [];
  } catch (e) {
    return [];
  }
}

module.exports = { absUrl, absUrls, parseImageList };
