package dto

import (
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"

	"go-admin/app/biz/models"
	"go-admin/common/dto"
	common "go-admin/common/models"
)

// GoodsCategoryMaxLev 分类树最多两级。
//
// 产品口径（2026-11-30 用户裁定）：一级是大类（如「木材」），二级是具体品类
// （如「家具、沙发、桌子、椅子」），允许自由增删改。层级再深，界面上已经
// 难以辨认，运营也用不到。
const GoodsCategoryMaxLev = 2

// BizGoodsCategorySearch 分类树查询条件。
//
// 搜索按"节点自身命中"处理：命中的节点会连同它的所有祖先一起保留，
// 否则筛选后子节点会挂到看不见的父节点下面。
type BizGoodsCategorySearch struct {
	dto.Pagination `search:"-"`

	Name          string `form:"name" search:"type:icontains;column:name;table:biz_goods_category"`
	ServiceTypeId *int   `form:"serviceTypeId" search:"type:exact;column:service_type_id;table:biz_goods_category"`
	Type          *int   `form:"type" search:"type:exact;column:type;table:biz_goods_category"`
	Status        *int   `form:"status" search:"type:exact;column:status;table:biz_goods_category"`
}

func (m *BizGoodsCategorySearch) GetNeedSearch() interface{} { return *m }

func (m *BizGoodsCategorySearch) Bind(ctx *gin.Context) error {
	return ctx.ShouldBind(m)
}

// BizGoodsCategoryNode 分类树节点。
//
// 字段名与官方接口文档 /category/lists 的出参保持一致：id / pid / lev / name /
// image / jifen / price / type / is_modify / children。ServiceTypeName 是本系统
// 自有的冗余字段（服务类型名），省得前端为了显示一列再查一次服务类型表。
type BizGoodsCategoryNode struct {
	Id              int                    `json:"id"`
	Pid             int                    `json:"pid"`
	Lev             int                    `json:"lev"`
	Name            string                 `json:"name"`
	Image           string                 `json:"image"`
	ServiceTypeId   *int                   `json:"serviceTypeId"`
	ServiceTypeName string                 `json:"serviceTypeName"`
	Type            int                    `json:"type"`
	Jifen           float64                `json:"jifen"`
	Price           float64                `json:"price"`
	IsModify        int                    `json:"isModify"`
	Status          int                    `json:"status"`
	Sort            int                    `json:"sort"`
	Remark          string                 `json:"remark"`
	Children        []BizGoodsCategoryNode `json:"children"`
}

// BizGoodsCategoryControl 分类的新增与修改共用请求体。
//
// 层级 lev 由服务端按父节点推导，所以这里没有 lev 字段——
// 客户端传了也进不了库。
type BizGoodsCategoryControl struct {
	Id            int     `json:"id" comment:"主键"`
	Name          string  `json:"name" comment:"分类名"`
	Pid           int     `json:"pid" comment:"上级分类ID，0为顶级"`
	Image         string  `json:"image" comment:"分类图URL"`
	ServiceTypeId *int    `json:"serviceTypeId" comment:"服务类型ID"`
	Type          int     `json:"type" comment:"计算方式 1积分/kg 2积分/次 3金额/kg 4金额/次"`
	Jifen         float64 `json:"jifen" comment:"积分"`
	Price         float64 `json:"price" comment:"价格"`
	IsModify      int     `json:"isModify" comment:"是否允许修改价格或积分 1允许 2不许"`
	Status        *int    `json:"status" comment:"1启用 0停用；不传表示启用"`
	Sort          int     `json:"sort" comment:"排序"`
	Remark        string  `json:"remark" comment:"备注"`
}

func (s *BizGoodsCategoryControl) Bind(ctx *gin.Context) error {
	return ctx.ShouldBind(s)
}

