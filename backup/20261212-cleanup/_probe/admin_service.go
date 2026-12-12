package service

import (
	"strings"

	"errors"
	"sort"

	coreService "github.com/go-admin-team/go-admin-core/v2/sdk/service"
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

// DriverOptions 后台司机指派下拉：名单直接来自站点员工（biz_staff_station），
// 取启用员工对应的 sys_user 并去重；传了 stationId 时只返回该站点的员工。
func (e *AdminService) DriverOptions(req *dto.DriverOptionReq) ([]dto.DriverOption, error) {
	opts := make([]dto.DriverOption, 0)
	q := e.Orm.Table("biz_staff_station ss").
		Select("DISTINCT u.user_id, u.username, u.nick_name").
		Joins("JOIN sys_user u ON u.user_id = ss.user_id AND u.deleted_at = 0 AND u.status = '2'").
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

// ListOrders 回收单列表（原作业台账）：单据 + 点位数 + 回场总重 + 展示冗余
// （回收人员姓名、打卡站点、站点四级区域、首条打卡地址），列表必须带数据权限。
func (e *AdminService) ListOrders(req *dto.AdminOrderPageReq, p *actions.DataPermission) ([]dto.AdminOrderItem, int64, error) {
	list := make([]dto.AdminOrderItem, 0)
	var count int64
	q := e.Orm.Model(&models.BizOrder{}).
		Select("biz_order.id, biz_order.order_no, biz_order.driver_id, biz_order.status, biz_order.source, " +
			"biz_order.plan_address, biz_order.appoint_time, biz_order.created_at, biz_order.create_by, biz_order.images, biz_order.total_weight, " +
			"(SELECT COUNT(*) FROM biz_order_load_record l WHERE l.order_id = biz_order.id AND l.deleted_at = 0) AS point_count, " +
			"COALESCE((SELECT NULLIF(su.nick_name, '') FROM sys_user su WHERE su.user_id = biz_order.driver_id AND su.deleted_at = 0 LIMIT 1), " +
			"(SELECT su.username FROM sys_user su WHERE su.user_id = biz_order.driver_id AND su.deleted_at = 0 LIMIT 1), '') AS driver_name, " +
			"COALESCE((SELECT GROUP_CONCAT(DISTINCT bc.name ORDER BY bc.name SEPARATOR '、') FROM biz_order_load_record l " +
			"JOIN biz_community bc ON bc.id = l.station_id AND bc.deleted_at = 0 " +
			"WHERE l.order_id = biz_order.id AND l.deleted_at = 0 AND l.station_id IS NOT NULL), '') AS station_names, " +
			"COALESCE((SELECT GROUP_CONCAT(DISTINCT bc.region ORDER BY bc.region SEPARATOR '、') FROM biz_order_load_record l " +
			"JOIN biz_community bc ON bc.id = l.station_id AND bc.deleted_at = 0 " +
			"WHERE l.order_id = biz_order.id AND l.deleted_at = 0 AND l.station_id IS NOT NULL), '') AS station_regions, " +
			"COALESCE((SELECT l2.address FROM biz_order_load_record l2 WHERE l2.order_id = biz_order.id AND l2.deleted_at = 0 " +
			"AND l2.address IS NOT NULL ORDER BY l2.point_seq ASC, l2.id ASC LIMIT 1), '') AS load_address").
		Joins("LEFT JOIN biz_order_settle_record bs ON bs.order_id = biz_order.id AND bs.deleted_at = 0")

	// 站点 / 区域筛选：订单无区域字段，经「该单的打卡站点」落地（EXISTS 子查询）
	if req.StationId != nil && *req.StationId > 0 {
		q = q.Where("EXISTS (SELECT 1 FROM biz_order_load_record l3 WHERE l3.order_id = biz_order.id AND "+
			"l3.deleted_at = 0 AND l3.station_id = ?)", *req.StationId)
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
			q = q.Where("EXISTS (SELECT 1 FROM biz_order_load_record l3 JOIN biz_community bc ON bc.id = l3.station_id AND bc.deleted_at = 0 "+
				"WHERE l3.order_id = biz_order.id AND l3.deleted_at = 0 AND bc."+cond.column+" = ?)", cond.id)
		}
	}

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
	return list, count, nil
}

// CreateOrder 后台录单：校验指派司机存在，再复用下单逻辑。
func (e *AdminService) CreateOrder(req *dto.CreateOrderReq, createBy int) (*models.BizOrder, error) {
	if req.DriverId <= 0 {
		return nil, bizErr("DRIVER_INVALID", "指派司机不能为空")
	}
	if req.Source <= 0 || req.Source >= models.SourceSelfBuilt {
		return nil, bizErr("SOURCE_INVALID", "来源无效（仅允许 1 物业 / 2 街道 / 3 公司清运计划）")
	}
	var n int64
	if err := e.Orm.Table("sys_user").
		Where("user_id = ? AND deleted_at = 0", req.DriverId).Count(&n).Error; err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, bizErr("DRIVER_NOT_FOUND", "指派司机不存在")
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
	return NewOrderService(e.Orm).CreateByAdmin(
		req.DriverId, req.Source, req.PlanAddress, req.PlanLng, req.PlanLat,
		req.AppointTime, req.GoodsDesc, req.Remark, req.Images, req.TotalWeight,
		createStatus, int64(createBy),
	)
}

// LoadByAdmin 后台补录装车：复用司机端状态机，仅 data_source=1。
func (e *AdminService) LoadByAdmin(driverId int64, req *dto.LoadReq) (*dto.LoadResp, error) {
	return NewClockService(e.Orm).LoadWithSource(driverId, req, models.DataSourceAdmin)
}

// SettleByAdmin 后台补录回场：复用司机端状态机，仅 data_source=1。
func (e *AdminService) SettleByAdmin(driverId, orderId int64, req *dto.SettleReq) (*dto.SettleResp, error) {
	return NewClockService(e.Orm).SettleWithSource(driverId, orderId, req, models.DataSourceAdmin)
}

// UpdateOrderStatus 回收单列表手动改状态：10/20/30/90 四态自由互改（后台运营操作，不驱动打卡状态机）。
func (e *AdminService) UpdateOrderStatus(id int64, status int) error {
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
	if err := e.Orm.Model(&models.BizOrder{}).
		Where("id = ? AND deleted_at = 0", id).
		Update("status", status).Error; err != nil {
		e.Log.Errorf("update order status %d error: %s", id, err)
		return err
	}
	return nil
}

// Trace 回溯：单据 + 装车点位（含货物）+ 回场记录 + 按时间排序的事件流。
func (e *AdminService) Trace(orderId int64) (*dto.TraceResp, error) {
	var order models.BizOrder
	if err := e.Orm.Where("id = ? AND deleted_at = 0", orderId).First(&order).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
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
			Photos: l.Photos, Address: l.Address, District: l.District, Adcode: l.Adcode,
			Lng: l.Lng, Lat: l.Lat, ClientTime: l.ClientTime, DataSource: l.DataSource,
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
			Address: settle.Address, District: settle.District, Adcode: settle.Adcode,
			Lng: settle.Lng, Lat: settle.Lat, ClientTime: settle.ClientTime,
			DataSource: settle.DataSource, TotalWeight: settle.TotalWeight, Remark: settle.Remark,
		})
	}
	sort.Slice(timeline, func(i, j int) bool { return timeline[i].At.Before(timeline[j].At) })

	return &dto.TraceResp{Order: order, Loads: loads, Settle: settle, Timeline: timeline}, nil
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
