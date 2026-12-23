package service

import (
	"errors"
	"strings"
	"time"

	coreService "github.com/go-admin-team/go-admin-core/v2/sdk/service"
	"gorm.io/gorm"

	adminModels "go-admin/app/admin/models"
	adminService "go-admin/app/admin/service"
	"go-admin/app/biz/dto"
	"go-admin/app/biz/models"
	"go-admin/common/actions"
	cDto "go-admin/common/dto"
)

// BizStaff 站点员工（回收员/工作人员）维护。
//
// 人员不另建表：员工就是 sys_user 中 role_id 指向 role_key='recycler' 的账号，
// 回收员端登录（StaffAuthenticator）也正是按这个关系判定身份。这里只提供
// 「员工范围内的增删改查」，避免后台用全量用户管理去手工挑角色。
//
// 与站点的归属关系放在关联表 biz_staff_station：一个员工可属于多个站点。
//
// 四处硬约束：
//  1. 新增必须带密码，且落库前由 models.SysUser 的 BeforeCreate 走 bcrypt；
//  2. 修改不允许改账号，密码留空表示不变；
//  3. 删除前检查是否有未完成回收单（status 10/20），有则拒绝，提示改为停用——
//     否则员工的历史趟次会挂在已删除的账号上；
//  4. 状态切换即停用/启用：停用后回收员端登录立刻失效（StaffAuthenticator 校验 status）。
type BizStaff struct {
	coreService.Service
}

// StaffRuleCode 人员维护的业务规则错误码。带业务码的错误由 writeError 映射成
// HTTP 200 + body.code=400；沿用 500 会让前端把「校验没过」当成服务端崩溃。
const StaffRuleCode = "STAFF_RULE_VIOLATION"

// RecyclerRoleKey 回收员角色标识，与小程序端 StaffAuthenticator 使用同一常量语义。
const RecyclerRoleKey = "recycler"

// StationAdminRoleKey 站点管理员：拥有全部站点范围的业务管理员。
//
// 它不是小程序角色 —— StaffAuthenticator 只放行 recycler，所以这个角色的人
// 登录不了回收人员端，也就不需要（也不应该）绑定站点：站点范围直接判全量。
// 权限上与「回收站长」的区别只有站点范围和多出的站点/商品维护，
// 与 admin 的区别是进不了系统设置、角色权限、操作日志。
const StationAdminRoleKey = "station_admin"

// RoleStatusEnabled 角色可用状态。定义在 models 里，这里只是就近引用，
// 避免同一个魔法值在两个包里各写一份。
const RoleStatusEnabled = adminModels.RoleStatusEnabled

// staffUserScope 操作者对「员工」的可见与可写范围。
//
// 所有按 id 的读、改、删、审核都必须经过它，而不只是列表：只在列表上过滤
// 等于 IDOR —— 列表里看不到，拿着 id 直接请求仍然能读到、改到、删到。
//
// 范围口径与回收单一致（见 admin_service.chiefOrderScopeSQL）：站长只管自己
// 直接绑定站点里的人，区域展开不参与。两处若用不同口径，会出现「回收单里看不到
// 的人，却能在员工管理里改」这种自相矛盾。
func (e *BizStaff) staffUserScope(db *gorm.DB, op AuditOperator) *gorm.DB {
	// 员工边界只认 user_type，不认 role_id 集合：角色是可变的，人的归属不会
	// 因为角色改名或新增而改变。这也是「站长天然进入员工管理」的来源。
	db = db.Where("user_type = ?", adminModels.UserTypeCompany)
	switch op.RoleKey {
	case "admin", StationAdminRoleKey:
		return db
	case "station_chief":
		if op.UserId <= 0 {
			return db.Where("1 = 0")
		}
		return db.Where(
			"EXISTS (SELECT 1 FROM biz_staff_station mine "+
				"JOIN biz_staff_station theirs ON theirs.station_id = mine.station_id "+
				"AND theirs.user_id = sys_user.user_id AND theirs.deleted_at = 0 "+
				"WHERE mine.user_id = ? AND mine.deleted_at = 0 AND mine.status = 1)",
			op.UserId,
		)
	default:
		// 其余角色（回收员等）没有进入员工管理的资格，一律空集，不依赖
		// Casbin 之外再判一次「能不能调这个接口」。
		return db.Where("1 = 0")
	}
}

// lockAssignableRole 在事务内锁住「可以分配给员工」的角色，并返回加锁后的行。
//
// 三个条件缺一不可：角色存在、被标记为员工角色（is_staff=1）、处于启用状态。
// 停用的角色不能再分配给新人——否则建出来的员工第二天登录就被中间件挡掉，
// 而管理员在列表里看不出原因。
//
// 必须传事务进来：这把锁要一直持到建号提交为止，和角色删除侧争的是同一行
// （admin service 的 LockRoleById）。分两步——先按 role_key 查出 id，再按主键
// 加锁——是为了让两侧都按主键加锁，加锁顺序一致。
//
// 注意第一步是非锁定读：它会在事务里建立一致性读快照。这里之所以无害，
// 是因为这个快照之后没有被任何判断复用——有效性复核用的是 LockRoleById
// 返回的行（锁定读总是取最新已提交版本），插入也发生在锁之后。
func (e *BizStaff) lockAssignableRole(tx *gorm.DB, key string) (*adminModels.SysRole, error) {
	key = strings.TrimSpace(key)
	if key == "" {
		return nil, bizErr(StaffRuleCode, "请选择员工角色")
	}
	var probe adminModels.SysRole
	if err := tx.Select("role_id").Where("role_key = ?", key).Limit(1).Find(&probe).Error; err != nil {
		e.Log.Errorf("query assignable role %s error: %s", key, err)
		return nil, err
	}
	if probe.RoleId == 0 {
		return nil, bizErr(StaffRuleCode, "角色「"+key+"」不存在、已停用或未被标记为员工角色")
	}
	role, err := adminService.LockRoleById(tx, probe.RoleId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// 查出 id 之后、加锁之前角色被删掉了。这正是本次要堵的那道缝。
			return nil, bizErr(StaffRuleCode, "角色「"+key+"」刚刚被删除，请重新选择")
		}
		e.Log.Errorf("lock role %d error: %s", probe.RoleId, err)
		return nil, err
	}
	// 锁到手之后再判一次：从查询到加锁之间，它可能被改成停用或取消员工角色。
	// role_key 一并复核，防止这个 id 已经不是当初查到的那个角色。
	if role.RoleKey != key || role.IsStaff != 1 || role.Status != RoleStatusEnabled {
		return nil, bizErr(StaffRuleCode, "角色「"+key+"」不存在、已停用或未被标记为员工角色")
	}
	return role, nil
}

