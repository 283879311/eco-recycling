import io
import sys

H = "/home/hp/go-admin/backend/common/middleware/handler/"


def patch(path, pairs):
    s = io.open(path, encoding="utf-8").read()
    for old, new in pairs:
        if old not in s:
            print("NO MATCH in", path, "->", old[:60].replace("\n", "\\n"))
            sys.exit(1)
        s = s.replace(old, new, 1)
    io.open(path, "w", encoding="utf-8").write(s)
    print("patched", path)


# ── 1. login.go：验证码字段不再 required，并接收设备令牌 ──────────────────
patch(H + "login.go", [(
    """type Login struct {
	Username string `form:"UserName" json:"username" binding:"required"`
	Password string `form:"Password" json:"password" binding:"required"`
	Code     string `form:"Code" json:"code" binding:"required"`
	UUID     string `form:"UUID" json:"uuid" binding:"required"`
}""",
    """type Login struct {
	Username string `form:"UserName" json:"username" binding:"required"`
	Password string `form:"Password" json:"password" binding:"required"`
	// Code / UUID 刻意不设 required：本机信任令牌有效时可以不带验证码。
	// 「这次是否必须输验证码」由 Authenticator 判断，不能交给绑定层 ——
	// 绑定层只会一刀切地拒绝，免验证码就无从谈起。
	Code        string `form:"Code" json:"code"`
	UUID        string `form:"UUID" json:"uuid"`
	DeviceToken string `form:"DeviceToken" json:"deviceToken"`
}""",
)])

# ── 2. auth.go：设备令牌可顶替验证码；密码通过后滑动续期 ──────────────────
patch(H + "auth.go", [(
    """	if config.ApplicationConfig.Mode != "dev" {
		if !captcha.Verify(loginVals.UUID, loginVals.Code, true) {
			username = loginVals.Username
			msg = "验证码错误"
			status = "1"

			return nil, jwt.ErrInvalidVerificationode
		}
	}""",
    """	if config.ApplicationConfig.Mode != "dev" {
		// 本机信任令牌可以顶替验证码，但只对「签发它的那个账号」有效：
		// 同一台电脑换个用户名登录时令牌对不上 user_id，照样要输验证码。
		// 这里只查 user_id，不查密码 —— 密码仍由下面的 GetUser 校验，
		// 所以令牌泄露也换不来一次没有密码的登录。
		trusted := false
		if loginVals.DeviceToken != "" {
			if uid := TrustedDeviceUserId(db, loginVals.DeviceToken); uid > 0 {
				var owner struct {
					UserId int
				}
				if e := db.Table("sys_user").
					Select("user_id").
					Where("username = ? AND status = '2'", loginVals.Username).
					Scan(&owner).Error; e == nil && owner.UserId == uid {
					trusted = true
				}
			}
		}
		if !trusted && (loginVals.Code == "" || !captcha.Verify(loginVals.UUID, loginVals.Code, true)) {
			username = loginVals.Username
			msg = "验证码错误"
			status = "1"

			return nil, jwt.ErrInvalidVerificationode
		}
	}""",
), (
    """	sysUser, role, e := loginVals.GetUser(db)
	if e == nil {
		username = loginVals.Username

		return map[string]interface{}{"user": sysUser, "role": role}, nil""",
    """	sysUser, role, e := loginVals.GetUser(db)
	if e == nil {
		username = loginVals.Username
		// 密码校验通过之后才续期：错密码的一次请求不该延长令牌寿命。
		if loginVals.DeviceToken != "" {
			TouchTrustedDevice(db, loginVals.DeviceToken)
		}

		return map[string]interface{}{"user": sysUser, "role": role}, nil""",
)])

# ── 3. sys_router.go：注册三个接口 ──────────────────────────────────────
patch("/home/hp/go-admin/backend/app/admin/router/sys_router.go", [(
    """		v1.POST("/login", authMiddleware.LoginHandler)""",
    """		v1.POST("/login", authMiddleware.LoginHandler)
		// 本机信任设备（免验证码）。签发要登录态，校验与撤销必须公开 ——
		// 登录页在拿到 token 之前就要问「要不要显示验证码」。
		v1.POST("/login/device", authMiddleware.MiddlewareFunc(), handler.IssueTrustedDevice)
		v1.GET("/login/device/trust", handler.CheckTrustedDevice)
		v1.DELETE("/login/device", handler.RevokeTrustedDevice)""",
)])
