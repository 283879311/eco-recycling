package dto

import (
	"encoding/json"
	"time"
)

// StaffDashboardReq 小程序管理台看板查询参数。
// Range 取 today / week / month，缺省按 week（近 7 天）处理。
type StaffDashboardReq struct {
	Range string `form:"range"`
}

// StaffDashboardCards 顶部四个指标。
//
// Pending 是「当前进行中、还没回场结算」的单数，不受时间范围限制——
// 它回答的是「现在还有多少活没干完」，按日期切片反而看不懂。
type StaffDashboardCards struct {
	Orders  int64   `json:"orders"`
	Points  int64   `json:"points"`
	Weight  float64 `json:"weight"`
	Pending int64   `json:"pending"`
}

// StaffTrendItem 趋势图的一天。Kg 只统计已回场结算的重量，没结算的单不计。
type StaffTrendItem struct {
	Date  string  `json:"date"`
	Label string  `json:"label"`
	Trips int64   `json:"trips"`
	Kg    float64 `json:"kg"`
}

// StaffCategoryItem 品类占比。Ratio 是 0~1 的小数，前端按百分比展示。
type StaffCategoryItem struct {
	Name  string  `json:"name"`
	Times int64   `json:"times"`
	Ratio float64 `json:"ratio"`
}

// StaffRankingItem 回收员排行（按单量倒序）。
type StaffRankingItem struct {
	UserId int64   `json:"userId"`
	Name   string  `json:"name"`
	Trips  int64   `json:"trips"`
	Kg     float64 `json:"kg"`
}

// StaffRecentItem 最近回收单。
type StaffRecentItem struct {
	Id         int64     `json:"id"`
	OrderNo    string    `json:"orderNo"`
	StaffName string    `json:"staffName" gorm:"column:driver_name"`
	Status     int       `json:"status"`
	PointCount int64     `json:"pointCount"`
	CreatedAt  time.Time `json:"createdAt"`
}

// MarshalJSON 过渡期同时输出 driverName，口径同后台列表。
func (i StaffRecentItem) MarshalJSON() ([]byte, error) {
	type alias StaffRecentItem
	return json.Marshal(struct {
		alias
		DriverName string `json:"driverName"`
	}{alias(i), i.StaffName})
}

// StaffDashboardScope 当前登录人的数据范围说明，管理台标题下展示。
type StaffDashboardScope struct {
	RoleKey  string `json:"roleKey"`
	RoleName string `json:"roleName"`
	// AllStations 为 true 表示不受站点限制（站点管理员 / 系统管理员）。
	AllStations bool `json:"allStations"`
	// StationNames 仅站长有值：他只看得到这几个站点的单。
	StationNames []string `json:"stationNames,omitempty"`
}

// StaffDashboardResp 看板聚合结果。一次请求拿全，避免小程序连发五六次。
type StaffDashboardResp struct {
	Cards      StaffDashboardCards `json:"cards"`
	Trend      []StaffTrendItem    `json:"trend"`
	Categories []StaffCategoryItem `json:"categories"`
	Ranking    []StaffRankingItem  `json:"ranking"`
	Recent     []StaffRecentItem   `json:"recent"`
	Scope      StaffDashboardScope `json:"scope"`
	// Range / BeginDate / EndDate 回显实际生效的区间，
	// 前端切换 today/week/month 时不必自己算日期。
	Range     string `json:"range"`
	BeginDate string `json:"beginDate"`
	EndDate   string `json:"endDate"`
}
