package dto

import "time"

// DriverDashboardReq 小程序管理台看板查询参数。
// Range 取 today / week / month，缺省按 week（近 7 天）处理。
type DriverDashboardReq struct {
	Range string `form:"range"`
}

// DriverDashboardCards 顶部四个指标。
//
// Pending 是「当前进行中、还没回场结算」的单数，不受时间范围限制——
// 它回答的是「现在还有多少活没干完」，按日期切片反而看不懂。
type DriverDashboardCards struct {
	Orders  int64   `json:"orders"`
	Points  int64   `json:"points"`
	Weight  float64 `json:"weight"`
	Pending int64   `json:"pending"`
}

// DriverTrendItem 趋势图的一天。Kg 只统计已回场结算的重量，没结算的单不计。
type DriverTrendItem struct {
	Date  string  `json:"date"`
	Label string  `json:"label"`
	Trips int64   `json:"trips"`
	Kg    float64 `json:"kg"`
}

// DriverCategoryItem 品类占比。Ratio 是 0~1 的小数，前端按百分比展示。
type DriverCategoryItem struct {
	Name  string  `json:"name"`
	Times int64   `json:"times"`
	Ratio float64 `json:"ratio"`
}

// DriverRankingItem 回收员排行（按单量倒序）。
type DriverRankingItem struct {
	UserId int64   `json:"userId"`
	Name   string  `json:"name"`
	Trips  int64   `json:"trips"`
	Kg     float64 `json:"kg"`
}

// DriverRecentItem 最近回收单。
type DriverRecentItem struct {
	Id         int64     `json:"id"`
	OrderNo    string    `json:"orderNo"`
	DriverName string    `json:"driverName"`
	Status     int       `json:"status"`
	PointCount int64     `json:"pointCount"`
	CreatedAt  time.Time `json:"createdAt"`
}

// DriverDashboardScope 当前登录人的数据范围说明，管理台标题下展示。
type DriverDashboardScope struct {
	RoleKey  string `json:"roleKey"`
	RoleName string `json:"roleName"`
	// AllStations 为 true 表示不受站点限制（站点管理员 / 系统管理员）。
	AllStations bool `json:"allStations"`
	// StationNames 仅站长有值：他只看得到这几个站点的单。
	StationNames []string `json:"stationNames,omitempty"`
}

// DriverDashboardResp 看板聚合结果。一次请求拿全，避免小程序连发五六次。
type DriverDashboardResp struct {
	Cards      DriverDashboardCards `json:"cards"`
	Trend      []DriverTrendItem    `json:"trend"`
	Categories []DriverCategoryItem `json:"categories"`
	Ranking    []DriverRankingItem  `json:"ranking"`
	Recent     []DriverRecentItem   `json:"recent"`
	Scope      DriverDashboardScope `json:"scope"`
	// Range / BeginDate / EndDate 回显实际生效的区间，
	// 前端切换 today/week/month 时不必自己算日期。
	Range     string `json:"range"`
	BeginDate string `json:"beginDate"`
	EndDate   string `json:"endDate"`
}
