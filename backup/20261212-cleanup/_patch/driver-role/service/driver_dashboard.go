package service

import (
	"time"

	coreService "github.com/go-admin-team/go-admin-core/v2/sdk/service"
	"gorm.io/gorm"

	"go-admin/app/biz/dto"
	"go-admin/app/biz/models"
)

// DriverDashboardService 小程序「管理台」首页的聚合看板。
//
// 与后台统计页（AdminService.Summary）的区别：这里必须按角色圈范围。
// 站长只看自己直绑站点，站点管理员与系统管理员看全部——范围口径复用
// admin_service.go 的 applyOrderScope，与回收单列表完全一致，不会出现
// 「看板说 5 单、点进列表只有 2 单」这种对不上的情况。
type DriverDashboardService struct {
	coreService.Service
}

// trendRow 趋势查询的原始行。
type trendRow struct {
	D     string  `gorm:"column:d"`
	Trips int64   `gorm:"column:trips"`
	Kg    float64 `gorm:"column:kg"`
}

// Dashboard 一次返回卡片、趋势、品类、排行、最近单与范围说明。
func (e *DriverDashboardService) Dashboard(req *dto.DriverDashboardReq, op dto.OperatorInfo) (*dto.DriverDashboardResp, error) {
	rangeKey, days := normalizeDashboardRange(req.Range)

	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	start := today.AddDate(0, 0, -(days - 1))
	end := today.AddDate(0, 0, 1)

	resp := &dto.DriverDashboardResp{
		Trend:      make([]dto.DriverTrendItem, 0, days),
		Categories: make([]dto.DriverCategoryItem, 0),
		Ranking:    make([]dto.DriverRankingItem, 0),
		Recent:     make([]dto.DriverRecentItem, 0),
		Range:      rangeKey,
		BeginDate:  start.Format("2006-01-02"),
		EndDate:    today.Format("2006-01-02"),
	}

	// ---- 卡片 ----
	// 四条 SQL 分开写，不拼成一条大 JOIN：订单与打卡记录、结算记录都是一对多，
	// 拼一起会让 SUM(total_weight) 被打卡条数放大。
	cards, err := e.cards(start, end, op)
	if err != nil {
		return nil, err
	}
	resp.Cards = cards

	resp.Trend, err = e.trend(start, end, days, op)
	if err != nil {
		return nil, err
	}

	resp.Categories, err = e.categories(start, end, op)
	if err != nil {
		return nil, err
	}

	resp.Ranking, err = e.ranking(start, end, op)
	if err != nil {
		return nil, err
	}

	resp.Recent, err = e.recent(op)
	if err != nil {
		return nil, err
	}

	resp.Scope = e.scope(op)
	return resp, nil
}

// normalizeDashboardRange 把前端传的 range 收敛成白名单值。
// 未知值一律当 week，不返回 400——小程序偶尔传 "7d" 之类的旧值不该白屏。
func normalizeDashboardRange(v string) (string, int) {
	switch v {
	case "today":
		return "today", 1
	case "month":
		return "month", 30
	default:
		return "week", 7
	}
}

// scopeFilter 把时间范围 + 角色范围一次落到查询上。
func (e *DriverDashboardService) scopeFilter(start, end time.Time, op dto.OperatorInfo) *gorm.DB {
	q := e.Orm.Table("biz_order").
		Where("biz_order.deleted_at = 0 AND biz_order.created_at >= ? AND biz_order.created_at < ?", start, end)
	return applyOrderScope(q, op)
}