// roleByKeyAny 按标识取角色，不限 is_staff / status，只排除已删除。
//
// 编辑时用它判断「提交的角色是不是这个人当前的角色」。当前角色哪怕已经停用、
// 甚至不再算员工角色，也必须能被识别成「没改」——否则这类账号在列表里看得到、
// 点进去却永远保存不了。
func (e *BizStaff) roleByKeyAny(key string) (*adminModels.SysRole, error) {
	key = strings.TrimSpace(key)
	var role adminModels.SysRole
	if err := e.Orm.Where("role_key = ? AND deleted_at = 0", key).Limit(1).Find(&role).Error; err != nil {
		e.Log.Errorf("query role %s error: %s", key, err)
		return nil, err
	}
	if role.RoleId == 0 {
		return nil, bizErr(StaffRuleCode, "角色「"+key+"」不存在")
	}
	return &role, nil
}

// RoleOptions 员工角色下拉。只返回「可分配给员工且已启用」的角色：
// 前端不再手写选项，以后新增角色只要在角色管理里勾上「员工角色」，
// 这里就会自动出现，不需要改代码。
func (e *BizStaff) RoleOptions() ([]dto.StaffRoleOption, error) {
	roles := make([]adminModels.SysRole, 0)
	if err := e.Orm.Where("is_staff = 1 AND status = ? AND deleted_at = 0", RoleStatusEnabled).
		Order("role_sort ASC, role_id ASC").Find(&roles).Error; err != nil {
		e.Log.Errorf("query role options error: %s", err)
		return nil, err
	}
	out := make([]dto.StaffRoleOption, 0, len(roles))
	for _, r := range roles {
		out = append(out, dto.StaffRoleOption{
			RoleKey:     r.RoleKey,
			RoleName:    r.RoleName,
			NeedStation: r.NeedStation == 1,
		})
	}
	return out, nil
}

// assertStationsUsable 校验站点「真实存在 + 在操作者可管理范围内」。
//
// 只校验存在性是不够的：站长拿别的站点 id 也能把自己的员工绑过去，
// 等于绕开了「只能管自己站点」这条约束。
func (e *BizStaff) assertStationsUsable(stationIds []int, op AuditOperator) error {
	ids := uniqueIds(stationIds)
	if len(ids) == 0 {
		return nil
	}
	var count int64
	if err := e.Orm.Model(&models.BizCommunity{}).
		Where("id IN ? AND deleted_at = 0", ids).Count(&count).Error; err != nil {
		e.Log.Errorf("count stations %v error: %s", ids, err)
		return err
	}
	if int(count) != len(ids) {
		return bizErr(StaffRuleCode, "归属站点不存在或已删除，请重新选择")
	}
	return e.assertStationsInScope(ids, op)
}

// staffSelect 列表与详情共用的字段。sex 复用 sys_user 已有列，不新增表。
//
// wx_bound 只回一个布尔值，不回 openid：后台需要知道「这人是微信注册还是后台建的」，
// 但 openid 本身是身份凭据，不该出现在列表响应里。
const staffSelect = "user_id, username, staff_no, nick_name, wx_nick_name, phone, sex, status, remark, created_at, " +
	"role_id, audit_status, audit_remark, audit_at, " +
	"(COALESCE(wx_openid, '') <> '') AS wx_bound"

// roleName 取角色显示名，列表里作为「角色」列返回。
func (e *BizStaff) roleName(roleId int) string {
	var role adminModels.SysRole
	if err := e.Orm.Where("role_id = ? AND deleted_at = 0", roleId).First(&role).Error; err != nil {
		e.Log.Errorf("query role %d error: %s", roleId, err)
		return ""
	}
	return role.RoleName
}

// fillRoles 批量补齐列表里的角色名与角色标识，避免每行查一次角色表。
func (e *BizStaff) fillRoles(list []dto.BizStaffItem) error {
	if len(list) == 0 {
		return nil
	}

	seen := make(map[int]struct{}, len(list))
	for _, it := range list {
		if it.RoleId > 0 {
			seen[it.RoleId] = struct{}{}
		}
	}
	if len(seen) == 0 {
		return nil
	}
	ids := make([]int, 0, len(seen))
	for id := range seen {
		ids = append(ids, id)
	}

	var roles []adminModels.SysRole
	if err := e.Orm.Where("role_id IN ? AND deleted_at = 0", ids).Find(&roles).Error; err != nil {
		e.Log.Errorf("query roles %v error: %s", ids, err)
		return err
	}
	byId := make(map[int]adminModels.SysRole, len(roles))
	for _, r := range roles {
		byId[r.RoleId] = r
	}
	for i := range list {
		if r, ok := byId[list[i].RoleId]; ok {
			list[i].RoleName = r.RoleName
			list[i].RoleKey = r.RoleKey
			// 由角色表字段驱动，前端不再靠 roleKey == 'station_admin' 决定站点列
			list[i].NeedStation = r.NeedStation == 1
		}
	}
	return nil
}

