package service

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"

	coreService "github.com/go-admin-team/go-admin-core/v2/sdk/service"
	"gorm.io/gorm"

	"go-admin/app/biz/dto"
	"go-admin/app/biz/models"
	"go-admin/common/actions"
	cDto "go-admin/common/dto"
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
// 回收人员端等没有 MakeService 可用的场景，用它把 Orm 注进来。
func NewBizCommunityService(db *gorm.DB) *BizCommunityService {
	return &BizCommunityService{Service: coreService.Service{Orm: db}}
}

// Options 启用中的小区，按名称排序。
// 只取下拉需要的列，不带分页结构，录单页可直接使用。
//
// 回收站长只能拿到自己直绑的站点：录单、筛选的站点下拉都走这里，
// 不收窄的话站长能选到别站，选了却查不出任何单据。
func (e *BizCommunityService) Options(list *[]dto.BizCommunityOption, op dto.OperatorInfo) error {
	q := e.Orm.Model(&models.BizCommunity{}).
		Select("id, name, type, district, address, lng, lat").
		Where("status = ?", 1)
	return restrictToOperatorStations(q, op, "biz_community").
		Order("district ASC, name ASC").
		Limit(1000).
		Find(list).Error
}

// List 站点档案分页列表。
//
// 为什么要专用实现：通用 actions.Index 没法注入角色范围，站长会在
// 「站点设置」和回收单页的站点筛选里看到全部站点。这里把范围条件拼在
// 分页之前，count 与列表用同一段 WHERE。
func (e *BizCommunityService) List(req *dto.BizCommunitySearch, op dto.OperatorInfo, p *actions.DataPermission) ([]models.BizCommunity, int64, error) {
	list := make([]models.BizCommunity, 0)
	var count int64
	q := e.Orm.Model(&models.BizCommunity{})
	q = restrictToOperatorStations(q, op, "biz_community")
	err := q.Scopes(
		cDto.MakeCondition(req.GetNeedSearch()),
		actions.Permission(models.BizCommunity{}.TableName(), p),
		cDto.Paginate(req.GetPageSize(), req.GetPageIndex()),
	).
		Order("biz_community.created_at DESC").
		Find(&list).Limit(-1).Offset(-1).Count(&count).Error
	if err != nil {
		e.Log.Errorf("list biz community failed: %s", err)
		return nil, 0, err
	}
	return list, count, nil
}

// MineStationIds 操作人直绑的站点集合，用于「附近站点」这类无法在 SQL 里
// 追加条件的场景做二次过滤。非站长角色返回 nil，调用方据此跳过过滤。
func (e *BizCommunityService) MineStationIds(op dto.OperatorInfo) (map[int64]bool, error) {
	if op.RoleKey != "station_chief" {
		return nil, nil
	}
	ids := make([]int64, 0)
	if err := e.Orm.Model(&models.BizStaffStation{}).
		Where("user_id = ? AND deleted_at = 0 AND status = 1", op.UserId).
		Pluck("station_id", &ids).Error; err != nil {
		return nil, err
	}
	out := make(map[int64]bool, len(ids))
	for _, id := range ids {
		out[id] = true
	}
	return out, nil
}

// restrictToOperatorStations 站长只看自己直绑站点，其余角色（admin /
// station_admin）不限。站点归属口径与员工管理 assertStationsInScope 一致。
func restrictToOperatorStations(q *gorm.DB, op dto.OperatorInfo, table string) *gorm.DB {
	if op.RoleKey != "station_chief" {
		return q
	}
	return q.Where(table+".id IN (SELECT ss.station_id FROM biz_staff_station ss "+
		"WHERE ss.user_id = ? AND ss.deleted_at = 0 AND ss.status = 1)", op.UserId)
}

// NearbyStations 后台侧的附近站点查询（管理端已挂 Orm）。
func (e *BizCommunityService) NearbyStations(lat, lng, distanceMeters float64, limit int) ([]dto.NearbyStation, error) {
	return NearbyStations(e.Orm, lat, lng, distanceMeters, limit)
}

// NearbyStations 按经纬度查附近启用中的站点，按距离升序返回。
//
// 对齐官方接口文档 /address/get_station_by_latlng：出参是 id / name / type / distance
// 四个字符串字段，distance 单位米。回收人员端与后台端共用这一份实现。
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

// ListForStaff 回收人员端站点列表：按类型查启用中的站点，坐标只用于回填距离。
//
// 与 NearbyStations 的分工：
//   - 装车打卡用 NearbyStations（半径内候选，回收人员就在现场附近）；
//   - 回场结算用本方法（Type=2 取全部分拣站），因为回收人员可能离分拣站超出半径，
//     或站点档案没录坐标，按半径筛会让回收人员选不到站。
//
// 传了合法坐标时按距离升序，未传坐标则按类型 + 名称排序、distance 留空。
func (e *BizCommunityService) ListForStaff(req *dto.StationListReq) ([]dto.StationBrief, error) {
	if e.Orm == nil {
		return nil, errors.New("数据库连接未初始化")
	}
	q := e.Orm.Model(&models.BizCommunity{}).
		Where("deleted_at = 0 AND status = 1")
	if s := strings.TrimSpace(req.Type); s != "" {
		t, err := strconv.Atoi(s)
		if err != nil {
			return nil, fmt.Errorf("站点类型 %q 不合法", s)
		}
		q = q.Where("type = ?", t)
	}
	if kw := strings.TrimSpace(req.Keyword); kw != "" {
		q = q.Where("name LIKE ?", "%"+kw+"%")
	}
	var rows []models.BizCommunity
	if err := q.Order("type ASC, name ASC").Limit(200).Find(&rows).Error; err != nil {
		return nil, err
	}

	hasCoord, lat, lng := optionalCoord(req.Latitude, req.Longitude)
	list := make([]dto.StationBrief, 0, len(rows))
	for _, r := range rows {
		item := dto.StationBrief{
			Id:      strconv.Itoa(r.Id),
			Name:    r.Name,
			Type:    strconv.Itoa(r.Type),
			Region:  r.Region,
			Address: r.Address,
		}
		if hasCoord && r.Lng != nil && r.Lat != nil {
			item.Distance = strconv.FormatFloat(haversineMeters(lat, lng, *r.Lat, *r.Lng), 'f', 0, 64)
		}
		list = append(list, item)
	}
	// 有距离的排前面并按升序；没坐标的站点保持名称序排在后面，不让它插队。
	if hasCoord {
		sort.SliceStable(list, func(i, j int) bool {
			if list[i].Distance == "" {
				return false
			}
			if list[j].Distance == "" {
				return true
			}
			fi, _ := strconv.ParseFloat(list[i].Distance, 64)
			fj, _ := strconv.ParseFloat(list[j].Distance, 64)
			return fi < fj
		})
	}
	return list, nil
}

// optionalCoord 解析可选的经纬度入参：两者都合法才返回 true，否则视为未提供。
func optionalCoord(latS, lngS string) (bool, float64, float64) {
	latS, lngS = strings.TrimSpace(latS), strings.TrimSpace(lngS)
	if latS == "" || lngS == "" {
		return false, 0, 0
	}
	lat, errLat := strconv.ParseFloat(latS, 64)
	lng, errLng := strconv.ParseFloat(lngS, 64)
	if errLat != nil || errLng != nil || lat < -90 || lat > 90 || lng < -180 || lng > 180 {
		return false, 0, 0
	}
	return true, lat, lng
}
