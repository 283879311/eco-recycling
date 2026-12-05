/**
 * 坐标转换：GCJ-02（国测局加密坐标）↔ WGS84（天地图 / GPS 原始坐标）。
 *
 * 为什么后台需要这个：
 *  - 天地图地图上点出来的、搜索返回的，都是 WGS84（CGCS2000，与 WGS84 差异在
 *    厘米级，业务上按同一套处理）；
 *  - 系统里 `biz_community.lng/lat` 存的是 GCJ-02（与小程序 wx.getLocation
 *    同口径，附近站点按它算距离）；
 *  - 上海一带两者相差约 500 米。任何一边漏转，站点位置就会整体错位，
 *    而且从界面上看不出来——地图上点得很准，存进去偏一条街。
 *
 * 算法与后端 app/biz/service/geo_transform.go 完全一致，保证前后端算出来
 * 是同一个点。反向转换用不动点迭代 3 次（单向近似残差可达十几米）。
 */

const A = 6378245.0
const EE = 0.00669342162296594323

/** 粗略判断是否在境外。GCJ-02 只在国内加密，境外坐标原样返回。 */
export function outOfChina(lng: number, lat: number): boolean {
  return lng < 72.004 || lng > 137.8347 || lat < 0.8293 || lat > 55.8271
}

function transformLat(x: number, y: number): number {
  let ret =
    -100.0 + 2.0 * x + 3.0 * y + 0.2 * y * y + 0.1 * x * y + 0.2 * Math.sqrt(Math.abs(x))
  ret += ((20.0 * Math.sin(6.0 * x * Math.PI) + 20.0 * Math.sin(2.0 * x * Math.PI)) * 2.0) / 3.0
  ret += ((20.0 * Math.sin(y * Math.PI) + 40.0 * Math.sin((y / 3.0) * Math.PI)) * 2.0) / 3.0
  ret += ((160.0 * Math.sin((y / 12.0) * Math.PI) + 320 * Math.sin((y * Math.PI) / 30.0)) * 2.0) / 3.0
  return ret
}

function transformLng(x: number, y: number): number {
  let ret = 300.0 + x + 2.0 * y + 0.1 * x * x + 0.1 * x * y + 0.1 * Math.sqrt(Math.abs(x))
  ret += ((20.0 * Math.sin(6.0 * x * Math.PI) + 20.0 * Math.sin(2.0 * x * Math.PI)) * 2.0) / 3.0
  ret += ((20.0 * Math.sin(x * Math.PI) + 40.0 * Math.sin((x / 3.0) * Math.PI)) * 2.0) / 3.0
  ret += ((150.0 * Math.sin((x / 12.0) * Math.PI) + 300.0 * Math.sin((x / 30.0) * Math.PI)) * 2.0) / 3.0
  return ret
}

/** WGS84 → GCJ-02。入库前用这个。 */
export function wgs84ToGcj02(lng: number, lat: number): [number, number] {
  if (outOfChina(lng, lat)) {
    return [lng, lat]
  }
  let dLat = transformLat(lng - 105.0, lat - 35.0)
  let dLng = transformLng(lng - 105.0, lat - 35.0)

  const radLat = (lat / 180.0) * Math.PI
  let magic = Math.sin(radLat)
  magic = 1 - EE * magic * magic
  const sqrtMagic = Math.sqrt(magic)

  dLat = (dLat * 180.0) / (((A * (1 - EE)) / (magic * sqrtMagic)) * Math.PI)
  dLng = (dLng * 180.0) / ((A / sqrtMagic) * Math.cos(radLat) * Math.PI)
  return [lng + dLng, lat + dLat]
}

/** GCJ-02 → WGS84。把库里已有坐标回显到天地图时用这个。 */
export function gcj02ToWgs84(lng: number, lat: number): [number, number] {
  if (outOfChina(lng, lat)) {
    return [lng, lat]
  }
  let wLng = lng
  let wLat = lat
  for (let i = 0; i < 3; i++) {
    const [gLng, gLat] = wgs84ToGcj02(wLng, wLat)
    wLng += lng - gLng
    wLat += lat - gLat
  }
  return [wLng, wLat]
}
