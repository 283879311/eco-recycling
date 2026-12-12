package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"

	"go-admin/config"
)

// 逆地理编码（天地图）+ 坐标网格缓存 + 单司机限流。
//
// 为什么必须在服务端中转，而不是像早前那样让小程序直接调地图开放接口：
//  1. tk（天地图访问密钥）一旦打进小程序包就等于公开，别人能直接拿去刷你的配额；
//  2. 同一小区反复打卡是常态，按坐标网格缓存能省掉绝大部分外部请求；
//  3. 司机连点「重新定位」时，限流只有放在后端才拦得住，前端防抖可以绕过。
//
// 坐标系：微信 wx.getLocation(type:'gcj02') 返回 GCJ-02，天地图用 CGCS2000
// （≈WGS84），国内两者相差 50~500 米，直接查会解析到隔壁街道，所以查询前先转换。
// 注意只有「查天地图」这一步换坐标：入库与附近站点算距离仍然用 GCJ-02。
const (
	// geoCacheTTL 地址基本不变，缓存久一点省配额。网格精度 4 位小数约 11 米，
	// 覆盖同一门牌，又不至于把整条街的数据混在一起。
	geoCacheTTL   = 7 * 24 * time.Hour
	geoRatePerMin = 30
	geoCacheKey   = "geo:addr:"
	geoRateKey    = "geo:rate:"
	geoHTTPTime   = 6 * time.Second
	tiandituURL   = "https://api.tianditu.gov.cn/geocoder"
)

// ErrGeoRateLimited 单司机调用过频。由 API 层映射成明确的业务错误码，
// 不能静默降级——否则司机以为定位坏了会一直点。
var ErrGeoRateLimited = errors.New("定位解析太频繁，请稍后再试")

// GeoAddress 逆编码结果。
//
// Source 用于排查问题：tianditu=本次实查、cache=命中缓存、none=未配置或上游失败。
// 三种情况前端都按「有地址就显示，没地址显示坐标」处理，不需要区分。
type GeoAddress struct {
	Address  string `json:"address"`
	District string `json:"district"`
	Adcode   string `json:"adcode"`
	Source   string `json:"source"`
}

// GeocodeService 逆地理编码服务。redis 可为 nil（此时不缓存、不限流）。
type GeocodeService struct {
	redis *redis.Client
	tk    string
}

// NewGeocodeService tk 从配置读取，绝不从请求参数取，避免被替换成别人的 key。
func NewGeocodeService(r *redis.Client) *GeocodeService {
	fmt.Printf("[GEO-DEBUG] tk.len=%d tk=%q\n", len(strings.TrimSpace(config.ExtConfig.Tianditu.Key)), config.ExtConfig.Tianditu.Key)
	return &GeocodeService{
		redis: r,
		tk:    strings.TrimSpace(config.ExtConfig.Tianditu.Key),
	}
}

// Reverse 把 GCJ-02 坐标解析成文字地址。
//
// 返回 (nil, ErrGeoRateLimited) 表示被限流；返回 (地址, nil) 时地址可能为空
// （未配置 tk 或上游失败），这是刻意设计：逆编码失败不能阻断打卡，
// 坐标照常记录，地址由后台补录。
func (s *GeocodeService) Reverse(driverId int64, lng, lat float64) (*GeoAddress, error) {
	if math.IsNaN(lng) || math.IsNaN(lat) || lng == 0 || lat == 0 ||
		math.Abs(lng) > 180 || math.Abs(lat) > 90 {
		return &GeoAddress{Source: "none"}, nil
	}

	// 没配 tk 就是没配：直接返回空地址让前端显示坐标。
	// 这一步必须放在限流之前——没配密钥还报「解析太频繁」只会把人带偏。
	if s.tk == "" {
		return &GeoAddress{Source: "none"}, nil
	}

	if s.redis != nil && driverId > 0 && !s.allow(driverId) {
		return nil, ErrGeoRateLimited
	}

	cell := fmt.Sprintf("%s%.4f,%.4f", geoCacheKey, lng, lat)
	if s.redis != nil {
		if raw, err := s.redis.Get(context.Background(), cell).Result(); err == nil && raw != "" {
			var cached GeoAddress
			if json.Unmarshal([]byte(raw), &cached) == nil && cached.Address != "" {
				cached.Source = "cache"
				return &cached, nil
			}
		}
	}

	addr, err := s.queryTianditu(lng, lat)
	if err != nil {
		return &GeoAddress{Source: "none"}, nil
	}

	if s.redis != nil && addr.Address != "" {
		if b, e := json.Marshal(addr); e == nil {
			s.redis.Set(context.Background(), cell, string(b), geoCacheTTL)
		}
	}
	return addr, nil
}

// allow 单司机每分钟配额。用自然分钟做键前缀，过期时间给 2 分钟兜底，
// 避免「第 59 秒计数、第 61 秒过期」这种跨分钟误差导致配额翻倍。
func (s *GeocodeService) allow(driverId int64) bool {
	key := fmt.Sprintf("%s%d:%s", geoRateKey, driverId, time.Now().Format("200601021504"))
	n, err := s.redis.Incr(context.Background(), key).Result()
	if err != nil {
		// Redis 故障不能变成业务故障：放行，退化成无缓存无限流
		return true
	}
	if n == 1 {
		s.redis.Expire(context.Background(), key, 2*time.Minute)
	}
	return n <= geoRatePerMin
}

// tdtGeoResp 天地图 geocoder(type=geocode) 的响应体。
// 只声明用得到的字段：status="0" 才是成功，失败时 result 为空。
type tdtGeoResp struct {
	Status string `json:"status"`
	Msg    string `json:"msg"`
	Result struct {
		FormattedAddress string `json:"formatted_address"`
		AddressComponent struct {
			Address  string `json:"address"`
			Province string `json:"province"`
			City     string `json:"city"`
			County   string `json:"county"`
			Town     string `json:"town"`
			Road     string `json:"road"`
		} `json:"addressComponent"`
	} `json:"result"`
}

// queryTianditu 调天地图逆地理编码。
//
// postStr 是 JSON 且必须 URL 编码，天地图对参数格式很挑，少个 ver 会返回参数错误。
func (s *GeocodeService) queryTianditu(lng, lat float64) (*GeoAddress, error) {
	wlng, wlat := gcj02ToWgs84(lng, lat)
	postStr := fmt.Sprintf(`{"lon":%.6f,"lat":%.6f,"ver":1}`, wlng, wlat)
	u := fmt.Sprintf("%s?postStr=%s&type=geocode&tk=%s",
		tiandituURL, url.QueryEscape(postStr), url.QueryEscape(s.tk))

	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	client := &http.Client{Timeout: geoHTTPTime}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	var r tdtGeoResp
	if err := json.Unmarshal(body, &r); err != nil {
		return nil, fmt.Errorf("天地图响应解析失败: %w", err)
	}
	if r.Status != "0" || strings.TrimSpace(r.Result.FormattedAddress) == "" {
		return nil, fmt.Errorf("天地图逆编码失败: status=%s msg=%s", r.Status, r.Msg)
	}

	addr := &GeoAddress{
		Address: strings.TrimSpace(r.Result.FormattedAddress),
		// 区县名给后台的「收货区域」用；天地图逆编码不返回行政区划代码，
		// Adcode 留空（后台区域筛选按站点/区县名走，不依赖它）。
		District: strings.TrimSpace(r.Result.AddressComponent.County),
		Source:   "tianditu",
	}
	return addr, nil
}
