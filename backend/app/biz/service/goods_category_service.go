package service

import (
	"fmt"
	"sort"
	"strings"

	coreService "github.com/go-admin-team/go-admin-core/v2/sdk/service"
	"gorm.io/gorm"

	"go-admin/app/biz/dto"
	"go-admin/app/biz/models"
)

// CodeGoodsCategoryInvalid 货物分类的业务校验失败（参数不合法、层级越界等）。
// apis 层据此映射成 400，而不是笼统的 500。
const CodeGoodsCategoryInvalid = "GOODS_CATEGORY_INVALID"

// GoodsCategoryService 货物分类（树形）服务。
//
// 分类树不是普通的单表 CRUD：层级由父节点推导、删除要看子节点、
// 列表要按父归组，所以这里自写 Api 与 Service，不走 common/actions 泛型。
type GoodsCategoryService struct {
	coreService.Service
}

// NewGoodsCategoryService 构造带指定连接的分类服务。
func NewGoodsCategoryService(db *gorm.DB) *GoodsCategoryService {
	return &GoodsCategoryService{Service: coreService.Service{Orm: db}}
}

// Tree 返回整棵分类树。
func (e *GoodsCategoryService) Tree(req dto.BizGoodsCategorySearch) ([]dto.BizGoodsCategoryNode, error) {
	var rows []models.BizGoodsCategory
	err := e.Orm.Model(&models.BizGoodsCategory{}).
		Where("deleted_at = 0").
		Order("sort ASC, id ASC").
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	names, err := e.serviceTypeNames()
	if err != nil {
		return nil, err
	}
	return buildCategoryTree(rows, names, req), nil
}

// buildCategoryTree 把扁平的分类行组装成树。
//
// 筛选命中的是「节点自身」，但命中的节点会连同它的祖先一起保留：只留下命中的
// 子节点，它就会挂在一个看不见的父节点下面，树就断了。
//
// 单独拆成纯函数是为了能单测——组树是这段逻辑里最容易出错的部分，
// 而它依赖的只有入参，不该非得连着数据库才测得了。
func buildCategoryTree(
	rows []models.BizGoodsCategory,
	names map[int]string,
	req dto.BizGoodsCategorySearch,
) []dto.BizGoodsCategoryNode {
	byId := make(map[int]*models.BizGoodsCategory, len(rows))
	for i := range rows {
		byId[rows[i].Id] = &rows[i]
	}

	// keep 是最终要出现在树里的节点：命中的 + 命中的祖先。
	keep := make(map[int]bool, len(rows))
	for i := range rows {
		if !matchCategory(&rows[i], req) {
			continue
		}
		keep[rows[i].Id] = true
		for p := rows[i].Pid; p != 0; {
			parent, ok := byId[p]
			if !ok {
				break
			}
			keep[p] = true
			p = parent.Pid
		}
	}

	childrenOf := make(map[int][]int)
	roots := make([]int, 0)
	for id := range keep {
		node := byId[id]
		if node.Pid != 0 && keep[node.Pid] {
			childrenOf[node.Pid] = append(childrenOf[node.Pid], id)
			continue
		}
		roots = append(roots, id)
	}
	for parent := range childrenOf {
		kids := childrenOf[parent]
		sort.Slice(kids, func(i, j int) bool {
			a, b := byId[kids[i]], byId[kids[j]]
			if a.Sort != b.Sort {
				return a.Sort < b.Sort
			}
			return a.Id < b.Id
		})
	}
	sort.Slice(roots, func(i, j int) bool {
		a, b := byId[roots[i]], byId[roots[j]]
		if a.Sort != b.Sort {
			return a.Sort < b.Sort
		}
		return a.Id < b.Id
	})

	var build func(id int, depth int) dto.BizGoodsCategoryNode
	build = func(id int, depth int) dto.BizGoodsCategoryNode {
		node := byId[id]
		out := dto.BizGoodsCategoryNode{
			Id:       node.Id,
			Pid:      node.Pid,
			Lev:      node.Lev,
			Name:     node.Name,
			Type:     node.Type,
			Jifen:    node.Jifen,
			Price:    node.Price,
			IsModify: node.IsModify,
			Sort:     node.Sort,
			Children: make([]dto.BizGoodsCategoryNode, 0),
		}
		if node.Image != nil {
			out.Image = *node.Image
		}
		if node.Remark != nil {
			out.Remark = *node.Remark
		}
		if node.Status != nil {
			out.Status = *node.Status
		}
		if node.ServiceTypeId != nil {
			out.ServiceTypeId = node.ServiceTypeId
			out.ServiceTypeName = names[*node.ServiceTypeId]
		}
		// depth 是递归深度，用来兜住数据被改坏时可能出现的环：
		// 超过层级上限就不再往下展开，免得把栈跑爆。
		if depth >= dto.GoodsCategoryMaxLev {
			return out
		}
		for _, kid := range childrenOf[id] {
			out.Children = append(out.Children, build(kid, depth+1))
		}
		return out
	}

	list := make([]dto.BizGoodsCategoryNode, 0, len(roots))
	for _, id := range roots {
		list = append(list, build(id, 1))
	}
	return list
}