// stationScope 按站点过滤员工。站点归属在关联表里，用 EXISTS 子句而不是 JOIN——
// JOIN 会让一名属于多个站点的员工在结果里出现多行，分页就会算错。
func stationScope(db *gorm.DB, stationId int) *gorm.DB {
	if stationId <= 0 {
		return db
	}
	return db.Where(
		"EXISTS (SELECT 1 FROM biz_staff_station ss WHERE ss.user_id = sys_user.user_id AND ss.station_id = ? AND ss.deleted_at = 0)",
		stationId,
	)
}

// GetPage 员工列表。可见范围统一由 staffUserScope 决定，不再写 role_id 集合：
// 角色是可变的，人的归属只看 user_type。操作者身份从 token 取（数据权限开关
// 关闭时 DataPermission 是零值，判不出是谁）。
func (e *BizStaff) GetPage(req *dto.BizStaffSearch, p *actions.DataPermission, op AuditOperator) ([]dto.BizStaffItem, int64, error) {
	base := func() *gorm.DB {
		return e.staffUserScope(
			e.Orm.Model(&adminModels.SysUser{}).
				Scopes(cDto.MakeCondition(req.GetNeedSearch()), actions.Permission("sys_user", p)),
			op,
		)
	}

	list := make([]dto.BizStaffItem, 0)
	var count int64
	err := stationScope(
		base().Select(staffSelect).Scopes(cDto.Paginate(req.GetPageSize(), req.GetPageIndex())),
		req.StationId,
	).
		Order("user_id DESC").
		Find(&list).Error
	if err != nil {
		e.Log.Errorf("query staff page error: %s", err)
		return nil, 0, err
	}

	err = stationScope(base(), req.StationId).Count(&count).Error
	if err != nil {
		e.Log.Errorf("count staff error: %s", err)
		return nil, 0, err
	}

	if err := e.fillStations(list); err != nil {
		return nil, 0, err
	}
	if err := e.fillRoles(list); err != nil {
		return nil, 0, err
	}
	return list, count, nil
}

// Get 单个员工详情。走同一个 staffUserScope：列表看不到的人，按 id 也不能读。
func (e *BizStaff) Get(id int, p *actions.DataPermission, op AuditOperator) (*dto.BizStaffItem, error) {
	item := dto.BizStaffItem{}
	db := e.staffUserScope(
		e.Orm.Model(&adminModels.SysUser{}).
			Select(staffSelect).
			Scopes(actions.Permission("sys_user", p)),
		op,
	).
		Where("user_id = ?", id).
		Limit(1).Find(&item)
	if db.Error != nil {
		e.Log.Errorf("query staff %d error: %s", id, db.Error)
		return nil, db.Error
	}
	if item.UserId == 0 {
		return nil, ErrNotFound
	}

	rows := []dto.BizStaffItem{item}
	if err := e.fillStations(rows); err != nil {
		return nil, err
	}
	if err := e.fillRoles(rows); err != nil {
		return nil, err
	}
	item = rows[0]
	return &item, nil
}

