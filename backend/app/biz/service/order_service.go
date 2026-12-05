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
var ErrNotFound = errors.New("订单不存在")

// OrderService 作业单查询/录单业务（不含状态流转，流转在 ClockService）
type OrderService struct {
	db *gorm.DB
}

func NewOrderService(db *gorm.DB) *OrderService { return &OrderService{db: db} }

// genOrderNo 生成作业单号 GD+yyyyMMddHH+4位序号（每小时从 0001 起）。
// 序号存独立表 biz_order_no_seq，按小时原子自增，与 biz_order 解耦：
// 删除订单不回退序号，单号永不复用；uk_order_no 仍作唯一兜底。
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

// CreateByAdmin 后台录单（初始状态 10）
func (s *OrderService) CreateByAdmin(driverId int64, source int, planAddress *string,
	planLng, planLat *float64, appointTime *time.Time, goodsDesc, remark *string, images []string,
	totalWeight *float64, status int, createBy int64) (*models.BizOrder, error) {
	uid := createBy
	if uid == 0 {
		uid = 1
	}
	// 后台录单未填收运时间时，默认当前时间落库。
	if appointTime == nil {
		t := now()
		appointTime = &t
	}
	o := &models.BizOrder{
		DriverId:    driverId,
		Status:      status,
		Source:      source,
		PlanAddress: planAddress,
		PlanLng:     planLng,
		PlanLat:     planLat,
		AppointTime: appointTime,
		GoodsDesc:   goodsDesc,
		TotalWeight: totalWeight,
		Remark:      remark,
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

// ListByDriver 司机端作业单列表（强制 driver_id 过滤）
func (s *OrderService) ListByDriver(driverId int64, req dto.OrderListReq) ([]models.BizOrder, int64, error) {
	q := s.db.Model(&models.BizOrder{}).Where("driver_id = ? AND deleted_at = 0", driverId)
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

// GetDetail 作业单详情（含装车点位+货物清单+回场记录）
func (s *OrderService) GetDetail(driverId, orderId int64) (*models.BizOrder, []models.BizOrderLoadRecord, *models.BizOrderSettleRecord, error) {
	var order models.BizOrder
	if err := s.db.Where("id = ? AND driver_id = ? AND deleted_at = 0", orderId, driverId).First(&order).Error; err != nil {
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

// CurrentActive 查询司机当前作业中趟次（无则返回 ErrNotFound）
func (s *OrderService) CurrentActive(driverId int64) (*models.BizOrder, error) {
	var o models.BizOrder
	err := s.db.Where("driver_id = ? AND status = ? AND deleted_at = 0", driverId, models.OrderStatusActive).
		Order("created_at DESC").First(&o).Error
	if err != nil {
		return nil, err
	}
	return &o, nil
}

// CheckRecords 我的打卡记录（装车含货物+归属单号；回场含总重）
func (s *OrderService) CheckRecords(driverId int64, typ string, page, size int) ([]models.BizOrderLoadRecord, []models.BizOrderSettleRecord, error) {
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
			Where("o.driver_id = ? AND l.deleted_at = 0", driverId).
			Order("l.server_time DESC").Offset((page - 1) * size).Limit(size).
			Scan(&loads).Error
		if err != nil {
			return nil, nil, err
		}
		for i := range loads {
			var goods []models.BizRecordGoods
			s.db.Where("record_type = ? AND record_id = ? AND deleted_at = 0", models.RecordTypeLoad, loads[i].Id).Find(&goods)
			loads[i].GoodsList = goods
			var o models.BizOrder
			s.db.Select("source").Where("id = ?", loads[i].OrderId).First(&o)
			loads[i].SelfBuilt = o.Source == models.SourceSelfBuilt
		}
	}
	if typ == "" || typ == "settle" {
		err := s.db.Table("biz_order_settle_record s").
			Select("s.*, o.order_no").
			Joins("JOIN biz_order o ON o.id = s.order_id").
			Where("o.driver_id = ? AND s.deleted_at = 0", driverId).
			Order("s.server_time DESC").Offset((page - 1) * size).Limit(size).
			Scan(&settles).Error
		if err != nil {
			return nil, nil, err
		}
	}
	return loads, settles, nil
}
