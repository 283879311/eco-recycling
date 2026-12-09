package service

import (
	"encoding/json"
	"fmt"
	"strings"

	"errors"
	"sort"

	coreService "github.com/go-admin-team/go-admin-core/v2/sdk/service"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"

	"go-admin/app/biz/dto"
	"go-admin/app/biz/models"
	"go-admin/common/actions"
	cDto "go-admin/common/dto"
)

// AdminService 后台端业务服务。只持有请求上下文中的 Orm，不使用全局 DB，也不接触 gin.Context。
type AdminService struct {
	coreService.Service
}

// StaffOptions 后台司机指派下拉：名单直接来自站点员工（biz_staff_station），
// 取启用员工对应的 sys_user 并去重；传了 stationId 时只返回该站点的员工。
func (e *AdminService) StaffOptions(req *dto.StaffOptionReq) ([]dto.StaffOption, error) {
	opts := make([]dto.StaffOption, 0)
	q := e.Orm.Table("biz_staff_station ss").
		Select("DISTINCT u.user_id, u.username, u.nick_name, u.wx_nick_name, u.staff_no").
		Joins("JOIN sys_user u ON u.user_id = ss.user_id AND u.deleted_at = 0 AND u.status = '2'").
		// 只出回收员：站点管理员也在员工表里，但不接单，出现在派单名单里
		// 会让派单人以为可以指派给他。
		Joins("JOIN sys_role r ON r.role_id = u.role_id AND r.deleted_at = 0 AND r.role_key = 'recycler'").
		Where("ss.deleted_at = 0 AND ss.status = 1")
	if req.StationId != nil && *req.StationId > 0 {
		q = q.Where("ss.station_id = ?", *req.StationId)
	}
	if req.Keyword != "" {
		kw := "%" + req.Keyword + "%"
		q = q.Where("(u.username LIKE ? OR u.nick_name LIKE ?)", kw, kw)
	}
	err := q.Order("u.user_id ASC").Limit(100).Scan(&opts).Error
	return opts, err
}

// 站点集合子查询：某张订单的「有效站点集合」。
//
// 背景：收货站点 / 收货区域原先只从装车打卡记录（biz_order_load_record.station_id）推导，
// 而后台录单（AdminService.CreateOrder → order_service.CreateByAdmin）只写 biz_order 主表，
// 从不产生打卡记录，于是后台录的单这两列恒为空。后台录单不产生打卡记录是设计如此
// （打卡是小程序司机的动作），不能靠补数据解决。
//
// 口径：打卡选中的站点优先；该单没有任何打卡站点时，回退到「回收员在站点员工里
// 绑定的站点」（biz_staff_station → biz_community）。一个回收员可属于多个站点，
// 故用 FIND_IN_SET 匹配逗号分隔的站点 ID 列表。
//
// 重要：列表展示（station_names / station_regions）与站点/区域筛选（EXISTS 子查询）
// 必须复用同一段 SQL，否则会出现「列表显示了站点名，却按该站点筛不出来」的割裂。
const (
	// effectiveStationIdsSQL 返回该订单的有效站点 ID 列表（逗号分隔）。
	// 打卡站点优先，无打卡站点时回退到回收员归属站点。
	effectiveStationIdsSQL = "COALESCE(" +
		"(SELECT GROUP_CONCAT(l.station_id) FROM biz_order_load_record l " +
		"WHERE l.order_id = biz_order.id AND l.deleted_at = 0 AND l.station_id IS NOT NULL), " +
		"(SELECT GROUP_CONCAT(ss.station_id) FROM biz_staff_station ss " +
		"WHERE ss.user_id = biz_order.driver_id AND ss.deleted_at = 0 AND ss.status = 1))"

	// effectiveStationNamesSQL 汇总有效站点的名称（去重、顿号分隔）。
	effectiveStationNamesSQL = "COALESCE((SELECT GROUP_CONCAT(DISTINCT bc.name ORDER BY bc.name SEPARATOR '、') " +
		"FROM biz_community bc " +
		"WHERE bc.deleted_at = 0 AND FIND_IN_SET(bc.id, " + effectiveStationIdsSQL + ") > 0), '')"

	// effectiveStationRegionsSQL 汇总有效站点的四级区域全称（去重、顿号分隔）。
	effectiveStationRegionsSQL = "COALESCE((SELECT GROUP_CONCAT(DISTINCT bc.region ORDER BY bc.region SEPARATOR '、') " +
		"FROM biz_community bc " +
		"WHERE bc.deleted_at = 0 AND FIND_IN_SET(bc.id, " + effectiveStationIdsSQL + ") > 0), '')"

	// chiefOrderScopeSQL 回收站长（station_chief）的回收单范围：
	// 单据的「有效站点集合」必须与站长直绑站点（biz_staff_station）有交集。
	// 有效站点集合复用 effectiveStationIdsSQL，与列表展示口径不会分叉；
	// 站点归属口径与员工管理 assertStationsInScope 一致——只看直绑站点，
	// 服务区域（biz_staff_region）尚未接入，等区域维护上线后再叠加。
	chiefOrderScopeSQL = "EXISTS (SELECT 1 FROM biz_community bc " +
		"WHERE bc.deleted_at = 0 AND FIND_IN_SET(bc.id, " + effectiveStationIdsSQL + ") > 0 " +
		"AND bc.id IN (SELECT ss.station_id FROM biz_staff_station ss " +
		"WHERE ss.user_id = ? AND ss.deleted_at = 0 AND ss.status = 1))"
)

