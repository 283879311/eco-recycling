package service

import (
	coreService "github.com/go-admin-team/go-admin-core/v2/sdk/service"

	"go-admin/app/biz/dto"
	"go-admin/app/biz/models"
)

// BizCommunityService 小区档案服务。
//
// 增删改查由 common/actions 泛型承担（见 router），本服务只提供下拉所需的
// 轻量查询——它要的是「启用中的全部小区」，与列表的分页/权限语义不同。
type BizCommunityService struct {
	coreService.Service
}

// Options 启用中的小区，按名称排序。
// 只取下拉需要的列，不带分页结构，录单页可直接使用。
func (e *BizCommunityService) Options(list *[]dto.BizCommunityOption) error {
	return e.Orm.Model(&models.BizCommunity{}).
		Select("id, name, district, address, lng, lat").
		Where("status = ?", 1).
		Order("district ASC, name ASC").
		Limit(1000).
		Find(list).Error
}
