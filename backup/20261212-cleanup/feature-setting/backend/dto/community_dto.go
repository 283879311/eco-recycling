package dto

import (
	"fmt"

	"github.com/gin-gonic/gin"

	"go-admin/app/biz/models"
	"go-admin/common/dto"
	common "go-admin/common/models"
)

// 站点类型枚举。数值口径对齐官方接口文档（分拣站列表 / 小区列表 /
// 根据经纬度获取分拣站 三处一致）：{2:分拣站; 3:回收站}。
// 1 是本系统自有的流动回收站，文档未定义，保留用于「移动回收车」场景。
const (
	// StationTypeMobile 流动回收站
	StationTypeMobile = 1
	// StationTypeSort 分拣站
	StationTypeSort = 2
	// StationTypeRecycle 回收站
	StationTypeRecycle = 3
)

// BizCommunitySearch 小区列表查询条件。
//
// search tag 决定 MakeCondition 拼出的 WHERE；未打 tag 的字段不参与过滤，
// 避免无意间开放查询维度。
type BizCommunitySearch struct {
	dto.Pagination `search:"-"`

	Name       string `form:"name" search:"type:icontains;column:name;table:biz_community"`
	Type       *int   `form:"type" search:"type:exact;column:type;table:biz_community"`
	Code       string `form:"code" search:"type:icontains;column:code;table:biz_community"`
	ProvinceId string `form:"provinceId" search:"type:exact;column:province_id;table:biz_community"`
	CityId     string `form:"cityId" search:"type:exact;column:city_id;table:biz_community"`
	CountyId   string `form:"countyId" search:"type:exact;column:county_id;table:biz_community"`
	TownId     string `form:"townId" search:"type:exact;column:town_id;table:biz_community"`
	Region     string `form:"region" search:"type:icontains;column:region;table:biz_community"`
	District   string `form:"district" search:"type:icontains;column:district;table:biz_community"`
	Status     *int   `form:"status" search:"type:exact;column:status;table:biz_community"`

	BizCommunityOrder
}

// BizCommunityOrder 排序字段单独成组
type BizCommunityOrder struct {
	CreatedAtOrder string `form:"createdAtOrder" search:"type:order;column:created_at;table:biz_community"`
}

func (m *BizCommunitySearch) GetNeedSearch() interface{} { return *m }

func (m *BizCommunitySearch) Bind(ctx *gin.Context) error {
	return ctx.ShouldBind(m)
}

// BizCommunityControl 新增与修改共用的请求体。
// 写入行由 ToModel 产出，模型本身不对外暴露，字段规则用 validate tag 声明。
type BizCommunityControl struct {
	Id           int      `json:"id" comment:"主键"`
	Name         string   `json:"name" comment:"站点名称" validate:"required"`
	Type         int      `json:"type" comment:"1流动回收站 2分拣站 3回收站"`
	Code         string   `json:"code" comment:"站点编号"`
	Points       *int     `json:"points" comment:"积分"`
	ProvinceId   string   `json:"provinceId" comment:"省份ID"`
	CityId       string   `json:"cityId" comment:"城市ID"`
	CountyId     string   `json:"countyId" comment:"区县ID"`
	TownId       string   `json:"townId" comment:"乡镇ID"`
	ProvinceName string   `json:"provinceName" comment:"省份名"`
	CityName     string   `json:"cityName" comment:"城市名"`
	CountyName   string   `json:"countyName" comment:"区县名"`
	TownName     string   `json:"townName" comment:"乡镇名"`
	Region       string   `json:"region" comment:"区域全称"`
	District     string   `json:"district" comment:"区县"`
	Address      string   `json:"address" comment:"详细地址"`
	Lng          *float64 `json:"lng" comment:"经度 GCJ-02"`
	Lat          *float64 `json:"lat" comment:"纬度 GCJ-02"`
	ContactName  string   `json:"contactName" comment:"联系人"`
	ContactPhone string   `json:"contactPhone" comment:"联系电话"`
	Status       *int     `json:"status" comment:"1启用 0停用；不传表示不变"`
	Remark       string   `json:"remark" comment:"备注"`
}

func (s *BizCommunityControl) Bind(ctx *gin.Context) error {
	return ctx.ShouldBind(s)
}

// ToModel 构造待写入行。CreateBy / UpdateBy 由 actions 之后统一注入，此处不设。
func (s *BizCommunityControl) ToModel() (*models.BizCommunity, error) {
	// 新增时未传 status 就落 1（启用）；指针保留「传了 0」与「没传」的区别，
	// 否则停用（0）会被 GORM 当成零值跳过。
	status := s.Status
	if status == nil {
		enabled := 1
		status = &enabled
	}
	// 类型归一化：0 与非法值都不接受。
	//
	// 枚举对齐官方接口文档：{2:分拣站; 3:回收站}；1 是本系统自有的流动回收站。
	// 前端未传 type（0）时默认落 3（回收站）——回收站是清运主流程的落点，
	// 分拣站是下游，流动回收站是补充，默认取最常用的一种。
	stationType := s.Type
	if stationType == 0 {
		stationType = StationTypeRecycle
	}
	if stationType != StationTypeMobile && stationType != StationTypeSort && stationType != StationTypeRecycle {
		return nil, fmt.Errorf("站点类型 %d 非法，可选值：%d 流动回收站 / %d 分拣站 / %d 回收站",
			stationType, StationTypeMobile, StationTypeSort, StationTypeRecycle)
	}
	return &models.BizCommunity{
		Model:        common.Model{Id: s.Id},
		Name:         s.Name,
		Type:         stationType,
		Code:         s.Code,
		Points:       s.Points,
		ProvinceId:   s.ProvinceId,
		CityId:       s.CityId,
		CountyId:     s.CountyId,
		TownId:       s.TownId,
		ProvinceName: s.ProvinceName,
		CityName:     s.CityName,
		CountyName:   s.CountyName,
		TownName:     s.TownName,
		Region:       s.Region,
		District:     s.District,
		Address:      s.Address,
		Lng:          s.Lng,
		Lat:          s.Lat,
		ContactName:  s.ContactName,
		ContactPhone: s.ContactPhone,
		Status:       status,
		Remark:       s.Remark,
	}, nil
}

// BizCommunityById 详情与删除共用，支持单个 id 与批量 ids。
// Bind / GetId 由内嵌的 dto.ObjectById 提供，不重复实现。
type BizCommunityById struct {
	dto.ObjectById
}

// BizCommunityOption 录单页下拉项：只取启用的小区，字段压到最小。
type BizCommunityOption struct {
	Id       int      `json:"id"`
	Name     string   `json:"name"`
	District string   `json:"district"`
	Address  string   `json:"address"`
	Lng      *float64 `json:"lng"`
	Lat      *float64 `json:"lat"`
}