// Insert 新增员工账号
func (e *BizStaff) Insert(c *dto.BizStaffControl, op AuditOperator) (*dto.BizStaffItem, error) {
	username := strings.TrimSpace(c.Username)
	// 账号与编号已合并：留空表示「用系统分配的编号当登录账号」，
	// 后台新建员工不必再另想一个用户名。
	if validStaffNo(username) {
		return nil, bizErr(StaffRuleCode, "登录账号不能填员工编号，编号由系统分配")
	}
	if strings.TrimSpace(c.Password) == "" {
		return nil, bizErr(StaffRuleCode, "登录密码不能为空")
	}
	if len(c.Password) < 6 {
		return nil, bizErr(StaffRuleCode, "登录密码长度不能少于 6 位")
	}

	// 唯一性用 Unscoped：软删的账号仍占着唯一索引，只查活跃行会在写入时撞库报错。
	var exists int64
	if err := e.Orm.Model(&adminModels.SysUser{}).Unscoped().
		Where("username = ?", username).Count(&exists).Error; err != nil {
		e.Log.Errorf("check username error: %s", err)
		return nil, err
	}
	if exists > 0 {
		return nil, bizErr(StaffRuleCode, "登录账号已存在："+username)
	}

	// 手机号是三种登录标识之一，非空时必须唯一，否则同一个号能查出两个人，
	// 登录结果取决于查询顺序。空值允许（账号登录、微信登录仍可用）。
	phone, err := normalizePhone(c.Phone)
	if err != nil {
		return nil, err
	}
	if err := e.assertPhoneAvailable(phone, 0); err != nil {
		return nil, err
	}

	// 新增必须明确角色。以前空值兜底成回收员，等于让「漏传字段」悄悄建出一个
	// 回收员账号；而员工角色现在由角色表的 is_staff 定义，兜底成某个具体角色名
	// 会在角色改名或停用后直接失效，所以空值一律拒绝。
	wantRole := ""
	if c.RoleKey != nil {
		wantRole = *c.RoleKey
	}

	// 站点先只做去重；要不要它、要几个，取决于角色的 needStation，
	// 而角色必须等事务里锁住之后才能信，所以判断放到事务内。
	stationIds := uniqueIds(c.StationIds)

	// 角色一律在事务内加锁后再读：这里查出来的是旧快照，而「删角色」可能
	// 正好发生在查询与插入之间。占位变量只用于事务成功之后拼返回体。
	var (
		role    adminModels.SysRole
		roleId  int
		roleKey string
	)

	user := adminModels.SysUser{
		Username:   username,
		Password:   c.Password, // BeforeCreate 会做 bcrypt，此处必须是明文
		NickName:   strings.TrimSpace(c.NickName),
		WxNickName: strings.TrimSpace(c.WxNickName),
		Phone:      phone,
		Sex:        normalizeSex(c.Sex),
		// 从这里建出来的人都是公司员工，不接受前端传类型。
		UserType: adminModels.UserTypeCompany,
		Status:   normalizeStaffStatus(c.Status),
		Remark:   c.Remark,
		// 后台建的人不需要再走一遍审核：创建这个动作本身就是管理员的决定。
		// 不显式赋值会落到模型零值，被审核中间件当成「待审核」挡在登录之外。
		AuditStatus: AuditApproved,
	}
	// 编号由系统分配，不接受前端传入：手工指定会出现重号、跳号，
	// 而编号是员工对外唯一的标识。撞唯一索引时内部会换号重试。
	// 编号占位与建号必须同生共死：台账插入成功但账号失败会白吃掉一个号。
	// 建号与站点绑定必须同一个事务：账号建好但站点没绑上，人已经能登录却永远
	// 派不到单，而管理员从列表里看不出是哪一步没成。
	if err := e.Orm.Transaction(func(tx *gorm.DB) error {
		// 事务的第一条锁定读是锁角色行（lockAssignableRole 里先查 id 再锁，
		// 那次查询只做 role_key → role_id 的解析）。顺序不能反：先建号再锁
		// 等于没锁——insert 一旦落盘，删除方就会把它数进人数里，而那时角色
		// 早被删了。锁后复核用的也是锁返回的行，不是那次查询的 probe。
		locked, lerr := e.lockAssignableRole(tx, wantRole)
		if lerr != nil {
			return lerr
		}
		role, roleId, roleKey = *locked, locked.RoleId, locked.RoleKey
		user.RoleId = locked.RoleId

		// 站点：不需要绑站点的角色（如站点管理员）写几条归属只会误导后来的维护者
		// ——新增站点时它不会自动补进来。需要绑站点的角色则必须至少一个，否则
		// 员工下拉（StaffOptions 从 biz_staff_station 取人）里永远找不到他。
		if locked.NeedStation != 1 {
			stationIds = nil
		} else if len(stationIds) == 0 {
			return bizErr(StaffRuleCode, "「"+locked.RoleName+"」必须指定归属站点，否则选取员工时找不到他")
		}

		sub := *e
		sub.Orm = tx
		if len(stationIds) > 0 {
			if err := sub.assertStationsUsable(stationIds, op); err != nil {
				return err
			}
		}

		if err := createWithStaffNo(tx, &user); err != nil {
			return err
		}
		return sub.replaceStations(user.UserId, stationIds)
	}); err != nil {
		e.Log.Errorf("create staff error: %s", err)
		return nil, err
	}

	// 站点名要和列表/详情返回同一种形态：前端只拿到 stationIds 无法显示，
	// 会误以为站点没绑上。这里必须查一次库，不能拿入参拼接——站点管理员
	// 的 stationIds 在上面已被清空，而普通员工的站点可能含已停用的行。
	items := []dto.BizStaffItem{{
		UserId:      user.UserId,
		Username:    user.Username,
		StaffNo:     user.StaffNo,
		NickName:    user.NickName,
		WxNickName:  user.WxNickName,
		Phone:       user.Phone,
		Sex:         user.Sex,
		RoleId:      roleId,
		RoleKey:     roleKey,
		RoleName:    e.roleName(roleId),
		NeedStation: role.NeedStation == 1,
		StationIds:  uniqueIds(stationIds),
		Status:      user.Status,
		Remark:      user.Remark,
		CreatedAt:   user.CreatedAt,
		AuditStatus: AuditApproved,
	}}
	// 账号此时已提交入库，填充失败只记日志、不返错：返错会让前端提示「创建失败」，
	// 而人其实已经建好，用户重复提交就会撞用户名唯一索引。
	if err := e.fillStations(items); err != nil {
		e.Log.Errorf("fill stations after create error: %s", err)
	}

	return &items[0], nil
}

// 审核状态取值。与 sys_user.audit_status 的注释保持一致，三处（迁移、模型、这里）
// 用的是同一组数字，改一处必须同时改另外两处。
const (
	AuditPending  = 0 // 微信注册后待后台确认
	AuditApproved = 1 // 通过，可正常使用回收员端全部功能
	AuditRejected = 2 // 驳回，小程序端展示 AuditRemark 让申请人补充
)

// AuditOperator 审核操作者身份。
//
// 单独传而不是用 actions.DataPermission：数据权限开关（enabledp）关闭时，
// 那个结构是零值，UserId / RoleId 都是 0，无法判断操作者是谁。身份由 api 层
// 从 JWT claim 取出后传进来，与鉴权中间件用的是同一份依据。
type AuditOperator struct {
	UserId  int
	RoleKey string
}

