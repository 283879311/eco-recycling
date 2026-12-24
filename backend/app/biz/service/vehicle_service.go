package service

import (
	"errors"
	"mime/multipart"
	"strings"
	"unicode/utf8"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"

	"go-admin/app/biz/dto"
	"go-admin/app/biz/models"
)

// 车辆业务码。小程序/后台按消息文案展示。
const (
	CodeVehicleRule       = "VEHICLE_RULE"
	VehiclePhotoMaxCount  = 2
	VehiclePhotoMaxBytes  = 500 * 1024
	vehicleTareWeightMax  = 999999
	vehiclePlateMaxRunes  = 32
	vehicleRemarkMaxRunes = 255
)

// VehicleService 车辆档案：只增不改。
//
// 所有通过审核的回收员与后台都走同一套校验；新增后车牌、自重、照片不可修改，
// 只能停用/启用，或删除未被回收单引用的车辆。
type VehicleService struct {
	db *gorm.DB
}

func NewVehicleService(db *gorm.DB) *VehicleService { return &VehicleService{db: db} }

// List 后台车辆列表（含停用车辆）。
func (s *VehicleService) List(req *dto.VehicleSearchReq) ([]dto.VehicleItem, int64, error) {
	q := s.db.Model(&models.BizVehicle{}).Where("deleted_at = 0")
	if kw := strings.TrimSpace(req.PlateNo); kw != "" {
		q = q.Where("plate_no LIKE ?", "%"+kw+"%")
	}
	if req.Status != nil {
		q = q.Where("status = ?", *req.Status)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	page, size := req.GetPageIndex(), req.GetPageSize()
	if size > 100 {
		size = 100
	}
	var rows []models.BizVehicle
	if err := q.Order("created_at DESC, id DESC").Offset((page - 1) * size).Limit(size).Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	out := make([]dto.VehicleItem, 0, len(rows))
	for i := range rows {
		out = append(out, vehicleItemOf(rows[i]))
	}
	return out, total, nil
}

// Options 启用中的车辆下拉选项（后台录单 / 小程序选车）。
func (s *VehicleService) Options() ([]dto.VehicleOption, error) {
	rows := make([]models.BizVehicle, 0)
	if err := s.db.Where("deleted_at = 0 AND status = ?", models.VehicleStatusEnabled).
		Order("plate_no ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]dto.VehicleOption, 0, len(rows))
	for i := range rows {
		out = append(out, dto.VehicleOption{
			Id:         rows[i].Id,
			PlateNo:    rows[i].PlateNo,
			TareWeight: rows[i].TareWeight,
			Photos:     copyVehiclePhotos(rows[i].Photos),
		})
	}
	return out, nil
}

// CreateVehicle 新增车辆。车牌规范化后唯一，重复车牌拒绝。
func (s *VehicleService) CreateVehicle(req *dto.VehicleCreateReq, operatorId int) (*dto.VehicleItem, error) {
	plate, err := normalizeVehiclePlate(req.PlateNo)
	if err != nil {
		return nil, err
	}
	tare := req.TareWeight.Round(3)
	if tare.LessThanOrEqual(decimal.Zero) {
		return nil, bizErr(CodeVehicleRule, "车辆自重必须大于 0")
	}
	if tare.GreaterThan(decimal.NewFromInt(vehicleTareWeightMax)) {
		return nil, bizErr(CodeVehicleRule, "车辆自重无效（0-999999 kg）")
	}
	photos, err := normalizeVehiclePhotos(req.Photos)
	if err != nil {
		return nil, err
	}
	remark := strings.TrimSpace(req.Remark)
	if utf8.RuneCountInString(remark) > vehicleRemarkMaxRunes {
		return nil, bizErr(CodeVehicleRule, "备注最长 255 个字符")
	}

	var dup int64
	if err := s.db.Model(&models.BizVehicle{}).
		Where("plate_no = ? AND deleted_at = 0", plate).Count(&dup).Error; err != nil {
		return nil, err
	}
	if dup > 0 {
		return nil, bizErr(CodeVehicleRule, "车牌号已存在："+plate)
	}

	v := models.BizVehicle{
		PlateNo:    plate,
		TareWeight: tare,
		Photos:     models.StringList(photos),
		Status:     models.VehicleStatusEnabled,
		Remark:     remark,
	}
	v.SetCreateBy(operatorId)
	v.SetUpdateBy(operatorId)
	if err := s.db.Create(&v).Error; err != nil {
		if isDuplicateKey(err) {
			return nil, bizErr(CodeVehicleRule, "车牌号已存在："+plate)
		}
		return nil, err
	}
	item := vehicleItemOf(v)
	return &item, nil
}

// UpdateStatus 启用/停用车辆。
func (s *VehicleService) UpdateStatus(id, status, operatorId int) error {
	if status != models.VehicleStatusEnabled && status != models.VehicleStatusDisabled {
		return bizErr(CodeVehicleRule, "车辆状态只能是启用或停用")
	}
	var v models.BizVehicle
	if err := s.db.Where("id = ? AND deleted_at = 0", id).First(&v).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return bizErr(CodeVehicleRule, "车辆不存在或已被删除")
		}
		return err
	}
	if v.Status == status {
		return nil
	}
	return s.db.Model(&models.BizVehicle{}).Where("id = ? AND deleted_at = 0", id).
		Updates(map[string]interface{}{"status": status, "update_by": operatorId}).Error
}