// applyOrderScope 把操作人的可见范围落到订单查询上。
//
// admin 与 station_admin 的定义都是「全部站点」，不加条件；station_chief 限定
// 为直绑站点；其余角色在后台没有订单入口，这里兜底返回空集——权限层已经拦过，
// 但要防「漏配 Casbin 就变成全量可见」。
func applyOrderScope(q *gorm.DB, op dto.OperatorInfo) *gorm.DB {
	switch op.RoleKey {
	case "admin", StationAdminRoleKey:
		return q
	case "station_chief":
		return q.Where(chiefOrderScopeSQL, op.UserId)
	default:
		return q.Where("1 = 0")
	}
}

// assertOrderInScope 单条单据的越权校验。
//
// 列表已经过滤，但详情 / 回溯 / 改状态 / 回场结算都是按 id 直接取数，
// 不校验的话站长手改 URL 里的一位数就能看、能改别的站点的单。
func (e *AdminService) assertOrderInScope(orderId int64, op dto.OperatorInfo) error {
	if op.RoleKey != "station_chief" {
		return nil
	}
	var n int64
	if err := e.Orm.Table("biz_order").
		Where("biz_order.id = ? AND "+chiefOrderScopeSQL, orderId, op.UserId).
		Count(&n).Error; err != nil {
		e.Log.Errorf("check order %d scope error: %s", orderId, err)
		return err
	}
	if n == 0 {
		return bizErr(CodeOrderOutOfScope, "该回收单不在你管理的站点范围内")
	}
	return nil
}

// ListOrders 回收单列表（原作业台账）：单据 + 点位数 + 回场总重 + 展示冗余
// （回收人员姓名、收货站点、收货区域、首条打卡地址），列表必须带数据权限。
func (e *AdminService) ListOrders(req *dto.AdminOrderPageReq, op dto.OperatorInfo, p *actions.DataPermission) ([]dto.AdminOrderItem, int64, error) {
	list := make([]dto.AdminOrderItem, 0)
	var count int64
	q := e.Orm.Model(&models.BizOrder{}).
		Select("biz_order.id, biz_order.order_no, biz_order.driver_id, biz_order.status, biz_order.source, " +
			"biz_order.plan_address, biz_order.appoint_time, biz_order.created_at, biz_order.create_by, biz_order.images, biz_order.total_weight, " +
			"(SELECT COUNT(*) FROM biz_order_load_record l WHERE l.order_id = biz_order.id AND l.deleted_at = 0) AS point_count, " +
			"(SELECT " + personNameExpr("su") + " FROM sys_user su WHERE su.user_id = biz_order.driver_id AND su.deleted_at = 0 LIMIT 1) AS driver_name, " +
			effectiveStationNamesSQL + " AS station_names, " +
			effectiveStationRegionsSQL + " AS station_regions, " +
			"COALESCE((SELECT l2.address FROM biz_order_load_record l2 WHERE l2.order_id = biz_order.id AND l2.deleted_at = 0 " +
			"AND l2.address IS NOT NULL ORDER BY l2.point_seq ASC, l2.id ASC LIMIT 1), '') AS load_address").
		Joins("LEFT JOIN biz_order_settle_record bs ON bs.order_id = biz_order.id AND bs.deleted_at = 0")

	// 站点 / 区域筛选：订单无区域字段，经「该单的有效站点集合」落地（EXISTS 子查询）。
	// 有效站点集合与列表展示共用 effectiveStationIdsSQL，保证「显示的站点一定筛得到」。
	if req.StationId != nil && *req.StationId > 0 {
		q = q.Where("EXISTS (SELECT 1 FROM biz_community bc WHERE bc.deleted_at = 0 AND bc.id = ? AND "+
			"FIND_IN_SET(bc.id, "+effectiveStationIdsSQL+") > 0)", *req.StationId)
	} else {
		for _, cond := range []struct {
			id     string
			column string
		}{
			{req.ProvinceId, "province_id"},
			{req.CityId, "city_id"},
			{req.CountyId, "county_id"},
			{req.TownId, "town_id"},
		} {
			if cond.id == "" {
				continue
			}
			q = q.Where("EXISTS (SELECT 1 FROM biz_community bc WHERE bc.deleted_at = 0 AND bc."+cond.column+" = ? AND "+
				"FIND_IN_SET(bc.id, "+effectiveStationIdsSQL+") > 0)", cond.id)
		}
	}

	// 角色范围先于分页落到 WHERE，count 与列表用的是同一段条件，不会「列表 3 条、总数 30」。
	q = applyOrderScope(q, op)

	err := q.Scopes(
		cDto.MakeCondition(req.GetNeedSearch()),
		actions.Permission(models.BizOrder{}.TableName(), p),
		cDto.Paginate(req.GetPageSize(), req.GetPageIndex()),
	).
		Order("biz_order.created_at DESC").
		Find(&list).Limit(-1).Offset(-1).Count(&count).Error
	if err != nil {
		e.Log.Errorf("list biz orders failed: %s", err)
		return nil, 0, err
	}
	// 现场图片合集：一单多现场后图片不再是「一组」，放在查询后批量合并更清晰。
	if err := e.fillLoadImages(list); err != nil {
		e.Log.Errorf("fill load images failed: %s", err)
	}
	return list, count, nil
}

