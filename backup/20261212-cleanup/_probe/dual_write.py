"""staff 重命名第 2 步：JSON 双写（staffId/driverId 并存），出参用 MarshalJSON 统一补旧字段。"""
import io
import sys

BASE = '/home/hp/go-admin/backend/'
ADMIN = BASE + 'app/biz/dto/admin_dto.go'
DASH = BASE + 'app/biz/dto/staff_dashboard_dto.go'
MODEL = BASE + 'app/biz/models/biz_order.go'


def patch(path, jobs):
    s = io.open(path, encoding='utf-8').read()
    for old, new, want in jobs:
        n = s.count(old)
        if n != want:
            raise SystemExit('FAIL %s\n  %r\n  期望 %d 实际 %d' % (path, old[:120], want, n))
        s = s.replace(old, new)
    io.open(path, 'w', encoding='utf-8').write(s)
    print('ok', path.split('/')[-1])


# ---------- admin_dto.go ----------
patch(ADMIN, [
    # import 增加 encoding/json
    ('''import (
	"time"

	"github.com/shopspring/decimal"''', '''import (
	"encoding/json"
	"time"

	"github.com/shopspring/decimal"''', 1),

    # 入参：CreateOrderReq + UpdateOrderReq 各一处，改成 staffId + driverId 双收
    ('''	StaffId    int64      `json:"driverId" binding:"required"`''',
     '''	StaffId    int64      `json:"staffId"`
	// DriverId 过渡期兼容：旧后台页面/旧脚本只传 driverId，服务层按 staffId 兜底。
	DriverId   int64      `json:"driverId"`''', 2),

    # 出参 AdminOrderItem
    ('''	StaffId    int64      `json:"driverId"`''',
     '''	StaffId    int64      `json:"staffId"`''', 1),

    # 出参 WeightStat
    ('''	StaffId int64           `json:"driverId"`''',
     '''	StaffId int64           `json:"staffId"`''', 1),

    # AdminOrderItem 的 StaffName
    ('''	StaffName string `json:"driverName"` // 回收人员：sys_user.nick_name（空则回退 username）''',
     '''	StaffName string `json:"staffName"` // 回收人员：sys_user.nick_name（空则回退 username）''', 1),

    # TraceResp 的 StaffName
    ('''	StaffName string                       `json:"driverName"`''',
     '''	StaffName string                       `json:"staffName"`''', 1),

    # AdminOrderItem 结构体结束处插 MarshalJSON
    ('''	LoadImages string `json:"loadImages"`
}''', '''	LoadImages string `json:"loadImages"`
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
}''', 1),

    # TraceResp 结构体结束处插 MarshalJSON
    ('''	DefaultSites []OrderSiteReq `json:"defaultSites"`
}''', '''	DefaultSites []OrderSiteReq `json:"defaultSites"`
}

// MarshalJSON 过渡期同时输出 driverName，口径同 AdminOrderItem。
func (r TraceResp) MarshalJSON() ([]byte, error) {
	type alias TraceResp
	return json.Marshal(struct {
		alias
		DriverName string `json:"driverName"`
	}{alias(r), r.StaffName})
}''', 1),

    # WeightStat 结构体结束处插 MarshalJSON（统计页按回收人员分组）
    ('''type WeightStat struct {
	StaffId int64           `json:"staffId"`
	StatDay  string          `json:"day"`
	Source   int             `json:"source"`
	TotalKg  decimal.Decimal `json:"totalKg"`
	Trips    int64           `json:"trips"`
}''', '''type WeightStat struct {
	StaffId int64           `json:"staffId"`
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
}''', 1),
])

# ---------- staff_dashboard_dto.go ----------
patch(DASH, [
    ('import "time"', '''import (
	"encoding/json"
	"time"
)''', 1),

    ('''	StaffName string    `json:"driverName"`''',
     '''	StaffName string    `json:"staffName"`''', 1),

    ('''type StaffRecentItem struct {
	Id         int64     `json:"id"`
	OrderNo    string    `json:"orderNo"`
	StaffName string    `json:"staffName"`
	Status     int       `json:"status"`
	PointCount int64     `json:"pointCount"`
	CreatedAt  time.Time `json:"createdAt"`
}''', '''type StaffRecentItem struct {
	Id         int64     `json:"id"`
	OrderNo    string    `json:"orderNo"`
	StaffName string    `json:"staffName"`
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
}''', 1),
])

# ---------- models/biz_order.go ----------
patch(MODEL, [
    ('''import (
	"time"

	"go-admin/common/models"
)''', '''import (
	"encoding/json"
	"time"

	"go-admin/common/models"
)''', 1),

    ('''	StaffId    int64      `json:"driverId" gorm:"column:driver_id;index:idx_driver_status,priority:1"`''',
     '''	StaffId    int64      `json:"staffId" gorm:"column:driver_id;index:idx_driver_status,priority:1"`''', 1),
])

print('done')