func (e *DriverDashboardService) cards(start, end time.Time, op dto.OperatorInfo) (dto.DriverDashboardCards, error) {
	var c dto.DriverDashboardCards

	var orders int64
	if err := e.scopeFilter(start, end, op).Count(&orders).Error; err != nil {
		return c, err
	}
	c.Orders = orders

	var points int64
	if err := e.scopeFilter(start, end, op).
		Joins("JOIN biz_order_load_record l ON l.order_id = biz_order.id AND l.deleted_at = 0").
		Count(&points).Error; err != nil {
		return c, err
	}
	c.Points = points

	var weight float64
	if err := e.scopeFilter(start, end, op).
		Joins("JOIN biz_order_settle_record s ON s.order_id = biz_order.id AND s.deleted_at = 0").
		Select("COALESCE(SUM(s.total_weight), 0)").
		Scan(&weight).Error; err != nil {
		return c, err
	}
	c.Weight = weight

	// 进行中：实时待办，不按日期切。
	var pending int64
	pq := e.Orm.Table("biz_order").
		Where("biz_order.deleted_at = 0 AND biz_order.status = ?", models.OrderStatusActive)
	if err := applyOrderScope(pq, op).Count(&pending).Error; err != nil {
		return c, err
	}
	c.Pending = pending

	return c, nil
}

func (e *DriverDashboardService) trend(start, end time.Time, days int, op dto.OperatorInfo) ([]dto.DriverTrendItem, error) {
	trips := make([]trendRow, 0)
	if err := e.scopeFilter(start, end, op).
		Select("DATE_FORMAT(biz_order.created_at, '%Y-%m-%d') AS d, COUNT(*) AS trips").
		Group("DATE_FORMAT(biz_order.created_at, '%Y-%m-%d')").
		Scan(&trips).Error; err != nil {
		return nil, err
	}

	// 重量单独查：只有回场结算过的单才有重量，不能与单量共用同一条 SQL，
	// 否则没结算的单会被 INNER JOIN 掉，单量数字变小。
	kgs := make([]trendRow, 0)
	if err := e.scopeFilter(start, end, op).
		Joins("JOIN biz_order_settle_record s ON s.order_id = biz_order.id AND s.deleted_at = 0").
		Select("DATE_FORMAT(biz_order.created_at, '%Y-%m-%d') AS d, COALESCE(SUM(s.total_weight), 0) AS kg").
		Group("DATE_FORMAT(biz_order.created_at, '%Y-%m-%d')").
		Scan(&kgs).Error; err != nil {
		return nil, err
	}

	tripMap := make(map[string]int64, len(trips))
	for _, r := range trips {
		tripMap[r.D] = r.Trips
	}
	kgMap := make(map[string]float64, len(kgs))
	for _, r := range kgs {
		kgMap[r.D] = r.Kg
	}

	// 补齐缺失日期：前端画柱状图要固定根数，不能今天没单就少一根。
	out := make([]dto.DriverTrendItem, 0, days)
	for d := 0; d < days; d++ {
		day := start.AddDate(0, 0, d)
		key := day.Format("2006-01-02")
		out = append(out, dto.DriverTrendItem{
			Date:  key,
			Label: day.Format("01-02"),
			Trips: tripMap[key],
			Kg:    kgMap[key],
		})
	}
	return out, nil
}

func (e *DriverDashboardService) categories(start, end time.Time, op dto.OperatorInfo) ([]dto.DriverCategoryItem, error) {
	rows := make([]struct {
		Name  string `gorm:"column:name"`
		Times int64  `gorm:"column:times"`
	}, 0)
	if err := e.scopeFilter(start, end, op).
		Joins("JOIN biz_order_load_record l ON l.order_id = biz_order.id AND l.deleted_at = 0").
		Joins("JOIN biz_record_goods g ON g.record_id = l.id AND g.deleted_at = 0").
		Where("g.goods_name <> ''").
		Select("g.goods_name AS name, COUNT(*) AS times").
		Group("g.goods_name").
		Order("times DESC").
		Limit(20).
		Scan(&rows).Error; err != nil {
		return nil, err
	}

	out := make([]dto.DriverCategoryItem, 0, 6)
	if len(rows) == 0 {
		return out, nil
	}
	// 占比按全部品类算，截断只看前 6 个，否则「床垫 100%」会盖掉其他品类。
	var total int64
	for _, r := range rows {
		total += r.Times
	}
	for i, r := range rows {
		if i >= 6 {
			break
		}
		ratio := 0.0
		if total > 0 {
			ratio = float64(r.Times) / float64(total)
		}
		out = append(out, dto.DriverCategoryItem{Name: r.Name, Times: r.Times, Ratio: ratio})
	}
	return out, nil
}

