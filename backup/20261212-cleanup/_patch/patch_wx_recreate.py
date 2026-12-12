# -*- coding: utf-8 -*-
"""删除过的微信不再被永久拉黑：允许重新注册成待审核账号。

两处改动：
1. WeChatService.Login 去掉「发现软删账号就报错」的拦截分支 —— 索引已改成
   (wx_openid, deleted_at)，可以正常建新号。
2. WeChatApi.Me 在「账号不存在/已删除」时返回 401，而不是 400。小程序
   request.js 只把 401 当成掉线（清 token 回登录页），400 会被当成普通业务
   错误，于是继续拿旧 token 撞业务接口，先弹一句误导的「登录已失效，请重新登录」。
"""
import io
import sys

SVC = "/home/hp/go-admin/backend/app/biz/service/wechat_service.go"
API = "/home/hp/go-admin/backend/app/driver/apis/wechat_api.go"

# ---------- 1) Login：删掉拦截分支 ----------
s = io.open(SVC, encoding="utf-8").read()
OLD = """	// 软删的账号仍然占着 openid 唯一索引。不单独判断的话，注册会在写入时
	// 撞唯一键，前端只会看到一句「注册失败」，没人知道是历史账号的原因。
	var removed int64
	if err := s.db.Unscoped().Model(&adminModels.SysUser{}).
		Where("wx_openid = ? AND deleted_at <> 0", sess.OpenId).Count(&removed).Error; err != nil {
		return nil, err
	}
	if removed > 0 {
		return nil, bizErr(CodeWxDeleted, "该微信曾注册的账号已被删除，请联系管理员恢复")
	}

	// 这个微信还没有账号：直接建号，注册即进入「待审核」。
"""
NEW = """	// 这个微信还没有活跃账号：直接建号，注册即进入「待审核」。
	//
	// 曾经注册过、后来被管理员删除的微信，这里同样走建新号，不拦。原来的做法
	// 是发现软删记录就报「请联系管理员恢复」，但后台没有恢复入口，等于把这个
	// 微信永久拉黑 —— 而一个从没注册过的微信反而能自由注册，逻辑上说不过去。
	// 现在唯一索引是 (wx_openid, deleted_at)，软删行不再占用 openid；新号仍是
	// 「待审核」，管理员重新审核才放行，所以删除动作依然有效。老账号的历史作业
	// 记录继续挂在老 user_id 上，不会被新号顶替。
"""
if OLD not in s:
    print("NO MATCH login block")
    sys.exit(1)
s = s.replace(OLD, NEW, 1)
io.open(SVC, "w", encoding="utf-8").write(s)
print("login 拦截已移除")

# ---------- 2) Me：账号已删按 401 返回 ----------
a = io.open(API, encoding="utf-8").read()
OLD2 = """	res, err := service.NewWeChatService(e.Orm).Me(driverId)
	if err != nil {
		handleBizErr(&e.Api, err)
		return
	}"""
NEW2 = """	res, err := service.NewWeChatService(e.Orm).Me(driverId)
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
	}"""
if OLD2 not in a:
    print("NO MATCH me handler")
    sys.exit(1)
a = a.replace(OLD2, NEW2, 1)

if '"errors"' not in a:
    # 补 import
    a = a.replace('import (\n', 'import (\n\t"errors"\n', 1)

io.open(API, "w", encoding="utf-8").write(a)
print("Me 401 映射已加")
