package apis

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-admin-team/go-admin-core/v2/sdk/api"

	"go-admin/app/biz/dto"
	"go-admin/app/biz/service"
	"go-admin/common/middleware"
	"go-admin/common/middleware/handler"
)

// WeChatApi 小程序微信登录与自助注册。
//
// 与 AuthApi（账号密码登录）并存但不共用：后者走框架 LoginHandler，
// 前者需要先换 openid 再决定「发 token 还是发注册凭证」，中间多一步业务判断。
type WeChatApi struct {
	api.Api
}

// Login 微信一键登录。免 JWT。
//
// 首次登录也不跳任何资料页：服务端直接建号（待审核）并签发 token，
// 前端拿 auditStatus=0 直接进审核等待页。
func (e WeChatApi) Login(c *gin.Context) {
	var req dto.WxLoginReq
	if err := e.MakeContext(c).MakeOrm().Bind(&req, binding.JSON).Errors; err != nil {
		e.Error(400, err, err.Error())
		return
	}

	res, err := service.NewWeChatService(e.Orm).Login(req.Code)
	if err != nil {
		handleBizErr(&e.Api, err)
		return
	}
	e.issueToken(res, "登录成功")
}

// Register 微信自助注册。创建即「待审核」，但仍签发 token——
// 否则申请人看不到「审核中/已驳回」页面，每次打开都只是登录页。
func (e WeChatApi) Register(c *gin.Context) {
	var req dto.WxRegisterReq
	if err := e.MakeContext(c).MakeOrm().Bind(&req, binding.JSON).Errors; err != nil {
		e.Error(400, err, err.Error())
		return
	}

	res, err := service.NewWeChatService(e.Orm).Register(req.RegisterToken, req.NickName, req.Phone)
	if err != nil {
		handleBizErr(&e.Api, err)
		return
	}
	e.issueToken(res, "注册成功，等待管理员审核")
}

// Me 查询自身资料与审核状态。挂 JWT 但不挂审核中间件——
// 这是待审核账号唯一能调的接口。
func (e WeChatApi) Me(c *gin.Context) {
	if err := e.MakeContext(c).MakeOrm().Errors; err != nil {
		fail(&e.Api, 500, err.Error())
		return
	}
	driverId := getDriverId(c)
	if driverId == 0 {
		fail(&e.Api, 401, "回收员身份无效")
		return
	}

	res, err := service.NewWeChatService(e.Orm).Me(driverId)
	if err != nil {
		handleBizErr(&e.Api, err)
		return
	}
	ok(&e.Api, dto.WxMeResp{
		UserId:      res.UserId,
		NickName:    res.NickName,
		StaffNo:     res.StaffNo,
		AuditStatus: res.AuditStatus,
		AuditRemark: res.AuditRemark,
	}, "ok")
}

// issueToken 用司机端 JWT 实例签发 token。复用同一个 PayloadFunc，
// 保证微信登录与账号密码登录发出去的 claim 完全一致——
// 下游 getDriverId / 审核中间件都只认 driverId 这一个字段。
func (e WeChatApi) issueToken(res *service.WxLoginResult, msg string) {
	token, expire, err := middleware.GetDriverAuthMiddleware().TokenGenerator(map[string]interface{}{
		"user": handler.DriverUser{
			UserId:   int64(res.UserId),
			Username: res.Username,
			Status:   "2",
		},
	})
	if err != nil {
		e.Error(500, err, "签发登录凭证失败")
		return
	}
	ok(&e.Api, dto.WxLoginResp{
		Token:       token,
		Expire:      expire.Format(time.RFC3339),
		UserId:      res.UserId,
		NickName:    res.NickName,
		StaffNo:     res.StaffNo,
		AuditStatus: res.AuditStatus,
		AuditRemark: res.AuditRemark,
	}, msg)
}