// DeleteVehicle 删除未被任何回收单/结算记录引用的车辆（软删，释放车牌唯一键）。
func (s *VehicleService) DeleteVehicle(id int, operatorId int) error {
	var v models.BizVehicle
	if err := s.db.Where("id = ? AND deleted_at = 0", id).First(&v).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return bizErr(CodeVehicleRule, "车辆不存在或已被删除")
		}
		return err
	}
	var orderRefs, settleRefs int64
	if err := s.db.Unscoped().Model(&models.BizOrder{}).Where("vehicle_id = ?", id).Count(&orderRefs).Error; err != nil {
		return err
	}
	if err := s.db.Unscoped().Model(&models.BizOrderSettleRecord{}).Where("vehicle_id = ?", id).Count(&settleRefs).Error; err != nil {
		return err
	}
	if orderRefs+settleRefs > 0 {
		return bizErr(CodeVehicleRule, "该车辆已被回收单引用，不能删除，可改为停用")
	}
	if operatorId > 0 {
		if err := s.db.Model(&models.BizVehicle{}).Where("id = ?", id).Update("update_by", operatorId).Error; err != nil {
			return err
		}
	}
	return s.db.Delete(&models.BizVehicle{}, id).Error
}

// resolveEnabledVehicle 校验并取启用中的车辆（录单/编辑/装车共用）。
// vehicleId 为空按「请选择车辆」拒绝；强调不采信客户端传来的车牌/自重，一律回查。
func resolveEnabledVehicle(db *gorm.DB, vehicleId *int64) (*models.BizVehicle, error) {
	if vehicleId == nil || *vehicleId <= 0 {
		return nil, bizErr(CodeVehicleRule, "请选择车辆")
	}
	var v models.BizVehicle
	if err := db.Where("id = ? AND deleted_at = 0", *vehicleId).First(&v).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, bizErr(CodeVehicleRule, "所选车辆不存在，请重新选择")
		}
		return nil, err
	}
	if v.Status != models.VehicleStatusEnabled {
		return nil, bizErr(CodeVehicleRule, "所选车辆已停用，请重新选择")
	}
	return &v, nil
}

// ValidateVehicleUploadFiles 后端硬校验车辆照片：最多 2 张、单张 ≤ 500KB。
func ValidateVehicleUploadFiles(files []*multipart.FileHeader) error {
	if len(files) == 0 {
		return bizErr(CodeVehicleRule, "图片不能为空")
	}
	if len(files) > VehiclePhotoMaxCount {
		return bizErr(CodeVehicleRule, "车辆照片最多 2 张")
	}
	for _, f := range files {
		if f.Size > VehiclePhotoMaxBytes {
			return bizErr(CodeVehicleRule, "车辆照片不能超过 500KB")
		}
	}
	return nil
}

func normalizeVehiclePlate(raw string) (string, error) {
	plate := strings.ToUpper(strings.TrimSpace(raw))
	if plate == "" {
		return "", bizErr(CodeVehicleRule, "请填写车牌号")
	}
	if utf8.RuneCountInString(plate) > vehiclePlateMaxRunes {
		return "", bizErr(CodeVehicleRule, "车牌号最长 32 个字符")
	}
	for _, r := range plate {
		if r < 0x20 || r == 0x7f {
			return "", bizErr(CodeVehicleRule, "车牌号不能包含控制字符")
		}
	}
	return plate, nil
}

func normalizeVehiclePhotos(raw []string) ([]string, error) {
	photos := make([]string, 0, len(raw))
	for _, p := range raw {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if len(p) > 512 {
			return nil, bizErr(CodeVehicleRule, "车辆照片地址过长")
		}
		photos = append(photos, p)
	}
	if len(photos) > VehiclePhotoMaxCount {
		return nil, bizErr(CodeVehicleRule, "车辆照片最多 2 张")
	}
	return photos, nil
}

func copyVehiclePhotos(src models.StringList) []string {
	out := make([]string, 0, len(src))
	return append(out, src...)
}

func vehicleItemOf(v models.BizVehicle) dto.VehicleItem {
	return dto.VehicleItem{
		Id:         v.Id,
		PlateNo:    v.PlateNo,
		TareWeight: v.TareWeight,
		Photos:     copyVehiclePhotos(v.Photos),
		Status:     v.Status,
		Remark:     v.Remark,
		CreatedAt:  v.CreatedAt,
		UpdatedAt:  v.UpdatedAt,
	}
}
