package dto

import (
	"errors"
	"fmt"

	"go-admin/app/admin/models"
	common "go-admin/common/models"

	"go-admin/common/dto"
)

type SysRoleGetPageReq struct {
	dto.Pagination `search:"-"`

	RoleId    int    `form:"roleId" search:"type:exact;column:role_id;table:sys_role" comment:"角色编码"`     // 角色编码
	RoleName  string `form:"roleName" search:"type:exact;column:role_name;table:sys_role" comment:"角色名称"` // 角色名称
	Status    string `form:"status" search:"type:exact;column:status;table:sys_role" comment:"状态"`        // 状态
	RoleKey   string `form:"roleKey" search:"type:exact;column:role_key;table:sys_role" comment:"角色代码"`   // 角色代码
	RoleSort  int    `form:"roleSort" search:"type:exact;column:role_sort;table:sys_role" comment:"角色排序"` // 角色排序
	Flag      string `form:"flag" search:"type:exact;column:flag;table:sys_role" comment:"标记"`            // 标记
	Remark    string `form:"remark" search:"type:exact;column:remark;table:sys_role" comment:"备注"`        // 备注
	Admin     bool   `form:"admin" search:"type:exact;column:admin;table:sys_role" comment:"是否管理员"`
	DataScope string `form:"dataScope" search:"type:exact;column:data_scope;table:sys_role" comment:"是否管理员"`
}

type SysRoleOrder struct {
	RoleIdOrder    string `search:"type:order;column:role_id;table:sys_role" form:"roleIdOrder"`
	RoleNameOrder  string `search:"type:order;column:role_name;table:sys_role" form:"roleNameOrder"`
	RoleSortOrder  string `search:"type:order;column:role_sort;table:sys_role" form:"usernameOrder"`
	StatusOrder    string `search:"type:order;column:status;table:sys_role" form:"statusOrder"`
	CreatedAtOrder string `search:"type:order;column:created_at;table:sys_role" form:"createdAtOrder"`
}

func (m *SysRoleGetPageReq) GetNeedSearch() interface{} {
	return *m
}

type SysRoleInsertReq struct {
	RoleId   int    `uri:"id" comment:"角色编码"`        // 角色编码
	RoleName string `form:"roleName" comment:"角色名称"` // 角色名称
	Status   string `form:"status" comment:"状态"`     // 状态 1禁用 2正常
	RoleKey  string `form:"roleKey" comment:"角色代码"`  // 角色代码
	// IsStaff / NeedStation 角色是否可作为员工角色、是否必须绑站点。
	// 两个开关的语义见 models.SysRole，写入口的合法性由 api 层校验：
	// admin 角色不允许置 1；needStation=1 时 isStaff 必须为 1。
	IsStaff     int    `form:"isStaff" comment:"1可分配为公司员工 0仅系统用户"`
	NeedStation int    `form:"needStation" comment:"1需绑定归属站点 0不需要"`
	RoleSort    int    `form:"roleSort" comment:"角色排序"` // 角色排序
	Flag        string `form:"flag" comment:"标记"`       // 标记
	Remark      string `form:"remark" comment:"备注"`     // 备注
	Admin       bool   `form:"admin" comment:"是否管理员"`
	// 数据范围必填，只接受 1..5。空串会被 actions.Permission 当成「识别不了」
	// 而落到 fail-closed 默认分支；而「不传就给个 1（全部数据）」等于把权限
	// 放大写进默认值。新建的默认 "1" 由前端表单提供，后端不替请求猜。
	DataScope string           `form:"dataScope" vd:"$=='1'||$=='2'||$=='3'||$=='4'||$=='5'"`
	SysMenu   []models.SysMenu `form:"sysMenu"`
	MenuIds   []int            `form:"menuIds"`
	SysDept   []models.SysDept `form:"sysDept"`
	DeptIds   []int            `form:"deptIds"`
	common.ControlBy
}

func (s *SysRoleInsertReq) Generate(model *models.SysRole) {
	if s.RoleId != 0 {
		model.RoleId = s.RoleId
	}
	model.RoleName = s.RoleName
	model.Status = s.Status
	model.RoleKey = s.RoleKey
	model.IsStaff = s.IsStaff
	model.NeedStation = s.NeedStation
	model.RoleSort = s.RoleSort
	model.Flag = s.Flag
	model.Remark = s.Remark
	model.Admin = s.Admin
	// 不再兜底成 "1"：空串已被 vd 和 apis 层双重拒绝，真漏到这里说明校验被
	// 绕过，此时写入「全部数据」是最坏结果——宁可留空，让下游 fail-closed。
	model.DataScope = s.DataScope
	model.SysMenu = &s.SysMenu
	model.SysDept = s.SysDept
}

func (s *SysRoleInsertReq) GetId() interface{} {
	return s.RoleId
}

