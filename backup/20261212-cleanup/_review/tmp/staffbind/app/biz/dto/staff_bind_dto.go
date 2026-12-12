package dto

// StaffBindByQRReq 小程序扫码绑定入参。
//
// 不带任何身份字段：身份由 scene（后台发的一次性码）确定，
// 微信身份由 code 换取，两者都不由客户端声明，避免「声明我是谁」的越权面。
type StaffBindByQRReq struct {
	// Scene 小程序码里带的一次性凭证，扫码后由页面读出。
	Scene string `json:"scene" binding:"required" comment:"绑定码（小程序码 scene）"`
	// Code wx.login 拿到的一次性 code，服务端用它换 openid。
	Code string `json:"code" binding:"required" comment:"微信登录 code"`
}
