#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""天地图地图选点：后端改动（配置 + 搜索/反查接口 + 路由）。

每一步都要求待替换片段在文件里唯一出现，否则直接退出，避免"改了但改错位置"。
"""
import io
import os
import shutil
import sys

BASE = "/home/hp/go-admin/backend"
STAMP = "20261202-2355"


def backup(path):
    b = path + ".bak-" + STAMP
    if not os.path.exists(b):
        shutil.copy2(path, b)
        print("  backup ->", os.path.basename(b))


def edit(path, pairs):
    full = os.path.join(BASE, path)
    s = io.open(full, encoding="utf-8").read()
    for old, new in pairs:
        n = s.count(old)
        if n != 1:
            print("FAIL %s: 片段出现 %d 次（要求 1 次）：\n%s" % (path, n, old[:200]))
            sys.exit(1)
        s = s.replace(old, new)
    backup(full)
    io.open(full, "w", encoding="utf-8", newline="\n").write(s)
    print("patched", path)


# ---------------------------------------------------------------- 1. extend.go
edit("config/extend.go", [(
    '''type Tianditu struct {
	Key string
}

// Configured 是否已配置 tk。
func (t Tianditu) Configured() bool {
	return strings.TrimSpace(t.Key) != ""
}''',
    '''type Tianditu struct {
	// Key Web 服务端 tk：逆地理编码、地名搜索都由后端代调。
	Key string
	// BrowserKey 浏览器端 tk，只用于后台「地图选点」加载天地图 JS API。
	//
	// 天地图的 key 创建后类型不可修改：服务端 key 调 JS API 返回 301012，
	// 浏览器端 key 调 REST 同样返回 301012，所以两个 key 必须分开配置。
	// 浏览器端 key 出现在前端是设计如此（它靠 UA/来源约束，配额有限），
	// 真正需要保密并只留在服务端的是 Key。
	BrowserKey string
}

// Configured 是否已配置服务端 tk（逆编码/搜索可用）。
func (t Tianditu) Configured() bool {
	return strings.TrimSpace(t.Key) != ""
}

// BrowserConfigured 是否已配置浏览器端 tk（后台地图选点可用）。
func (t Tianditu) BrowserConfigured() bool {
	return strings.TrimSpace(t.BrowserKey) != ""
}''')])

# ------------------------------------------------------------- 2. settings.yml
edit("config/settings.yml", [(
    '''    tianditu:
      key: "<TIANDITU_TK>"''',
    '''    tianditu:
      # Web 服务端 tk：逆地理编码 + 地名搜索（后端代调，不进前端）
      key: "<TIANDITU_TK>"
      # 浏览器端 tk：后台「地图选点」加载 JS API 用。类型创建后不可改，
      # 与服务端 key 不能混用（混用会返回 301012 权限类型错误）。
      browserKey: "<TIANDITU_BROWSER_TK>"''')])

# -------------------------------------------------------- 3. geocode_service.go
edit("app/biz/service/geocode_service.go", [
    # 3.1 GeoAddress 增加乡镇，供后台校验坐标是否落在所选区域
    ('''type GeoAddress struct {
	Address  string `json:"address"`
	District string `json:"district"`
	Adcode   string `json:"adcode"`
	Source   string `json:"source"`
}''',
     '''type GeoAddress struct {
	Address  string `json:"address"`
	District string `json:"district"`
	// Town 乡镇/街道。后台地图选点用它校验「坐标是否落在所选乡镇」，
	// 司机端不消费，保持为空也不影响。
	Town   string `json:"town"`
	Adcode string `json:"adcode"`
	Source string `json:"source"`
}'''),
    # 3.2 拆出「不做转换」的查询基元
    ('''func (s *GeocodeService) queryTianditu(lng, lat float64) (*GeoAddress, error) {
	wlng, wlat := gcj02ToWgs84(lng, lat)
	postStr := fmt.Sprintf(`{"lon":%.6f,"lat":%.6f,"ver":1}`, wlng, wlat)''',
     '''func (s *GeocodeService) queryTianditu(lng, lat float64) (*GeoAddress, error) {
	wlng, wlat := gcj02ToWgs84(lng, lat)
	return s.queryTiandituWGS(wlng, wlat)
}

// queryTiandituWGS 用 WGS84（天地图实际坐标系）直接查，不再做任何转换。
//
// 拆出来是为了让后台地图选点复用同一段请求代码：那边的坐标本来就来自天地图，
// 再走一次 gcj02ToWgs84 等于凭空多转一次，误差会叠加。
func (s *GeocodeService) queryTiandituWGS(wlng, wlat float64) (*GeoAddress, error) {
	postStr := fmt.Sprintf(`{"lon":%.6f,"lat":%.6f,"ver":1}`, wlng, wlat)'''),
    # 3.3 回填 Town
    ('''		District: strings.TrimSpace(r.Result.AddressComponent.County),
		Source:   "tianditu",''',
     '''		District: strings.TrimSpace(r.Result.AddressComponent.County),
		Town:     strings.TrimSpace(r.Result.AddressComponent.Town),
		Source:   "tianditu",'''),
])

# --------------------------------------- 3.4 geocode_service.go 末尾追加搜索能力
APPEND = '''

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
}

// tdtSearchResp v2/search 响应。注意 status 是对象，与 geocoder 的字符串不同。
type tdtSearchResp struct {
	Count int `json:"count"`
	Pois  []struct {
		Name    string `json:"name"`
		Address string `json:"address"`
		Lonlat  string `json:"lonlat"` // "121.5112,30.82281"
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

// ReverseWGS84 后台地图选点专用：入参就是天地图坐标系，直接查，不转换。
//
// 不写缓存：后台手工调整坐标频率极低，而司机端那套缓存键是按 GCJ-02 坐标算的，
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
'''

full = os.path.join(BASE, "app/biz/service/geocode_service.go")
s = io.open(full, encoding="utf-8").read()
if "func (s *GeocodeService) Search(" in s:
    print("SKIP append: Search 已存在")
else:
    backup(full)
    io.open(full, "w", encoding="utf-8", newline="\n").write(s + APPEND)
    print("appended geocode_service.go")

# ------------------------------------------- 4. geocode_service.go 补 strconv 导入
edit("app/biz/service/geocode_service.go", [(
    '''	"net/url"
	"strings"
	"time"''',
    '''	"net/url"
	"strconv"
	"strings"
	"time"''')])

# ------------------------------------------------------------ 5. community_api.go
API_APPEND = '''

// GeoConfig 后台「地图选点」所需的公开配置。
//
// 下发的 BrowserKey 是浏览器端 tk，本来就只对前端生效（服务端调它反而报
// 301012），所以暴露出去不构成泄密；真正保密的 Web 服务端 tk 不出这个接口。
// 走接口下发而不是写死在前端构建产物里，是为了换 key 不用重新构建前端。
// @Summary 地图选点配置
// @Tags 大件垃圾清运-站点设置
// @Success 200 {object} response.Response
// @Router /api/v1/biz-community/geo-config [get]
// @Security Bearer
func (e AdminCommunityApi) GeoConfig(c *gin.Context) {
	tk := strings.TrimSpace(config.ExtConfig.Tianditu.BrowserKey)
	e.OK(gin.H{
		"tk":      tk,
		"enabled": tk != "",
		// 未定位时的兜底中心：上海市中心（当前区域字典只导入了上海）
		"center": gin.H{"lng": 121.473701, "lat": 31.230416},
	}, "查询成功")
}

// GeoSearch 按关键词搜地点，供地图选点挑坐标。
//
// 返回的坐标是天地图坐标系（WGS84），前端入库前自行转 GCJ-02。
// @Summary 地名搜索
// @Tags 大件垃圾清运-站点设置
// @Param keyword query string true "关键词（建议带上区县/乡镇）"
// @Param bound query string false "搜索范围 minLng,minLat,maxLng,maxLat"
// @Success 200 {object} response.Response
// @Router /api/v1/biz-community/geo-search [get]
// @Security Bearer
func (e AdminCommunityApi) GeoSearch(c *gin.Context) {
	keyword := strings.TrimSpace(c.Query("keyword"))
	if keyword == "" {
		e.OK([]service.GeoPlace{}, "查询成功")
		return
	}
	s := service.NewGeocodeService(nil)
	places, err := s.Search(keyword, strings.TrimSpace(c.Query("bound")), 10)
	if err != nil {
		e.Logger.Error(err)
		// 搜索是辅助功能，失败也不让表单卡住，返回空列表由前端提示
		e.OK([]service.GeoPlace{}, "未找到匹配地点")
		return
	}
	e.OK(places, "查询成功")
}

// GeoReverse 坐标反查地址（入参为天地图坐标系 WGS84）。
//
// 与司机端 /app/driver/location/reverse 的区别：那个收 GCJ-02（微信定位口径），
// 这里收 WGS84（地图点选口径），不在这里转换，避免二次转换叠加误差。
// @Summary 坐标反查地址
// @Tags 大件垃圾清运-站点设置
// @Param lng query number true "经度（WGS84）"
// @Param lat query number true "纬度（WGS84）"
// @Success 200 {object} response.Response
// @Router /api/v1/biz-community/geo-reverse [get]
// @Security Bearer
func (e AdminCommunityApi) GeoReverse(c *gin.Context) {
	lng, err1 := strconv.ParseFloat(c.Query("lng"), 64)
	lat, err2 := strconv.ParseFloat(c.Query("lat"), 64)
	if err1 != nil || err2 != nil {
		e.Error(400, nil, "经纬度格式不正确")
		return
	}
	s := service.NewGeocodeService(nil)
	addr, err := s.ReverseWGS84(lng, lat)
	if err != nil {
		e.Error(500, err, err.Error())
		return
	}
	e.OK(addr, "查询成功")
}
'''

api_path = os.path.join(BASE, "app/biz/apis/community_api.go")
s = io.open(api_path, encoding="utf-8").read()
if "GeoConfig" in s:
    print("SKIP api append: 已存在")
else:
    backup(api_path)
    s = s + API_APPEND
    # 补导入：config + service（service 已有）+ strconv + strings
    old_import = '''import (
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-admin-team/go-admin-core/v2/sdk/api"

	"go-admin/app/biz/dto"
	"go-admin/app/biz/service"
)'''
    new_import = '''import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-admin-team/go-admin-core/v2/sdk/api"

	"go-admin/app/biz/dto"
	"go-admin/app/biz/service"
	"go-admin/config"
)'''
    if old_import not in s:
        print("FAIL community_api.go 导入段不匹配")
        sys.exit(1)
    s = s.replace(old_import, new_import)
    io.open(api_path, "w", encoding="utf-8", newline="\n").write(s)
    print("patched community_api.go")

# ----------------------------------------------------------------- 6. 路由注册
edit("app/biz/router/biz_router.go", [(
    '''		community.GET("/options", communityApi.Options)
		community.GET("/nearby", communityApi.Nearby)''',
    '''		community.GET("/options", communityApi.Options)
		community.GET("/nearby", communityApi.Nearby)
		// 地图选点：geo-config 下发浏览器端 tk，geo-search 搜地点，
		// geo-reverse 把地图上点的坐标反查成地址。都必须在 /:id 之前注册。
		community.GET("/geo-config", communityApi.GeoConfig)
		community.GET("/geo-search", communityApi.GeoSearch)
		community.GET("/geo-reverse", communityApi.GeoReverse)''')])

print("ALL_BACKEND_PATCHES_DONE")
