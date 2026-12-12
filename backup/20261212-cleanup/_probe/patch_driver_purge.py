import io

ROOT = '/home/hp/go-admin/backend/'

def patch(path, pairs):
    p = ROOT + path
    t = io.open(p, encoding='utf-8').read()
    for old, new in pairs:
        n = t.count(old)
        if n == 0:
            print('MISS %s :: %s' % (path, old.split('\n')[0][:70]))
            continue
        t = t.replace(old, new)
    io.open(p, 'w', encoding='utf-8').write(t)
    print('patched', path)

# 1) 员工端 JWT：去掉 driverId 双写与兜底
patch('common/middleware/handler/staff_auth_handler.go', [
("""		// staffId 与 staffId 双写：旧 token 只认 staffId，新代码只读 staffId，
		// 过渡期内两者同值。删旧键时去掉相应一行即可。
		return jwt.MapClaims{
			jwt.IdentityKey: int64(u.UserId),
			jwt.NiceKey:     u.Username,
			"staffId":       int64(u.UserId),
			"staffId":      int64(u.UserId),
			"rolekey":       u.RoleKey,
		}""",
"""		return jwt.MapClaims{
			jwt.IdentityKey: int64(u.UserId),
			jwt.NiceKey:     u.Username,
			"staffId":       int64(u.UserId),
			"rolekey":       u.RoleKey,
		}"""),
("""// StaffIdentityHandler 从 claim 还原回收人员上下文（staffId 优先，兼容旧 token）。
func StaffIdentityHandler(c *gin.Context) interface{} {
	claims := jwt.ExtractClaims(c)
	staffId := claims["staffId"]
	if staffId == nil {
		staffId = claims["staffId"]
	}
	return map[string]interface{}{
		"staffId":  staffId,
		"staffId": claims["staffId"],
		"username": claims["nice"],
		"rolekey":  claims["rolekey"],
	}
}""",
"""// StaffIdentityHandler 从 claim 还原回收人员上下文。
func StaffIdentityHandler(c *gin.Context) interface{} {
	claims := jwt.ExtractClaims(c)
	return map[string]interface{}{
		"staffId":  claims["staffId"],
		"username": claims["nice"],
		"rolekey":  claims["rolekey"],
	}
}"""),
])

patch('app/staff/apis/base.go', [
("""	v := claims["staffId"]
	if v == nil {
		// 旧 token 只有 staffId，过渡期内继续认。
		v = claims["staffId"]
	}""",
"""	v := claims["staffId"]"""),
])

patch('common/middleware/staff_approved.go', [
("""	// 旧 token 只有 staffId，过渡期内继续认。
	if id := claimInt64(claims["staffId"]); id != 0 {
		return id
	}
""", ""),
])

# 2) DTO：去掉兼容字段与三个 MarshalJSON 旧键输出
patch('app/biz/dto/admin_dto.go', [
("""	StaffId    int64      `json:"staffId"`
	// StaffId 过渡期兼容：旧后台页面/旧脚本只传 staffId，服务层按 staffId 兜底。
	StaffId   int64      `json:"staffId"`
""",
"""	StaffId    int64      `json:"staffId"`
"""),
("""// MarshalJSON 过渡期同时输出 staffId / driverName。
//
// 小程序旧版本和后台旧缓存页面读的是旧字段名，这里一次性补上，避免为了
// 一个改名让线上正在使用的版本读不到回收人员。删旧字段时整块删掉即可。
func (o AdminOrderItem) MarshalJSON() ([]byte, error) {
	type alias AdminOrderItem
	return json.Marshal(struct {
		alias
		StaffId   int64  `json:"staffId"`
		StaffName string `json:"driverName"`
	}{alias(o), o.StaffId, o.StaffName})
}

""", ""),
("""// MarshalJSON 过渡期同时输出 driverName，口径同 AdminOrderItem。
func (r TraceResp) MarshalJSON() ([]byte, error) {
	type alias TraceResp
	return json.Marshal(struct {
		alias
		StaffName string `json:"driverName"`
	}{alias(r), r.StaffName})
}

""", ""),
("""// MarshalJSON 过渡期同时输出 staffId，口径同 AdminOrderItem。
func (w WeightStat) MarshalJSON() ([]byte, error) {
	type alias WeightStat
	return json.Marshal(struct {
		alias
		StaffId int64 `json:"staffId"`
	}{alias(w), w.StaffId})
}

""", ""),
])

# 3) 服务层：去掉 driverId 回填
patch('app/biz/service/admin_service.go', [
("""	// 过渡期：旧后台页面仍只传 staffId，回填一次，旧字段删掉后整段删除。
	if req.StaffId <= 0 {
		req.StaffId = req.StaffId
	}
""", ""),
])

# 4) 订单模型：删 MarshalJSON 旧键与旧索引名
patch('app/biz/models/biz_order.go', [
("""// MarshalJSON 过渡期同时输出 staffId。
//
// 小程序旧版本与后台旧缓存页面读的是 staffId；字段已按 staff 命名，
// 这里补一份旧键，删除旧字段时整块删掉即可。
func (o BizOrder) MarshalJSON() ([]byte, error) {
	type alias BizOrder
	return json.Marshal(struct {
		alias
		StaffId int64 `json:"staffId"`
	}{alias(o), o.StaffId})
}

""", ""),
("index:idx_driver_status", "index:idx_staff_status"),
])

# 5) 路由：只挂 /app/staff
patch('app/staff/router/staff_router.go', [
("""// 同一批 handler 同时挂两个前缀：/app/staff 是当前入口，/app/driver 是线上
// 旧版小程序仍在使用的历史入口。两套前缀共用同一套中间件与限流，业务代码
// 不区分来源；等确认没有旧版本在线后，删掉数组里的旧前缀即可。""",
"""// 小程序端统一前缀 /app/staff。历史前缀 /app/driver 已于 2026-12-10 下线，
// 旧版客户端发来的请求会直接 404。"""),
("""	for _, prefix := range []string{"/app/driver", "/app/staff"} {
		registerStaffRoutes(r, mw, prefix)
	}""",
"""	registerStaffRoutes(r, mw, "/app/staff")"""),
])

# 6) 后台旧下拉路径
patch('app/biz/router/biz_router.go', [
("""		order.GET("/driver-options", api.StaffOptions)
""", ""),
])

# 7) swagger 参数名与旧前缀注释
patch('app/biz/apis/admin_api.go', [
('// @Param driverId query int false "回收人员ID"', '// @Param staffId query int false "回收人员ID"'),
])
