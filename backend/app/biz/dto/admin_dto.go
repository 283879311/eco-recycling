package dto

import (
	"encoding/json"
	"time"

	"github.com/shopspring/decimal"
	"go-admin/app/biz/models"
	"go-admin/common/dto"
)

// AdminOrderPageReq 后台回收单列表查询（原作业台账）
type AdminOrderPageReq struct {
	dto.Pagination `search:"-"`
	OrderNo        string `form:"orderNo" search:"type:contains;column:order_no;table:biz_order"`
	StaffId       *int64 `form:"driverId" search:"type:exact;column:driver_id;table:biz_order"`
	Status         *int   `form:"status" search:"type:exact;column:status;table:biz_order"`
	Source         *int   `form:"source" search:"type:exact;column:source;table:biz_order"`
	BeginTime      string `form:"beginTime" search:"type:gte;column:created_at;table:biz_order"`
	EndTime        string `form:"endTime" search:"type:lte;column:created_at;table:biz_order"`
	// 站点 / 区域筛选：订单本身没有区域字段，按「该单的有效站点落在所选区域」落地
	// （biz_community 档案有省市区镇四级 ID）。有效站点 = 打卡选中的站点；
	// 无打卡站点（后台录单的单）回退为回收员在站点员工里绑定的站点，与列表展示同口径。
	// search:"-" 由 service 手工拼 EXISTS，框架的 MakeCondition 表达不了跨表子查询。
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

// OrderSiteReq 收运现场：一个订单可能有多个收运现场（小区/流动回收站），
// 每个现场各自一组补拍图片。StationId 指向 biz_community，站点名与地址由后端回查，
// 不采信客户端传值。
type OrderSiteReq struct {
	StationId int64    `json:"stationId"`
	Address   *string  `json:"address"`
	Images    []string `json:"images"`
	Remark    *string  `json:"remark"`
}

// OrderSettleReq 回场结算：回到分拣站后补拍图片并录入整车总重，录完订单即完成。
type OrderSettleReq struct {
	StationId   int64    `json:"stationId"`
	Address     *string  `json:"address"`
	Images      []string `json:"images"`
	TotalWeight *float64 `json:"totalWeight"`
	Remark      *string  `json:"remark"`
}

// UpdateOrderReq 后台编辑回收单：字段口径与录单一致，状态允许四态自由互改。
type UpdateOrderReq struct {
	StaffId    int64      `json:"staffId"`
	// DriverId 过渡期兼容：旧后台页面/旧脚本只传 driverId，服务层按 staffId 兜底。
	DriverId   int64      `json:"driverId"`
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
	// Sites 收运现场（可多个）：提交后整体替换后台补录的现场记录，
	// 司机上报的现场（data_source=2）不受影响。
	Sites []OrderSiteReq `json:"sites"`
	// Settle 回场结算，选填；填了就等价于完成回场，订单置为已完成。
	Settle *OrderSettleReq `json:"settle"`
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
	StaffId    int64      `json:"staffId"`
	// DriverId 过渡期兼容：旧后台页面/旧脚本只传 driverId，服务层按 staffId 兜底。
	DriverId   int64      `json:"driverId"`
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
	// Sites 收运现场（可多个），每个现场一组补拍图片
	Sites []OrderSiteReq `json:"sites"`
	// Settle 回场结算，选填；填了则录单直接落为已完成
	Settle *OrderSettleReq `json:"settle"`
}

// StaffOptionReq 后台司机指派下拉（名单来自站点员工；可选按站点过滤）
type StaffOptionReq struct {
	Keyword   string `form:"keyword" search:"-"`
	StationId *int64 `form:"stationId" search:"-"`
}

// StaffOption 司机下拉项
type StaffOption struct {
	UserId   int64  `json:"userId"`
	Username string `json:"username"`
	NickName string `json:"nickName"`
	// WxNickName / StaffNo 供前端拼「昵称（YG003）」：name 全空时至少还能显示工号，
	// 不会退回 username 露出 wx_+openid。
	WxNickName string `json:"wxNickName"`
	StaffNo    string `json:"staffNo"`
}

// AdminOrderItem 回收单列表行：单据 + 点位数 + 回场总重 + 展示冗余
type AdminOrderItem struct {
	Id          int64      `json:"id"`
	OrderNo     string     `json:"orderNo"`
	StaffId    int64      `json:"staffId" gorm:"column:driver_id"`
	Status      int        `json:"status"`
	Source      int        `json:"source"`
	PlanAddress *string    `json:"planAddress"`
	AppointTime *time.Time `json:"appointTime"`
	PointCount  int        `json:"pointCount"`
	TotalWeight *float64   `json:"totalWeight"` // 录单总重量 kg，选填（空为 null）
	CreatedAt   time.Time  `json:"createdAt"`
	CreateBy    int        `json:"createBy"`
	// 以下为展示冗余，均由 SQL 子查询计算：
	StaffName string `json:"staffName" gorm:"column:driver_name"` // 回收人员：sys_user.nick_name（空则回退 username）
	// StationNames 收货站点：有效站点名去重、顿号分隔。
	// 有效站点 = 打卡选中的站点；无打卡站点（后台录单的单）回退为回收员在站点员工里绑定的站点。
	StationNames string `json:"stationNames"`
	// StationRegions 收货区域：有效站点的四级区域全称去重，口径同 StationNames。
	StationRegions string  `json:"stationRegions"`
	LoadAddress    string  `json:"loadAddress"` // 收货地址兜底：第一条打卡地址（planAddress 为空时前端取用）
	Images         *string `json:"images"`      // 现场图片：JSON 数组字符串，如 ["/static/uploadfile/x.jpg"]
	// LoadImages 收运现场图片合集：该单所有现场（司机打卡 + 后台补录）的图片去重后
	// 拼成的 JSON 数组字符串。一单多现场后，图片不再是「一组」，列表按合集展示。
	LoadImages string `json:"loadImages"`
}

// MarshalJSON 过渡期同时输出 driverId / driverName。
//
// 小程序旧版本和后台旧缓存页面读的是旧字段名，这里一次性补上，避免为了
// 一个改名让线上正在使用的版本读不到回收人员。删旧字段时整块删掉即可。
func (o AdminOrderItem) MarshalJSON() ([]byte, error) {
	type alias AdminOrderItem
	return json.Marshal(struct {
		alias
		DriverId   int64  `json:"driverId"`
		DriverName string `json:"driverName"`
	}{alias(o), o.StaffId, o.StaffName})
}

// TraceResp 回溯结果：单据详情 + 点位/回场记录 + 时间线
type TraceResp struct {
	Order models.BizOrder `json:"order"`
	// StaffName 回收员名称：昵称优先，为空回退用户名
	StaffName string                       `json:"staffName"`
	Loads      []models.BizOrderLoadRecord  `json:"loads"`
	Settle     *models.BizOrderSettleRecord `json:"settle"`
	Timeline   []TraceEvent                 `json:"timeline"`
	// DefaultSites 老单兼容：该单还没有任何现场记录时（改造前录的单），
	// 用回收员归属站点 + 原收运地址/图片预填一行，前端「编辑」时直接带出，
	// 保存后这类单就有了真实站点，列表展示与筛选不再依赖兜底。
	DefaultSites []OrderSiteReq `json:"defaultSites"`
}

// MarshalJSON 过渡期同时输出 driverName，口径同 AdminOrderItem。
func (r TraceResp) MarshalJSON() ([]byte, error) {
	type alias TraceResp
	return json.Marshal(struct {
		alias
		DriverName string `json:"driverName"`
	}{alias(r), r.StaffName})
}

// TraceEvent 时间线事件（点位打卡 或 回场结算）
type TraceEvent struct {
	Kind     string    `json:"kind"`
	At       time.Time `json:"at"`
	RecordId int64     `json:"recordId"`
	PointSeq int       `json:"pointSeq,omitempty"`
	Photos   []string  `json:"photos"`
	Address  *string   `json:"address"`
	// StationName 该次作业对应的站点名：现场为收运站点，结算为回场分拣站。
	StationName *string  `json:"stationName"`
	District    *string  `json:"district"`
	Adcode      *string  `json:"adcode"`
	Lng         *float64 `json:"lng"`
	Lat         *float64 `json:"lat"`
	// Accuracy 定位精度（米，来自 wx.getLocation）。坐标有值但 Accuracy 为空说明
	// 客户端没上报精度；Accuracy 偏大（>100）时坐标很可能偏到隔壁小区，
	// 后台展示时据此给「偏差大」的提示，方便核查定位真伪。
	Accuracy    *float32        `json:"accuracy"`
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
	StaffId int64           `json:"staffId" gorm:"column:driver_id"`
	StatDay  string          `json:"day"`
	Source   int             `json:"source"`
	TotalKg  decimal.Decimal `json:"totalKg"`
	Trips    int64           `json:"trips"`
}

// MarshalJSON 过渡期同时输出 driverId，口径同 AdminOrderItem。
func (w WeightStat) MarshalJSON() ([]byte, error) {
	type alias WeightStat
	return json.Marshal(struct {
		alias
		DriverId int64 `json:"driverId"`
	}{alias(w), w.StaffId})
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