// fillLoadImages 填充收运现场图片合集：把该页所有订单的现场图片去重合并。
// 老单（改造前录的，没有现场记录）回退主表 images，保证图片不会凭空消失。
func (e *AdminService) fillLoadImages(list []dto.AdminOrderItem) error {
	if len(list) == 0 {
		return nil
	}
	ids := make([]int64, 0, len(list))
	for i := range list {
		ids = append(ids, list[i].Id)
	}
	var rows []struct {
		OrderId int64  `gorm:"column:order_id"`
		Photos  string `gorm:"column:photos"`
	}
	if err := e.Orm.Table("biz_order_load_record").
		Select("order_id, photos").
		Where("order_id IN ? AND deleted_at = 0", ids).
		Order("order_id ASC, point_seq ASC").Scan(&rows).Error; err != nil {
		return err
	}
	merged := make(map[int64][]string, len(ids))
	seen := make(map[int64]map[string]bool, len(ids))
	for _, r := range rows {
		var arr []string
		if r.Photos == "" || json.Unmarshal([]byte(r.Photos), &arr) != nil {
			continue
		}
		if seen[r.OrderId] == nil {
			seen[r.OrderId] = make(map[string]bool, len(arr))
		}
		for _, p := range arr {
			if p == "" || seen[r.OrderId][p] {
				continue
			}
			seen[r.OrderId][p] = true
			merged[r.OrderId] = append(merged[r.OrderId], p)
		}
	}
	for i := range list {
		photos := merged[list[i].Id]
		if len(photos) == 0 {
			if list[i].Images != nil && *list[i].Images != "" {
				list[i].LoadImages = *list[i].Images
			} else {
				list[i].LoadImages = "[]"
			}
			continue
		}
		if b, err := json.Marshal(photos); err == nil {
			list[i].LoadImages = string(b)
		} else {
			list[i].LoadImages = "[]"
		}
	}
	return nil
}

// CreateOrder 后台录单：校验指派司机存在，再复用下单逻辑。
func (e *AdminService) CreateOrder(req *dto.CreateOrderReq, createBy int) (*models.BizOrder, error) {
	// 过渡期：旧后台页面仍只传 driverId，回填一次，旧字段删掉后整段删除。
	if req.StaffId <= 0 {
		req.StaffId = req.DriverId
	}
	if req.StaffId <= 0 {
		return nil, bizErr("DRIVER_INVALID", "指派回收人员不能为空")
	}
	if req.Source <= 0 || req.Source >= models.SourceSelfBuilt {
		return nil, bizErr("SOURCE_INVALID", "来源无效（仅允许 1 物业 / 2 街道 / 3 公司清运计划）")
	}
	var n int64
	if err := e.Orm.Table("sys_user").
		Where("user_id = ? AND deleted_at = 0", req.StaffId).Count(&n).Error; err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, bizErr("DRIVER_NOT_FOUND", "指派回收人员不存在")
	}
	// 图片上限 6 张，且必须是本站上传目录内的路径，防止塞外链或脏数据。
	if len(req.Images) > 6 {
		return nil, bizErr("IMAGES_TOO_MANY", "现场图片最多上传 6 张")
	}
	for _, img := range req.Images {
		if !strings.HasPrefix(img, "/static/uploadfile/") {
			return nil, bizErr("IMAGE_INVALID", "图片地址无效，请重新上传")
		}
	}
	// 录单初始状态：默认待装车；允许直接录为已完成（30）或已取消（90），
	// 不允许"作业中"（20）——那是司机打卡推进出来的状态。
	createStatus := models.OrderStatusPending
	if req.Status != nil {
		switch *req.Status {
		case models.OrderStatusPending, models.OrderStatusSettled, models.OrderStatusCancelled:
			createStatus = *req.Status
		default:
			return nil, bizErr("STATUS_INVALID", "订单状态无效（仅允许 等待装车 / 已完成 / 已取消）")
		}
	}
	if req.TotalWeight != nil && (*req.TotalWeight < 0 || *req.TotalWeight > 999999) {
		return nil, bizErr("WEIGHT_INVALID", "总重量无效（0-999999 kg）")
	}
	if req.Settle != nil && createStatus == models.OrderStatusCancelled {
		return nil, bizErr("STATUS_INVALID", "已取消的订单不能做回场结算")
	}
	// 现场与回场先在事务外校验补全（站点存在性、图片目录、重量范围），
	// 校验通过再进事务，事务里只做写入。
	sites, err := e.normalizeSites(req.Sites)
	if err != nil {
		return nil, err
	}
	stationName, err := e.normalizeSettle(req.Settle)
	if err != nil {
		return nil, err
	}
	var order *models.BizOrder
	if err := e.Orm.Transaction(func(tx *gorm.DB) error {
		o, err := NewOrderService(tx).CreateByAdmin(
			req.StaffId, req.Source, req.PlanAddress, req.PlanLng, req.PlanLat,
			req.AppointTime, req.GoodsDesc, req.Remark, req.Images, req.TotalWeight,
			createStatus, int64(createBy),
		)
		if err != nil {
			return err
		}
		if err := replaceAdminSites(tx, int64(o.Id), sites, createBy); err != nil {
			return err
		}
		// 现场站点确定后推导区域归属（第一个站点的区县/乡镇）。
		// 推导不出时订单区域留空，不阻断录单。
		if err := refreshOrderRegion(tx, int64(o.Id)); err != nil {
			return err
		}
		if req.Settle != nil {
			// 录单时直接填了回场：写结算记录 + 回写主表重量，订单落为已完成。
			if err := upsertOrderSettle(tx, int64(o.Id), req.Settle, stationName, createBy); err != nil {
				return err
			}
			o.Status = models.OrderStatusSettled
		}
		order = o
		return nil
	}); err != nil {
		return nil, err
	}
	return order, nil
}