// Create 新增分类。
func (e *GoodsCategoryService) Create(req dto.BizGoodsCategoryControl, createBy int) (int, error) {
	m, err := req.ToModel()
	if err != nil {
		return 0, bizErr(CodeGoodsCategoryInvalid, err.Error())
	}
	lev, err := e.resolveLev(m.Pid, 0)
	if err != nil {
		return 0, bizErr(CodeGoodsCategoryInvalid, err.Error())
	}
	m.Lev = lev
	if err := e.checkServiceType(m.ServiceTypeId); err != nil {
		return 0, bizErr(CodeGoodsCategoryInvalid, err.Error())
	}
	m.CreateBy = createBy
	m.UpdateBy = createBy
	if err := e.Orm.Create(m).Error; err != nil {
		return 0, err
	}
	return m.Id, nil
}

// Update 修改分类。
//
// 换上级时整棵子树的层级都要跟着挪：挂到更深的父节点下，子节点会跟着变深，
// 超过层级上限就拒绝，而不是写进去一个越界的树。
func (e *GoodsCategoryService) Update(id int, req dto.BizGoodsCategoryControl, updateBy int) error {
	m, err := req.ToModel()
	if err != nil {
		return bizErr(CodeGoodsCategoryInvalid, err.Error())
	}
	var cur models.BizGoodsCategory
	if err := e.Orm.Where("id = ? AND deleted_at = 0", id).First(&cur).Error; err != nil {
		return bizErr(CodeGoodsCategoryInvalid, "分类不存在")
	}
	newLev, err := e.resolveLev(m.Pid, id)
	if err != nil {
		return bizErr(CodeGoodsCategoryInvalid, err.Error())
	}
	if err := e.checkServiceType(m.ServiceTypeId); err != nil {
		return bizErr(CodeGoodsCategoryInvalid, err.Error())
	}

	// 子树要挪的层级：先按新层级算出子孙，再逐层平移。
	delta := newLev - cur.Lev
	var rows []models.BizGoodsCategory
	if err := e.Orm.Model(&models.BizGoodsCategory{}).Where("deleted_at = 0").Find(&rows).Error; err != nil {
		return err
	}
	byId := make(map[int]*models.BizGoodsCategory, len(rows))
	for i := range rows {
		byId[rows[i].Id] = &rows[i]
	}
	childrenOf := make(map[int][]int)
	for i := range rows {
		childrenOf[rows[i].Pid] = append(childrenOf[rows[i].Pid], rows[i].Id)
	}
	moves := map[int]int{}
	if delta != 0 {
		queue := []int{id}
		for len(queue) > 0 {
			curId := queue[0]
			queue = queue[1:]
			for _, kid := range childrenOf[curId] {
				moves[kid] = byId[kid].Lev + delta
				queue = append(queue, kid)
			}
		}
		for _, lv := range moves {
			if lv > dto.GoodsCategoryMaxLev || lv < 1 {
				return bizErr(CodeGoodsCategoryInvalid,
					fmt.Sprintf("换到该上级后，子分类会超过 %d 级", dto.GoodsCategoryMaxLev))
			}
		}
	}

	// 用 map 更新：status=0、price=0 这些合法值不会被当成"未提供"跳过。
	err = e.Orm.Model(&models.BizGoodsCategory{}).Where("id = ?", id).Updates(map[string]interface{}{
		"pid":             m.Pid,
		"lev":             newLev,
		"name":            m.Name,
		"image":           m.Image,
		"service_type_id": m.ServiceTypeId,
		"type":            m.Type,
		"jifen":           m.Jifen,
		"price":           m.Price,
		"is_modify":       m.IsModify,
		"status":          *m.Status,
		"sort":            m.Sort,
		"remark":          m.Remark,
		"update_by":       updateBy,
	}).Error
	if err != nil {
		return err
	}
	for kidId, lv := range moves {
		if err := e.Orm.Model(&models.BizGoodsCategory{}).Where("id = ?", kidId).
			Update("lev", lv).Error; err != nil {
			return err
		}
	}
	return nil
}

