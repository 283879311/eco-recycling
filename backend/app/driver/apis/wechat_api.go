package apis

import (
	"errors"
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
		// 账号被删除后 token 可能还在有效期内。这里必须按「登录失效」返回 401：
		// 小程序只在 401 时清 token 并回登录页；若按普通业务码 400 返回，它会
		// 继续拿这个已失效的身份去调业务接口，先弹一句「登录已失效，请重新登录」，
		// 把真正的原因盖掉。
		var be *service.BizError
		if errors.As(err, &be) && be.Code == service.CodeWxDeleted {
			fail(&e.Api, 401, "账号已被删除，请重新登录")
			return
		}
		handleBizErr(&e.Api, err)
		return
	}
	ok(&e.Api, meResp(res), "ok")
}

// meResp 登录结果 → /me 响应体。Me 与 UpdateProfile 共用，避免两处字段写歪。
func meResp(res *service.WxLoginResult) dto.WxMeResp {
	return dto.WxMeResp{
		UserId:       res.UserId,
		NickName:     res.NickName,
		WxNickName:   res.WxNickName,
		Phone:        res.Phone,
		StaffNo:      res.StaffNo,
		AuditStatus:  res.AuditStatus,
		AuditRemark:  res.AuditRemark,
		RoleKey:      res.RoleKey,
		RoleName:     res.RoleName,
		StationNames: res.StationNames,
	}
}

// UpdateProfile 司机自助补资料：姓名、手机号、用户昵称。免审核校验（挂在只验
// JWT 的路由组）：待审核的司机也应该能先把自己填清楚，管理员在审核列表里才
// 认得出人。三个字段都可独立提交，未提交的项保持不变。
func (e WeChatApi) UpdateProfile(c *gin.Context) {
	var req dto.WxProfileReq
	if err := e.MakeContext(c).MakeOrm().Bind(&req, binding.JSON).Errors; err != nil {
		e.Error(400, err, err.Error())
		return
	}

	driverId := getDriverId(c)
	if driverId == 0 {
		fail(&e.Api, 401, "回收员身份无效")
		return
	}

	// 昵称有两个入参名：wxNickName 是正式字段，nickName 只为老客户端保留。
	// 归并与冲突判定放在 DTO 里（有单测），不让这段协议散落在 handler：
	// 两个字段同时给且值不同时直接 400，避免静默取一个造成「发 A 存 B」。
	nickName, err := req.ResolveWxNickName()
	if err != nil {
		fail(&e.Api, 400, err.Error())
		return
	}
	in := service.UpdateProfileInput{
		RealName:   req.RealName,
		Phone:      req.Phone,
		WxNickName: nickName,
	}

	res, err := service.NewWeChatService(e.Orm).UpdateProfile(driverId, in)
	if err != nil {
		handleBizErr(&e.Api, err)
		return
	}
	ok(&e.Api, meResp(res), "已保存")
}

// issueToken 用司机端 JWT 实例签发 token。复用同一个 PayloadFunc，
// 保证微信登录与账号密码登录发出去的 claim 完全一致——
// 下游 getDriverId / 审核中间件都只认 driverId 这一个字段。
func (e WeChatApi) issueToken(res *service.WxLoginResult, msg string) {
	// 微信注册接口（兼容旧客户端的 /wx-register）返回的结果没有角色字段，
	// 但这类账号必然是回收员，兜底填上，保证 token 里一定有 rolekey。
	roleKey := res.RoleKey
	if roleKey == "" {
		roleKey = service.RecyclerRoleKey
	}
	token, expire, err := middleware.GetDriverAuthMiddleware().TokenGenerator(map[string]interface{}{
		"user": handler.DriverUser{
			UserId:   int64(res.UserId),
			Username: res.Username,
			RoleKey:  roleKey,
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
		WxNickName:  res.WxNickName,
		Phone:       res.Phone,
		StaffNo:     res.StaffNo,
		AuditStatus: res.AuditStatus,
		AuditRemark: res.AuditRemark,
		RoleKey:     roleKey,
		RoleName:    res.RoleName,
	}, msg)
}
