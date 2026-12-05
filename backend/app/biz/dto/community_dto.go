package dto

import (
	"fmt"
	"strconv"
	"strings"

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
	Id   int    `json:"id"`
	Name string `json:"name"`
	// Type 站点类型：1 流动回收站 / 2 分拣站 / 3 回收站。
	// 回场结算只允许选分拣站，前端据此过滤下拉。
	Type     int      `json:"type"`
	District string   `json:"district"`
	Address  string   `json:"address"`
	Lng      *float64 `json:"lng"`
	Lat      *float64 `json:"lat"`
}

// NearbyDefaultDistance 附近站点查询的默认半径（米）。
// 取值与官方接口文档（/address/get_station_by_latlng）一致：distance 不传时按 5000 米。
const NearbyDefaultDistance = 5000.0

// NearbyStationReq 按经纬度查附近站点的入参。
//
// 参数名与官方接口文档完全一致：latitude / longitude / distance 三者在文档里都是 String，
// distance 可选、缺省 5000 米。本项目的接口按 REST 约定用 query 传参，query 的值天然
// 是字符串，语义与文档等价，因此这里保持 string 而不是 float。
type NearbyStationReq struct {
	Latitude  string `form:"latitude" json:"latitude" comment:"纬度"`
	Longitude string `form:"longitude" json:"longitude" comment:"经度"`
	Distance  string `form:"distance" json:"distance" comment:"范围，单位米，默认5000"`
}

// Parse 解析入参为纬度 / 经度 / 半径（米）。
// 纬度、经度必填且要落在合法区间；distance 为空取默认 5000 米，非法值直接报错。
func (r *NearbyStationReq) Parse() (lat float64, lng float64, distance float64, err error) {
	lat, err = parseFloatField(r.Latitude, "纬度")
	if err != nil {
		return 0, 0, 0, err
	}
	lng, err = parseFloatField(r.Longitude, "经度")
	if err != nil {
		return 0, 0, 0, err
	}
	if lat < -90 || lat > 90 {
		return 0, 0, 0, fmt.Errorf("纬度 %s 超出范围（-90 ~ 90）", r.Latitude)
	}
	if lng < -180 || lng > 180 {
		return 0, 0, 0, fmt.Errorf("经度 %s 超出范围（-180 ~ 180）", r.Longitude)
	}
	distance = NearbyDefaultDistance
	if s := strings.TrimSpace(r.Distance); s != "" {
		distance, err = strconv.ParseFloat(s, 64)
		if err != nil {
			return 0, 0, 0, fmt.Errorf("距离 %q 不是合法数字", r.Distance)
		}
		if distance <= 0 {
			return 0, 0, 0, fmt.Errorf("距离必须大于 0")
		}
	}
	return lat, lng, distance, nil
}

// parseFloatField 解析一个字符串数值参数；空串按缺失处理（由调用方给默认或报错）。
func parseFloatField(s, name string) (float64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, fmt.Errorf("%s不能为空", name)
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, fmt.Errorf("%s %q 不是合法数字", name, s)
	}
	return v, nil
}

// NearbyStation 附近站点出参。
//
// 严格对齐官方接口文档（/address/get_station_by_latlng）：id / name / type / distance
// 四个字段都是字符串，distance 单位为米、保留 4 位小数（文档示例 9110.3508）。
// type 取值与文档同口径：{2:分拣站; 3:回收站}，另有本系统自有的 1 流动回收站。
type NearbyStation struct {
	Id       string `json:"id"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	Distance string `json:"distance"`
}

// StationListReq 司机端站点列表筛选。
//
// 与 NearbyStationReq 的区别：附近站点只查半径内候选，司机回场时可能离分拣站
// 很远（或站点没录坐标），因此这里按类型查全量，坐标只用于回填距离、不做过滤。
// Type 为空表示全部类型；回场结算页传 type=2 只取分拣站。
type StationListReq struct {
	Type      string `form:"type" json:"type" comment:"站点类型 1流动 2分拣 3回收，空=全部"`
	Latitude  string `form:"latitude" json:"latitude" comment:"当前纬度，选填，用于回填距离"`
	Longitude string `form:"longitude" json:"longitude" comment:"当前经度，选填，用于回填距离"`
	Keyword   string `form:"keyword" json:"keyword" comment:"名称关键字，选填"`
}

// StationBrief 司机端站点选项。
//
// 打卡时用它确认「本次是站点打卡还是外勤打卡」：司机在站点范围内则可选中站点，
// 否则只带定位地址（外勤打卡）。distance 在未传坐标时为空字符串。
type StationBrief struct {
	Id       string `json:"id"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	Region   string `json:"region"`
	Address  string `json:"address"`
	Distance string `json:"distance"`
}
