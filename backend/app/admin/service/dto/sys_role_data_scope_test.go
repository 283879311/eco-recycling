package dto

import (
	"testing"

	vd "github.com/bytedance/go-tagexpr/v2/validator"

	"go-admin/app/admin/models"
)

// 期望值与被测实现分开写，避免"改实现顺手改期望"。
var (
	validDataScopes   = []string{"1", "2", "3", "4", "5"}
	invalidDataScopes = []string{"", "0", "6", "all", " 1", "1 ", "01", "true", "ALL"}
)

// 新建：必须显式给 1..5。空串不是"走默认值"的口子——旧实现把它兜底成 "1"
// （全部数据），而 api.Bind 会无条件跑 vd，所以 vd 必须自己就拒绝空串。
// 新建表单的默认 "1" 由前端 defaultModel 提供，后端不替请求猜。
func TestInsertDataScopeMustBeExplicit(t *testing.T) {
	for _, s := range invalidDataScopes {
		req := SysRoleInsertReq{RoleName: "r", RoleKey: "r", DataScope: s}
		if err := vd.Validate(&req); err == nil {
			t.Errorf("Insert DataScope %q 被放行，期望拒绝", s)
		}
		if err := ValidateDataScopeValue(s); err == nil {
			t.Errorf("ValidateDataScopeValue(%q) = nil，期望拒绝", s)
		}
	}
	for _, s := range validDataScopes {
		req := SysRoleInsertReq{RoleName: "r", RoleKey: "r", DataScope: s}
		if err := vd.Validate(&req); err != nil {
			t.Errorf("Insert DataScope %q 被拒绝：%v", s, err)
		}
		model := models.SysRole{}
		req.Generate(&model)
		if model.DataScope != s {
			t.Errorf("Insert Generate 写入 %q，期望 %q", model.DataScope, s)
		}
	}
}

// 编辑：字段没提交时必须保留库里原值。这是本次修复的核心——
// 改一个普通字段绝不能顺手改掉数据访问范围。
func TestUpdateWithoutDataScopeKeepsStoredValue(t *testing.T) {
	t.Run("数据范围4改角色名称后仍为4", func(t *testing.T) {
		model := models.SysRole{RoleId: 3, RoleName: "回收站长", DataScope: "4"}
		req := SysRoleUpdateReq{RoleId: 3, RoleName: "回收站长（改名）"}

		req.Generate(&model)

		if model.DataScope != "4" {
			t.Errorf("数据范围被改成 %q，期望保持 4", model.DataScope)
		}
		if model.RoleName != "回收站长（改名）" {
			t.Errorf("普通字段没更新：RoleName=%q", model.RoleName)
		}
	})

	t.Run("数据范围5改备注后仍为5", func(t *testing.T) {
		model := models.SysRole{RoleId: 3, RoleName: "回收站长", Remark: "原备注", DataScope: "5"}
		req := SysRoleUpdateReq{RoleId: 3, RoleName: "回收站长", Remark: "只改备注"}

		req.Generate(&model)

		if model.DataScope != "5" {
			t.Errorf("数据范围被改成 %q，期望保持 5", model.DataScope)
		}
		if model.Remark != "只改备注" {
			t.Errorf("普通字段没更新：Remark=%q", model.Remark)
		}
	})
}

// 编辑：显式传值必须生效，包括把 4 明确改成 1（授权变更，不是兜底）。
func TestUpdateWithExplicitDataScope(t *testing.T) {
	for _, v := range validDataScopes {
		v := v
		model := models.SysRole{RoleId: 3, RoleName: "回收站长", DataScope: "4"}
		req := SysRoleUpdateReq{RoleId: 3, RoleName: "回收站长", DataScope: &v}

		req.Generate(&model)

		if model.DataScope != v {
			t.Errorf("显式传 %q，库里变成 %q", v, model.DataScope)
		}
	}
}

// 空串与非法值：Generate 只负责"带了就写"，真正的拒绝在 apis 层；
// 但无论走哪条路，都不允许把它们兜底成 "1"（那就是权限放大）。
func TestUpdateDataScopeNeverFallsBackToOne(t *testing.T) {
	for _, s := range invalidDataScopes {
		s := s
		if err := ValidateDataScopeValue(s); err == nil {
			t.Errorf("ValidateDataScopeValue(%q) 放行了非法值", s)
		}
		model := models.SysRole{RoleId: 3, DataScope: "4"}
		req := SysRoleUpdateReq{RoleId: 3, DataScope: &s}

		req.Generate(&model)

		if model.DataScope == "1" {
			t.Errorf("非法值 %q 被兜底成 1（权限放大）", s)
		}
	}
}

// 原始断言保留：独立的数据范围入口 /roledatascope 仍然只接受 1..5。
func TestDataScopeRejectsWhatPermissionCannotRecognize(t *testing.T) {
	for _, s := range invalidDataScopes {
		req := RoleDataScopeReq{RoleId: 1, DataScope: s}
		if err := vd.Validate(&req); err == nil {
			t.Errorf("RoleDataScopeReq.DataScope %q 被放行，期望拒绝", s)
		}
	}
	for _, s := range validDataScopes {
		req := RoleDataScopeReq{RoleId: 1, DataScope: s}
		if err := vd.Validate(&req); err != nil {
			t.Errorf("RoleDataScopeReq.DataScope %q 被拒绝：%v", s, err)
		}
	}
}
