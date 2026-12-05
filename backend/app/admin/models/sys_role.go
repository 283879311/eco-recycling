package models

import "go-admin/common/models"

// 角色状态取值。sys_role.status 的注释是「1 禁用 2 正常」，与员工状态同一套
// 取值——写成常量，免得下次有人按直觉当成 1=正常。
const (
	RoleStatusDisabled = "1"
	RoleStatusEnabled  = "2"
)

type SysRole struct {
	RoleId   int    `json:"roleId" gorm:"primaryKey;autoIncrement"` // 角色编码
	RoleName string `json:"roleName" gorm:"size:128;"`              // 角色名称
	Status   string `json:"status" gorm:"size:4;"`                  // 状态 1禁用 2正常
	RoleKey  string `json:"roleKey" gorm:"size:128;"`               //角色代码
	// IsStaff 该角色能否被分配为公司员工（即员工管理页的角色范围）。
	//
	// 它替代原先写死的 role_key IN ('recycler','station_admin')：角色的业务属性
	// 由角色表自己表达，将来新增角色不必再改代码。1=可作为员工角色 0=仅系统用户。
	IsStaff int `json:"isStaff" gorm:"column:is_staff;type:tinyint;not null;default:0;comment:1可分配为公司员工 0仅系统用户"`
	// NeedStation 该角色是否必须绑定归属站点。
	//
	// 替代原先对 station_admin 的两处写死判断（建号/改角色时清空站点、列表站点列
	// 是否展示）。1=必须绑站点 0=站点范围无意义（如全站范围的站点管理员）。
	NeedStation int        `json:"needStation" gorm:"column:need_station;type:tinyint;not null;default:0;comment:1需绑定归属站点 0不需要"`
	RoleSort    int        `json:"roleSort" gorm:""`        //角色排序
	Flag        string     `json:"flag" gorm:"size:128;"`   //
	Remark      string     `json:"remark" gorm:"size:255;"` //备注
	Admin       bool       `json:"admin" gorm:"size:4;"`
	DataScope   string     `json:"dataScope" gorm:"size:128;"`
	Params      string     `json:"params" gorm:"-"`
	MenuIds     []int      `json:"menuIds" gorm:"-"`
	DeptIds     []int      `json:"deptIds" gorm:"-"`
	SysDept     []SysDept  `json:"sysDept" gorm:"many2many:sys_role_dept;foreignKey:RoleId;joinForeignKey:role_id;references:DeptId;joinReferences:dept_id;"`
	SysMenu     *[]SysMenu `json:"sysMenu" gorm:"many2many:sys_role_menu;foreignKey:RoleId;joinForeignKey:role_id;references:MenuId;joinReferences:menu_id;"`
	models.ControlBy
	models.ModelTime
}

func (*SysRole) TableName() string {
	return "sys_role"
}

func (e *SysRole) Generate() models.ActiveRecord {
	o := *e
	return &o
}

func (e *SysRole) GetId() interface{} {
	return e.RoleId
}