// Audit 审核微信自助注册的回收员账号。
//
// 规则：
//   - 只有「待审核」和「已驳回」的账号可以审，已通过的重复审核直接拒绝，
//     避免把人的站点归属无意中清空；
//   - 通过必须绑站点：员工下拉（StaffOptions）从 biz_staff_station 取人，
//     不绑站点的回收员即使通过也永远派不到单；
//   - 驳回必须写原因：小程序端会把它原样展示给申请人；
//   - 站点负责人（station_chief）只能在「自己绑定的站点」范围内通过，
//     否则任何一个站长都能把别的站的人收到自己名下。
func (e *BizStaff) Audit(id int, req *dto.BizStaffAudit, op AuditOperator, p *actions.DataPermission) error {
	var user adminModels.SysUser
	db := e.staffUserScope(e.Orm.Scopes(actions.Permission("sys_user", p)), op).First(&user, id)
	if db.Error != nil {
		if errors.Is(db.Error, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		return db.Error
	}
	if user.AuditStatus == AuditApproved {
		return bizErr(StaffRuleCode, "该账号已通过审核，如需调整站点请用编辑功能")
	}

	// 「必须绑站点」由角色的 need_station 决定，不再看具体角色名：
	// 站点管理员这类全站范围的角色不需要归属，回收员不绑站点则永远派不到单。
	var role adminModels.SysRole
	if err := e.Orm.Where("role_id = ? AND deleted_at = 0", user.RoleId).Limit(1).Find(&role).Error; err != nil {
		e.Log.Errorf("query role %d error: %s", user.RoleId, err)
		return err
	}
	needStation := role.NeedStation == 1

	operatorId := op.UserId

	if !req.Approve {
		remark := strings.TrimSpace(req.Remark)
		if remark == "" {
			return bizErr(StaffRuleCode, "驳回必须填写原因，申请人会在小程序里看到它")
		}
		return e.Orm.Model(&adminModels.SysUser{}).Where("user_id = ?", id).
			Updates(map[string]interface{}{
				"audit_status": AuditRejected,
				"audit_remark": remark,
				"audit_at":     time.Now(),
				"audit_by":     operatorId,
			}).Error
	}

	// 姓名与手机号是员工档案的必填项：缺任意一项都不允许审核通过。
	// 小程序端首次登录已强制先补资料才会建号，这里是服务端兜底，防旧数据、
	// 手工 SQL 或并发产生空档案被放行。
	if strings.TrimSpace(user.NickName) == "" || strings.TrimSpace(user.Phone) == "" {
		return bizErr(StaffRuleCode, "申请人尚未填写姓名和手机号，不能通过审核")
	}

	stationIds := uniqueIds(req.StationIds)
	if !needStation {
		// 通过时清空归属：这类角色的范围是全站，留着几条绑定会误导后来的维护者。
		stationIds = nil
	} else {
		if len(stationIds) == 0 {
			return bizErr(StaffRuleCode, "通过审核必须选择归属站点，否则该员工不会出现在员工名单里")
		}
		if err := e.assertStationsUsable(stationIds, op); err != nil {
			return err
		}
	}

	return e.Orm.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&adminModels.SysUser{}).Where("user_id = ?", id).
			Updates(map[string]interface{}{
				"audit_status": AuditApproved,
				"audit_remark": strings.TrimSpace(req.Remark),
				"audit_at":     time.Now(),
				"audit_by":     operatorId,
			}).Error; err != nil {
			return err
		}
		// 兜底补编号：迁移已经给存量账号回填过，但迁移之后绕过建号逻辑
		// （手工 SQL 建号、其他后台入口）产生的账号可能还没有编号。
		// 通过审核意味着这个人要开始接单，没有编号后台就认不出他。
		if err := ensureStaffNo(tx, id); err != nil {
			return err
		}
		// replaceStations 内部用 e.Orm，事务里必须换到 tx 上，否则站点绑定不随审核回滚。
		sub := *e
		sub.Orm = tx
		return sub.replaceStations(id, stationIds)
	})
}

// assertStationsInScope 校验站点是否在操作者的可管理范围内。
// admin 与 station_admin 不限（后者的定义就是「全部站点」）；
// station_chief 只能操作自己绑定的站点；其他角色一律拒绝。
func (e *BizStaff) assertStationsInScope(stationIds []int, op AuditOperator) error {
	if op.RoleKey == "admin" || op.RoleKey == StationAdminRoleKey {
		return nil
	}
	if op.RoleKey != "station_chief" {
		return bizErr(StaffRuleCode, "当前角色没有审核权限")
	}
	if op.UserId == 0 {
		return bizErr(StaffRuleCode, "无法确认操作者身份")
	}

	mine := make([]int, 0)
	if err := e.Orm.Model(&models.BizStaffStation{}).
		Where("user_id = ? AND deleted_at = 0 AND status = 1", op.UserId).
		Pluck("station_id", &mine).Error; err != nil {
		e.Log.Errorf("query operator stations error: %s", err)
		return err
	}
	allowed := make(map[int]bool, len(mine))
	for _, id := range mine {
		allowed[id] = true
	}
	for _, id := range stationIds {
		if !allowed[id] {
			return bizErr(StaffRuleCode, "只能把回收员绑定到自己管理的站点")
		}
	}
	return nil
}

