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
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"

	"go-admin/config"
)

// 逆地理编码（天地图）+ 坐标网格缓存 + 单回收人员限流。
//
// 为什么必须在服务端中转，而不是像早前那样让小程序直接调地图开放接口：
//  1. tk（天地图访问密钥）一旦打进小程序包就等于公开，别人能直接拿去刷你的配额；
//  2. 同一小区反复打卡是常态，按坐标网格缓存能省掉绝大部分外部请求；
//  3. 回收人员连点「重新定位」时，限流只有放在后端才拦得住，前端防抖可以绕过。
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

// ErrGeoRateLimited 单回收人员调用过频。由 API 层映射成明确的业务错误码，
// 不能静默降级——否则回收人员以为定位坏了会一直点。
var ErrGeoRateLimited = errors.New("定位解析太频繁，请稍后再试")

// GeoAddress 逆编码结果。
//
// Source 用于排查问题：tianditu=本次实查、cache=命中缓存、none=未配置或上游失败。
// 三种情况前端都按「有地址就显示，没地址显示坐标」处理，不需要区分。
type GeoAddress struct {
	Address  string `json:"address"`
	District string `json:"district"`
	// Town 乡镇/街道。后台地图选点用它校验「坐标是否落在所选乡镇」，
	// 回收人员端不消费，保持为空也不影响。
	Town   string `json:"town"`
	Adcode string `json:"adcode"`
	Source string `json:"source"`
}

// GeocodeService 逆地理编码服务。redis 可为 nil（此时不缓存、不限流）。
type GeocodeService struct {
	redis *redis.Client
	tk    string
}

