package service

import "math"

// GCJ-02 → WGS84 坐标转换。
//
// 微信 wx.getLocation(type:'gcj02') 给的是国测局加密坐标（GCJ-02），天地图用
// CGCS2000（≈WGS84）。国内两者相差 50~500 米，不转换会导致「人在 A 小区、
// 地址解析成隔壁街道」这种看日志也难查的问题。
//
// 这里的做法是「加偏移的反向近似」：一次迭代，残余误差约 1 米级，对地址解析
// 完全够用；要做米级精度需要多次迭代，那是测绘场景，不是打卡场景。
const (
	gcjA  = 6378245.0
	gcjEE = 0.00669342162296594323
)

// outOfChina 粗略判断是否在境外。GCJ-02 只在国内加密，境外坐标原样返回，
// 否则会把人家的真实坐标平白改掉几百米。
func outOfChina(lng, lat float64) bool {
	return lng < 72.004 || lng > 137.8347 || lat < 0.8293 || lat > 55.8271
}

func transformLat(x, y float64) float64 {
	ret := -100.0 + 2.0*x + 3.0*y + 0.2*y*y + 0.1*x*y + 0.2*math.Sqrt(math.Abs(x))
	ret += (20.0*math.Sin(6.0*x*math.Pi) + 20.0*math.Sin(2.0*x*math.Pi)) * 2.0 / 3.0
	ret += (20.0*math.Sin(y*math.Pi) + 40.0*math.Sin(y/3.0*math.Pi)) * 2.0 / 3.0
	ret += (160.0*math.Sin(y/12.0*math.Pi) + 320*math.Sin(y*math.Pi/30.0)) * 2.0 / 3.0
	return ret
}

func transformLng(x, y float64) float64 {
	ret := 300.0 + x + 2.0*y + 0.1*x*x + 0.1*x*y + 0.1*math.Sqrt(math.Abs(x))
	ret += (20.0*math.Sin(6.0*x*math.Pi) + 20.0*math.Sin(2.0*x*math.Pi)) * 2.0 / 3.0
	ret += (20.0*math.Sin(x*math.Pi) + 40.0*math.Sin(x/3.0*math.Pi)) * 2.0 / 3.0
	ret += (150.0*math.Sin(x/12.0*math.Pi) + 300.0*math.Sin(x/30.0*math.Pi)) * 2.0 / 3.0
	return ret
}

// wgs84ToGcj02 正向转换（WGS84 → GCJ-02）。也是反向求解的迭代基元。
func wgs84ToGcj02(lng, lat float64) (float64, float64) {
	if outOfChina(lng, lat) {
		return lng, lat
	}
	dLat := transformLat(lng-105.0, lat-35.0)
	dLng := transformLng(lng-105.0, lat-35.0)

	radLat := lat / 180.0 * math.Pi
	magic := math.Sin(radLat)
	magic = 1 - gcjEE*magic*magic
	sqrtMagic := math.Sqrt(magic)

	dLat = (dLat * 180.0) / ((gcjA * (1 - gcjEE)) / (magic * sqrtMagic) * math.Pi)
	dLng = (dLng * 180.0) / (gcjA / sqrtMagic * math.Cos(radLat) * math.Pi)
	return lng + dLng, lat + dLat
}

// gcj02ToWgs84 把 GCJ-02 坐标转成 WGS84。境外坐标原样返回。
//
// 不用「减一次偏移」的近似写法：那是在 GCJ 点上算偏移量，而偏移量应该在 WGS
// 点上算，实测残差可达十几米。这里做不动点迭代——先用近似值求一次正向转换，
// 用差值修正，重复到收敛。3 次迭代足够把残差压到亚米级，比地址粒度小两个数量级。
func gcj02ToWgs84(lng, lat float64) (float64, float64) {
	if outOfChina(lng, lat) {
		return lng, lat
	}
	wLng, wLat := lng, lat
	for i := 0; i < 3; i++ {
		gLng, gLat := wgs84ToGcj02(wLng, wLat)
		wLng += lng - gLng
		wLat += lat - gLat
	}
	return wLng, wLat
}
