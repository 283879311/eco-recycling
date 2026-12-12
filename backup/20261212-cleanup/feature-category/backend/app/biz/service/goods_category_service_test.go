package service

import (
	"testing"

	"go-admin/app/biz/dto"
	"go-admin/app/biz/models"
	common "go-admin/common/models"
)

func intPtr(v int) *int { return &v }

// cat 造一行分类，省得每个用例都写一长串字段。
func cat(id, pid, lev int, name string, sort, status int) models.BizGoodsCategory {
	return models.BizGoodsCategory{
		Model:  common.Model{Id: id},
		Pid:    pid,
		Lev:    lev,
		Name:   name,
		Sort:   sort,
		Status: intPtr(status),
		Type:   models.GoodsCalcTypeMoneyPerKg,
	}
}

func TestBuildCategoryTreeNestsChildren(t *testing.T) {
	rows := []models.BizGoodsCategory{
		cat(1, 0, 1, "纸类", 1, 1),
		cat(2, 1, 2, "黄纸板", 1, 1),
		cat(3, 1, 2, "书本", 2, 1),
		cat(4, 2, 3, "旧报纸", 1, 1),
	}

	tree := buildCategoryTree(rows, nil, dto.BizGoodsCategorySearch{})

	if len(tree) != 1 {
		t.Fatalf("根节点数 = %d，期望 1", len(tree))
	}
	root := tree[0]
	if root.Name != "纸类" || root.Lev != 1 {
		t.Errorf("根节点 = %s(lev %d)，期望 纸类(lev 1)", root.Name, root.Lev)
	}
	if len(root.Children) != 2 {
		t.Fatalf("根节点的子节点数 = %d，期望 2", len(root.Children))
	}
	// 同级按 sort 升序：sort 相同的按 id 升序
	if root.Children[0].Name != "黄纸板" || root.Children[1].Name != "书本" {
		t.Errorf("子节点顺序 = %s, %s，期望 黄纸板, 书本", root.Children[0].Name, root.Children[1].Name)
	}
	if len(root.Children[0].Children) != 1 || root.Children[0].Children[0].Name != "旧报纸" {
		t.Errorf("三级节点缺失：%+v", root.Children[0].Children)
	}
}

func TestBuildCategoryTreeKeepsAncestorsOfMatches(t *testing.T) {
	rows := []models.BizGoodsCategory{
		cat(1, 0, 1, "纸类", 1, 1),
		cat(2, 1, 2, "黄纸板", 1, 1),
		cat(3, 1, 2, "书本", 2, 1),
		cat(4, 2, 3, "旧报纸", 1, 1),
	}

	// 只命中最深的一层：祖先要跟着留下，否则子节点会挂到看不见的父节点下
	tree := buildCategoryTree(rows, nil, dto.BizGoodsCategorySearch{Name: "旧报纸"})

	if len(tree) != 1 || tree[0].Name != "纸类" {
		t.Fatalf("筛选后根节点 = %+v，期望保留 纸类", tree)
	}
	if len(tree[0].Children) != 1 || tree[0].Children[0].Name != "黄纸板" {
		t.Fatalf("筛选后二级节点 = %+v，期望只留 黄纸板", tree[0].Children)
	}
	if len(tree[0].Children[0].Children) != 1 {
		t.Fatalf("筛选后三级节点 = %+v，期望 旧报纸", tree[0].Children[0].Children)
	}
}

func TestBuildCategoryTreeFiltersStatus(t *testing.T) {
	rows := []models.BizGoodsCategory{
		cat(1, 0, 1, "纸类", 1, 1),
		cat(2, 1, 2, "停用的子分类", 1, 0),
		cat(3, 1, 2, "启用的子分类", 2, 1),
	}

	disabled := 0
	tree := buildCategoryTree(rows, nil, dto.BizGoodsCategorySearch{Status: &disabled})

	if len(tree) != 1 || tree[0].Name != "纸类" {
		t.Fatalf("根节点 = %+v，期望 纸类", tree)
	}
	if len(tree[0].Children) != 1 || tree[0].Children[0].Name != "停用的子分类" {
		t.Fatalf("子节点 = %+v，期望只留 停用的子分类", tree[0].Children)
	}
}

func TestBuildCategoryTreeKeepsDisabledAncestorAsContext(t *testing.T) {
	rows := []models.BizGoodsCategory{
		cat(1, 0, 1, "纸类", 1, 0),
		cat(2, 1, 2, "黄纸板", 1, 1),
	}

	// 只看启用的：父节点没命中，但它是命中节点的路径，
	// 留着它层级才不断；它自己的状态在状态列上一眼可见
	enabled := 1
	tree := buildCategoryTree(rows, nil, dto.BizGoodsCategorySearch{Status: &enabled})

	if len(tree) != 1 || tree[0].Name != "纸类" {
		t.Fatalf("根节点 = %+v，期望 纸类 作为路径保留", tree)
	}
	if len(tree[0].Children) != 1 || tree[0].Children[0].Name != "黄纸板" {
		t.Fatalf("子节点 = %+v，期望 黄纸板", tree[0].Children)
	}
}

func TestMatchCategoryByServiceTypeAndCalcType(t *testing.T) {
	serviceTypeId := 7
	row := cat(1, 0, 1, "纸类", 1, 1)
	row.ServiceTypeId = &serviceTypeId
	row.Type = models.GoodsCalcTypePointsPerKg

	if !matchCategory(&row, dto.BizGoodsCategorySearch{ServiceTypeId: &serviceTypeId}) {
		t.Error("服务类型匹配时应命中")
	}
	other := 8
	if matchCategory(&row, dto.BizGoodsCategorySearch{ServiceTypeId: &other}) {
		t.Error("服务类型不匹配时不应命中")
	}
	calcType := models.GoodsCalcTypePointsPerKg
	if !matchCategory(&row, dto.BizGoodsCategorySearch{Type: &calcType}) {
		t.Error("计算方式匹配时应命中")
	}
	moneyType := models.GoodsCalcTypeMoneyPerKg
	if matchCategory(&row, dto.BizGoodsCategorySearch{Type: &moneyType}) {
		t.Error("计算方式不匹配时不应命中")
	}
}