// Remove 批量删除分类。
//
// 只要选中项里有任何一个还带着子分类，整批就拒绝：删一半留一半，
// 用户看到的列表和数据库里的树会对不上。
func (e *GoodsCategoryService) Remove(ids []int) error {
	if len(ids) == 0 {
		return bizErr(CodeGoodsCategoryInvalid, "没有选择要删除的分类")
	}
	var children int64
	err := e.Orm.Model(&models.BizGoodsCategory{}).
		Where("pid IN (?) AND deleted_at = 0", ids).
		Count(&children).Error
	if err != nil {
		return err
	}
	if children > 0 {
		return bizErr(CodeGoodsCategoryInvalid, "选中的分类下还有子分类，请先删除子分类")
	}
	return e.Orm.Where("id IN (?)", ids).Delete(&models.BizGoodsCategory{}).Error
}

// ServiceTypes 全部服务类型（含停用），供「服务类型管理」弹窗使用。
func (e *GoodsCategoryService) ServiceTypes() ([]dto.BizGoodsServiceTypeItem, error) {
	var rows []models.BizGoodsServiceType
	err := e.Orm.Model(&models.BizGoodsServiceType{}).
		Where("deleted_at = 0").
		Order("sort ASC, id ASC").
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	list := make([]dto.BizGoodsServiceTypeItem, 0, len(rows))
	for _, r := range rows {
		item := dto.BizGoodsServiceTypeItem{Id: r.Id, Name: r.Name, Sort: r.Sort}
		if r.Status != nil {
			item.Status = *r.Status
		}
		list = append(list, item)
	}
	return list, nil
}

// CreateServiceType 新增服务类型。
func (e *GoodsCategoryService) CreateServiceType(req dto.BizGoodsServiceTypeControl, createBy int) (int, error) {
	m, err := req.ToModel()
	if err != nil {
		return 0, bizErr(CodeGoodsCategoryInvalid, err.Error())
	}
	var cnt int64
	err = e.Orm.Model(&models.BizGoodsServiceType{}).
		Where("name = ? AND deleted_at = 0", m.Name).
		Count(&cnt).Error
	if err != nil {
		return 0, err
	}
	if cnt > 0 {
		return 0, bizErr(CodeGoodsCategoryInvalid, fmt.Sprintf("服务类型「%s」已存在", m.Name))
	}
	m.CreateBy = createBy
	m.UpdateBy = createBy
	if err := e.Orm.Create(m).Error; err != nil {
		return 0, err
	}
	return m.Id, nil
}

// UpdateServiceType 修改服务类型。
func (e *GoodsCategoryService) UpdateServiceType(id int, req dto.BizGoodsServiceTypeControl, updateBy int) error {
	m, err := req.ToModel()
	if err != nil {
		return bizErr(CodeGoodsCategoryInvalid, err.Error())
	}
	var cur models.BizGoodsServiceType
	if err := e.Orm.Where("id = ? AND deleted_at = 0", id).First(&cur).Error; err != nil {
		return bizErr(CodeGoodsCategoryInvalid, "服务类型不存在")
	}
	var cnt int64
	err = e.Orm.Model(&models.BizGoodsServiceType{}).
		Where("name = ? AND id <> ? AND deleted_at = 0", m.Name, id).
		Count(&cnt).Error
	if err != nil {
		return err
	}
	if cnt > 0 {
		return bizErr(CodeGoodsCategoryInvalid, fmt.Sprintf("服务类型「%s」已存在", m.Name))
	}
	return e.Orm.Model(&models.BizGoodsServiceType{}).Where("id = ?", id).Updates(map[string]interface{}{
		"name":      m.Name,
		"sort":      m.Sort,
		"status":    *m.Status,
		"update_by": updateBy,
	}).Error
}

