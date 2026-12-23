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

// WeChatApi 小程序微信登录与自助资料。
//
// 与 AuthApi（账号密码登录）并存但不共用：后者走框架 LoginHandler，
// 前者需要先换 openid 再决定「已注册发正式 token，还是未注册发待补资料令牌」，
// 中间多一步业务判断。
type WeChatApi struct {
	api.Api
}

// Login 微信一键登录。免 JWT。
//
// 已绑定微信的账号直接签发正式 token；未注册的微信不建号，签发待补资料令牌
// （NeedProfile=true，staffId=0 + wxopenid claim），由小程序跳到补资料页，
// 首次提交姓名+手机号（/app/staff/profile）时才创建待审核账号。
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

// Me 查询自身资料与审核状态。挂 JWT 但不挂审核中间件——
// 这是待审核账号唯一能调的接口。
func (e WeChatApi) Me(c *gin.Context) {
	if err := e.MakeContext(c).MakeOrm().Errors; err != nil {
		fail(&e.Api, 500, err.Error())
		return
	}
	staffId := getStaffId(c)
	svc := service.NewWeChatService(e.Orm)
	var res *service.WxLoginResult
	var err error
	if staffId == 0 {
		// 待补资料令牌还没有对应的 sys_user 行，按 wxopenid 返回空资料让补资料页能渲染。
		openid := getPendingOpenid(c)
		if openid == "" {
			fail(&e.Api, 401, "回收员身份无效")
			return
		}
		res, err = svc.PendingMe(openid)
	} else {
		res, err = svc.Me(staffId)
	}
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
		WxBound:      res.WxBound,
	}
}

// UpdateProfile 回收人员自助补资料：姓名、手机号、用户昵称。免审核校验（挂在只验
// JWT 的路由组）：待审核的回收人员也应该能先把自己填清楚，管理员在审核列表里才
// 认得出人。三个字段都可独立提交，未提交的项保持不变。
func (e WeChatApi) UpdateProfile(c *gin.Context) {
	var req dto.WxProfileReq
	if err := e.MakeContext(c).MakeOrm().Bind(&req, binding.JSON).Errors; err != nil {
		e.Error(400, err, err.Error())
		return
	}

	staffId := getStaffId(c)
	openid := ""
	if staffId == 0 {
		// 待补资料阶段：还没有 sys_user 行，首次提交姓名+手机号时创建账号。
		openid = getPendingOpenid(c)
		if openid == "" {
			fail(&e.Api, 401, "回收员身份无效")
			return
		}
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

	svc := service.NewWeChatService(e.Orm)
	var res *service.WxLoginResult
	if staffId == 0 {
		res, err = svc.RegisterPending(openid, getPendingUnionid(c), in)
	} else {
		res, err = svc.UpdateProfile(staffId, in)
	}
	if err != nil {
		handleBizErr(&e.Api, err)
		return
	}
	ok(&e.Api, meResp(res), "已保存")
}

// BindWechat 当前登录账号自助绑定微信。免审核校验（挂在只验 JWT 的组）。
//
// 给管理账号与后台创建的员工账号提供入口：先用账号密码登录小程序，再把当前
// 微信绑定到本账号；绑定后即可用微信一键登录本账号，无需担心误点微信登录
// 建出回收员影子号。
func (e WeChatApi) BindWechat(c *gin.Context) {
	var req dto.WxBindWechatReq
	if err := e.MakeContext(c).MakeOrm().Bind(&req, binding.JSON).Errors; err != nil {
		e.Error(400, err, err.Error())
		return
	}
	staffId := getStaffId(c)
	if staffId == 0 {
		fail(&e.Api, 401, "回收员身份无效")
		return
	}
	res, err := service.NewWeChatService(e.Orm).BindWechat(staffId, req.Code)
	if err != nil {
		handleBizErr(&e.Api, err)
		return
	}
	ok(&e.Api, meResp(res), "微信绑定成功")
}

// issueToken 用回收人员端 JWT 实例签发 token。复用同一个 PayloadFunc，
// 保证微信登录与账号密码登录发出去的 claim 完全一致——
// 下游 getStaffId / 审核中间件都只认 staffId 这一个字段。
func (e WeChatApi) issueToken(res *service.WxLoginResult, msg string) {
	// 待补资料：账号还没建，签发一个 staffId=0 + wxopenid 的临时令牌。
	// 小程序拿它进补资料页调 /me、/profile；提交姓名+手机号建号后，
	// StaffIdentityHandler 会按 wxopenid 把它解析成真实账号，不用重新登录。
	if res.NeedProfile && res.PendingOpenid != "" {
		token, expire, err := middleware.GetStaffAuthMiddleware().TokenGenerator(map[string]interface{}{
			"user": handler.StaffUser{
				Username:  "wx_" + res.PendingOpenid,
				RoleKey:   service.RecyclerRoleKey,
				Status:    "2",
				WxOpenid:  res.PendingOpenid,
				WxUnionid: res.PendingUnionid,
			},
		})
		if err != nil {
			e.Error(500, err, "签发登录凭证失败")
			return
		}
		ok(&e.Api, dto.WxLoginResp{
			NeedProfile: true,
			Token:       token,
			Expire:      expire.Format(time.RFC3339),
			AuditStatus: 0,
			RoleKey:     service.RecyclerRoleKey,
			RoleName:    "回收员",
		}, msg)
		return
	}

	// 角色字段兜底：正常登录结果必带 roleKey；缺省时按回收员处理，
	// 保证 token 里一定有 rolekey。
	roleKey := res.RoleKey
	if roleKey == "" {
		roleKey = service.RecyclerRoleKey
	}
	token, expire, err := middleware.GetStaffAuthMiddleware().TokenGenerator(map[string]interface{}{
		"user": handler.StaffUser{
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
