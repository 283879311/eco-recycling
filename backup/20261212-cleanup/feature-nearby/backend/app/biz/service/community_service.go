package service

import (
	"errors"
	"math"
	"sort"
	"strconv"

	coreService "github.com/go-admin-team/go-admin-core/v2/sdk/service"
	"gorm.io/gorm"

	"go-admin/app/biz/dto"
	"go-admin/app/biz/models"
)

const (
	// NearbyMaxDistance 单次允许的最大搜索半径（米）。
	// 官方接口文档只规定默认 5000 米、没有上限，这里给 100 公里兜底，
	// 免得一次请求把全表拉出来算距离。
	NearbyMaxDistance = 100000.0
	// NearbyMaxLimit 单次返回条数上限。
	NearbyMaxLimit = 50
	// earthRadiusMeters 地球平均半径（米，IUGG）。
	earthRadiusMeters = 6371008.8
	// metersPerDegree 纬度 1° 对应的米数，用于矩形粗筛。
	metersPerDegree = 111320.0
)

// BizCommunityService 小区档案服务。
//
// 增删改查由 common/actions 泛型承担（见 router），本服务只提供下拉所需的
// 轻量查询——它要的是「启用中的全部小区」，与列表的分页/权限语义不同。
type BizCommunityService struct {
	coreService.Service
}

// NewBizCommunityService 构造带指定连接的站点服务。
// 司机端等没有 MakeService 可用的场景，用它把 Orm 注进来。
func NewBizCommunityService(db *gorm.DB) *BizCommunityService {
	return &BizCommunityService{Service: coreService.Service{Orm: db}}
}

// Options 启用中的小区，按名称排序。
// 只取下拉需要的列，不带分页结构，录单页可直接使用。
func (e *BizCommunityService) Options(list *[]dto.BizCommunityOption) error {
	return e.Orm.Model(&models.BizCommunity{}).
		Select("id, name, district, address, lng, lat").
		Where("status = ?", 1).
		Order("district ASC, name ASC").
		Limit(1000).
		Find(list).Error
}

// NearbyStations 后台侧的附近站点查询（管理端已挂 Orm）。
func (e *BizCommunityService) NearbyStations(lat, lng, distanceMeters float64, limit int) ([]dto.NearbyStation, error) {
	return NearbyStations(e.Orm, lat, lng, distanceMeters, limit)
}

// NearbyStations 按经纬度查附近启用中的站点，按距离升序返回。
//
// 对齐官方接口文档 /address/get_station_by_latlng：出参是 id / name / type / distance
// 四个字符串字段，distance 单位米。司机端与后台端共用这一份实现。
//
// 两段式取数：先用经纬度矩形在 SQL 里粗筛出候选集（纬度 1° ≈ 111320 米，经度跨度随
// 纬度收缩），再对候选集用 Haversine 精算球面距离。矩形只是超集，真正的距离判定在
// Go 侧做，避免把「看着近」的直角点算进结果；反过来，真距离落在矩形内的站点也一定
// 不会被漏掉。
func NearbyStations(db *gorm.DB, lat, lng, distanceMeters float64, limit int) ([]dto.NearbyStation, error) {
	if db == nil {
		return nil, errors.New("数据库连接未初始化")
	}
	if distanceMeters <= 0 {
		distanceMeters = dto.NearbyDefaultDistance
	}
	if distanceMeters > NearbyMaxDistance {
		distanceMeters = NearbyMaxDistance
	}
	if limit <= 0 || limit > NearbyMaxLimit {
		limit = NearbyMaxLimit
	}

	// 矩形粗筛的半宽：纬度固定，经度要除以 cos(lat)（高纬处同样的米数跨的经度更少）。
	dLat := distanceMeters / metersPerDegree
	dLng := dLat
	if c := math.Cos(lat * math.Pi / 180); c > 1e-6 {
		dLng = distanceMeters / (metersPerDegree * c)
	}
	if dLng > 180 {
		dLng = 180
	}

	type candidate struct {
		Id   int     `gorm:"column:id"`
		Name string  `gorm:"column:name"`
		Type int     `gorm:"column:type"`
		Lng  float64 `gorm:"column:lng"`
		Lat  float64 `gorm:"column:lat"`
	}
	var rows []candidate
	err := db.Model(&models.BizCommunity{}).
		Select("id, name, type, lng, lat").
		Where("status = ? AND deleted_at = 0", 1).
		Where("lng IS NOT NULL AND lat IS NOT NULL").
		Where("lat BETWEEN ? AND ?", lat-dLat, lat+dLat).
		Where("lng BETWEEN ? AND ?", lng-dLng, lng+dLng).
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	type hit struct {
		dto.NearbyStation
		meters float64
	}
	hits := make([]hit, 0, len(rows))
	for _, r := range rows {
		d := haversineMeters(lat, lng, r.Lat, r.Lng)
		if d > distanceMeters {
			continue
		}
		hits = append(hits, hit{
			NearbyStation: dto.NearbyStation{
				Id:       strconv.Itoa(r.Id),
				Name:     r.Name,
				Type:     strconv.Itoa(r.Type),
				Distance: strconv.FormatFloat(d, 'f', 4, 64),
			},
			meters: d,
		})
	}
	// 距离升序；距离相同按名称排，保证同一请求多次调用结果稳定。
	sort.SliceStable(hits, func(i, j int) bool {
		if hits[i].meters != hits[j].meters {
			return hits[i].meters < hits[j].meters
		}
		return hits[i].Name < hits[j].Name
	})
	if len(hits) > limit {
		hits = hits[:limit]
	}

	list := make([]dto.NearbyStation, 0, len(hits))
	for _, h := range hits {
		list = append(list, h.NearbyStation)
	}
	return list, nil
}

// haversineMeters 两点之间的球面距离（米）。
// 坐标全链路 GCJ-02，与站点档案、点位记录同一坐标系，不做纠偏。
func haversineMeters(lat1, lng1, lat2, lng2 float64) float64 {
	const rad = math.Pi / 180
	dLat := (lat2 - lat1) * rad
	dLng := (lng2 - lng1) * rad
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*rad)*math.Cos(lat2*rad)*math.Sin(dLng/2)*math.Sin(dLng/2)
	return 2 * earthRadiusMeters * math.Asin(math.Sqrt(math.Min(1, a)))
}
