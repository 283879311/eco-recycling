"""JWT claim 双写：新 token 同时带 staffId 与 driverId，读取以 staffId 优先。"""
import io

BASE = '/home/hp/go-admin/backend/'


def patch(path, jobs):
    s = io.open(path, encoding='utf-8').read()
    for old, new in jobs:
        n = s.count(old)
        if n != 1:
            raise SystemExit('FAIL %s matched %d: %r' % (path, n, old[:80]))
        s = s.replace(old, new)
    io.open(path, 'w', encoding='utf-8').write(s)
    print('ok', path.split('/')[-1])


patch(BASE + 'common/middleware/handler/staff_auth_handler.go', [
    # 签发：两个键都写，旧客户端/token 仍能读 driverId
    ('''		return jwt.MapClaims{
			jwt.IdentityKey: int64(u.UserId),
			jwt.NiceKey:     u.Username,
			"driverId":      int64(u.UserId),
			"rolekey":       u.RoleKey,
		}''',
     '''		// staffId 与 driverId 双写：旧 token 只认 driverId，新代码只读 staffId，
		// 过渡期内两者同值。删旧键时去掉相应一行即可。
		return jwt.MapClaims{
			jwt.IdentityKey: int64(u.UserId),
			jwt.NiceKey:     u.Username,
			"staffId":       int64(u.UserId),
			"driverId":      int64(u.UserId),
			"rolekey":       u.RoleKey,
		}'''),

    # 还原上下文：staffId 优先
    ('''// StaffIdentityHandler 从 claim 还原司机上下文
func StaffIdentityHandler(c *gin.Context) interface{} {
	claims := jwt.ExtractClaims(c)
	return map[string]interface{}{
		"driverId": claims["driverId"],''',
     '''// StaffIdentityHandler 从 claim 还原回收人员上下文（staffId 优先，兼容旧 token）。
func StaffIdentityHandler(c *gin.Context) interface{} {
	claims := jwt.ExtractClaims(c)
	staffId := claims["staffId"]
	if staffId == nil {
		staffId = claims["driverId"]
	}
	return map[string]interface{}{
		"staffId":  staffId,
		"driverId": claims["driverId"],'''),
])

patch(BASE + 'common/middleware/staff_approved.go', [
    ('''	if id := claimInt64(claims["driverId"]); id != 0 {
		return id
	}''',
     '''	if id := claimInt64(claims["staffId"]); id != 0 {
		return id
	}
	// 旧 token 只有 driverId，过渡期内继续认。
	if id := claimInt64(claims["driverId"]); id != 0 {
		return id
	}'''),
])

patch(BASE + 'app/staff/apis/base.go', [
    ('''	v := claims["driverId"]''',
     '''	v := claims["staffId"]
	if v == nil {
		// 旧 token 只有 driverId，过渡期内继续认。
		v = claims["driverId"]
	}'''),
])

patch(BASE + 'common/middleware/staff_auth.go', [
    ('// driverAuthMiddleware 司机端独立 JWT 实例（进程内单例），与后台 admin 完全隔离。',
     '// staffAuthMiddleware 回收人员端独立 JWT 实例（进程内单例），与后台 admin 完全隔离。'),
    ('var driverAuthMiddleware *jwt.GinJWTMiddleware', 'var staffAuthMiddleware *jwt.GinJWTMiddleware'),
    ('		Realm:           "gaclean-driver",', '		Realm:           "gaclean-staff",'),
    ('	driverAuthMiddleware = mw', '	staffAuthMiddleware = mw'),
    ('''	if driverAuthMiddleware == nil {
		if _, err := StaffAuthInit(); err != nil {
			panic("driver JWT middleware init failed: " + err.Error())
		}
	}
	return driverAuthMiddleware''',
     '''	if staffAuthMiddleware == nil {
		if _, err := StaffAuthInit(); err != nil {
			panic("staff JWT middleware init failed: " + err.Error())
		}
	}
	return staffAuthMiddleware'''),
])