// RemoveServiceType 删除服务类型。
//
// 还有分类在用这个类型时拒绝：删了类型，分类上的类型就成了悬空引用。
func (e *GoodsCategoryService) RemoveServiceType(id int) error {
	var cnt int64
	err := e.Orm.Model(&models.BizGoodsCategory{}).
		Where("service_type_id = ? AND deleted_at = 0", id).
		Count(&cnt).Error
	if err != nil {
		return err
	}
	if cnt > 0 {
		return bizErr(CodeGoodsCategoryInvalid,
			fmt.Sprintf("该服务类型下还有 %d 个分类，请先调整这些分类的服务类型", cnt))
	}
	return e.Orm.Where("id = ?", id).Delete(&models.BizGoodsServiceType{}).Error
}

// resolveLev 算出挂到 pid 下面时，本节点的层级。
//
// 层级从父节点推出来，客户端传什么都不作数；同时沿着父链走一遍，
// 防止把节点挂到自己的子孙下面（那样会成环）。
func (e *GoodsCategoryService) resolveLev(pid int, selfId int) (int, error) {
	if pid == 0 {
		return 1, nil
	}
	if selfId != 0 && pid == selfId {
		return 0, fmt.Errorf("上级分类不能是自己")
	}
	var parent models.BizGoodsCategory
	if err := e.Orm.Where("id = ? AND deleted_at = 0", pid).First(&parent).Error; err != nil {
		return 0, fmt.Errorf("上级分类不存在")
	}
	if selfId != 0 {
		cur := parent.Pid
		for i := 0; i < dto.GoodsCategoryMaxLev+2 && cur != 0; i++ {
			if selfId == cur {
				return 0, fmt.Errorf("上级分类不能是自己的子分类")
			}
			var p models.BizGoodsCategory
			if err := e.Orm.Select("id, pid").Where("id = ? AND deleted_at = 0", cur).First(&p).Error; err != nil {
				break
			}
			cur = p.Pid
		}
	}
	lev := parent.Lev + 1
	if lev > dto.GoodsCategoryMaxLev {
		return 0, fmt.Errorf("分类最多支持 %d 级", dto.GoodsCategoryMaxLev)
	}
	return lev, nil
}

// checkServiceType 服务类型必须存在；不指定类型不算错。
func (e *GoodsCategoryService) checkServiceType(id *int) error {
	if id == nil || *id == 0 {
		return nil
	}
	var cnt int64
	err := e.Orm.Model(&models.BizGoodsServiceType{}).
		Where("id = ? AND deleted_at = 0", *id).
		Count(&cnt).Error
	if err != nil {
		return err
	}
	if cnt == 0 {
		return fmt.Errorf("服务类型不存在")
	}
	return nil
}

// serviceTypeNames 服务类型 id -> 名称，供列表直接显示。
func (e *GoodsCategoryService) serviceTypeNames() (map[int]string, error) {
	var rows []models.BizGoodsServiceType
	err := e.Orm.Model(&models.BizGoodsServiceType{}).
		Where("deleted_at = 0").
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	names := make(map[int]string, len(rows))
	for _, r := range rows {
		names[r.Id] = r.Name
	}
	return names, nil
}

// matchCategory 判断一个分类节点是否命中筛选条件。
func matchCategory(m *models.BizGoodsCategory, req dto.BizGoodsCategorySearch) bool {
	if req.Name != "" && !strings.Contains(strings.ToLower(m.Name), strings.ToLower(req.Name)) {
		return false
	}
	if req.ServiceTypeId != nil {
		if m.ServiceTypeId == nil || *m.ServiceTypeId != *req.ServiceTypeId {
			return false
		}
	}
	if req.Type != nil && m.Type != *req.Type {
		return false
	}
	if req.Status != nil {
		status := 0
		if m.Status != nil {
			status = *m.Status
		}
		if status != *req.Status {
			return false
		}
	}
	return true
}