// UpdateOrderStatus 回收单列表手动改状态：10/20/30/90 四态自由互改（后台运营操作，不驱动打卡状态机）。
func (e *AdminService) UpdateOrderStatus(id int64, status int, op dto.OperatorInfo) error {
	switch status {
	case models.OrderStatusPending, models.OrderStatusActive, models.OrderStatusSettled, models.OrderStatusCancelled:
	default:
		return bizErr("STATUS_INVALID", "订单状态无效")
	}
	var order models.BizOrder
	if err := e.Orm.Where("id = ? AND deleted_at = 0", id).First(&order).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		return err
	}
	if err := e.assertOrderInScope(int64(order.Id), op); err != nil {
		return err
	}
	if err := e.Orm.Model(&models.BizOrder{}).
		Where("id = ? AND deleted_at = 0", id).
		Update("status", status).Error; err != nil {
		e.Log.Errorf("update order status %d error: %s", id, err)
		return err
	}
	return nil
}

// Trace 回溯：单据 + 装车点位（含货物）+ 回场记录 + 按时间排序的事件流。
func (e *AdminService) Trace(orderId int64, op dto.OperatorInfo) (*dto.TraceResp, error) {
	var order models.BizOrder
	if err := e.Orm.Where("id = ? AND deleted_at = 0", orderId).First(&order).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if err := e.assertOrderInScope(orderId, op); err != nil {
		return nil, err
	}

	loads := make([]models.BizOrderLoadRecord, 0)
	if err := e.Orm.Where("order_id = ? AND deleted_at = 0", orderId).
		Order("point_seq ASC").Find(&loads).Error; err != nil {
		return nil, err
	}
	for i := range loads {
		goods := make([]models.BizRecordGoods, 0)
		if err := e.Orm.Where("record_type = ? AND record_id = ? AND deleted_at = 0",
			models.RecordTypeLoad, loads[i].Id).Find(&goods).Error; err != nil {
			return nil, err
		}
		items := make([]dto.GoodsItem, 0, len(goods))
		for _, g := range goods {
			items = append(items, dto.GoodsItem{GoodsName: g.GoodsName, CategoryId: g.CategoryId})
		}
		loads[i].GoodsList = goods
	}

	var settleRecord models.BizOrderSettleRecord
	var settle *models.BizOrderSettleRecord
	sErr := e.Orm.Where("order_id = ? AND deleted_at = 0", orderId).First(&settleRecord).Error
	if sErr == nil {
		settle = &settleRecord
	} else if !errors.Is(sErr, gorm.ErrRecordNotFound) {
		return nil, sErr
	}

	timeline := make([]dto.TraceEvent, 0, len(loads)+1)
	for _, l := range loads {
		at := l.ServerTime
		if at.IsZero() {
			at = l.CreatedAt
		}
		items := make([]dto.GoodsItem, 0, len(l.GoodsList))
		for _, g := range l.GoodsList {
			items = append(items, dto.GoodsItem{GoodsName: g.GoodsName, CategoryId: g.CategoryId})
		}
		timeline = append(timeline, dto.TraceEvent{
			Kind: "load", At: at, RecordId: int64(l.Id), PointSeq: l.PointSeq,
			Photos: l.Photos, Address: l.Address, StationName: l.StationName,
			District: l.District, Adcode: l.Adcode,
			Lng: l.Lng, Lat: l.Lat, Accuracy: l.Accuracy, ClientTime: l.ClientTime, DataSource: l.DataSource,
			GoodsList: items, Remark: l.Remark,
		})
	}
	if settle != nil {
		at := settle.ServerTime
		if at.IsZero() {
			at = settle.CreatedAt
		}
		timeline = append(timeline, dto.TraceEvent{
			Kind: "settle", At: at, RecordId: int64(settle.Id), Photos: settle.Photos,
			Address: settle.Address, StationName: settle.StationName,
			District: settle.District, Adcode: settle.Adcode,
			Lng: settle.Lng, Lat: settle.Lat, Accuracy: settle.Accuracy, ClientTime: settle.ClientTime,
			DataSource: settle.DataSource, TotalWeight: settle.TotalWeight, Remark: settle.Remark,
		})
	}
	sort.Slice(timeline, func(i, j int) bool { return timeline[i].At.Before(timeline[j].At) })

	// 回收员名称：昵称优先，为空回退用户名（与回收单列表口径一致）。
	var driverName string
	if order.StaffId > 0 {
		if err := e.Orm.Raw(
			"SELECT "+personNameExpr("")+" FROM sys_user WHERE user_id = ? AND deleted_at = 0 LIMIT 1",
			order.StaffId,
		).Scan(&driverName).Error; err != nil {
			e.Log.Errorf("trace driver name %d error: %s", order.StaffId, err)
		}
	}

	// 老单兼容：该单还没有任何现场记录（改造前录的单），用回收员归属站点 +
	// 原收运地址与图片预填一行，前端编辑时直接带出，保存后站点即为真实数据。
	defaultSites := make([]dto.OrderSiteReq, 0)
	if len(loads) == 0 && settle == nil {
		var stationIds []int64
		if err := e.Orm.Table("biz_staff_station").
			Where("user_id = ? AND deleted_at = 0 AND status = 1", order.StaffId).
			Order("id ASC").Pluck("station_id", &stationIds).Error; err != nil {
			e.Log.Errorf("trace default site %d error: %s", order.StaffId, err)
		}
		if len(stationIds) > 0 && stationIds[0] > 0 {
			images := make([]string, 0)
			if order.Images != nil && *order.Images != "" {
				_ = json.Unmarshal([]byte(*order.Images), &images)
			}
			defaultSites = append(defaultSites, dto.OrderSiteReq{
				StationId: stationIds[0], Address: order.PlanAddress, Images: images,
			})
		}
	}

	return &dto.TraceResp{
		Order: order, StaffName: driverName, Loads: loads,
		Settle: settle, Timeline: timeline, DefaultSites: defaultSites,
	}, nil
}

