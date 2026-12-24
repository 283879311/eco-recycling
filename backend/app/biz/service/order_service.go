package service

import (
	"encoding/json"

	"errors"
	"time"

	"go-admin/app/biz/dto"
	"go-admin/app/biz/models"
	"gorm.io/gorm"
)

// ErrNotFound 单据不存在
var ErrNotFound = errors.New("回收单不存在")

// OrderService 回收单查询/录单业务（不含状态流转，流转在 ClockService）
type OrderService struct {
	db *gorm.DB
}

func NewOrderService(db *gorm.DB) *OrderService { return &OrderService{db: db} }

// genOrderNo 生成回收单号 GD+yyyyMMddHH+4位序号（每小时从 0001 起）。
// 序号存独立表 biz_order_no_seq，按小时原子自增，与 biz_order 解耦：
// 删除回收单不回退序号，单号永不复用；uk_order_no 仍作唯一兜底。
// 调用方必须传入事务，使序号分配与建单同生共死。
func genOrderNo(tx *gorm.DB) (string, error) {
	hourKey := time.Now().Format("2006010215")
	if err := tx.Exec(
		"INSERT INTO biz_order_no_seq (hour_key, next_seq) VALUES (?, 1) "+
			"ON DUPLICATE KEY UPDATE next_seq = next_seq + 1", hourKey,
	).Error; err != nil {
		return "", err
	}
	var seq int64
	if err := tx.Raw("SELECT next_seq FROM biz_order_no_seq WHERE hour_key = ?", hourKey).Scan(&seq).Error; err != nil {
		return "", err
	}
	return "GD" + hourKey + fmtSeq(int(seq)), nil
}

// fmtSeq 4 位补零
func fmtSeq(n int) string {
	const digits = "0123456789"
	buf := []byte{'0', '0', '0', '0'}
	for i := 3; i >= 0 && n > 0; i-- {
		buf[i] = digits[n%10]
		n /= 10
	}
	return string(buf)
}

// CreateByAdmin 后台录单（初始状态 10）。
// vehicle 由调用方按 vehicleId 回查校验后传入；车牌/自重快照以库中车辆为准。
func (s *OrderService) CreateByAdmin(staffId int64, source int, planAddress *string,
	planLng, planLat *float64, appointTime *time.Time, goodsDesc, remark *string, images []string,
	totalWeight *float64, vehicle *models.BizVehicle, status int, createBy int64) (*models.BizOrder, error) {
	uid := createBy
	if uid == 0 {
		uid = 1
	}
	if vehicle == nil {
		return nil, bizErr(CodeVehicleRule, "请选择车辆")
	}
	// 后台录单未填收运时间时，默认当前时间落库。
	if appointTime == nil {
		t := now()
		appointTime = &t
	}
	vid := int64(vehicle.Id)
	plate := vehicle.PlateNo
	tare := vehicle.TareWeight.InexactFloat64()
	o := &models.BizOrder{
		StaffId:            staffId,
		Status:             status,
		Source:             source,
		VehicleId:          &vid,
		PlateNoSnapshot:    &plate,
		TareWeightSnapshot: &tare,
		PlanAddress:        planAddress,
		PlanLng:            planLng,
		PlanLat:            planLat,
		AppointTime:        appointTime,
		GoodsDesc:          goodsDesc,
		TotalWeight:        totalWeight,
		Remark:             remark,
	}
	if len(images) > 0 {
		if raw, err := json.Marshal(images); err == nil {
			stored := string(raw)
			o.Images = &stored
		}
	}
	o.SetCreateBy(int(uid))
	// 序号分配与建单同一事务：建单失败则序号回滚，不会出现空洞或复用。
	if err := s.db.Transaction(func(tx *gorm.DB) error {
		no, err := genOrderNo(tx)
		if err != nil {
			return err
		}
		o.OrderNo = no
		return tx.Create(o).Error
	}); err != nil {
		return nil, err
	}
	return o, nil
}

