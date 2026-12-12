package dto

import (
	"time"

	"github.com/shopspring/decimal"
	"go-admin/app/biz/models"
	"go-admin/common/dto"
)

// AdminOrderPageReq 后台回收单列表查询（原作业台账）
type AdminOrderPageReq struct {
	dto.Pagination `search:"-"`
	OrderNo        string `form:"orderNo" search:"type:contains;column:order_no;table:biz_order"`
	DriverId       *int64 `form:"driverId" search:"type:exact;column:driver_id;table:biz_order"`
	Status         *int   `form:"status" search:"type:exact;column:status;table:biz_order"`
	Source         *int   `form:"source" search:"type:exact;column:source;table:biz_order"`
	BeginTime      string `form:"beginTime" search:"type:gte;column:created_at;table:biz_order"`
	EndTime        string `form:"endTime" search:"type:lte;column:created_at;table:biz_order"`
	// 站点 / 区域筛选：订单本身没有区域字段，按「该单的打卡站点落在所选区域」落地
	// （biz_community 档案有省市区镇四级 ID）。search:"-" 由 service 手工拼 EXISTS，
	// 框架的 MakeCondition 表达不了跨表子查询。
	ProvinceId string `form:"provinceId" search:"-"`
	CityId     string `form:"cityId" search:"-"`
	CountyId   string `form:"countyId" search:"-"`
	TownId     string `form:"townId" search:"-"`
	StationId  *int64 `form:"stationId" search:"-"`
}

func (m *AdminOrderPageReq) GetNeedSearch() interface{} { return *m }

// CreateOrderReq 后台录单（初始状态 10）
// UpdateOrderStatusReq 回收单列表手动改状态：四个状态自由互改。
type UpdateOrderStatusReq struct {
	Status int `json:"status"`
}

// UpdateOrderReq 后台编辑回收单：字段口径与录单一致，状态允许四态自由互改。
type UpdateOrderReq struct {
	DriverId    int64      `json:"driverId" binding:"required"`
	Source      int        `json:"source" binding:"required"`
	Status      int        `json:"status"`
	PlanAddress *string    `json:"planAddress"`
	PlanLng     *float64   `json:"planLng"`
	PlanLat     *float64   `json:"planLat"`
	AppointTime *time.Time `json:"appointTime"`
	GoodsDesc   *string    `json:"goodsDesc"`
	Remark      *string    `json:"remark"`
	Images      []string   `json:"images"`
	TotalWeight *float64   `json:"totalWeight"`
}

// DeleteOrderReq 批量硬删除回收单：ids 为逗号分隔的主键串。
type DeleteOrderReq struct {
	Ids string `form:"ids" binding:"required"`
}

// OperatorInfo 操作人上下文：由 HTTP 层采集，Service 只负责落库与日志。
type OperatorInfo struct {
	UserId   int
	UserName string
	RoleKey  string
	IP       string
	URL      string
}

type CreateOrderReq struct {
	DriverId    int64      `json:"driverId" binding:"required"`
	Source      int        `json:"source" binding:"required"`
	Status      *int       `json:"status"`
	PlanAddress *string    `json:"planAddress"`
	PlanLng     *float64   `json:"planLng"`
	PlanLat     *float64   `json:"planLat"`
	AppointTime *time.Time `json:"appointTime"`
	GoodsDesc   *string    `json:"goodsDesc"`
	Remark      *string    `json:"remark"`
	Images      []string   `json:"images"`
	// 总重量（kg），选填
	TotalWeight *float64 `json:"totalWeight"`
}

// AdminLoadReq 后台补录装车；业务字段复用 LoadReq，仅额外指定司机
type AdminLoadReq struct {
	DriverId int64 `json:"driverId" binding:"required"`
	LoadReq
}

// AdminSettleReq 后台补录回场；业务字段复用 SettleReq，额外指定司机与单据
type AdminSettleReq struct {
	DriverId int64 `json:"driverId" binding:"required"`
	OrderId  int64 `json:"orderId" binding:"required"`
	SettleReq
}

// DriverOptionReq 后台司机指派下拉（名单来自站点员工；可选按站点过滤）
type DriverOptionReq struct {
	Keyword   string `form:"keyword" search:"-"`
	StationId *int64 `form:"stationId" search:"-"`
}