// NewGeocodeService tk 从配置读取，绝不从请求参数取，避免被替换成别人的 key。
func NewGeocodeService(r *redis.Client) *GeocodeService {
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
func (s *GeocodeService) Reverse(staffId int64, lng, lat float64) (*GeoAddress, error) {
	if math.IsNaN(lng) || math.IsNaN(lat) || lng == 0 || lat == 0 ||
		math.Abs(lng) > 180 || math.Abs(lat) > 90 {
		return &GeoAddress{Source: "none"}, nil
	}

	// 没配 tk 就是没配：直接返回空地址让前端显示坐标。
	// 这一步必须放在限流之前——没配密钥还报「解析太频繁」只会把人带偏。
	if s.tk == "" {
		return &GeoAddress{Source: "none"}, nil
	}

	if s.redis != nil && staffId > 0 && !s.allow(staffId) {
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

// allow 单回收人员每分钟配额。用自然分钟做键前缀，过期时间给 2 分钟兜底，
// 避免「第 59 秒计数、第 61 秒过期」这种跨分钟误差导致配额翻倍。
func (s *GeocodeService) allow(staffId int64) bool {
	key := fmt.Sprintf("%s%d:%s", geoRateKey, staffId, time.Now().Format("200601021504"))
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
	return s.queryTiandituWGS(wlng, wlat)
}

// queryTiandituWGS 用 WGS84（天地图实际坐标系）直接查，不再做任何转换。
//
// 拆出来是为了让后台地图选点复用同一段请求代码：那边的坐标本来就来自天地图，
// 再走一次 gcj02ToWgs84 等于凭空多转一次，误差会叠加。
func (s *GeocodeService) queryTiandituWGS(wlng, wlat float64) (*GeoAddress, error) {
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
		Town:     strings.TrimSpace(r.Result.AddressComponent.Town),
		Source:   "tianditu",
	}
	return addr, nil
}

// ---------------------------------------------------------------------------
// 地名搜索（后台地图选点用）
// ---------------------------------------------------------------------------

// tiandituSearchURL 天地图 v2 地名搜索。
//
// 为什么不用 geocoder?ds={"keyWord":...}（正向地理编码）：它只返回一条结果，
// 且不认范围约束——实测搜「阳光海岸」返回的是江苏盐城的同名点（score 99），
// 落在上海的点根本出不来。v2/search 返回候选列表，配 mapBound 限定范围后
// 才能让用户自己挑对的那一个。
const tiandituSearchURL = "https://api.tianditu.gov.cn/v2/search"

// GeoPlace 一条地名搜索结果。
//
// Lng/Lat 保持天地图的原始坐标系（CGCS2000 ≈ WGS84），**不在这里转 GCJ-02**：
// 前端要把它画回天地图底图上，转成 GCJ-02 反而会偏；入库前由前端统一转换。
type GeoPlace struct {
	Name    string  `json:"name"`
	Address string  `json:"address"`
	Lng     float64 `json:"lng"`
	Lat     float64 `json:"lat"`
}

// tdtSearchReq v2/search 的 postStr 结构。mapBound 必传，缺了直接 400。
type tdtSearchReq struct {
	KeyWord   string `json:"keyWord"`
	Level     int    `json:"level"`
	MapBound  string `json:"mapBound"`
	QueryType int    `json:"queryType"`
	Start     int    `json:"start"`
	Count     int    `json:"count"`
	// 以下三项只在周边搜索（queryType=3）时使用。
	// queryType=3 时点位的圆心与半径都必须给，否则只按 mapBound 矩形做普通搜索。
	PointLonlat string `json:"pointLonlat,omitempty"`
	QueryRadius int    `json:"queryRadius,omitempty"`
}

// tdtSearchResp v2/search 响应。注意 status 是对象，与 geocoder 的字符串不同。
type tdtSearchResp struct {
	Count int `json:"count"`
	Pois  []struct {
		Name       string `json:"name"`
		Address    string `json:"address"`
		Lonlat     string `json:"lonlat"`   // "121.5112,30.82281"
		Distance   string `json:"distance"` // "320m" / "1.2km"，字符串，仅作参考
		HotPointID string `json:"hotPointID"`
		PoiType    string `json:"poiType"`
	} `json:"pois"`
	Status struct {
		Infocode int    `json:"infocode"`
		Cndesc   string `json:"cndesc"`
	} `json:"status"`
}

// Search 按关键词搜地点，返回最多 limit 条候选。
//
// keyword 为空、未配置 tk、上游失败都返回空列表而不是错误：后台只是少几条候选，
// 经纬度手填通道仍然可用，不该让一个辅助功能把表单卡住。
func (s *GeocodeService) Search(keyword, bound string, limit int) ([]GeoPlace, error) {
	out := make([]GeoPlace, 0)
	keyword = strings.TrimSpace(keyword)
	if keyword == "" || s.tk == "" {
		return out, nil
	}
	if strings.TrimSpace(bound) == "" {
		// 天地图要求 mapBound 必须存在，给全球范围等价于不限范围
		bound = "-180,-90,180,90"
	}
	if limit <= 0 || limit > 20 {
		limit = 10
	}

	payload, err := json.Marshal(tdtSearchReq{
		KeyWord:   keyword,
		Level:     12,
		MapBound:  bound,
		QueryType: 1,
		Start:     0,
		Count:     limit,
	})
	if err != nil {
		return out, err
	}

	u := fmt.Sprintf("%s?postStr=%s&type=query&tk=%s",
		tiandituSearchURL, url.QueryEscape(string(payload)), url.QueryEscape(s.tk))
	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return out, err
	}
	client := &http.Client{Timeout: geoHTTPTime}
	resp, err := client.Do(req)
	if err != nil {
		return out, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return out, err
	}
	var r tdtSearchResp
	if err := json.Unmarshal(body, &r); err != nil {
		return out, fmt.Errorf("天地图搜索响应解析失败: %w", err)
	}

	for _, p := range r.Pois {
		parts := strings.SplitN(p.Lonlat, ",", 2)
		if len(parts) != 2 {
			continue
		}
		lng, err1 := strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
		lat, err2 := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
		if err1 != nil || err2 != nil || lng == 0 || lat == 0 {
			continue
		}
		out = append(out, GeoPlace{
			Name:    strings.TrimSpace(p.Name),
			Address: strings.TrimSpace(p.Address),
			Lng:     lng,
			Lat:     lat,
		})
	}
	return out, nil
}

// ---------------------------------------------------------------------------
// 周边地址（回收人员端「选择附近地址」用）
// ---------------------------------------------------------------------------

const (
	// geoNearbyRadiusDefault 周边搜索默认半径。1.5km 覆盖镇区主要住宅与停车场，
	// 又不至于把隔壁镇的点混进来。
	geoNearbyRadiusDefault = 1500
	geoNearbyLimitDefault  = 20
	// GeoNearbyKeywordDefault 兜底关键词。
	// 天地图周边搜索「keyWord 为空直接返回 2003 缺少参数」，所以必须给一个词；
	// 实测「小区」能覆盖住宅小区、公寓、苑/村等命名，命中率最高。
	GeoNearbyKeywordDefault = "小区"

	// geoNearbyGap 两个关键词之间的间隔，规避天地图 tk 的 QPS 限制。
	geoNearbyGap = 200 * time.Millisecond
	// geoNearbyRetryWait 撞到 429 限流后的重试等待。
	geoNearbyRetryWait = 800 * time.Millisecond
	// geoNearbyCacheTTL 周边结果缓存。
	// 回收人员在同一个小区里反复点「选附近地址」是常态，缓存能挡掉绝大部分重复请求，
	// 也降低整个 tk 被限流的概率。5 分钟内位置基本不变，距离误差可接受。
	geoNearbyCacheTTL = 5 * time.Minute
	geoNearbyCacheKey = "geo:nearby:"
)

// GeoNearbyPlace 一个周边地址候选。
//
// Lng/Lat 已转成 GCJ-02：小程序地图组件、附近站点接口、回收单落库统一是 GCJ-02，
// 在这里转完前端就不用再实现一遍坐标转换（小程序端没有 geo_transform 的对应版本）。
//
// Distance 由后端用 haversine 重算，不采用天地图的 distance 字符串：
// 那个是"320m"/"1.2km"这种展示文本，且基于 WGS84 圆心，与前端口径差一层。
type GeoNearbyPlace struct {
	Name     string  `json:"name"`
	Address  string  `json:"address"`
	Lng      float64 `json:"lng"`
	Lat      float64 `json:"lat"`
	Distance int     `json:"distance"`
	// Keyword 命中的搜索词。仅用于「这个结果是按哪个词搜到的」这类排查与轻量标注，
	// 不参与排序、不参与分组——列表严格按距离升序，混排。
	Keyword string `json:"keyword"`
}

// SearchNearby 以 GCJ-02 坐标为中心做周边搜索，多关键词合并后**按距离升序**返回。
//
// 为什么要有这个接口：逆地理编码只会返回「最近的那一个点位」，坐标一偏就变成
// 隔壁停车场（实测坐标偏 500m 就换到别的小区）。而回收人员本人一眼能认出自己在哪个
// 小区，所以把周边候选列出来让他点，比任何自动解析都可靠。
//
// 多关键词并发查再合并：单次请求只认一个 keyWord，而回收人员找的点八成落在「小区」
// 或「停车场」里，并发拿两批比串行快一倍。
func (s *GeocodeService) SearchNearby(staffId int64, lng, lat float64, radius, limit int, keywords []string) ([]GeoNearbyPlace, error) {
	out := make([]GeoNearbyPlace, 0)
	if s.tk == "" || math.IsNaN(lng) || math.IsNaN(lat) ||
		lng == 0 || lat == 0 || math.Abs(lng) > 180 || math.Abs(lat) > 90 {
		return out, nil
	}
	// 与逆编码共用同一份「每分钟配额」：一次打开列表最多触发两个关键词请求，
	// 都算在这个回收人员头上，避免有人反复点「刷新」把天地图配额刷没。
	if s.redis != nil && staffId > 0 && !s.allow(staffId) {
		return nil, ErrGeoRateLimited
	}
	if radius <= 0 || radius > 5000 {
		radius = geoNearbyRadiusDefault
	}
	if limit <= 0 || limit > 50 {
		limit = geoNearbyLimitDefault
	}

	words := make([]string, 0, len(keywords))
	seenWord := make(map[string]bool, len(keywords))
	for _, k := range keywords {
		k = strings.TrimSpace(k)
		if k == "" || seenWord[k] {
			continue
		}
		seenWord[k] = true
		words = append(words, k)
	}
	if len(words) == 0 {
		words = []string{GeoNearbyKeywordDefault}
	}

	// 天地图用 CGCS2000（≈WGS84），先把圆心转过去，返回的点再转回 GCJ-02
	wlng, wlat := gcj02ToWgs84(lng, lat)

	// 关键词串行请求，不并发。
	// 天地图的服务端 tk 有 QPS 限制，实测两个关键词同时发会立刻拿到
	// 429「该tk已限流」（code 302010），反而一个都查不到；
	// 中间留一点间隔，代价是慢 200ms，换来稳定。
	merged := make([]GeoNearbyPlace, 0, limit*len(words))
	for i, kw := range words {
		if i > 0 {
			time.Sleep(geoNearbyGap)
		}
		merged = append(merged, s.queryNearbyCached(wlng, wlat, kw, radius, limit)...)
	}

	// 去重：同名且相距 30m 内视为同一地点。
	// 不同关键词会返回同一个 POI（例如「XX小区停车场」既命中"小区"也命中"停车场"），
	// 不去重列表里会出现两三条一模一样的。
	dedup := make([]GeoNearbyPlace, 0, len(merged))
	for _, it := range merged {
		dup := false
		for _, keep := range dedup {
			if keep.Name == it.Name && haversineMeters(keep.Lat, keep.Lng, it.Lat, it.Lng) < 30 {
				dup = true
				break
			}
		}
		if !dup {
			dedup = append(dedup, it)
		}
	}

	// 严格按距离升序混排，不按类型分组——回收人员是照着距离远近找的
	sort.SliceStable(dedup, func(i, j int) bool { return dedup[i].Distance < dedup[j].Distance })
	if len(dedup) > limit {
		dedup = dedup[:limit]
	}
	return dedup, nil
}

// queryNearbyCached 带缓存的单关键词周边搜索。
//
// 缓存键用 4 位小数的 WGS 圆心（约 11m 一座楼）+ 关键词：
// 回收人员在同一小区里反复点「选附近地址」直接命中，既快又能把 tk 从限流边缘拉回来。
func (s *GeocodeService) queryNearbyCached(wlng, wlat float64, keyword string, radius, limit int) []GeoNearbyPlace {
	key := ""
	if s.redis != nil {
		key = fmt.Sprintf("%s%.4f,%.4f:%s", geoNearbyCacheKey, wlng, wlat, keyword)
		if raw, err := s.redis.Get(context.Background(), key).Result(); err == nil && raw != "" {
			var cached []GeoNearbyPlace
			if json.Unmarshal([]byte(raw), &cached) == nil {
				return cached
			}
		}
	}

	items := s.queryNearbyWGS(wlng, wlat, keyword, radius, limit)
	if s.redis != nil && key != "" && len(items) > 0 {
		if b, e := json.Marshal(items); e == nil {
			s.redis.Set(context.Background(), key, string(b), geoNearbyCacheTTL)
		}
	}
	return items
}

// queryNearbyWGS 单关键词周边搜索，撞到限流自动重试一次。
//
// 天地图 tk 是「整账号级」限流，不是按回收人员：早高峰几个回收人员同时开列表就可能撞上
// 429「该tk已限流」。重试一次比直接给回收人员一个空列表好——他只会以为附近没地方。
func (s *GeocodeService) queryNearbyWGS(wlng, wlat float64, keyword string, radius, limit int) []GeoNearbyPlace {
	items, limited := s.doQueryNearby(wlng, wlat, keyword, radius, limit)
	if limited {
		time.Sleep(geoNearbyRetryWait)
		items, _ = s.doQueryNearby(wlng, wlat, keyword, radius, limit)
	}
	return items
}

// doQueryNearby 真正发请求的那一层。第二返回值表示是否被限流（供上层决定重试）。
func (s *GeocodeService) doQueryNearby(wlng, wlat float64, keyword string, radius, limit int) ([]GeoNearbyPlace, bool) {
	// mapBound 必传（缺了直接 400），按半径折算成近似矩形，留 20% 余量
	d := float64(radius) / 111320.0 * 1.2
	bound := fmt.Sprintf("%.6f,%.6f,%.6f,%.6f", wlng-d, wlat-d, wlng+d, wlat+d)

	payload, err := json.Marshal(tdtSearchReq{
		KeyWord:     keyword,
		Level:       12,
		MapBound:    bound,
		QueryType:   3,
		PointLonlat: fmt.Sprintf("%.6f,%.6f", wlng, wlat),
		QueryRadius: radius,
		Start:       0,
		Count:       limit,
	})
	if err != nil {
		return nil, false
	}

	u := fmt.Sprintf("%s?postStr=%s&type=query&tk=%s",
		tiandituSearchURL, url.QueryEscape(string(payload)), url.QueryEscape(s.tk))
	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return nil, false
	}
	client := &http.Client{Timeout: geoHTTPTime}
	resp, err := client.Do(req)
	if err != nil {
		return nil, false
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, false
	}
	// 429 且 body 是「该tk已限流」（code 302010）时交给上层重试；
	// 不能当空结果处理，否则回收人员看到的是「附近没有任何地点」。
	if resp.StatusCode == http.StatusTooManyRequests {
		return nil, true
	}
	var r tdtSearchResp
	if err := json.Unmarshal(body, &r); err != nil {
		return nil, false
	}
	if r.Status.Infocode != 1000 {
		return nil, false
	}

	items := make([]GeoNearbyPlace, 0, len(r.Pois))
	for _, p := range r.Pois {
		parts := strings.SplitN(p.Lonlat, ",", 2)
		if len(parts) != 2 {
			continue
		}
		plng, err1 := strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
		plat, err2 := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
		if err1 != nil || err2 != nil || plng == 0 || plat == 0 {
			continue
		}
		name := strings.TrimSpace(p.Name)
		if name == "" || isGenericPoiName(name) {
			continue
		}
		// 距离用 WGS 圆心算：GCJ 与 WGS 是整体平移，两点间距离基本不变
		dist := haversineMeters(wlat, wlng, plat, plng)
		// 回到 GCJ-02 再交给前端
		glng, glat := wgs84ToGcj02(plng, plat)
		items = append(items, GeoNearbyPlace{
			Name:     name,
			Address:  strings.TrimSpace(p.Address),
			Lng:      glng,
			Lat:      glat,
			Distance: int(math.Round(dist)),
			Keyword:  keyword,
		})
	}
	return items, false
}