type SysRoleUpdateReq struct {
	RoleId   int    `uri:"id" comment:"角色编码"`        // 角色编码
	RoleName string `form:"roleName" comment:"角色名称"` // 角色名称
	Status   string `form:"status" comment:"状态"`     // 状态
	RoleKey  string `form:"roleKey" comment:"角色代码"`  // 角色代码
	// IsStaff / NeedStation 角色是否可作为员工角色、是否必须绑站点。
	// 两个开关的语义见 models.SysRole，写入口的合法性由 api 层校验：
	// admin 角色不允许置 1；needStation=1 时 isStaff 必须为 1。
	IsStaff     int    `form:"isStaff" comment:"1可分配为公司员工 0仅系统用户"`
	NeedStation int    `form:"needStation" comment:"1需绑定归属站点 0不需要"`
	RoleSort    int    `form:"roleSort" comment:"角色排序"` // 角色排序
	Flag        string `form:"flag" comment:"标记"`       // 标记
	Remark      string `form:"remark" comment:"备注"`     // 备注
	Admin       bool   `form:"admin" comment:"是否管理员"`
	// 数据范围用指针：要区分「没提交这个字段」和「提交了空串」。值类型根本
	// 分不出来——漏传会变成空串，再被兜底成 "1"（全部数据），等于改个角色
	// 名就顺手把数据范围放大到全站。校验放在 apis 层：vd 对 nil 指针的语义
	// 不够可靠，而这条规则的后果是权限放大，不能赌框架行为。
	DataScope *string          `form:"dataScope"`
	SysMenu   []models.SysMenu `form:"sysMenu"`
	MenuIds   []int            `form:"menuIds"`
	SysDept   []models.SysDept `form:"sysDept"`
	DeptIds   []int            `form:"deptIds"`
	common.ControlBy
}

func (s *SysRoleUpdateReq) Generate(model *models.SysRole) {
	if s.RoleId != 0 {
		model.RoleId = s.RoleId
	}
	model.RoleName = s.RoleName
	model.Status = s.Status
	model.RoleKey = s.RoleKey
	model.IsStaff = s.IsStaff
	model.NeedStation = s.NeedStation
	model.RoleSort = s.RoleSort
	model.Flag = s.Flag
	model.Remark = s.Remark
	model.Admin = s.Admin
	// 只有请求明确带了 dataScope 才覆盖。model 是先按主键从库里查出来、
	// 再交给本方法的，不赋值就等于保留原值——「改个角色名」不该顺手动掉
	// 数据访问范围。空串到不了这里：apis 层已经用 400 拒绝。
	if s.DataScope != nil {
		model.DataScope = *s.DataScope
	}
	model.SysMenu = &s.SysMenu
	model.SysDept = s.SysDept
}

func (s *SysRoleUpdateReq) GetId() interface{} {
	return s.RoleId
}

type UpdateStatusReq struct {
	RoleId int    `form:"roleId" comment:"角色编码"` // 角色编码
	Status string `form:"status" comment:"状态"`   // 状态
	common.ControlBy
}

func (s *UpdateStatusReq) Generate(model *models.SysRole) {
	if s.RoleId != 0 {
		model.RoleId = s.RoleId
	}
	model.Status = s.Status
}

func (s *UpdateStatusReq) GetId() interface{} {
	return s.RoleId
}

type SysRoleByName struct {
	RoleName string `form:"role"` // 角色编码
}

type SysRoleGetReq struct {
	Id int `uri:"id"`
}

func (s *SysRoleGetReq) GetId() interface{} {
	return s.Id
}

type SysRoleDeleteReq struct {
	Ids []int `json:"ids"`
}

func (s *SysRoleDeleteReq) GetId() interface{} {
	return s.Ids
}

// RoleDataScopeReq 角色数据权限修改
type RoleDataScopeReq struct {
	RoleId    int    `json:"roleId" binding:"required"`
	DataScope string `json:"dataScope" binding:"required" vd:"$=='1'||$=='2'||$=='3'||$=='4'||$=='5'"` // must be one of actions.DataScope{All,Custom,Dept,DeptTree,Self}; PRD 006 F14/H2
	DeptIds   []int  `json:"deptIds"`
}

func (s *RoleDataScopeReq) Generate(model *models.SysRole) {
	if s.RoleId != 0 {
		model.RoleId = s.RoleId
	}
	model.DataScope = s.DataScope
	model.DeptIds = s.DeptIds
}

type DeptIdList struct {
	DeptId int `json:"DeptId"`
}

// ValidateDataScopeValue 校验数据范围取值，只接受 1..5。
//
// 空串不是「没填」而是非法参数：角色表单漏提交、客户端传 null、前端清空下拉，
// 都会变成空串。旧实现把它兜底成 "1"（全部数据），即一次静默的权限放大。
// 这里统一拒绝，让调用方显式给值。
func ValidateDataScopeValue(v string) error {
	switch v {
	case "1", "2", "3", "4", "5":
		return nil
	case "":
		return errors.New("数据范围不能为空")
	}
	return fmt.Errorf("数据范围取值非法：%s", v)
}
