package dto

// WxLoginReq 微信登录请求体。code 来自 wx.login()，一次性，用完即废。
type WxLoginReq struct {
	Code string `json:"code" binding:"required" comment:"wx.login 获取的临时凭证"`
}

// WxRegisterReq 微信自助注册请求体。
// registerToken 由 wx-login 在「该微信还没有账号」时下发，10 分钟有效、只能用一次。
type WxRegisterReq struct {
	RegisterToken string `json:"registerToken" binding:"required" comment:"一次性注册凭证"`
	NickName      string `json:"nickName" binding:"required" comment:"微信昵称"`
	// Phone 手机号选填：微信 / 内部账号 / 手机号三种登录标识有一个就能登录，
	// 所以在注册这一步不阻塞流程，缺的由管理员在后台补录。
	Phone string `json:"phone" comment:"手机号（选填，11 位）"`
}

// WxLoginResp 登录与注册共用的响应体。
//
// NeedProfile 是旧版两步注册流程的遗留字段，现在首次登录直接建号并返回
// AuditStatus=0（待审核），它恒为 false，保留只为兼容旧客户端。
type WxLoginResp struct {
	NeedProfile   bool   `json:"needProfile"`
	RegisterToken string `json:"registerToken,omitempty"`
	Token         string `json:"token,omitempty"`
	Expire        string `json:"expire,omitempty"`
	UserId        int    `json:"userId,omitempty"`
	NickName      string `json:"nickName,omitempty"`
	WxNickName    string `json:"wxNickName,omitempty"`
	Phone         string `json:"phone,omitempty"`
	StaffNo       string `json:"staffNo,omitempty"`
	AuditStatus   int    `json:"auditStatus"`
	AuditRemark   string `json:"auditRemark,omitempty"`
	// RoleKey 决定登录后进哪套首页：recycler 进工作台，
	// station_chief / station_admin / admin 进管理台。
	RoleKey  string `json:"roleKey,omitempty"`
	RoleName string `json:"roleName,omitempty"`
}

// WxMeResp 自身资料与审核状态。待审核的账号只能调这一个接口。
//
// StaffNo 是待审核阶段唯一能指认申请人的标识：这类账号没有姓名，
// 小程序端要把编号显示给本人，管理员按编号审核。
type WxMeResp struct {
	UserId int `json:"userId"`
	// NickName 姓名（后台维护）；WxNickName 微信昵称（司机自助填）。两者并存，
	// 小程序个人中心分别展示，姓名不可在此修改。
	NickName    string `json:"nickName"`
	WxNickName  string `json:"wxNickName"`
	Phone       string `json:"phone"`
	StaffNo     string `json:"staffNo"`
	AuditStatus int    `json:"auditStatus"`
	AuditRemark string `json:"auditRemark"`
	// RoleKey 角色标识，小程序据此分流；RoleName 是中文名，用于管理台标题。
	RoleKey  string `json:"roleKey,omitempty"`
	RoleName string `json:"roleName,omitempty"`
	// StationNames 站长直绑站点名。为空表示「全部站点」或不适用（回收员）。
	StationNames []string `json:"stationNames,omitempty"`
}

// WxProfileReq 司机自助修改资料。目前只有昵称一项，允许为空（清空后退回显示工号）。
type WxProfileReq struct {
	NickName string `json:"nickName" comment:"微信昵称，可为空"`
}
