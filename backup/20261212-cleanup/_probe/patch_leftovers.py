import io

ROOT = '/home/hp/go-admin/backend/'

def patch(path, pairs):
    p = ROOT + path
    t = io.open(p, encoding='utf-8').read()
    for old, new in pairs:
        n = t.count(old)
        if n == 0:
            print('MISS %s :: %s' % (path, old.split('\n')[0][:60]))
            continue
        t = t.replace(old, new)
    io.open(p, 'w', encoding='utf-8').write(t)
    print('patched', path)

patch('app/biz/dto/staff_dashboard_dto.go', [
("""// MarshalJSON 过渡期同时输出 driverName，口径同后台列表。
func (i StaffRecentItem) MarshalJSON() ([]byte, error) {
	type alias StaffRecentItem
	return json.Marshal(struct {
		alias
		StaffName string `json:"driverName"`
	}{alias(i), i.StaffName})
}

""", ""),
])

patch('app/biz/service/admin_service.go', [
("\tvar driverName string", "\tvar staffName string"),
("\t\t).Scan(&driverName).Error; err != nil {", "\t\t).Scan(&staffName).Error; err != nil {"),
("Order: order, StaffName: driverName, Loads: loads,", "Order: order, StaffName: staffName, Loads: loads,"),
])

patch('app/staff/apis/base.go', [
("// driverRoleKey 取当前登录人的角色 key。", "// staffRoleKey 取当前登录人的角色 key。"),
("func driverRoleKey(c *gin.Context) string {", "func staffRoleKey(c *gin.Context) string {"),
("// getDriverOperator 组装操作人信息", "// getStaffOperator 组装操作人信息"),
("func getDriverOperator(c *gin.Context) dto.OperatorInfo {", "func getStaffOperator(c *gin.Context) dto.OperatorInfo {"),
("RoleKey: driverRoleKey(c)", "RoleKey: staffRoleKey(c)"),
])

patch('app/staff/apis/manager_api.go', [
("getDriverOperator(c)", "getStaffOperator(c)"),
])

patch('app/biz/service/community_service.go', [
("// ListForDriver 回收人员端站点列表", "// ListForStaff 回收人员端站点列表"),
("func (e *BizCommunityService) ListForDriver(req *dto.StationListReq)", "func (e *BizCommunityService) ListForStaff(req *dto.StationListReq)"),
])

patch('app/staff/apis/station_api.go', [
("ListForDriver(&req)", "ListForStaff(&req)"),
])

patch('app/staff/apis/auth_api.go', [
("// 校验 sys_user + driver 角色，签发独立 JWT。", "// 校验 sys_user + 回收人员角色，签发独立 JWT。"),
])