// Update 修改员工资料。账号不可改；角色可改；密码留空表示不变。
func (e *BizStaff) Update(id int, c *dto.BizStaffControl, p *actions.DataPermission, op AuditOperator) error {
	var user adminModels.SysUser
	// 用同一套 staffUserScope 取行：站长改不了别的站点的人，拿 id 直连也不行。
	db := e.staffUserScope(e.Orm.Scopes(actions.Permission("sys_user", p)), op).First(&user, id)
	if db.Error != nil {
		if errors.Is(db.Error, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		e.Log.Errorf("query staff %d error: %s", id, db.Error)
		return db.Error
	}
	if db.RowsAffected == 0 {
		return bizErr(StaffRuleCode, "无权更新该数据")
	}

	phone, err := normalizePhone(c.Phone)
	if err != nil {
		return err
	}
	if err := e.assertPhoneAvailable(phone, id); err != nil {
		return err
	}

	// 空手机号写 NULL 而不是 ''：uk_sys_user_phone 是 (phone, deleted_at)，
	// 唯一索引允许多个 NULL，但 '' 是确定值 —— 两个人同时清空手机号就会撞索引。
	var phoneValue interface{} = phone
	if phone == "" {
		phoneValue = nil
	}

	updates := map[string]interface{}{
		"nick_name":    strings.TrimSpace(c.NickName),
		"wx_nick_name": strings.TrimSpace(c.WxNickName),
		"phone":        phoneValue,
		"sex":          normalizeSex(c.Sex),
		"status":       normalizeStaffStatus(c.Status),
		"remark":       c.Remark,
	}

	// 密码单独处理：走一次 Encrypt 拿到 hash 再写，避免把明文塞进 map。
	if pwd := strings.TrimSpace(c.Password); pwd != "" {
		if len(pwd) < 6 {
			return bizErr(StaffRuleCode, "登录密码长度不能少于 6 位")
		}
		hashed := adminModels.SysUser{Password: pwd}
		if err := hashed.Encrypt(); err != nil {
			e.Log.Errorf("hash password error: %s", err)
			return err
		}
		updates["password"] = hashed.Password
	}

	// 员工编号由系统分配，不可修改：编号在台账里永久占用，改号等于凭空作废一个号，
	// 也会让「我是 YG008」这种口头标识跟历史记录对不上。旧页面若还提交了改过的
	// 编号，明确拒绝而不是静默忽略——静默忽略会让人以为改成功了。
	if no := normalizeStaffNo(c.StaffNo); no != "" && no != user.StaffNo {
		return bizErr(StaffRuleCode, "员工编号由系统分配，不可修改")
	}

	// 登录账号可改：它才是员工真正记住、用来登录的东西，写错了要能修。
	// 规则与新增一致——不能占用 YG 编号格式（编号由系统发）、全局唯一
	// （唯一索引不看软删状态，所以判定也要 Unscoped）。留空表示不改。
	if newName := strings.TrimSpace(c.Username); newName != "" && newName != user.Username {
		if validStaffNo(newName) {
			return bizErr(StaffRuleCode, "登录账号不能填员工编号，编号由系统分配")
		}
		var exists int64
		if err := e.Orm.Model(&adminModels.SysUser{}).Unscoped().
			Where("username = ? AND user_id <> ?", newName, id).Count(&exists).Error; err != nil {
			e.Log.Errorf("check username error: %s", err)
			return err
		}
		if exists > 0 {
			return bizErr(StaffRuleCode, "登录账号已存在："+newName)
		}
		updates["username"] = newName
	}

	// 角色：RoleKey 是指针，「未传」和「传了空串」都表示不动角色——前端漏一个
	// 字段就把人降级成回收员，代价太大。判断「有没有变」一律比 RoleId，
	// 不比 role_key：role_key 是可改的，改名之后字符串比较会误判成变更。
	//
	// 校验分两档：原样回传当前角色永远放行（哪怕它已停用、甚至不再是员工角色），
	// 换成别的角色才要求「可作员工角色且已启用」。否则脏账号会卡在
	// 「列表看得到、点进去永远保存不了」。
	targetRole := adminModels.SysRole{}
	roleChanged := false
	if key := strings.TrimSpace(ptrValue(c.RoleKey)); key != "" {
		candidate, roleErr := e.roleByKeyAny(key)
		if roleErr != nil {
			return roleErr
		}
		if candidate.RoleId == user.RoleId {
			targetRole = *candidate
		} else {
			if candidate.IsStaff != 1 || candidate.Status != RoleStatusEnabled {
				return bizErr(StaffRuleCode, "只能改为「可作员工角色」且已启用的角色")
			}
			targetRole = *candidate
			updates["role_id"] = candidate.RoleId
			roleChanged = true
		}
	} else {
		if err := e.Orm.Where("role_id = ? AND deleted_at = 0", user.RoleId).Limit(1).
			Find(&targetRole).Error; err != nil {
			e.Log.Errorf("query role %d error: %s", user.RoleId, err)
			return err
		}
		if targetRole.RoleId == 0 {
			return bizErr(StaffRuleCode, "该员工当前角色已不存在，请先指定新角色")
		}
	}

	// 站点：区分「没传」和「传了空数组」——没传是保留原绑定，空数组是明确要求
	// 清空。对需要绑站点的角色，后者必须拒绝：站点被清掉后人还留在列表里，
	// 但员工下拉里已经找不到他，而页面上看不出任何异常。
	stationIds := uniqueIds(c.StationIds)
	keepStations := c.StationIds == nil
	switch {
	case targetRole.NeedStation != 1:
		// 不需要绑站点的角色范围本来就是全站，留着几条归属只会误导维护者
		stationIds = nil
		keepStations = false
	case keepStations:
		// 保留原绑定；但「刚换成需要绑站点的角色」时原绑定很可能是空的
		if roleChanged {
			var linked int64
			if err := e.Orm.Model(&models.BizStaffStation{}).
				Where("user_id = ? AND deleted_at = 0 AND status = 1", id).Count(&linked).Error; err != nil {
				e.Log.Errorf("count staff stations %d error: %s", id, err)
				return err
			}
			if linked == 0 {
				return bizErr(StaffRuleCode, "改为「"+targetRole.RoleName+"」后必须指定归属站点，否则选取员工时找不到他")
			}
		}
	case len(stationIds) == 0:
		return bizErr(StaffRuleCode, "「"+targetRole.RoleName+"」必须至少保留一个归属站点")
	default:
		if err := e.assertStationsUsable(stationIds, op); err != nil {
			return err
		}
	}

	// 资料、角色、站点绑定同一个事务：角色改了站点没改，会出现「回收员没有站点」
	// 这种半截状态，而前端提示保存成功。
	if err := e.Orm.Transaction(func(tx *gorm.DB) error {
		// 换角色时先在事务里锁住目标角色，再写 role_id：上面判定「可以分配」用的是
		// 事务外的快照，快照与这一笔 UPDATE 之间目标角色可能已被删除或停用。
		// 锁的是同一行、同一顺序（先锁角色再写账号），才能和角色删除真正互斥。
		if roleChanged {
			locked, lerr := adminService.LockRoleById(tx, targetRole.RoleId)
			if lerr != nil {
				if errors.Is(lerr, gorm.ErrRecordNotFound) {
					return bizErr(StaffRuleCode, "目标角色刚刚被删除，请重新选择")
				}
				e.Log.Errorf("lock role %d error: %s", targetRole.RoleId, lerr)
				return lerr
			}
			if locked.RoleKey != targetRole.RoleKey || locked.IsStaff != 1 || locked.Status != RoleStatusEnabled {
				return bizErr(StaffRuleCode, "只能改为「可作员工角色」且已启用的角色")
			}
			// 写入值也取自锁到的那一行，而不是事务外快照的 candidate。
			// 两者此刻应当相等，但「校验用 A、写入用 B」的写法经不起后续改动，
			// 一旦有人把校验改成宽松分支，就会变成校验和落库看的是两个对象。
			updates["role_id"] = locked.RoleId
		}
		if err := tx.Model(&adminModels.SysUser{}).Where("user_id = ?", id).Updates(updates).Error; err != nil {
			return err
		}
		if no, ok := updates["staff_no"].(string); ok {
			if err := reserveStaffNo(tx, no, id, staffNoLedgerChange); err != nil {
				return err
			}
		}
		if keepStations {
			return nil
		}
		sub := *e
		sub.Orm = tx
		return sub.replaceStations(id, stationIds)
	}); err != nil {
		e.Log.Errorf("update staff %d error: %s", id, err)
		return err
	}

	return nil
}

// ptrValue 取字符串指针的值，nil 按空串处理。
func ptrValue(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// UpdateStatus 行内开关：2 正常 / 1 停用。停用后该员工无法再登录回收员端。
func (e *BizStaff) UpdateStatus(id int, status string, p *actions.DataPermission, op AuditOperator) error {
	var user adminModels.SysUser
	db := e.staffUserScope(e.Orm.Scopes(actions.Permission("sys_user", p)), op).First(&user, id)
	if db.Error != nil {
		if errors.Is(db.Error, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		return db.Error
	}

	if err := e.Orm.Model(&adminModels.SysUser{}).
		Where("user_id = ?", id).
		Update("status", normalizeStaffStatus(status)).Error; err != nil {
		e.Log.Errorf("update staff status %d error: %s", id, err)
		return err
	}
	return nil
}

// Remove 删除员工。有未完成回收单时拒绝，避免历史趟次挂到已删账号上。
func (e *BizStaff) Remove(id int, p *actions.DataPermission, op AuditOperator) error {
	var user adminModels.SysUser
	db := e.staffUserScope(e.Orm.Scopes(actions.Permission("sys_user", p)), op).First(&user, id)
	if db.Error != nil {
		if errors.Is(db.Error, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		return db.Error
	}

	if err := e.assertNoActiveOrders([]int{id}); err != nil {
		return err
	}

	if err := e.Orm.Delete(&adminModels.SysUser{}, id).Error; err != nil {
		e.Log.Errorf("delete staff %d error: %s", id, err)
		return err
	}
	return e.removeStationLinks([]int{id})
}

// RemoveBatch 批量删除员工。任一员工有未完成回收单时整批拒绝——
// 批量操作最怕删一半留一半，宁可什么都不做并提示改为停用。
func (e *BizStaff) RemoveBatch(ids []int, p *actions.DataPermission, op AuditOperator) error {
	ids = uniqueIds(ids)
	if len(ids) == 0 {
		return bizErr(StaffRuleCode, "未选择要删除的员工")
	}

	var users []adminModels.SysUser
	if err := e.staffUserScope(e.Orm.Scopes(actions.Permission("sys_user", p)), op).
		Where("user_id IN ?", ids).Find(&users).Error; err != nil {
		e.Log.Errorf("query staff batch error: %s", err)
		return err
	}
	if len(users) == 0 {
		return ErrNotFound
	}
	// 混入越权或非员工的 id 时整批拒绝，不做「删一半留一半」：批量操作最怕
	// 用户以为全删了，实际只删掉一部分，而后台没有任何提示。
	if len(users) != len(ids) {
		return bizErr(StaffRuleCode, "选中的账号里有不属于当前范围的员工，已整批取消，请重新勾选")
	}

	if err := e.assertNoActiveOrders(ids); err != nil {
		return err
	}

	if err := e.Orm.Where("user_id IN ?", ids).Delete(&adminModels.SysUser{}).Error; err != nil {
		e.Log.Errorf("delete staff batch error: %s", err)
		return err
	}
	return e.removeStationLinks(ids)
}

// assertNoActiveOrders 校验这些员工没有待装车/回收中的回收单。
func (e *BizStaff) assertNoActiveOrders(ids []int) error {
	var active int64
	if err := e.Orm.Model(&models.BizOrder{}).
		Where("staff_id IN ? AND status IN ? AND deleted_at = 0", ids, []int{10, 20}).
		Count(&active).Error; err != nil {
		e.Log.Errorf("check active orders for staff %v error: %s", ids, err)
		return err
	}
	if active > 0 {
		return bizErr(StaffRuleCode, "选中的员工还有未完成的回收单，不能删除；可改为停用")
	}
	return nil
}

// removeStationLinks 清理站点归属。关联行只是从属关系，这里硬删，
// 软删会在 (user_id, station_id, deleted_at) 唯一索引上留下不可复用的坑。
func (e *BizStaff) removeStationLinks(ids []int) error {
	if len(ids) == 0 {
		return nil
	}
	if err := e.Orm.Unscoped().
		Where("user_id IN ?", ids).
		Delete(&models.BizStaffStation{}).Error; err != nil {
		e.Log.Errorf("delete staff station links error: %s", err)
		return err
	}
	return nil
}

// replaceStations 覆盖式写入站点归属：先清旧关联，再写新关联。
func (e *BizStaff) replaceStations(userId int, stationIds []int) error {
	if err := e.removeStationLinks([]int{userId}); err != nil {
		return err
	}

	ids := uniqueIds(stationIds)
	if len(ids) == 0 {
		return nil
	}

	// 站点必须真实存在，否则归属会指向一个空站点，筛选时查不出来。
	var count int64
	if err := e.Orm.Model(&models.BizCommunity{}).
		Where("id IN ? AND deleted_at = 0", ids).Count(&count).Error; err != nil {
		e.Log.Errorf("check stations error: %s", err)
		return err
	}
	if int(count) != len(ids) {
		return bizErr(StaffRuleCode, "存在无效的站点，请重新选择")
	}

	enabled := 1
	rows := make([]models.BizStaffStation, 0, len(ids))
	for _, sid := range ids {
		rows = append(rows, models.BizStaffStation{UserId: userId, StationId: sid, Status: &enabled})
	}
	if err := e.Orm.Create(&rows).Error; err != nil {
		e.Log.Errorf("create staff station links error: %s", err)
		return err
	}
	return nil
}

// fillStations 批量补齐列表里的站点归属，避免 N+1 查询。
func (e *BizStaff) fillStations(list []dto.BizStaffItem) error {
	if len(list) == 0 {
		return nil
	}

	ids := make([]int, 0, len(list))
	for _, it := range list {
		ids = append(ids, it.UserId)
	}

	type link struct {
		UserId    int
		StationId int
		Name      string
	}
	var links []link
	err := e.Orm.Model(&models.BizStaffStation{}).
		Select("biz_staff_station.user_id, biz_staff_station.station_id, biz_community.name AS name").
		Joins("LEFT JOIN biz_community ON biz_community.id = biz_staff_station.station_id AND biz_community.deleted_at = 0").
		Where("biz_staff_station.user_id IN ? AND biz_staff_station.deleted_at = 0", ids).
		Order("biz_community.name ASC").
		Scan(&links).Error
	if err != nil {
		e.Log.Errorf("query staff station links error: %s", err)
		return err
	}

	byUser := make(map[int][]link, len(ids))
	for _, l := range links {
		byUser[l.UserId] = append(byUser[l.UserId], l)
	}
	for i := range list {
		rows := byUser[list[i].UserId]
		stationIds := make([]int, 0, len(rows))
		stationNames := make([]string, 0, len(rows))
		for _, r := range rows {
			stationIds = append(stationIds, r.StationId)
			if r.Name != "" {
				stationNames = append(stationNames, r.Name)
			}
		}
		list[i].StationIds = stationIds
		list[i].StationNames = stationNames
	}
	return nil
}

// normalizeStaffStatus 只允许 2（正常）/1（停用），其它值一律按正常处理，
// 避免前端漏传导致账号变成「既非正常也非停用」的脏状态。
func normalizeStaffStatus(s string) string {
	if s == "1" {
		return "1"
	}
	return "2"
}

// normalizeSex 只允许 0（未知）/1（男）/2（女），空值按未知处理。
func normalizeSex(s string) string {
	switch strings.TrimSpace(s) {
	case "1", "2":
		return strings.TrimSpace(s)
	default:
		return "0"
	}
}

// uniqueIds 去重并剔除非法 id，保证批量操作不会因为重复 id 写坏关联表。
func uniqueIds(ids []int) []int {
	seen := make(map[int]struct{}, len(ids))
	out := make([]int, 0, len(ids))
	for _, id := range ids {
		if id <= 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}

// normalizePhone 规范化手机号并校验格式。空值合法——手机号只是三种登录标识
// 之一，没有它仍然可以用内部账号或微信登录。
//
// 只收 11 位大陆手机号：这个字段同时是登录标识，混进座机号会导致唯一约束
// 约束到「同一台座机」，反而把多个员工挡在门外。
func normalizePhone(p string) (string, error) {
	p = strings.TrimSpace(p)
	if p == "" {
		return "", nil
	}
	if len(p) != 11 || p[0] != '1' || p[1] < '3' || p[1] > '9' {
		return "", bizErr(StaffRuleCode, "手机号格式不正确，应为 11 位大陆手机号")
	}
	for i := 0; i < len(p); i++ {
		if p[i] < '0' || p[i] > '9' {
			return "", bizErr(StaffRuleCode, "手机号只能包含数字")
		}
	}
	return p, nil
}

// assertPhoneAvailable 校验手机号没有被其他活跃账号占用。
//
// 只查活跃行：唯一索引是 (phone, deleted_at)，软删的账号 deleted_at 非 0，
// 不会和新账号冲突，把历史账号算进来反而会误报。
// assertPhoneAvailable 校验手机号没有被其他活跃账号占用。
//
// 判断规则只写在 phoneOwner 一处：回收人员自助补资料（WeChatService）与后台员工
// 维护（BizStaff）共用同一套口径，避免两边各写一份、日后走偏。
func (e *BizStaff) assertPhoneAvailable(phone string, excludeUserId int) error {
	owner, err := phoneOwner(e.Orm, phone, excludeUserId)
	if err != nil {
		e.Log.Errorf("check phone error: %s", err)
		return err
	}
	if owner == nil {
		return nil
	}
	return bizErr(StaffRuleCode, phoneInUseMessage(owner))
}

// phoneOwner 返回占用该手机号的活跃账号，没有占用返回 nil。
//
// 只查活跃行：唯一索引是 (phone, deleted_at)，软删行不会与新账号冲突，
// 把历史账号算进来反而会误报。excludeUserId > 0 用于「改自己」的场景。
func phoneOwner(db *gorm.DB, phone string, excludeUserId int) (*adminModels.SysUser, error) {
	if phone == "" {
		return nil, nil
	}
	q := db.Model(&adminModels.SysUser{}).Where("phone = ? AND deleted_at = 0", phone)
	if excludeUserId > 0 {
		q = q.Where("user_id <> ?", excludeUserId)
	}
	var owner adminModels.SysUser
	if err := q.Select("user_id, nick_name, wx_nick_name, staff_no").First(&owner).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &owner, nil
}

// phoneInUseMessage 手机号被占用时的提示文案。
//
// 提示语里不能出现 username：微信注册的账号 username 是 "wx_"+openid，
// 管理员看了也认不出是谁。口径与后台各列表一致：姓名 → 昵称 → 工号。
func phoneInUseMessage(owner *adminModels.SysUser) string {
	name := owner.NickName
	if name == "" {
		name = owner.WxNickName
	}
	if name == "" {
		name = owner.StaffNo
	}
	if name == "" {
		name = "未填姓名"
	}
	return "手机号已被「" + name + "」使用，请更换或先释放该账号的手机号"
}
