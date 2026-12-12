package models

import (
	"go-admin/common/models"
)

// BizStaffNoLedger 员工编号发放台账。
//
// 编号已经与登录账号合并（两者同值），一旦发出去就永久占用：员工改了编号，
// 旧号仍留在本表里，取号只增不减。这样避免「同一个编号在不同时期指两个人」——
// 历史单据虽然按 user_id 关联不会错，但口头和纸质记录只认编号。
//
// 用独立表而不是在 sys_user 里留残值：sys_user.staff_no 会被改写，唯一索引
// 拦不住已经改走的旧号；台账是只增不改的账本，唯一索引才真正起到占位作用。
type BizStaffNoLedger struct {
	models.Model

	StaffNo string `json:"staffNo" gorm:"column:staff_no;size:16;not null;uniqueIndex:uk_staff_no_ledger;comment:发放过的员工编号"`
	UserId  int    `json:"userId" gorm:"column:user_id;not null;default:0;comment:发放对象 sys_user.user_id；0 表示已占位未绑定"`
	Action  string `json:"action" gorm:"column:action;size:16;not null;default:assign;comment:assign 建号发放 change 改号发放"`

	models.ModelTime
}

func (BizStaffNoLedger) TableName() string {
	return "biz_staff_no_ledger"
}

func (e *BizStaffNoLedger) GetId() interface{} {
	return e.Id
}