// DriverOption 司机下拉项
type DriverOption struct {
	UserId   int64  `json:"userId"`
	Username string `json:"username"`
	NickName string `json:"nickName"`
}

// AdminOrderItem 回收单列表行：单据 + 点位数 + 回场总重 + 展示冗余
type AdminOrderItem struct {
	Id          int64      `json:"id"`
	OrderNo     string     `json:"orderNo"`
	DriverId    int64      `json:"driverId"`
	Status      int        `json:"status"`
	Source      int        `json:"source"`
	PlanAddress *string    `json:"planAddress"`
	AppointTime *time.Time `json:"appointTime"`
	PointCount  int        `json:"pointCount"`
	TotalWeight *float64   `json:"totalWeight"` // 录单总重量 kg，选填（空为 null）
	CreatedAt   time.Time  `json:"createdAt"`
	CreateBy    int        `json:"createBy"`
	// 以下为展示冗余，均由 SQL 子查询计算：
	DriverName     string  `json:"driverName"`     // 回收人员：sys_user.nick_name（空则回退 username）
	StationNames   string  `json:"stationNames"`   // 收货站点：该单打卡选中的站点名去重、顿号分隔
	StationRegions string  `json:"stationRegions"` // 收货区域：打卡站点的四级区域全称去重
	LoadAddress    string  `json:"loadAddress"`    // 收货地址兜底：第一条打卡地址（planAddress 为空时前端取用）
	Images         *string `json:"images"`         // 现场图片：JSON 数组字符串，如 ["/static/uploadfile/x.jpg"]
}

// TraceResp 回溯结果：单据详情 + 点位/回场记录 + 时间线
type TraceResp struct {
	Order    models.BizOrder              `json:"order"`
	Loads    []models.BizOrderLoadRecord  `json:"loads"`
	Settle   *models.BizOrderSettleRecord `json:"settle"`
	Timeline []TraceEvent                 `json:"timeline"`
}

// TraceEvent 时间线事件（点位打卡 或 回场结算）
type TraceEvent struct {
	Kind        string          `json:"kind"`
	At          time.Time       `json:"at"`
	RecordId    int64           `json:"recordId"`
	PointSeq    int             `json:"pointSeq,omitempty"`
	Photos      []string        `json:"photos"`
	Address     *string         `json:"address"`
	District    *string         `json:"district"`
	Adcode      *string         `json:"adcode"`
	Lng         *float64        `json:"lng"`
	Lat         *float64        `json:"lat"`
	ClientTime  *time.Time      `json:"clientTime"`
	DataSource  int             `json:"dataSource"`
	GoodsList   []GoodsItem     `json:"goodsList"`
	TotalWeight decimal.Decimal `json:"totalWeight,omitempty"`
	Remark      *string         `json:"remark"`
}

// StatResp 统计结果（三个口径 + 补录时间差审计）
type StatResp struct {
	Weight   []WeightStat   `json:"weight"`
	Goods    []GoodsStat    `json:"goods"`
	District []DistrictStat `json:"district"`
	AuditLag []AuditLagItem `json:"auditLag"`
}

// WeightStat 口径①：趟级总重（按司机/日期/来源）
type WeightStat struct {
	DriverId int64           `json:"driverId"`
	StatDay  string          `json:"day"`
	Source   int             `json:"source"`
	TotalKg  decimal.Decimal `json:"totalKg"`
	Trips    int64           `json:"trips"`
}

// GoodsStat 口径②：品名/品类出现件次（无重量维度）
type GoodsStat struct {
	GoodsName  string `json:"goodsName"`
	CategoryId *int64 `json:"categoryId"`
	Times      int64  `json:"times"`
}

// DistrictStat 口径③：小区点位数与趟数
type DistrictStat struct {
	District string `json:"district"`
	Adcode   string `json:"adcode"`
	Points   int64  `json:"points"`
	Trips    int64  `json:"trips"`
}

// AuditLagItem 口径④：补录时间差（分钟，现算不落库）
type AuditLagItem struct {
	Id     int64 `json:"id"`
	LagMin int64 `json:"lagMin"`
}
