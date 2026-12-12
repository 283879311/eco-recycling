package service

import (
	"encoding/base64"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"go-admin/app/biz/models"
	"go-admin/config"
)

// 静态位置示意图：把回收单的点位交给天地图 staticimage 出一张 PNG，
// 再以 base64 Data URI 返回给小程序。tk 只在服务端用，不下发到前端。
//
// 为什么用静态图而不是小程序原生 map：原生 map 用腾讯底图，与后台天地图
// 观感不一致；静态图能复用同一套天地图瓦片和标注样式，且不需要业务域名。
// 两者互补——原生 map 可缩放交互，静态图作为「一眼看全」的示意图。
const (
	staticMapURL       = "https://api.tianditu.gov.cn/staticimage"
	staticMapHTTPTime  = 6 * time.Second
	staticMapMaxPoints = 26 // 天地图 staticimage 上限
)

// BuildStaticMap 生成静态示意图；无坐标、未配置 tk 或上游失败时返回空串。
// 调用方据此隐藏图片卡片，绝不阻断明细查询。
func BuildStaticMap(order models.BizOrder, loads []models.BizOrderLoadRecord, settle *models.BizOrderSettleRecord) string {
	tk := strings.TrimSpace(config.ExtConfig.Tianditu.Key)
	if tk == "" {
		return ""
	}

	type pt struct {
		lng, lat float64
	}
	points := make([]pt, 0, len(loads)+1)
	for _, l := range loads {
		if l.Lng == nil || l.Lat == nil || *l.Lng == 0 || *l.Lat == 0 {
			continue
		}
		wlng, wlat := gcj02ToWgs84(*l.Lng, *l.Lat)
		points = append(points, pt{wlng, wlat})
	}
	if settle != nil && settle.Lng != nil && settle.Lat != nil && *settle.Lng != 0 && *settle.Lat != 0 {
		wlng, wlat := gcj02ToWgs84(*settle.Lng, *settle.Lat)
		points = append(points, pt{wlng, wlat})
	}
	if len(points) == 0 {
		// 老单无打卡坐标时退到计划坐标，仍是一张有意义的示意图。
		if order.PlanLng != nil && order.PlanLat != nil && *order.PlanLng != 0 && *order.PlanLat != 0 {
			wlng, wlat := gcj02ToWgs84(*order.PlanLng, *order.PlanLat)
			points = append(points, pt{wlng, wlat})
		}
	}
	if len(points) == 0 {
		return ""
	}
	if len(points) > staticMapMaxPoints {
		points = points[:staticMapMaxPoints]
	}

	clng, clat := 0.0, 0.0
	minLng, maxLng := points[0].lng, points[0].lng
	minLat, maxLat := points[0].lat, points[0].lat
	for _, p := range points {
		clng += p.lng
		clat += p.lat
		minLng = math.Min(minLng, p.lng)
		maxLng = math.Max(maxLng, p.lng)
		minLat = math.Min(minLat, p.lat)
		maxLat = math.Max(maxLat, p.lat)
	}
	clng /= float64(len(points))
	clat /= float64(len(points))

	markers := make([]string, 0, len(points))
	styles := make([]string, 0, len(points))
	pathPts := make([]string, 0, len(points))
	for i, p := range points {
		c := fmt.Sprintf("%.5f,%.5f", p.lng, p.lat)
		markers = append(markers, c)
		pathPts = append(pathPts, c)
		label := strconv.Itoa(i + 1)
		if i >= 9 {
			label = string(rune('A' + i - 9))
		}
		styles = append(styles, "l,"+label)
	}

	q := url.Values{}
	q.Set("center", fmt.Sprintf("%.5f,%.5f", clng, clat))
	q.Set("width", "640")
	q.Set("height", "400")
	q.Set("layers", "vec_c,cva_c")
	q.Set("zoom", strconv.Itoa(staticMapZoom(maxLng-minLng, maxLat-minLat)))
	q.Set("markers", strings.Join(markers, "|"))
	q.Set("markerStyles", strings.Join(styles, "|"))
	if len(pathPts) > 1 {
		q.Set("paths", strings.Join(pathPts, ";"))
		q.Set("pathStyles", "0xff0000,4,0.7")
	}
	q.Set("tk", tk)

	client := &http.Client{Timeout: staticMapHTTPTime}
	resp, err := client.Get(staticMapURL + "?" + q.Encode())
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return ""
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil || len(body) < 8 || !strings.HasPrefix(http.DetectContentType(body), "image/png") {
		return ""
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(body)
}

// staticMapZoom 按点位跨度选级别：跨度越大级别越小，保证所有点落在一张图里。
func staticMapZoom(lngSpan, latSpan float64) int {
	span := math.Max(lngSpan, latSpan)
	switch {
	case span <= 0.005:
		return 16
	case span <= 0.01:
		return 15
	case span <= 0.02:
		return 14
	case span <= 0.05:
		return 13
	case span <= 0.10:
		return 12
	case span <= 0.25:
		return 11
	case span <= 0.60:
		return 10
	default:
		return 9
	}
}
