package dto

import (
	"errors"
	"strings"
)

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
	// NickName 姓名；WxNickName 用户昵称。两者并存，小程序个人中心分别展示。
	// 姓名允许回收人员在首次登录时自助补录一次，之后由后台维护（见 UpdateProfile）。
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

// WxProfileReq 回收人员自助补资料。
//
// 三个字段都用指针：nil 表示本次不提交这一项，非 nil（含 ""）按提交值处理。
// 这样「只改昵称」与「姓名、手机号、昵称一起提交」共用同一个接口，
// 旧客户端只发 nickName 也照旧生效。
type WxProfileReq struct {
	RealName   *string `json:"realName" comment:"姓名，首次登录必填；有值后只读"`
	Phone      *string `json:"phone" comment:"手机号，首次登录必填，11 位"`
	WxNickName *string `json:"wxNickName" comment:"用户昵称，可为空"`
	NickName   *string `json:"nickName" comment:"兼容旧客户端，语义等同 wxNickName"`
}

// ResolveWxNickName 归并昵称的两个入参字段。
//
// wxNickName 是正式字段，nickName 只用于兼容已发布的老客户端：
//   - 只给一个：用那一个；
//   - 两个都给且值相同：用 wxNickName，结果等价；
//   - 两个都给但值不同：报错。同一语义只能有一个值——
//     静默取其中一个，会让「前端以为发的是 A、库里存的是 B」永远查不出来。
func (r *WxProfileReq) ResolveWxNickName() (*string, error) {
	if r.WxNickName != nil && r.NickName != nil {
		if strings.TrimSpace(*r.WxNickName) != strings.TrimSpace(*r.NickName) {
			return nil, errors.New("wxNickName 与 nickName 不一致，请只提交其中一个")
		}
		return r.WxNickName, nil
	}
	if r.WxNickName != nil {
		return r.WxNickName, nil
	}
	return r.NickName, nil
}