// Summary 统计：三个口径 + 补录时间差审计（SQL 现算，不落库）。
func (e *AdminService) Summary() (*dto.StatResp, error) {
	resp := &dto.StatResp{
		Weight:   make([]dto.WeightStat, 0),
		Goods:    make([]dto.GoodsStat, 0),
		District: make([]dto.DistrictStat, 0),
		AuditLag: make([]dto.AuditLagItem, 0),
	}
	weightSQL := `SELECT o.driver_id, DATE(o.created_at) AS stat_day, o.source,
		SUM(s.total_weight) AS total_kg, COUNT(*) AS trips
		FROM biz_order o JOIN biz_order_settle_record s
		  ON s.order_id = o.id AND s.deleted_at = 0
		WHERE o.status = 30 AND o.deleted_at = 0
		GROUP BY o.driver_id, DATE(o.created_at), o.source
		ORDER BY stat_day DESC`
	if err := e.Orm.Raw(weightSQL).Scan(&resp.Weight).Error; err != nil {
		return nil, err
	}
	goodsSQL := `SELECT g.goods_name, g.category_id, COUNT(*) AS times
		FROM biz_record_goods g
		JOIN biz_order_load_record l ON l.id = g.record_id AND l.deleted_at = 0
		WHERE g.deleted_at = 0
		GROUP BY g.goods_name, g.category_id
		ORDER BY times DESC`
	if err := e.Orm.Raw(goodsSQL).Scan(&resp.Goods).Error; err != nil {
		return nil, err
	}
	districtSQL := `SELECT district, adcode, COUNT(*) AS points, COUNT(DISTINCT order_id) AS trips
		FROM biz_order_load_record
		WHERE deleted_at = 0 AND district IS NOT NULL
		GROUP BY district, adcode
		ORDER BY points DESC`
	if err := e.Orm.Raw(districtSQL).Scan(&resp.District).Error; err != nil {
		return nil, err
	}
	lagSQL := `SELECT id, TIMESTAMPDIFF(MINUTE, client_time, server_time) AS lag_min
		FROM biz_order_load_record
		WHERE client_time IS NOT NULL AND deleted_at = 0
		ORDER BY ABS(TIMESTAMPDIFF(MINUTE, client_time, server_time)) DESC
		LIMIT 200`
	if err := e.Orm.Raw(lagSQL).Scan(&resp.AuditLag).Error; err != nil {
		return nil, err
	}
	return resp, nil
}

// validateOrderFields 录单/编辑共用的业务校验。
func validateOrderFields(db *gorm.DB, driverId int64, source, status int, images []string, weight *float64) error {
	if driverId <= 0 {
		return bizErr("DRIVER_INVALID", "指派回收人员不能为空")
	}
	if source <= 0 || source >= models.SourceSelfBuilt {
		return bizErr("SOURCE_INVALID", "来源无效（仅允许 1 物业 / 2 街道 / 3 公司清运计划）")
	}
	switch status {
	case models.OrderStatusPending, models.OrderStatusActive, models.OrderStatusSettled, models.OrderStatusCancelled:
	default:
		return bizErr("STATUS_INVALID", "订单状态无效")
	}
	var n int64
	if err := db.Table("sys_user").Where("user_id = ? AND deleted_at = 0", driverId).Count(&n).Error; err != nil {
		return err
	}
	if n == 0 {
		return bizErr("DRIVER_NOT_FOUND", "指派回收人员不存在")
	}
	if len(images) > 6 {
		return bizErr("IMAGES_TOO_MANY", "现场图片最多上传 6 张")
	}
	for _, img := range images {
		if !strings.HasPrefix(img, "/static/uploadfile/") {
			return bizErr("IMAGE_INVALID", "图片地址无效，请重新上传")
		}
	}
	if weight != nil && (*weight < 0 || *weight > 999999) {
		return bizErr("WEIGHT_INVALID", "总重量无效（0-999999 kg）")
	}
	return nil
}

