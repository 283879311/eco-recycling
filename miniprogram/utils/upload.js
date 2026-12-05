/**
 * 拍照上传：wx.chooseMedia → wx.uploadFile(/app/driver/upload, type=2)
 * ------------------------------------------------------------------
 * 约束：单次最多 9 张、单张 ≤ 10MB；先传后记录，任一失败都不允许提交记录，
 * 避免产生无证据记录。返回可直接随记录请求提交的 URL 数组。
 */
const config = require('../config.js');
const { getToken } = require('./request.js');

const MAX_COUNT = 9;
const MAX_BYTES = 10 * 1024 * 1024;

/** 上传单张，resolve URL 字符串 */
function uploadOne(filePath) {
  return new Promise((resolve, reject) => {
    const token = getToken();
    wx.uploadFile({
      url: config.baseURL + '/app/driver/upload',
      filePath,
      name: 'file',
      formData: { type: '2' },
      header: token ? { Authorization: 'Bearer ' + token } : {},
      success(res) {
        let body;
        try {
          body = typeof res.data === 'string' ? JSON.parse(res.data) : res.data;
        } catch (e) {
          reject(new Error('上传返回无法解析'));
          return;
        }
        // 遵循 body.code 契约（HTTP 恒 200）
        if (!body || body.code !== 200) {
          const err = new Error((body && body.msg) || '上传失败');
          err.code = body && body.code;
          reject(err);
          return;
        }
        const data = body.data;
        const file = Array.isArray(data) ? data[0] : data;
        const url = file && (file.full_path || file.fullPath || file.path);
        if (!url) {
          reject(new Error('上传未返回文件地址'));
          return;
        }
        resolve(url);
      },
      fail(err) {
        reject(err || new Error('网络请求失败'));
      },
    });
  });
}

/**
 * 选图并上传，resolve 已上传 URL 数组（全部成功或整体 reject）
 * @param {Number} count 还需要几张，最多 9
 */
function chooseAndUpload(count) {
  const remain = Math.max(0, Math.min(MAX_COUNT, Number(count) || MAX_COUNT));
  if (!config.baseURL) {
    return Promise.reject(new Error('尚未配置后端地址：请在 config.js 中填写 baseURL'));
  }
  if (remain === 0) {
    return Promise.reject(new Error('最多上传 ' + MAX_COUNT + ' 张照片'));
  }

  return new Promise((resolve, reject) => {
    wx.chooseMedia({
      count: remain,
      mediaType: ['image'],
      sourceType: ['album', 'camera'],
      success(res) {
        const files = (res.tempFiles || []).map((f) => ({
          path: f.tempFilePath,
          size: f.size || 0,
        }));
        const oversized = files.filter((f) => f.size > MAX_BYTES);
        if (oversized.length) {
          reject(new Error('单张照片不能超过 10MB'));
          return;
        }
        // 串行上传，全部成功后一次性返回；任一失败整体 reject
        const urls = [];
        files
          .reduce((chain, f) => chain.then(() => uploadOne(f.path).then((url) => urls.push(url))), Promise.resolve())
          .then(() => resolve(urls), reject);
      },
      fail(err) {
        // 用户取消选择不视为错误
        if (err && /cancel/.test(err.errMsg || '')) {
          resolve([]);
        } else {
          reject(err || new Error('选择照片失败'));
        }
      },
    });
  });
}

module.exports = { chooseAndUpload, MAX_COUNT, MAX_BYTES };