// geoGenericPoiNames 只有类型、没有专名的泛化 POI。
//
// 天地图在乡镇会返回一堆 name 就叫「停车场」、address 叫「XX镇停车场」的点
// （叶榭镇实测一次出 5 条），彼此在图上分不出来，列给回收人员反而更难选。
// 只过滤「名称完全等于类型词」的：像「叶榭汽摩配市场-停车场」这种带地名的照常保留。
var geoGenericPoiNames = map[string]bool{
	"停车场": true, "停车点": true, "公共停车场": true, "停车场入口": true,
	"小区": true, "住宅小区": true, "公寓": true,
}

func isGenericPoiName(name string) bool {
	return geoGenericPoiNames[name]
}

// ReverseWGS84 后台地图选点专用：入参就是天地图坐标系，直接查，不转换。
//
// 不写缓存：后台手工调整坐标频率极低，而回收人员端那套缓存键是按 GCJ-02 坐标算的，
// 两者混用会让同一个 key 对应两套坐标系，排查时极易误判。
func (s *GeocodeService) ReverseWGS84(lng, lat float64) (*GeoAddress, error) {
	if math.IsNaN(lng) || math.IsNaN(lat) || lng == 0 || lat == 0 ||
		math.Abs(lng) > 180 || math.Abs(lat) > 90 {
		return &GeoAddress{Source: "none"}, nil
	}
	if s.tk == "" {
		return &GeoAddress{Source: "none"}, nil
	}
	addr, err := s.queryTiandituWGS(lng, lat)
	if err != nil {
		return &GeoAddress{Source: "none"}, nil
	}
	return addr, nil
}