// orderSnapshot 编辑日志的字段快照，只取可编辑的基础字段。
func orderSnapshot(o *models.BizOrder) string {
	b, _ := json.Marshal(map[string]interface{}{
		"driverId": o.StaffId, "source": o.Source, "status": o.Status,
		"planAddress": o.PlanAddress, "planLng": o.PlanLng, "planLat": o.PlanLat,
		"appointTime": o.AppointTime, "goodsDesc": o.GoodsDesc, "remark": o.Remark,
		"images": o.Images, "totalWeight": o.TotalWeight,
	})
	return string(b)
}

// writeOrderOperaLog 写后台「操作日志」：编辑记前后快照，删除记订单号。
func (e *AdminService) writeOrderOperaLog(op dto.OperatorInfo, title, method, requestMethod, param string) {
	at := now()
	err := e.Orm.Table("sys_opera_log").Create(map[string]interface{}{
		"title": title, "business_type": "回收单", "method": method,
		"request_method": requestMethod, "operator_type": "0",
		"oper_name": op.UserName, "oper_url": op.URL, "oper_ip": op.IP,
		"oper_param": param, "status": "1", "oper_time": at,
		"json_result": "", "remark": "", "created_at": at, "updated_at": at,
		"create_by": op.UserId, "update_by": op.UserId,
	}).Error
	if err != nil {
		e.Log.Errorf("write order opera log failed: %s", err)
	}
}

// UpdateOrder 后台编辑回收单：校验后更新基础字段，并记录变更前后的操作日志。
// 数据权限沿用列表口径——员工只能编辑自己可见的单据。
func (e *AdminService) UpdateOrder(id int64, req *dto.UpdateOrderReq, op dto.OperatorInfo, p *actions.DataPermission) error {
	// 过渡期：旧后台页面仍只传 driverId，回填一次，旧字段删掉后整段删除。
	if req.StaffId <= 0 {
		req.StaffId = req.DriverId
	}
	var old models.BizOrder
	q := e.Orm.Model(&models.BizOrder{}).Where("id = ? AND deleted_at = 0", id)
	if p != nil {
		q = q.Scopes(actions.Permission(models.BizOrder{}.TableName(), p))
	}
	if err := q.First(&old).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		return err
	}
	if err := e.assertOrderInScope(int64(old.Id), op); err != nil {
		return err
	}
	if err := validateOrderFields(e.Orm, req.StaffId, req.Source, req.Status, req.Images, req.TotalWeight); err != nil {
		return err
	}
	before := orderSnapshot(&old)
	updates := map[string]interface{}{
		"driver_id": req.StaffId, "source": req.Source, "status": req.Status,
		"plan_address": req.PlanAddress, "plan_lng": req.PlanLng, "plan_lat": req.PlanLat,
		"goods_desc": req.GoodsDesc, "remark": req.Remark, "update_by": op.UserId,
	}
	// 现场图片改造后统一存 load_record，主表 images 只剩老单兼容语义：
	// 不传就不动（老单图片不丢），显式传空数组才是清空。
	if req.Images != nil {
		images := ""
		if len(req.Images) > 0 {
			b, _ := json.Marshal(req.Images)
			images = string(b)
		}
		updates["images"] = images
	}
	// 总重量由回场结算回写；编辑不传就保留原值，避免保存一次表单把结算重量清空。
	if req.TotalWeight != nil {
		updates["total_weight"] = req.TotalWeight
	}
	// 收运时间清空时不覆盖原值：只有手动录入了新时间才更新。
	if req.AppointTime != nil {
		updates["appoint_time"] = req.AppointTime
	}
	sites, err := e.normalizeSites(req.Sites)
	if err != nil {
		return err
	}
	stationName, err := e.normalizeSettle(req.Settle)
	if err != nil {
		return err
	}
	if err := e.Orm.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&models.BizOrder{}).Where("id = ? AND deleted_at = 0", id).Updates(updates).Error; err != nil {
			return err
		}
		// Sites 为 nil 表示调用方没提交现场区（老前端），保持既有现场不动；
		// 传空数组才是「清空后台补录的现场」。
		if req.Sites != nil {
			if err := replaceAdminSites(tx, id, sites, op.UserId); err != nil {
				return err
			}
		}
		if req.Settle != nil {
			if err := upsertOrderSettle(tx, id, req.Settle, stationName, op.UserId); err != nil {
				return err
			}
		}
		// 现场或司机变了，区域归属跟着重算；解析不出区域时保留原值（不清空）
		if err := refreshOrderRegion(tx, id); err != nil {
			return err
		}
		return nil
	}); err != nil {
		e.Log.Errorf("update order %d error: %s", id, err)
		return err
	}
	var fresh models.BizOrder
	if err := e.Orm.Where("id = ?", id).First(&fresh).Error; err != nil {
		return err
	}
	param := fmt.Sprintf("{\"orderNo\":%q,\"before\":%s,\"after\":%s}", old.OrderNo, before, orderSnapshot(&fresh))
	e.writeOrderOperaLog(op, "回收单编辑", "AdminService.UpdateOrder", "PUT", param)
	return nil
}

