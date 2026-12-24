/**
 * 车辆照片上传：最多 2 张，单张压缩到 ≤ 500KB。
 * ------------------------------------------------------------------
 * 与现场照片（最多 9 张、单张 ≤10MB）的限制彻底分开：车辆档案照片走专用
 * 上传接口 /app/staff/vehicles/upload，后端会再按 500KB 做一次硬校验。
 *
 * 压缩策略：wx.chooseMedia 选图 → getFileInfo 读大小 → 已达标直接用；
 * 否则按 quality 70 → 50 → 30 逐级 wx.compressImage 降低质量，直到 < 500KB
 * 仍超限则拒收，不允许把超限图片提交给后端。
 */
const config = require('../config.js');
const { getToken } = require('./request.js');

const MAX_COUNT = 2;
const MAX_BYTES = 500 * 1024;
const QUALITIES = [70, 50, 30];

function fileSize(filePath) {
  return new Promise((resolve, reject) => {
    wx.getFileSystemManager().getFileInfo({
      filePath,
      success: (res) => resolve(res.size || 0),
      fail: () => reject(new Error('读取图片大小失败')),
    });
  });
}

function compressOnce(src, quality) {
  return new Promise((resolve, reject) => {
    wx.compressImage({
      src,
      quality,
      success: (res) => resolve(res.tempFilePath || src),
      fail: () => reject(new Error('图片压缩失败')),
    });
  });
}

function compressByStep(path, idx) {
  if (idx >= QUALITIES.length) {
    return fileSize(path).then((size) => {
      if (size > MAX_BYTES) {
        throw new Error('图片压缩后仍超过 500KB，请换一张照片');
      }
      return path;
    });
  }
  return compressOnce(path, QUALITIES[idx]).then((next) =>
    fileSize(next).then((size) => {
      if (size > 0 && size <= MAX_BYTES) return next;
      return compressByStep(next, idx + 1);
    })
  );
}

function compressToLimit(path) {
  return fileSize(path).then((size) => {
    if (size > 0 && size <= MAX_BYTES) return path;
    return compressByStep(path, 0);
  });
}

/** 上传压缩后的单张照片，resolve 文件地址 */
function uploadOne(filePath) {
  return new Promise((resolve, reject) => {
    const token = getToken();
    wx.uploadFile({
      url: config.baseURL + '/app/staff/vehicles/upload',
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
        if (!body || body.code !== 200) {
          const err = new Error((body && body.msg) || '上传失败');
          err.code = body && body.code;
          reject(err);
          return;
        }
        const data = body.data;
        const file = Array.isArray(data) ? data[0] : data;
        let url = file && (file.full_path || file.fullPath || file.path);
        if (!url) {
          reject(new Error('上传未返回文件地址'));
          return;
        }
        // 后端返回相对路径（/static/uploadfile/...），小程序 image 组件需要完整地址
        if (url.charAt(0) === '/') {
          url = config.baseURL + url;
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
 * 选图、压缩并串行上传，resolve 已上传 URL 数组（全部成功或整体 reject）。
 * @param {Number} count 还需要几张，最多 2
 */
function chooseAndUpload(count) {
  const remain = Math.max(0, Math.min(MAX_COUNT, Number(count) || MAX_COUNT));
  if (!config.baseURL) {
    return Promise.reject(new Error('尚未配置后端地址：请在 config.js 中填写 baseURL'));
  }
  if (remain === 0) {
    return Promise.reject(new Error('车辆照片最多上传 ' + MAX_COUNT + ' 张'));
  }

  return new Promise((resolve, reject) => {
    wx.chooseMedia({
      count: remain,
      mediaType: ['image'],
      sourceType: ['album', 'camera'],
      success(res) {
        const files = (res.tempFiles || []).slice(0, remain).map((f) => f.tempFilePath);
        if (!files.length) {
          resolve([]);
          return;
        }
        const urls = [];
        files
          .reduce(
            (chain, filePath) =>
              chain
                .then(() => compressToLimit(filePath))
                .then((ready) => uploadOne(ready))
                .then((url) => urls.push(url)),
            Promise.resolve()
          )
          .then(() => resolve(urls), reject);
      },
      fail(err) {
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