// ListByStaff 回收人员端回收单列表（强制 staff_id 过滤）
func (s *OrderService) ListByStaff(staffId int64, req dto.OrderListReq) ([]models.BizOrder, int64, error) {
	q := s.db.Model(&models.BizOrder{}).Where("staff_id = ? AND deleted_at = 0", staffId)
	if req.Status != nil {
		q = q.Where("status = ?", *req.Status)
	}
	if req.Source != nil {
		q = q.Where("source = ?", *req.Source)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	page, size := req.Page, req.PageSize
	if page <= 0 {
		page = 1
	}
	if size <= 0 {
		size = 20
	}
	if size > 100 {
		size = 100
	}
	var list []models.BizOrder
	err := q.Order("created_at DESC").Offset((page - 1) * size).Limit(size).Find(&list).Error
	return list, total, err
}

// ListPendingForManager 管理角色在工作台看到的「待装车回收单」：
// 数据范围内全部 status=10 的单，供其认领后参与现场回收。
//
// 范围口径复用后台回收单列表的 applyOrderScope（站长按直绑站点，站点管理员
// / 系统管理员全量），与 /manage/orders 保持一致；只有管理角色能走到这里，
// 其他角色会命中 1 = 0。
func (s *OrderService) ListPendingForManager(op dto.OperatorInfo, req dto.OrderListReq) ([]models.BizOrder, int64, error) {
	q := s.db.Model(&models.BizOrder{}).
		Where("status = ? AND deleted_at = 0", models.OrderStatusPending)
	q = applyOrderScope(q, op)
	if req.Source != nil {
		q = q.Where("source = ?", *req.Source)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	page, size := req.Page, req.PageSize
	if page <= 0 {
		page = 1
	}
	if size <= 0 {
		size = 20
	}
	if size > 100 {
		size = 100
	}
	var list []models.BizOrder
	err := q.Order("created_at DESC").Offset((page - 1) * size).Limit(size).Find(&list).Error
	return list, total, err
}

// Claim 认领待装车回收单：把单据改到当前操作人名下。
//
// 仅允许管理角色（视图切换后在数据范围内看到全量待装车单）认领：
//   - 单据必须存在且在当前操作人的站点范围内（applyOrderScope）；
//   - 状态必须是待装车（10），已收运中/已完成/已取消的单不允许抢单；
//   - 已在自己名下时直接成功（幂等），重复点击或重试不会报错。
func (s *OrderService) Claim(orderId, staffId int64, op dto.OperatorInfo) error {
	var order models.BizOrder
	q := s.db.Model(&models.BizOrder{}).Where("id = ? AND deleted_at = 0", orderId)
	q = applyOrderScope(q, op)
	if err := q.First(&order).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		return err
	}
	if order.Status != models.OrderStatusPending {
		return bizErr(CodeOrderStatusInvalid, "只有待装车的回收单可以认领")
	}
	if order.StaffId == staffId {
		return nil
	}
	res := s.db.Model(&models.BizOrder{}).
		Where("id = ? AND status = ? AND deleted_at = 0", orderId, models.OrderStatusPending).
		Update("staff_id", staffId)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return bizErr(CodeOrderStatusInvalid, "回收单状态已变化，请刷新后重试")
	}
	return nil
}

// GetDetail 回收单详情（含装车点位+货物清单+回场记录）
func (s *OrderService) GetDetail(staffId, orderId int64) (*models.BizOrder, []models.BizOrderLoadRecord, *models.BizOrderSettleRecord, error) {
	var order models.BizOrder
	if err := s.db.Where("id = ? AND staff_id = ? AND deleted_at = 0", orderId, staffId).First(&order).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, nil, ErrNotFound
		}
		return nil, nil, nil, err
	}

	var loads []models.BizOrderLoadRecord
	if err := s.db.Where("order_id = ? AND deleted_at = 0", orderId).Order("point_seq ASC").Find(&loads).Error; err != nil {
		return nil, nil, nil, err
	}
	// 填充每个点位的货物清单
	for i := range loads {
		var goods []models.BizRecordGoods
		s.db.Where("record_type = ? AND record_id = ? AND deleted_at = 0", models.RecordTypeLoad, loads[i].Id).Find(&goods)
		loads[i].GoodsList = goods
		loads[i].OrderNo = order.OrderNo
		loads[i].SelfBuilt = order.Source == models.SourceSelfBuilt
	}

	var settle models.BizOrderSettleRecord
	sErr := s.db.Where("order_id = ? AND deleted_at = 0", orderId).First(&settle).Error
	var settlePtr *models.BizOrderSettleRecord
	if sErr == nil {
		settlePtr = &settle
	} else if !errors.Is(sErr, gorm.ErrRecordNotFound) {
		return nil, nil, nil, sErr
	}
	return &order, loads, settlePtr, nil
}