// SettleOrder 后台回场结算：列表里直接补录「分拣站 + 图片 + 总重量」，
// 不用重开整单编辑。结算成功后订单置为已完成，主表总重同步更新。
func (e *AdminService) SettleOrder(id int64, req *dto.OrderSettleReq, op dto.OperatorInfo, p *actions.DataPermission) error {
	var order models.BizOrder
	q := e.Orm.Model(&models.BizOrder{}).Where("id = ? AND deleted_at = 0", id)
	if p != nil {
		q = q.Scopes(actions.Permission(models.BizOrder{}.TableName(), p))
	}
	if err := q.First(&order).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		return err
	}
	if err := e.assertOrderInScope(int64(order.Id), op); err != nil {
		return err
	}
	if order.Status == models.OrderStatusCancelled {
		return bizErr("STATUS_INVALID", "已取消的订单不能做回场结算")
	}
	stationName, err := e.normalizeSettle(req)
	if err != nil {
		return err
	}
	// 空趟不可结算：与司机端状态机同一口径，至少要有一个收运现场。
	var siteCount int64
	if err := e.Orm.Model(&models.BizOrderLoadRecord{}).
		Where("order_id = ? AND deleted_at = 0", id).Count(&siteCount).Error; err != nil {
		return err
	}
	if siteCount == 0 {
		return bizErr("SITES_REQUIRED", "该订单还没有收运现场，不能回场结算")
	}
	if err := e.Orm.Transaction(func(tx *gorm.DB) error {
		return upsertOrderSettle(tx, id, req, stationName, op.UserId)
	}); err != nil {
		e.Log.Errorf("settle order %d error: %s", id, err)
		return err
	}
	param := fmt.Sprintf("{\"orderNo\":%q,\"stationId\":%d,\"stationName\":%q,\"totalWeight\":%.2f}",
		order.OrderNo, req.StationId, stationName, *req.TotalWeight)
	e.writeOrderOperaLog(op, "回收单回场结算", "AdminService.SettleOrder", "PUT", param)
	return nil
}

// resolvedSite 校验补全后的收运现场：站点名与地址按档案回填，不采信客户端。
type resolvedSite struct {
	StationId   int64
	StationName string
	Address     *string
	Images      []string
	Remark      *string
}

// validateSiteImages 现场图片规则：每组最多 6 张，且必须是本站上传目录内的路径。
func validateSiteImages(images []string) error {
	if len(images) > 6 {
		return bizErr("IMAGES_TOO_MANY", "每个现场最多补拍 6 张图片")
	}
	for _, img := range images {
		if !strings.HasPrefix(img, "/static/uploadfile/") {
			return bizErr("IMAGE_INVALID", "图片地址无效，请重新上传")
		}
	}
	return nil
}

// normalizeSites 校验收运现场列表：站点必须存在且启用，地址缺省取站点档案。
func (e *AdminService) normalizeSites(sites []dto.OrderSiteReq) ([]resolvedSite, error) {
	if len(sites) > 20 {
		return nil, bizErr("SITES_TOO_MANY", "单个订单最多 20 个收运现场")
	}
	out := make([]resolvedSite, 0, len(sites))
	for _, s := range sites {
		if s.StationId <= 0 {
			return nil, bizErr("STATION_INVALID", "请选择收运站点")
		}
		var c models.BizCommunity
		if err := e.Orm.Where("id = ? AND deleted_at = 0 AND status = 1", s.StationId).First(&c).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, bizErr("STATION_NOT_FOUND", "收运站点不存在或已停用")
			}
			return nil, err
		}
		if err := validateSiteImages(s.Images); err != nil {
			return nil, err
		}
		address := s.Address
		if address == nil || strings.TrimSpace(*address) == "" {
			full := strings.TrimSpace(c.Region + " " + c.Address)
			if full == "" {
				full = c.Name
			}
			address = &full
		}
		out = append(out, resolvedSite{
			StationId: s.StationId, StationName: c.Name,
			Address: address, Images: s.Images, Remark: s.Remark,
		})
	}
	return out, nil
}

// normalizeSettle 校验回场结算：必须是分拣站（biz_community.type=2），总重 > 0。
// 返回分拣站名称，供落库与时间线展示。
func (e *AdminService) normalizeSettle(req *dto.OrderSettleReq) (string, error) {
	if req == nil {
		return "", nil
	}
	if req.TotalWeight == nil || *req.TotalWeight <= 0 {
		return "", bizErr("WEIGHT_INVALID", "回场总重量必须大于 0")
	}
	if *req.TotalWeight > 999999 {
		return "", bizErr("WEIGHT_INVALID", "总重量无效（0-999999 kg）")
	}
	if err := validateSiteImages(req.Images); err != nil {
		return "", err
	}
	if req.StationId <= 0 {
		return "", bizErr("STATION_INVALID", "请选择回场分拣站")
	}
	var c models.BizCommunity
	if err := e.Orm.Where("id = ? AND deleted_at = 0 AND status = 1", req.StationId).First(&c).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", bizErr("STATION_NOT_FOUND", "回场分拣站不存在或已停用")
		}
		return "", err
	}
	if c.Type != 2 {
		return "", bizErr("STATION_INVALID", "回场站点必须是分拣站")
	}
	return c.Name, nil
}

