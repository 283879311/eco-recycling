package dto

import (
	"time"

	"go-admin/common/dto"
)

// BizStaffSearch 站点员工列表查询条件。
//
// 表名固定为 sys_user：人员管理不另建表，直接维护 sys_user 中 role_id 指向
// 「回收员」角色（role_key='recycler'）的账号。role_key='recycler' 的过滤在
// service 层按角色 id 施加，不在这里写死角色，避免换角色 key 后查不到人。
type BizStaffSearch struct {
	dto.Pagination `search:"-"`

	Username string `form:"username" search:"type:icontains;column:username;table:sys_user"`
	// StaffNo 员工编号（YG001）。微信注册的账号没有姓名，管理员只能靠编号找它。
	StaffNo  string `form:"staffNo" search:"type:icontains;column:staff_no;table:sys_user"`
	NickName string `form:"nickName" search:"type:icontains;column:nick_name;table:sys_user"`
	Phone    string `form:"phone" search:"type:exact;column:phone;table:sys_user"`
	Status   string `form:"status" search:"type:exact;column:status;table:sys_user"`
	// AuditStatus 审核状态筛选：0 待审核 / 1 已通过 / 2 已驳回。
	// 用字符串而不是 int，是因为 0 是合法取值，int 的零值与「不筛选」无法区分。
	AuditStatus string `form:"auditStatus" search:"type:exact;column:audit_status;table:sys_user"`

	// StationId 走关联表 biz_staff_station，不能用 MakeCondition 拼 WHERE，
	// 由 service 层用 EXISTS 子句处理。这里必须打 search:"-"，否则 MakeCondition
	// 会对没有 search tag 的整型字段取 NumField 而报错。
	StationId int `form:"stationId" search:"-"`

	BizStaffOrder
}

// BizStaffOrder 排序字段
type BizStaffOrder struct {
	CreatedAtOrder string `form:"createdAtOrder" search:"type:order;column:created_at;table:sys_user"`
}

func (m *BizStaffSearch) GetNeedSearch() interface{} { return *m }

// BizStaffControl 新增与修改共用。
//
// 约定：Username 只在新增时生效，修改时忽略（账号是登录凭据，改了会让该员工
// 手上的 token 与历史记录对不上）；Password 留空表示不修改密码；
// StationIds 是覆盖式写入——传什么就是什么，传空数组表示清空归属。
type BizStaffControl struct {
	Id       int    `json:"id" comment:"用户ID（sys_user.user_id）"`
	Username string `json:"username" comment:"登录账号；与员工编号合并，留空则由系统分配的编号回填"`
	StaffNo  string `json:"staffNo" comment:"员工编号；编辑时可改，改后同步为登录账号"`
	// NickName 选填。微信一键登录拿不到昵称，强制填写会把注册门槛拉回来；
	// 没有姓名时用系统分配的员工编号（YG001）指认。
	NickName string `json:"nickName" comment:"姓名（选填）"`
	// WxNickName 微信昵称。正常情况下由回收人员在小程序个人中心自助填写，
	// 这里开放是因为不少回收人员不会去点——管理员可以代填，代填不覆盖姓名。
	WxNickName string `json:"wxNickName" comment:"微信昵称（选填，回收人员自助填写，管理员可代改）"`
	Phone      string `json:"phone" comment:"手机号"`
	Sex        string `json:"sex" comment:"性别：0未知 1男 2女"`
	Password   string `json:"password" comment:"登录密码；修改时留空表示不变"`
	Status     string `json:"status" comment:"状态：2正常 1停用"`
	Remark     string `json:"remark" comment:"备注"`
	// StationIds 归属站点（biz_community.id），可多个；空表示不绑定站点。
	StationIds []int `json:"stationIds" comment:"归属站点ID列表"`
	// RoleKey 角色：recycler 回收员 / station_admin 站点管理员。
	//
	// 指针是为了区分「没传」和「传了回收员」：新增时不传按回收员处理，
	// 编辑时不传表示不改角色。用值类型的话，任何漏传这个字段的旧客户端
	// 都会把站点管理员悄悄降级成回收员，而且降级后他还莫名其妙派不到单。
	RoleKey *string `json:"roleKey" comment:"角色：recycler 回收员 / station_admin 站点管理员"`
}

// StaffRoleOption 员工角色下拉项。
//
// 只返回「可分配为公司员工且已启用」的角色（sys_role.is_staff=1 AND status=2），
// 前端不再手写选项。needStation 一并带上，站点栏位是否必填由它决定。
type StaffRoleOption struct {
	RoleKey     string `json:"roleKey"`
	RoleName    string `json:"roleName"`
	NeedStation bool   `json:"needStation"`
}

// BizStaffById 详情与删除共用
type BizStaffById struct {
	dto.ObjectById
}

// BizStaffByIds 批量删除请求体：ids 为空表示没有选中任何员工。
type BizStaffByIds struct {
	Ids []int `json:"ids" comment:"要删除的员工用户ID列表"`
}

// BizStaffStatus 状态切换请求体：2 正常 / 1 停用。
type BizStaffStatus struct {
	Status string `json:"status" comment:"状态：2正常 1停用"`
}

// BizStaffAudit 微信自助注册账号的审核请求体。
//
//   - Approve=true  通过：StationIds 必须是有效业务站点（type 1/3）且至少一个。
//     不绑站点的回收员虽然能登录，但派单下拉（StaffOptions）是从
//     biz_staff_station 取人，等于永远派不到他，所以这里强制必填。
//   - Approve=false 驳回：Remark 必填，会原样返回给小程序端展示，
//     让申请人知道要补什么，而不是只看得到「审核未通过」。
type BizStaffAudit struct {
	Approve    bool   `json:"approve" comment:"true 通过 / false 驳回"`
	StationIds []int  `json:"stationIds" comment:"通过时的归属站点ID列表（至少一个）"`
	Remark     string `json:"remark" comment:"审核意见；驳回时必填"`
}

// BizStaffItem 列表行。只暴露前端需要的字段，password / salt 不参与任何响应。
type BizStaffItem struct {
	UserId   int    `json:"userId"`
	Username string `json:"username"`
	// StaffNo 员工编号（YG001）。列表第一列展示它而不是 userId：
	// user_id 是自增主键，删号会跳号，对外沟通也不便。
	StaffNo    string `json:"staffNo"`
	NickName   string `json:"nickName"`
	WxNickName string `json:"wxNickName"`
	Phone      string `json:"phone"`
	Sex        string `json:"sex"`
	// RoleId 只在服务端内部用（拼角色名/角色标识），不对外暴露主键。
	RoleId       int      `json:"-"`
	RoleKey      string   `json:"roleKey"`
	RoleName     string   `json:"roleName"`
	StationIds   []int    `json:"stationIds"`
	StationNames []string `json:"stationNames"`
	// NeedStation 该员工的角色是否需要绑定归属站点。前端据此决定「站点」列
	// 是否显示、编辑时是否必填，不再靠 roleKey == 'station_admin' 写死判断。
	NeedStation bool      `json:"needStation"`
	Status      string    `json:"status"`
	Remark      string    `json:"remark"`
	CreatedAt   time.Time `json:"createdAt"`
	// 审核相关：AuditStatus 0 待审核 / 1 已通过 / 2 已驳回。
	// WxBound 只暴露「是否微信注册」，不暴露 openid 本身。
	AuditStatus int        `json:"auditStatus"`
	AuditRemark string     `json:"auditRemark"`
	AuditAt     *time.Time `json:"auditAt"`
	WxBound     bool       `json:"wxBound"`
}