// ToModel 构造待写入行。CreateBy / UpdateBy 由 Api 层注入，此处不设。
func (s *BizGoodsCategoryControl) ToModel() (*models.BizGoodsCategory, error) {
	name := strings.TrimSpace(s.Name)
	if name == "" {
		return nil, fmt.Errorf("分类名不能为空")
	}
	// 计算方式：0（未传）默认金额/kg，与官方示例的常见口径一致。
	calcType := s.Type
	if calcType == 0 {
		calcType = models.GoodsCalcTypeMoneyPerKg
	}
	switch calcType {
	case models.GoodsCalcTypePointsPerKg, models.GoodsCalcTypePointsPerTime,
		models.GoodsCalcTypeMoneyPerKg, models.GoodsCalcTypeMoneyPerTime:
	default:
		return nil, fmt.Errorf("计算方式 %d 非法，可选值：1 积分/kg、2 积分/次、3 金额/kg、4 金额/次", calcType)
	}
	// 是否允许修改：0（未传）默认允许，与官方示例的 is_modify=1 一致。
	isModify := s.IsModify
	if isModify == 0 {
		isModify = models.GoodsIsModifyAllow
	}
	if isModify != models.GoodsIsModifyAllow && isModify != models.GoodsIsModifyDeny {
		return nil, fmt.Errorf("是否允许修改 %d 非法，可选值：1 允许修改、2 不许修改", isModify)
	}
	if s.Jifen < 0 || s.Price < 0 {
		return nil, fmt.Errorf("积分与价格不能为负数")
	}
	if s.Pid < 0 {
		return nil, fmt.Errorf("上级分类非法")
	}
	if s.Id != 0 && s.Pid == s.Id {
		return nil, fmt.Errorf("上级分类不能是自己")
	}
	status := s.Status
	if status == nil {
		enabled := 1
		status = &enabled
	}
	if *status != 0 && *status != 1 {
		return nil, fmt.Errorf("状态 %d 非法，可选值：1 启用、0 停用", *status)
	}
	image := strings.TrimSpace(s.Image)
	remark := strings.TrimSpace(s.Remark)
	return &models.BizGoodsCategory{
		Model:         common.Model{Id: s.Id},
		Pid:           s.Pid,
		Name:          name,
		Image:         &image,
		ServiceTypeId: s.ServiceTypeId,
		Type:          calcType,
		Jifen:         s.Jifen,
		Price:         s.Price,
		IsModify:      isModify,
		Status:        status,
		Sort:          s.Sort,
		Remark:        &remark,
	}, nil
}

// BizGoodsCategoryById 详情与删除共用，支持单个 id 与批量 ids。
// Bind / GetId 由内嵌的 dto.ObjectById 提供，不重复实现。
type BizGoodsCategoryById struct {
	dto.ObjectById
}

// BizGoodsServiceTypeItem 服务类型行。
type BizGoodsServiceTypeItem struct {
	Id     int    `json:"id"`
	Name   string `json:"name"`
	Sort   int    `json:"sort"`
	Status int    `json:"status"`
}

// BizGoodsServiceTypeControl 服务类型的新增与修改共用请求体。
type BizGoodsServiceTypeControl struct {
	Id     int    `json:"id" comment:"主键"`
	Name   string `json:"name" comment:"服务类型名称"`
	Sort   int    `json:"sort" comment:"排序"`
	Status *int   `json:"status" comment:"1启用 0停用；不传表示启用"`
}

func (s *BizGoodsServiceTypeControl) Bind(ctx *gin.Context) error {
	return ctx.ShouldBind(s)
}

// ToModel 构造待写入行。
func (s *BizGoodsServiceTypeControl) ToModel() (*models.BizGoodsServiceType, error) {
	name := strings.TrimSpace(s.Name)
	if name == "" {
		return nil, fmt.Errorf("服务类型名称不能为空")
	}
	status := s.Status
	if status == nil {
		enabled := 1
		status = &enabled
	}
	if *status != 0 && *status != 1 {
		return nil, fmt.Errorf("状态 %d 非法，可选值：1 启用、0 停用", *status)
	}
	return &models.BizGoodsServiceType{
		Model:  common.Model{Id: s.Id},
		Name:   name,
		Sort:   s.Sort,
		Status: status,
	}, nil
}

// BizGoodsServiceTypeById 服务类型的详情与删除。
type BizGoodsServiceTypeById struct {
	dto.ObjectById
}