// CurrentActive 查询回收人员当前回收中趟次（无则返回 ErrNotFound）
func (s *OrderService) CurrentActive(staffId int64) (*models.BizOrder, error) {
	var o models.BizOrder
	err := s.db.Where("staff_id = ? AND status = ? AND deleted_at = 0", staffId, models.OrderStatusActive).
		Order("created_at DESC").First(&o).Error
	if err != nil {
		return nil, err
	}
	return &o, nil
}

// CheckRecords 我的打卡记录（装车含货物+归属单号+回收员；回场含总重）
func (s *OrderService) CheckRecords(staffId int64, typ string, page, size int) ([]models.BizOrderLoadRecord, []models.BizOrderSettleRecord, error) {
	if page <= 0 {
		page = 1
	}
	if size <= 0 {
		size = 20
	}
	if size > 100 {
		size = 100
	}
	var loads []models.BizOrderLoadRecord
	var settles []models.BizOrderSettleRecord
	if typ == "" || typ == "load" {
		err := s.db.Table("biz_order_load_record l").
			Select("l.*, o.order_no").
			Joins("JOIN biz_order o ON o.id = l.order_id").
			Where("o.staff_id = ? AND l.deleted_at = 0", staffId).
			Order("l.server_time DESC").Offset((page - 1) * size).Limit(size).
			Scan(&loads).Error
		if err != nil {
			return nil, nil, err
		}
		orderIds := make([]int64, 0, len(loads))
		for _, r := range loads {
			orderIds = append(orderIds, r.OrderId)
		}
		metas := s.checkRecordMetas(orderIds)
		for i := range loads {
			var goods []models.BizRecordGoods
			s.db.Where("record_type = ? AND record_id = ? AND deleted_at = 0", models.RecordTypeLoad, loads[i].Id).Find(&goods)
			loads[i].GoodsList = goods
			meta := metas[loads[i].OrderId]
			loads[i].OrderNo = meta.OrderNo
			loads[i].StaffName = meta.StaffName
			loads[i].GoodsDesc = meta.GoodsDesc
			loads[i].SelfBuilt = meta.Source == models.SourceSelfBuilt
		}
	}
	if typ == "" || typ == "settle" {
		err := s.db.Table("biz_order_settle_record s").
			Select("s.*, o.order_no").
			Joins("JOIN biz_order o ON o.id = s.order_id").
			Where("o.staff_id = ? AND s.deleted_at = 0", staffId).
			Order("s.server_time DESC").Offset((page - 1) * size).Limit(size).
			Scan(&settles).Error
		if err != nil {
			return nil, nil, err
		}
		orderIds := make([]int64, 0, len(settles))
		for _, r := range settles {
			orderIds = append(orderIds, r.OrderId)
		}
		metas := s.checkRecordMetas(orderIds)
		for i := range settles {
			meta := metas[settles[i].OrderId]
			settles[i].OrderNo = meta.OrderNo
			settles[i].StaffName = meta.StaffName
			settles[i].GoodsDesc = meta.GoodsDesc
		}
	}
	return loads, settles, nil
}

type checkRecordMeta struct {
	OrderNo   string
	Source    int
	StaffName string
	GoodsDesc string
}

// checkRecordMetas 批量回填历史记录的非表字段：归属单号、来源、回收员姓名。
// 这几列由 JOIN 查出，但模型字段标了 gorm:"-"，Scan 不会赋值，必须手动回填；
// 回收员姓名口径与管理员端列表一致（personNameExpr）。
func (s *OrderService) checkRecordMetas(orderIds []int64) map[int64]checkRecordMeta {
	metas := make(map[int64]checkRecordMeta, len(orderIds))
	if len(orderIds) == 0 {
		return metas
	}
	var rows []struct {
		Id        int64  `gorm:"column:id"`
		OrderNo   string `gorm:"column:order_no"`
		Source    int    `gorm:"column:source"`
		StaffName string `gorm:"column:staff_name"`
		GoodsDesc string `gorm:"column:goods_desc"`
	}
	err := s.db.Table("biz_order o").
		Select("o.id, o.order_no, o.source, COALESCE(o.goods_desc, '') AS goods_desc, "+personNameExpr("u")+" AS staff_name").
		Joins("LEFT JOIN sys_user u ON u.user_id = o.staff_id AND u.deleted_at = 0").
		Where("o.id IN ? AND o.deleted_at = 0", orderIds).
		Scan(&rows).Error
	if err != nil {
		return metas
	}
	for _, r := range rows {
		metas[r.Id] = checkRecordMeta{OrderNo: r.OrderNo, Source: r.Source, StaffName: r.StaffName, GoodsDesc: r.GoodsDesc}
	}
	return metas
}