// replaceAdminSites 重建后台补录的收运现场（data_source=1）。
// 司机上报的现场（data_source=2）不参与重建，后台编辑不会覆盖司机打卡数据。
// point_seq 从未软删的最大值继续自增，保持时间线顺序单调。
func replaceAdminSites(tx *gorm.DB, orderId int64, sites []resolvedSite, uid int) error {
	if err := tx.Where("order_id = ? AND data_source = ?", orderId, models.DataSourceAdmin).
		Delete(&models.BizOrderLoadRecord{}).Error; err != nil {
		return err
	}
	if len(sites) == 0 {
		return nil
	}
	var maxSeq int
	if err := tx.Model(&models.BizOrderLoadRecord{}).Unscoped().
		Where("order_id = ?", orderId).
		Select("COALESCE(MAX(point_seq), 0)").Scan(&maxSeq).Error; err != nil {
		return err
	}
	for i := range sites {
		s := sites[i]
		stationId := s.StationId
		stationName := s.StationName
		rec := models.BizOrderLoadRecord{
			OrderId:     orderId,
			PointSeq:    maxSeq + i + 1,
			Photos:      models.StringList(s.Images),
			Address:     s.Address,
			StationId:   &stationId,
			StationName: &stationName,
			ServerTime:  now(),
			DataSource:  models.DataSourceAdmin,
			Remark:      s.Remark,
		}
		rec.SetCreateBy(uid)
		if err := tx.Create(&rec).Error; err != nil {
			return err
		}
	}
	return nil
}

// upsertOrderSettle 写入/更新回场结算，并同步主表总重量与状态。
// 同一单只保留一条活结算记录（uk_order_settle 是 order_id + deleted_at），
// 因此走更新而不是软删重建，避免唯一键冲突。
func upsertOrderSettle(tx *gorm.DB, orderId int64, req *dto.OrderSettleReq, stationName string, uid int) error {
	weight := decimal.NewFromFloat(*req.TotalWeight)
	stationId := req.StationId
	var settle models.BizOrderSettleRecord
	err := tx.Where("order_id = ? AND deleted_at = 0", orderId).First(&settle).Error
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		rec := models.BizOrderSettleRecord{
			OrderId: orderId, Photos: models.StringList(req.Images),
			StationId: &stationId, StationName: &stationName,
			Address: req.Address, TotalWeight: weight,
			ServerTime: now(), DataSource: models.DataSourceAdmin, Remark: req.Remark,
		}
		rec.SetCreateBy(uid)
		if err := tx.Create(&rec).Error; err != nil {
			return err
		}
	case err != nil:
		return err
	default:
		updates := map[string]interface{}{
			"photos":       models.StringList(req.Images),
			"station_id":   stationId,
			"station_name": stationName,
			"address":      req.Address,
			"total_weight": weight,
			"remark":       req.Remark,
			"update_by":    uid,
		}
		if err := tx.Model(&models.BizOrderSettleRecord{}).
			Where("id = ?", settle.Id).Updates(updates).Error; err != nil {
			return err
		}
	}
	// 主表同步：回收单列表与回溯读的都是 biz_order.total_weight，必须同一口径。
	return tx.Model(&models.BizOrder{}).Where("id = ?", orderId).
		Updates(map[string]interface{}{
			"total_weight": weight,
			"status":       models.OrderStatusSettled,
			"update_by":    uid,
		}).Error
}

// HardDeleteOrders 全局管理员专用：物理删除订单及其装车/回场/货物明细。
func (e *AdminService) HardDeleteOrders(ids []int64, op dto.OperatorInfo) error {
	if len(ids) == 0 {
		return bizErr("IDS_INVALID", "请选择要删除的回收单")
	}
	var orders []models.BizOrder
	if err := e.Orm.Where("id IN ? AND deleted_at = 0", ids).Find(&orders).Error; err != nil {
		return err
	}
	if len(orders) == 0 {
		return ErrNotFound
	}
	realIds := make([]int64, 0, len(orders))
	orderNos := make([]string, 0, len(orders))
	for _, o := range orders {
		realIds = append(realIds, int64(o.Id))
		orderNos = append(orderNos, o.OrderNo)
	}
	var loadIds, settleIds []int64
	if err := e.Orm.Table("biz_order_load_record").Where("order_id IN ?", realIds).Pluck("id", &loadIds).Error; err != nil {
		return err
	}
	if err := e.Orm.Table("biz_order_settle_record").Where("order_id IN ?", realIds).Pluck("id", &settleIds).Error; err != nil {
		return err
	}
	tx := e.Orm.Begin()
	if tx.Error != nil {
		return tx.Error
	}
	if err := tx.Exec("DELETE FROM biz_record_goods WHERE (record_type = ? AND record_id IN ?) OR (record_type = ? AND record_id IN ?)",
		models.RecordTypeLoad, loadIds, models.RecordTypeSettle, settleIds).Error; err != nil {
		tx.Rollback()
		return err
	}
	if err := tx.Exec("DELETE FROM biz_order_load_record WHERE order_id IN ?", realIds).Error; err != nil {
		tx.Rollback()
		return err
	}
	if err := tx.Exec("DELETE FROM biz_order_settle_record WHERE order_id IN ?", realIds).Error; err != nil {
		tx.Rollback()
		return err
	}
	if err := tx.Exec("DELETE FROM biz_order WHERE id IN ?", realIds).Error; err != nil {
		tx.Rollback()
		return err
	}
	if err := tx.Commit().Error; err != nil {
		return err
	}
	b, _ := json.Marshal(orderNos)
	e.writeOrderOperaLog(op, "回收单删除", "AdminService.HardDeleteOrders", "DELETE", fmt.Sprintf("{\"orderNos\":%s}", string(b)))
	return nil
}
