/**
 * 定位与逆地址解析（GCJ-02 全链路，无坐标转换）
 * 逆编码失败不阻断打卡：坐标照常提交，地址留空由后端/后台兜底。
 */
const config = require('../config.js');

/** 仅取坐标，失败返回 null */
function getCoordinate() {
  return new Promise((resolve) => {
    wx.getLocation({
      type: 'gcj02',
      success(loc) {
        resolve({
          lng: loc.longitude,
          lat: loc.latitude,
          accuracy: loc.accuracy,
        });
      },
      fail() {
        resolve(null);
      },
    });
  });
}

/** 取坐标 + 逆编码；逆编码失败降级为空地址但保留坐标 */
function getLocationWithAddress() {
  return getCoordinate().then((base) => {
    if (!base) return null;
    const fallback = Object.assign({}, base, { address: '', district: '', adcode: '' });
    if (!config.tencentLbsKey) return fallback;
    return new Promise((resolve) => {
      wx.request({
        url: 'https://apis.map.qq.com/ws/geocoder/v1/',
        data: {
          location: base.lat + ',' + base.lng,
          key: config.tencentLbsKey,
          get_poi: 0,
        },
        success(res) {
          const r = res.data && res.data.result;
          if (r && r.address_component) {
            resolve(Object.assign({}, base, {
              address: r.address || '',
              district: r.address_component.district || '',
              adcode: r.adcode || '',
            }));
          } else {
            resolve(fallback);
          }
        },
        fail() {
          resolve(fallback);
        },
      });
    });
  });
}

/** 可读展示：有地址显示地址，否则显示坐标 */
function display(loc) {
  if (!loc) return '定位失败（可手动填写地址）';
  if (loc.address) return loc.address;
  if (loc.lng != null && loc.lat != null) {
    return Number(loc.lng).toFixed(6) + ', ' + Number(loc.lat).toFixed(6) + '（逆编码失败）';
  }
  return '定位失败';
}

module.exports = { getCoordinate, getLocationWithAddress, display };
