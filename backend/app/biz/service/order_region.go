package service

import (
	"errors"
	"strings"

	"gorm.io/gorm"

	"go-admin/app/biz/models"
)

// orderRegion 回收单的区域归属，对应 biz_order 上那 5 个冗余列。
// 存的是 biz_region.id 的字符串形式，与 biz_community.county_id/town_id 同口径：
// 用 varchar 是为了 JOIN 时不用做类型转换（CAST 会引发排序规则冲突）。
type orderRegion struct {
	ProvinceId string
	CityId     string
	CountyId   string
	TownId     string
	RegionName string
}

// filled 是否真的定位到了区县/乡镇。
// 没定位到就不该覆盖已有值——站点档案区域为空是数据质量问题，不能因此把回收单的区域清成 NULL。
func (r orderRegion) filled() bool { return r.CountyId != "" || r.TownId != "" }

// regionOfStation 按站点 id 取区域归属。站点不存在、已删或无区域时 ok=false。
func regionOfStation(tx *gorm.DB, stationId int64) (orderRegion, bool, error) {
	if stationId <= 0 {
		return orderRegion{}, false, nil
	}
	var c models.BizCommunity
	if err := tx.Where("id = ? AND deleted_at = 0", stationId).First(&c).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return orderRegion{}, false, nil
		}
		return orderRegion{}, false, err
	}
	r := orderRegion{
		ProvinceId: strings.TrimSpace(c.ProvinceId),
		CityId:     strings.TrimSpace(c.CityId),
		CountyId:   strings.TrimSpace(c.CountyId),
		TownId:     strings.TrimSpace(c.TownId),
		RegionName: strings.TrimSpace(c.Region),
	}
	// region 冗余列没维护时，用四段名拼一个，保证列表上「收货区域」不是空的
	if r.RegionName == "" {
		r.RegionName = strings.TrimSpace(c.ProvinceName + c.CityName + c.CountyName + c.TownName)
	}
	return r, r.filled(), nil
}

// resolveOrderRegion 决定回收单归哪个区域，优先级：
//  1. 该单第一个现场点位（point_seq 最小）所选的站点区域——实际收运发生地，最准；
//  2. 该单没有任何站点时，回退到回收人员直绑站点（取 station_id 最小的启用绑定）——
//     纯外勤自建单没有站点，只能按服务范围推断。
func resolveOrderRegion(tx *gorm.DB, orderId int64) (orderRegion, bool, error) {
	var stationId int64
	if err := tx.Raw(`SELECT station_id FROM biz_order_load_record
		WHERE order_id = ? AND deleted_at = 0 AND station_id IS NOT NULL
		ORDER BY point_seq ASC, id ASC LIMIT 1`, orderId).Scan(&stationId).Error; err != nil {
		return orderRegion{}, false, err
	}
	if r, ok, err := regionOfStation(tx, stationId); err != nil || ok {
		return r, ok, err
	}

	var staffId int64
	if err := tx.Raw("SELECT staff_id FROM biz_order WHERE id = ?", orderId).Scan(&staffId).Error; err != nil {
		return orderRegion{}, false, err
	}
	if staffId <= 0 {
		return orderRegion{}, false, nil
	}
	var bindStationId int64
	if err := tx.Raw(`SELECT COALESCE(MIN(station_id), 0) FROM biz_staff_station
		WHERE user_id = ? AND deleted_at = 0 AND status = 1`, staffId).Scan(&bindStationId).Error; err != nil {
		return orderRegion{}, false, err
	}
	return regionOfStation(tx, bindStationId)
}

// refreshOrderRegion 重算并写回回收单区域（后台录单 / 改单后调用：站点变了区域要跟着变）。
// 解析不出区域时不动原值，避免把已经填好的归属清空。
func refreshOrderRegion(tx *gorm.DB, orderId int64) error {
	r, ok, err := resolveOrderRegion(tx, orderId)
	if err != nil || !ok {
		return err
	}
	return tx.Model(&models.BizOrder{}).Where("id = ?", orderId).Updates(map[string]interface{}{
		"province_id": r.ProvinceId,
		"city_id":     r.CityId,
		"county_id":   r.CountyId,
		"town_id":     r.TownId,
		"region_name": r.RegionName,
	}).Error
}

// fillOrderRegion 只补空：回收人员打卡时如果这张单还没有区域归属就补上，已有则不动。
// 为什么不像后台那样强制重算：后台录单时按计划站点定的归属是「调度意图」，
// 不该被回收人员在现场临时选的站点改掉；反过来，自建单 / 老单缺归属时要能补上。
func fillOrderRegion(tx *gorm.DB, orderId int64) error {
	var cur struct {
		CountyId string
		TownId   string
	}
	if err := tx.Raw(`SELECT IFNULL(county_id, '') AS county_id, IFNULL(town_id, '') AS town_id
		FROM biz_order WHERE id = ?`, orderId).Scan(&cur).Error; err != nil {
		return err
	}
	if cur.CountyId != "" || cur.TownId != "" {
		return nil
	}
	return refreshOrderRegion(tx, orderId)
}