func (e *DriverDashboardService) ranking(start, end time.Time, op dto.OperatorInfo) ([]dto.DriverRankingItem, error) {
	rows := make([]struct {
		UserId int64  `gorm:"column:user_id"`
		Name   string `gorm:"column:name"`
		Trips  int64  `gorm:"column:trips"`
	}, 0)
	if err := e.scopeFilter(start, end, op).
		Joins("LEFT JOIN sys_user u ON u.user_id = biz_order.driver_id AND u.deleted_at = 0").
		Select("biz_order.driver_id AS user_id, " +
			"COALESCE(NULLIF(u.nick_name, ''), NULLIF(u.staff_no, ''), u.username, '未指派') AS name, " +
			"COUNT(*) AS trips").
		Group("biz_order.driver_id, name").
		Order("trips DESC").
		Limit(5).
		Scan(&rows).Error; err != nil {
		return nil, err
	}

	kgRows := make([]struct {
		UserId int64   `gorm:"column:user_id"`
		Kg     float64 `gorm:"column:kg"`
	}, 0)
	if err := e.scopeFilter(start, end, op).
		Joins("JOIN biz_order_settle_record s ON s.order_id = biz_order.id AND s.deleted_at = 0").
		Select("biz_order.driver_id AS user_id, COALESCE(SUM(s.total_weight), 0) AS kg").
		Group("biz_order.driver_id").
		Scan(&kgRows).Error; err != nil {
		return nil, err
	}
	kgMap := make(map[int64]float64, len(kgRows))
	for _, r := range kgRows {
		kgMap[r.UserId] = r.Kg
	}

	out := make([]dto.DriverRankingItem, 0, len(rows))
	for _, r := range rows {
		out = append(out, dto.DriverRankingItem{
			UserId: r.UserId,
			Name:   r.Name,
			Trips:  r.Trips,
			Kg:     kgMap[r.UserId],
		})
	}
	return out, nil
}

func (e *DriverDashboardService) recent(op dto.OperatorInfo) ([]dto.DriverRecentItem, error) {
	out := make([]dto.DriverRecentItem, 0, 8)
	// 最近单不受时间范围限制：选了「今天」但今天还没单时，也要能看到昨天干的活。
	q := e.Orm.Table("biz_order").
		Joins("LEFT JOIN sys_user u ON u.user_id = biz_order.driver_id AND u.deleted_at = 0").
		Select("biz_order.id, biz_order.order_no, biz_order.status, biz_order.created_at, " +
			"COALESCE(NULLIF(u.nick_name, ''), NULLIF(u.staff_no, ''), u.username, '') AS driver_name, " +
			"(SELECT COUNT(*) FROM biz_order_load_record l WHERE l.order_id = biz_order.id AND l.deleted_at = 0) AS point_count").
		Where("biz_order.deleted_at = 0")
	q = applyOrderScope(q, op)
	if err := q.Order("biz_order.created_at DESC").Limit(8).Scan(&out).Error; err != nil {
		return nil, err
	}
	return out, nil
}

func (e *DriverDashboardService) scope(op dto.OperatorInfo) dto.DriverDashboardScope {
	s := dto.DriverDashboardScope{
		RoleKey:     op.RoleKey,
		AllStations: op.RoleKey != "station_chief",
	}
	if op.UserId > 0 {
		var name string
		e.Orm.Table("sys_user u").
			Select("r.role_name").
			Joins("JOIN sys_role r ON r.role_id = u.role_id AND r.deleted_at = 0").
			Where("u.user_id = ? AND u.deleted_at = 0", op.UserId).
			Scan(&name)
		s.RoleName = name
	}
	if op.RoleKey == "station_chief" {
		// 站长的范围就是直绑站点，直接复用 /me 的查询口径。
		ws := &WeChatService{db: e.Orm}
		s.StationNames = ws.stationNames(op.UserId)
	}
	return s
}
