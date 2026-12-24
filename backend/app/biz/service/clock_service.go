package service

import (
	"errors"
	"fmt"

	"github.com/shopspring/decimal"
	"go-admin/app/biz/dto"
	"go-admin/app/biz/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// 业务错误码（与协议 5.3 对照）
const (
	CodeGoodsListRequired     = "GOODS_LIST_REQUIRED"
	CodeActiveTripExists      = "ACTIVE_TRIP_EXISTS"
	CodeOrderStatusInvalid    = "ORDER_STATUS_INVALID"
	CodeEmptyTripCannotSettle = "EMPTY_TRIP_CANNOT_SETTLE"
	CodeWeightInvalid         = "WEIGHT_INVALID"
	CodeNotFound              = "NOT_FOUND"
	CodeStationInvalid        = "STATION_INVALID"
	// CodeOrderOutOfScope 单据不在操作人的站点范围内（回收站长越权访问）
	CodeOrderOutOfScope = "ORDER_OUT_OF_SCOPE"
)

// BizError 带业务 code 的错误，apis 层据此映射 HTTP（部分场景 409）
type BizError struct {
	Code string
	Msg  string
}

func (e *BizError) Error() string { return e.Code + ": " + e.Msg }

func bizErr(code, msg string) *BizError { return &BizError{Code: code, Msg: msg} }

// ClockService 打卡状态机（装车 Load / 回场 Settle），全部在单事务内完成
type ClockService struct {
	db *gorm.DB
}

func NewClockService(db *gorm.DB) *ClockService { return &ClockService{db: db} }

// Load 装车打卡（3.5）：
// - 无 orderId：行锁查当前回收中趟次，无则自动建 source=4 单
// - 有 orderId：校验状态 10/20
// - 写点位记录 + 货物明细，point_seq = MAX+1
// - 首次打卡触发 10→20
func (s *ClockService) Load(staffId int64, req *dto.LoadReq) (*dto.LoadResp, error) {
	return s.LoadWithSource(staffId, req, models.DataSourceStaff)
}

// ensureOrderVehicle 为回收单选定/确认车辆。
//
//   - 订单还没有车辆快照（自建新单或历史在途单）：必须从本次请求里选一辆启用中的车，
//     并把车牌/自重快照写回订单（车牌/自重以后端回查为准，不采信客户端）；
//   - 订单已有车辆快照：请求可以不传车辆；传了必须与订单一致，防止同一趟中途换车。
func ensureOrderVehicle(tx *gorm.DB, order *models.BizOrder, vehicleId *int64) error {
	if order.VehicleId != nil {
		if vehicleId != nil && *vehicleId > 0 && int64(*vehicleId) != *order.VehicleId {
			return bizErr(CodeVehicleRule, "当前回收单已选择车辆，不能更换")
		}
		return nil
	}
	vehicle, err := resolveEnabledVehicle(tx, vehicleId)
	if err != nil {
		return err
	}
	vid := int64(vehicle.Id)
	plate := vehicle.PlateNo
	tare := vehicle.TareWeight.InexactFloat64()
	if err := tx.Model(&models.BizOrder{}).Where("id = ?", order.Id).Updates(map[string]interface{}{
		"vehicle_id": vid, "plate_no_snapshot": plate, "tare_weight_snapshot": tare,
	}).Error; err != nil {
		return err
	}
	order.VehicleId = &vid
	order.PlateNoSnapshot = &plate
	order.TareWeightSnapshot = &tare
	return nil
}

// LoadWithSource 与 Load 共用同一状态机，仅数据来源不同（后台补录传 DataSourceAdmin）。
func (s *ClockService) LoadWithSource(staffId int64, req *dto.LoadReq, dataSource int) (*dto.LoadResp, error) {
	// 前置校验：货物清单至少一项、每项品名非空
	if len(req.GoodsList) == 0 {
		return nil, bizErr(CodeGoodsListRequired, "货物清单至少一项")
	}
	for _, g := range req.GoodsList {
		if g.GoodsName == "" {
			return nil, bizErr(CodeGoodsListRequired, "货物品名不能为空")
		}
	}

	var resp *dto.LoadResp
	err := s.db.Transaction(func(tx *gorm.DB) error {
		var order models.BizOrder
		var err error

		if req.OrderId != nil && *req.OrderId > 0 {
			// 指定单据：行锁加载，校验归属与状态
			err = tx.Clauses(clause.Locking{Strength: "UPDATE"}).
				Where("id = ? AND staff_id = ? AND deleted_at = 0", *req.OrderId, staffId).
				First(&order).Error
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return bizErr(CodeNotFound, "回收单不存在或不属于当前回收人员")
			}
			if err != nil {
				return err
			}
			if order.Status != models.OrderStatusPending && order.Status != models.OrderStatusActive {
				return bizErr(CodeActiveTripExists, "回收单状态不允许装车打卡")
			}
			if err := ensureOrderVehicle(tx, &order, req.VehicleId); err != nil {
				return err
			}
		} else {
			// 无 orderId：行锁查当前回收中趟次（同一回收人员并发打卡在此串行化）
			err = tx.Clauses(clause.Locking{Strength: "UPDATE"}).
				Where("staff_id = ? AND status = ? AND deleted_at = 0", staffId, models.OrderStatusActive).
				Order("created_at DESC").First(&order).Error
			if errors.Is(err, gorm.ErrRecordNotFound) {
				// 无回收中趟次 → 自动建回收人员自建单 source=4；
				// 装车必须选车：先校验启用中的车辆，再写订单与车辆快照。
				vehicle, verr := resolveEnabledVehicle(tx, req.VehicleId)
				if verr != nil {
					return verr
				}
				no, genErr := genOrderNo(tx)
				if genErr != nil {
					return genErr
				}
				goodsDesc := joinGoodsNames(req.GoodsList)
				vid := int64(vehicle.Id)
				plate := vehicle.PlateNo
				tare := vehicle.TareWeight.InexactFloat64()
				order = models.BizOrder{
					OrderNo:            no,
					StaffId:            staffId,
					Status:             models.OrderStatusActive,
					Source:             models.SourceSelfBuilt,
					VehicleId:          &vid,
					PlateNoSnapshot:    &plate,
					TareWeightSnapshot: &tare,
					PlanAddress:        req.Address,
					PlanLng:            req.Lng,
					PlanLat:            req.Lat,
					GoodsDesc:          &goodsDesc,
					Remark:             req.Remark,
				}
				if err := tx.Create(&order).Error; err != nil {
					// 唯一索引/并发兜底：建单失败则重查一次
					qErr := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
						Where("staff_id = ? AND status = ? AND deleted_at = 0", staffId, models.OrderStatusActive).
						First(&order).Error
					if qErr != nil {
						return err
					}
					// 并发建单被另一个请求抢先：校验既有趟次的车辆是否与本次请求一致
					if ve := ensureOrderVehicle(tx, &order, req.VehicleId); ve != nil {
						return ve
					}
				}
			} else if err != nil {
				return err
			} else {
				// 已有回收中趟次：校验/补齐车辆快照（历史在途单可在此补选）
				if err := ensureOrderVehicle(tx, &order, req.VehicleId); err != nil {
					return err
				}
			}
		}

		// point_seq = 当前 MAX + 1
		var maxSeq int
		tx.Model(&models.BizOrderLoadRecord{}).
			Where("order_id = ? AND deleted_at = 0", order.Id).
			Select("COALESCE(MAX(point_seq), 0)").Scan(&maxSeq)

		// 选中的附近站点：按 id 回查，站点名以库里的为准，不采信客户端传值。
		var stationId *int64
		var stationName *string
		if req.StationId != nil && *req.StationId > 0 {
			var station models.BizCommunity
			if err := tx.Where("id = ? AND deleted_at = 0", *req.StationId).First(&station).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return bizErr(CodeStationInvalid, "所选站点不存在")
				}
				return err
			}
			name := station.Name
			stationId = req.StationId
			stationName = &name
		}

		record := models.BizOrderLoadRecord{
			OrderId:     int64(order.Id),
			PointSeq:    maxSeq + 1,
			Photos:      models.StringList(req.Photos),
			Lng:         req.Lng,
			Lat:         req.Lat,
			Accuracy:    req.Accuracy,
			Address:     req.Address,
			District:    req.District,
			Adcode:      req.Adcode,
			ClientTime:  req.ClientTime,
			ServerTime:  now(),
			DataSource:  dataSource,
			Remark:      req.Remark,
			StationId:   stationId,
			StationName: stationName,
		}
		if err := tx.Create(&record).Error; err != nil {
			return err
		}

		// 写货物明细（record_type=1 装车）
		for _, g := range req.GoodsList {
			goods := models.BizRecordGoods{
				RecordType: models.RecordTypeLoad,
				RecordId:   int64(record.Id),
				GoodsName:  g.GoodsName,
				CategoryId: g.CategoryId,
			}
			if err := tx.Create(&goods).Error; err != nil {
				return err
			}
		}

		// 回收单还没有区域归属时，用本次（或首个）打卡站点的区域补上；
		// 已有归属则不动——后台录单时按计划站点定的区域是真意图，不被现场改掉。
		if err := fillOrderRegion(tx, int64(order.Id)); err != nil {
			return err
		}

		// 首次打卡 10→20
		if order.Status == models.OrderStatusPending {
			if err := tx.Model(&models.BizOrder{}).Where("id = ?", order.Id).
				Update("status", models.OrderStatusActive).Error; err != nil {
				return err
			}
			order.Status = models.OrderStatusActive
		}

		resp = &dto.LoadResp{OrderId: int64(order.Id), PointSeq: record.PointSeq, Status: order.Status}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// Settle 回场结算（3.6）：
// - 状态必须 20（否则 ORDER_STATUS_INVALID，apis 层返回 409）
// - ≥1 条装车记录（空趟拒绝）
// - total_weight 必填且 > 0（"0.000" 拒绝）
// - stationId 选填：传了必须是启用中的分拣站（type=2），没传则单据仍置完成、分拣站留空
// - 写 settle 记录 + 状态 20→30 + 主表 total_weight 同步
func (s *ClockService) Settle(staffId, orderId int64, req *dto.SettleReq) (*dto.SettleResp, error) {
	return s.SettleWithSource(staffId, orderId, req, models.DataSourceStaff)
}

// SettleWithSource 与 Settle 共用同一状态机，仅数据来源不同（后台补录传 DataSourceAdmin）。
func (s *ClockService) SettleWithSource(staffId, orderId int64, req *dto.SettleReq, dataSource int) (*dto.SettleResp, error) {
	// 前置重量校验：录入的是整车总毛重；净重需在事务内按车辆自重计算。
	gross := req.GrossWeight.Round(3)
	if gross.LessThanOrEqual(decimal.Zero) {
		return nil, bizErr(CodeWeightInvalid, "整车总毛重必须大于 0")
	}
	if gross.GreaterThan(decimal.NewFromInt(999999)) {
		return nil, bizErr(CodeWeightInvalid, "总毛重无效（0-999999 kg）")
	}

	var resp *dto.SettleResp
	err := s.db.Transaction(func(tx *gorm.DB) error {
		var order models.BizOrder
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ? AND staff_id = ? AND deleted_at = 0", orderId, staffId).
			First(&order).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return bizErr(CodeNotFound, "回收单不存在或不属于当前回收人员")
			}
			return err
		}

		// 状态校验：必须回收中 20
		if order.Status != models.OrderStatusActive {
			return bizErr(CodeOrderStatusInvalid, fmt.Sprintf("结算要求状态 20，当前 %d", order.Status))
		}

		// 空趟校验：至少 1 条装车记录
		var loadCount int64
		if err := tx.Model(&models.BizOrderLoadRecord{}).
			Where("order_id = ? AND deleted_at = 0", orderId).Count(&loadCount).Error; err != nil {
			return err
		}
		if loadCount == 0 {
			return bizErr(CodeEmptyTripCannotSettle, "无装车记录，空趟不可结算")
		}

		// 唯一键兜底：同单已有 settle 记录则拒绝（重复结算）
		var exists int64
		tx.Model(&models.BizOrderSettleRecord{}).
			Where("order_id = ? AND deleted_at = 0", orderId).Count(&exists)
		if exists > 0 {
			return bizErr(CodeOrderStatusInvalid, "该回收单已结算")
		}

		// 结算前再次校验车辆：必须有效且启用（不采信客户端传来的车牌/自重）。
		vehicle, verr := resolveEnabledVehicle(tx, order.VehicleId)
		if verr != nil {
			return verr
		}
		tare := vehicle.TareWeight
		net := gross.Sub(tare)
		if net.LessThanOrEqual(decimal.Zero) {
			return bizErr(CodeWeightInvalid, "总毛重必须大于车辆自重")
		}
		vid := int64(vehicle.Id)
		plate := vehicle.PlateNo

		// 回场分拣站（选填）：传了就必须是启用中的 type=2 站点，站点名以库里为准。
		// 回收人员未回到分拣站时可以不传，回收单照常结单，分拣站留空等后台补录。
		var stationId *int64
		var stationName *string
		if req.StationId != nil && *req.StationId > 0 {
			var station models.BizCommunity
			if err := tx.Where("id = ? AND deleted_at = 0", *req.StationId).First(&station).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return bizErr(CodeStationInvalid, "所选回场站点不存在")
				}
				return err
			}
			if station.Type != 2 {
				return bizErr(CodeStationInvalid, "回场站点必须是分拣站")
			}
			if station.Status == nil || *station.Status != 1 {
				return bizErr(CodeStationInvalid, "所选回场分拣站已停用")
			}
			name := station.Name
			stationId = req.StationId
			stationName = &name
		}

		settle := models.BizOrderSettleRecord{
			OrderId:     orderId,
			Photos:      models.StringList(req.Photos),
			Lng:         req.Lng,
			Lat:         req.Lat,
			Accuracy:    req.Accuracy,
			Address:     req.Address,
			District:    req.District,
			Adcode:      req.Adcode,
			TotalWeight: net,
			ClientTime:  req.ClientTime,
			ServerTime:  now(),
			DataSource:  dataSource,
			Remark:      req.Remark,
			StationId:   stationId,
			StationName: stationName,
			VehicleId:   &vid,
			PlateNo:     &plate,
			TareWeight:  decimal.NewNullDecimal(tare),
			GrossWeight: decimal.NewNullDecimal(gross),
			NetWeight:   decimal.NewNullDecimal(net),
		}
		if err := tx.Create(&settle).Error; err != nil {
			return err
		}
		// 主表同步：total_weight 存净重（看板/统计按 total_weight 汇总），
		// 同时落总毛重与净重，订单列表/回溯按四项口径展示。
		tareFloat := tare.InexactFloat64()
		if err := tx.Model(&models.BizOrder{}).Where("id = ?", orderId).
			Updates(map[string]interface{}{
				"status":               models.OrderStatusSettled,
				"total_weight":         net,
				"gross_weight":         gross.InexactFloat64(),
				"net_weight":           net.InexactFloat64(),
				"vehicle_id":           vid,
				"plate_no_snapshot":    plate,
				"tare_weight_snapshot": tareFloat,
			}).Error; err != nil {
			return err
		}

		resp = &dto.SettleResp{OrderId: orderId, Status: models.OrderStatusSettled}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// Cancel 后台取消（空趟走此路径）
func (s *ClockService) Cancel(orderId int64) error {
	return s.db.Model(&models.BizOrder{}).
		Where("id = ? AND status IN ?", orderId, []int{models.OrderStatusPending, models.OrderStatusActive}).
		Update("status", models.OrderStatusCancelled).Error
}

func joinGoodsNames(items []dto.GoodsItem) string {
	s := ""
	for i, g := range items {
		if i > 0 {
			s += "、"
		}
		s += g.GoodsName
	}
	return s
}
