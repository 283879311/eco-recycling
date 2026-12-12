package service

import (
	"errors"
	"strings"
	"time"

	coreService "github.com/go-admin-team/go-admin-core/v2/sdk/service"
	"gorm.io/gorm"

	adminModels "go-admin/app/admin/models"
	"go-admin/app/biz/dto"
	"go-admin/app/biz/models"
	"go-admin/common/actions"
	cDto "go-admin/common/dto"
)

// BizStaff 站点员工（回收员/工作人员）维护。
//
// 人员不另建表：员工就是 sys_user 中 role_id 指向 role_key='recycler' 的账号，
// 回收员端登录（DriverAuthenticator）也正是按这个关系判定身份。这里只提供
// 「员工范围内的增删改查」，避免后台用全量用户管理去手工挑角色。
//
// 与站点的归属关系放在关联表 biz_staff_station：一个员工可属于多个站点。
//
// 四处硬约束：
//  1. 新增必须带密码，且落库前由 models.SysUser 的 BeforeCreate 走 bcrypt；
//  2. 修改不允许改账号，密码留空表示不变；
//  3. 删除前检查是否有未完成作业单（status 10/20），有则拒绝，提示改为停用——
//     否则员工的历史趟次会挂在已删除的账号上；
//  4. 状态切换即停用/启用：停用后回收员端登录立刻失效（DriverAuthenticator 校验 status）。
type BizStaff struct {
	coreService.Service
}

// StaffRuleCode 人员维护的业务规则错误码。带业务码的错误由 writeError 映射成
// HTTP 200 + body.code=400；沿用 500 会让前端把「校验没过」当成服务端崩溃。
const StaffRuleCode = "STAFF_RULE_VIOLATION"

// RecyclerRoleKey 回收员角色标识，与小程序端 DriverAuthenticator 使用同一常量语义。
const RecyclerRoleKey = "recycler"

// StationAdminRoleKey 站点管理员：拥有全部站点范围的业务管理员。
//
// 它不是小程序角色 —— DriverAuthenticator 只放行 recycler，所以这个角色的人
// 登录不了司机端，也就不需要（也不应该）绑定站点：站点范围直接判全量。
// 权限上与「回收站长」的区别只有站点范围和多出的站点/商品维护，
// 与 admin 的区别是进不了系统设置、角色权限、操作日志。
const StationAdminRoleKey = "station_admin"

// staffRoleIds 返回员工管理页承认的角色 id。
//
// 员工管理原先只认回收员。站点管理员也纳入进来，是因为两者都由同一批人维护，
// 拆成两个页面只会让人来回找。admin 仍然排除：系统管理员在用户管理里维护，
// 放进员工页会让「员工」这个概念失去边界。
func (e *BizStaff) staffRoleIds() ([]int, error) {
	var roles []adminModels.SysRole
	if err := e.Orm.Where("role_key IN ? AND deleted_at = 0",
		[]string{RecyclerRoleKey, StationAdminRoleKey}).Find(&roles).Error; err != nil {
		e.Log.Errorf("query staff roles error: %s", err)
		return nil, err
	}
	if len(roles) == 0 {
		return nil, bizErr(StaffRuleCode, "未找到「回收员」角色（role_key=recycler），请先在角色管理中创建")
	}
	ids := make([]int, 0, len(roles))
	for _, r := range roles {
		ids = append(ids, r.RoleId)
	}
	return ids, nil
}

// isStaffRole 判断某个角色 id 是否在员工管理范围内。
func (e *BizStaff) isStaffRole(roleId int) (bool, error) {
	ids, err := e.staffRoleIds()
	if err != nil {
		return false, err
	}
	for _, id := range ids {
		if id == roleId {
			return true, nil
		}
	}
	return false, nil
}

// roleIdByKey 把角色标识翻译成 id；空值按回收员处理，非法值直接拒绝。
func (e *BizStaff) roleIdByKey(key string) (int, string, error) {
	key = strings.TrimSpace(key)
	if key == "" {
		key = RecyclerRoleKey
	}
	if key != RecyclerRoleKey && key != StationAdminRoleKey {
		return 0, "", bizErr(StaffRuleCode, "只能设置「回收员」或「站点管理员」")
	}
	var role adminModels.SysRole
	if err := e.Orm.Where("role_key = ? AND deleted_at = 0", key).First(&role).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, "", bizErr(StaffRuleCode, "未找到角色："+key+"，请先在角色管理中创建")
		}
		e.Log.Errorf("query role %s error: %s", key, err)
		return 0, "", err
	}
	return role.RoleId, role.RoleKey, nil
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

// GetPage 员工列表。列表必须带数据权限，否则 DataScope 配置会静默失效。
func (e *BizStaff) GetPage(req *dto.BizStaffSearch, p *actions.DataPermission) ([]dto.BizStaffItem, int64, error) {
	roleIds, err := e.staffRoleIds()
	if err != nil {
		return nil, 0, err
	}

	list := make([]dto.BizStaffItem, 0)
	var count int64
	err = stationScope(
		e.Orm.Model(&adminModels.SysUser{}).
			Select(staffSelect).
			Scopes(
				cDto.MakeCondition(req.GetNeedSearch()),
				cDto.Paginate(req.GetPageSize(), req.GetPageIndex()),
				actions.Permission("sys_user", p),
			).
			Where("role_id IN ?", roleIds),
		req.StationId,
	).
		Order("user_id DESC").
		Find(&list).Error
	if err != nil {
		e.Log.Errorf("query staff page error: %s", err)
		return nil, 0, err
	}

	err = stationScope(
		e.Orm.Model(&adminModels.SysUser{}).
			Scopes(cDto.MakeCondition(req.GetNeedSearch()), actions.Permission("sys_user", p)).
			Where("role_id IN ?", roleIds),
		req.StationId,
	).Count(&count).Error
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

// Get 单个员工详情
func (e *BizStaff) Get(id int, p *actions.DataPermission) (*dto.BizStaffItem, error) {
	roleIds, err := e.staffRoleIds()
	if err != nil {
		return nil, err
	}

	item := dto.BizStaffItem{}
	db := e.Orm.Model(&adminModels.SysUser{}).
		Select(staffSelect).
		Scopes(actions.Permission("sys_user", p)).
		Where("user_id = ? AND role_id IN ?", id, roleIds).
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
func (e *BizStaff) Insert(c *dto.BizStaffControl) (*dto.BizStaffItem, error) {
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
	phone, err := e.normalizePhone(c.Phone)
	if err != nil {
		return nil, err
	}
	if err := e.assertPhoneAvailable(phone, 0); err != nil {
		return nil, err
	}

	// 新增时不传角色按回收员处理：绝大多数员工都是从回收员开始的，
	// 让调用方每次都写 roleKey 只会增加漏传的机会。
	wantRole := RecyclerRoleKey
	if c.RoleKey != nil {
		wantRole = *c.RoleKey
	}
	roleId, roleKey, err := e.roleIdByKey(wantRole)
	if err != nil {
		return nil, err
	}

	// 站点管理员管的是全部站点，不写归属关系：写进去反而不准——新增站点时
	// 不会自动补进来，还会让人误以为他只管这几个站。
	stationIds := c.StationIds
	if roleKey == StationAdminRoleKey {
		stationIds = nil
	}

	user := adminModels.SysUser{
		Username:   username,
		Password:   c.Password, // BeforeCreate 会做 bcrypt，此处必须是明文
		NickName:   strings.TrimSpace(c.NickName),
		WxNickName: strings.TrimSpace(c.WxNickName),
		Phone:      phone,
		Sex:        normalizeSex(c.Sex),
		RoleId:     roleId,
		Status:     normalizeStaffStatus(c.Status),
		Remark:     c.Remark,
		// 后台建的人不需要再走一遍审核：创建这个动作本身就是管理员的决定。
		// 不显式赋值会落到模型零值，被审核中间件当成「待审核」挡在登录之外。
		AuditStatus: AuditApproved,
	}
	// 编号由系统分配，不接受前端传入：手工指定会出现重号、跳号，
	// 而编号是员工对外唯一的标识。撞唯一索引时内部会换号重试。
	// 编号占位与建号必须同生共死：台账插入成功但账号失败会白吃掉一个号。
	if err := e.Orm.Transaction(func(tx *gorm.DB) error {
		return createWithStaffNo(tx, &user)
	}); err != nil {
		e.Log.Errorf("create staff error: %s", err)
		return nil, err
	}

	if err := e.replaceStations(user.UserId, stationIds); err != nil {
		return nil, err
	}

	return &dto.BizStaffItem{
		UserId:       user.UserId,
		Username:     user.Username,
		StaffNo:      user.StaffNo,
		NickName:     user.NickName,
		WxNickName:   user.WxNickName,
		Phone:        user.Phone,
		Sex:          user.Sex,
		RoleId:       roleId,
		RoleKey:      roleKey,
		RoleName:     e.roleName(roleId),
		StationIds:   uniqueIds(stationIds),
		StationNames: []string{},
		Status:       user.Status,
		Remark:       user.Remark,
		CreatedAt:    user.CreatedAt,
		AuditStatus:  AuditApproved,
	}, nil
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
//   - 通过必须绑站点：派单下拉（DriverOptions）从 biz_staff_station 取人，
//     不绑站点的回收员即使通过也永远派不到单；
//   - 驳回必须写原因：小程序端会把它原样展示给申请人；
//   - 站点负责人（station_chief）只能在「自己绑定的站点」范围内通过，
//     否则任何一个站长都能把别的站的人收到自己名下。
func (e *BizStaff) Audit(id int, req *dto.BizStaffAudit, op AuditOperator, p *actions.DataPermission) error {
	var user adminModels.SysUser
	db := e.Orm.Scopes(actions.Permission("sys_user", p)).First(&user, id)
	if db.Error != nil {
		if errors.Is(db.Error, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		return db.Error
	}
	ok, err := e.isStaffRole(user.RoleId)
	if err != nil {
		return err
	}
	if !ok {
		return bizErr(StaffRuleCode, "该账号不是站点员工，不能在此审核")
	}
	if user.AuditStatus == AuditApproved {
		return bizErr(StaffRuleCode, "该账号已通过审核，如需调整站点请用编辑功能")
	}

	// 站点管理员不接单、不进派单名单，所以「必须绑站点」这条只对回收员成立。
	var role adminModels.SysRole
	if err := e.Orm.Where("role_id = ? AND deleted_at = 0", user.RoleId).First(&role).Error; err != nil {
		e.Log.Errorf("query role %d error: %s", user.RoleId, err)
		return err
	}
	isStationAdmin := role.RoleKey == StationAdminRoleKey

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

	stationIds := uniqueIds(req.StationIds)
	if isStationAdmin {
		// 通过时清空归属：管理员的范围是全站，留着几条绑定会误导后来的维护者。
		stationIds = nil
	} else {
		if len(stationIds) == 0 {
			return bizErr(StaffRuleCode, "通过审核必须选择归属站点，否则该回收员不会出现在派单名单里")
		}
		if err := e.assertStationsInScope(stationIds, op); err != nil {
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
func (e *BizStaff) Update(id int, c *dto.BizStaffControl, p *actions.DataPermission) error {
	var user adminModels.SysUser
	db := e.Orm.Scopes(actions.Permission("sys_user", p)).First(&user, id)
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
	ok, err := e.isStaffRole(user.RoleId)
	if err != nil {
		return err
	}
	if !ok {
		return bizErr(StaffRuleCode, "该账号不是站点员工，不能在此维护")
	}

	phone, err := e.normalizePhone(c.Phone)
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

	// 员工编号可改：与登录账号合并后，改编号等于改登录账号。
	// 旧编号留在台账里永久占用，不会再发给下一个人。
	if no := normalizeStaffNo(c.StaffNo); no != "" && no != user.StaffNo {
		if !validStaffNo(no) {
			return bizErr(StaffRuleCode, "员工编号格式应为 YG+数字，例如 YG001")
		}
		if err := assertStaffNoAvailable(e.Orm, no, id); err != nil {
			return err
		}
		updates["staff_no"] = no
		// 微信账号的 username 存的是 openid，不能动；其它账号同步成新编号，
		// 保持「编号即账号」这一个概念。
		if strings.TrimSpace(user.WxOpenid) == "" {
			updates["username"] = no
		}
	}

	// 角色可改：新增时选错、或回收员升成管理员，都应该能纠正。
	// RoleKey 是指针：未传表示「不动角色」，避免前端漏字段把人悄悄降级。
	stationIds := c.StationIds
	roleChanged := false
	effectiveRoleKey := ""
	if c.RoleKey != nil {
		newRoleId, key, roleErr := e.roleIdByKey(*c.RoleKey)
		if roleErr != nil {
			return roleErr
		}
		effectiveRoleKey = key
		if newRoleId != user.RoleId {
			updates["role_id"] = newRoleId
			roleChanged = true
		}
	} else {
		var role adminModels.SysRole
		if err := e.Orm.Where("role_id = ? AND deleted_at = 0", user.RoleId).First(&role).Error; err != nil {
			e.Log.Errorf("query role %d error: %s", user.RoleId, err)
			return err
		}
		effectiveRoleKey = role.RoleKey
	}

	if effectiveRoleKey == StationAdminRoleKey {
		// 管理员的范围是全站，留着几条归属反而误导后来的维护者
		stationIds = nil
	} else if roleChanged && len(uniqueIds(stationIds)) == 0 {
		// 从管理员降回回收员必须重新指定站点，否则派单下拉里永远找不到他
		return bizErr(StaffRuleCode, "改为回收员后必须指定归属站点，否则派单时找不到他")
	}

	if err := e.Orm.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&adminModels.SysUser{}).Where("user_id = ?", id).Updates(updates).Error; err != nil {
			return err
		}
		if no, ok := updates["staff_no"].(string); ok {
			return reserveStaffNo(tx, no, id, staffNoLedgerChange)
		}
		return nil
	}); err != nil {
		e.Log.Errorf("update staff %d error: %s", id, err)
		return err
	}

	return e.replaceStations(id, stationIds)
}

// UpdateStatus 行内开关：2 正常 / 1 停用。停用后该员工无法再登录回收员端。
func (e *BizStaff) UpdateStatus(id int, status string, p *actions.DataPermission) error {
	var user adminModels.SysUser
	db := e.Orm.Scopes(actions.Permission("sys_user", p)).First(&user, id)
	if db.Error != nil {
		if errors.Is(db.Error, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		return db.Error
	}
	ok, err := e.isStaffRole(user.RoleId)
	if err != nil {
		return err
	}
	if !ok {
		return bizErr(StaffRuleCode, "该账号不是站点员工，不能在此维护")
	}

	if err := e.Orm.Model(&adminModels.SysUser{}).
		Where("user_id = ?", id).
		Update("status", normalizeStaffStatus(status)).Error; err != nil {
		e.Log.Errorf("update staff status %d error: %s", id, err)
		return err
	}
	return nil
}

// Remove 删除员工。有未完成作业单时拒绝，避免历史趟次挂到已删账号上。
func (e *BizStaff) Remove(id int, p *actions.DataPermission) error {
	var user adminModels.SysUser
	db := e.Orm.Scopes(actions.Permission("sys_user", p)).First(&user, id)
	if db.Error != nil {
		if errors.Is(db.Error, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		return db.Error
	}
	ok, err := e.isStaffRole(user.RoleId)
	if err != nil {
		return err
	}
	if !ok {
		return bizErr(StaffRuleCode, "该账号不是站点员工，不能在此维护")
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

// RemoveBatch 批量删除员工。任一员工有未完成作业单时整批拒绝——
// 批量操作最怕删一半留一半，宁可什么都不做并提示改为停用。
func (e *BizStaff) RemoveBatch(ids []int, p *actions.DataPermission) error {
	ids = uniqueIds(ids)
	if len(ids) == 0 {
		return bizErr(StaffRuleCode, "未选择要删除的员工")
	}

	roleIds, err := e.staffRoleIds()
	if err != nil {
		return err
	}
	allowed := make(map[int]bool, len(roleIds))
	for _, id := range roleIds {
		allowed[id] = true
	}

	var users []adminModels.SysUser
	if err := e.Orm.Scopes(actions.Permission("sys_user", p)).
		Where("user_id IN ?", ids).Find(&users).Error; err != nil {
		e.Log.Errorf("query staff batch error: %s", err)
		return err
	}
	if len(users) == 0 {
		return ErrNotFound
	}
	for _, u := range users {
		if !allowed[u.RoleId] {
			return bizErr(StaffRuleCode, "选中的账号「"+u.Username+"」不是站点员工，不能在此删除")
		}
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

// assertNoActiveOrders 校验这些员工没有待装车/作业中的作业单。
func (e *BizStaff) assertNoActiveOrders(ids []int) error {
	var active int64
	if err := e.Orm.Model(&models.BizOrder{}).
		Where("driver_id IN ? AND status IN ? AND deleted_at = 0", ids, []int{10, 20}).
		Count(&active).Error; err != nil {
		e.Log.Errorf("check active orders for staff %v error: %s", ids, err)
		return err
	}
	if active > 0 {
		return bizErr(StaffRuleCode, "选中的员工还有未完成的作业单，不能删除；可改为停用")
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
func (e *BizStaff) normalizePhone(p string) (string, error) {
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
func (e *BizStaff) assertPhoneAvailable(phone string, excludeUserId int) error {
	if phone == "" {
		return nil
	}
	q := e.Orm.Model(&adminModels.SysUser{}).
		Where("phone = ? AND deleted_at = 0", phone)
	if excludeUserId > 0 {
		q = q.Where("user_id <> ?", excludeUserId)
	}
	var owner adminModels.SysUser
	if err := q.Select("user_id, nick_name, wx_nick_name, staff_no").First(&owner).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		e.Log.Errorf("check phone error: %s", err)
		return err
	}
	// 提示语里不能出现 username：微信注册的账号 username 是 "wx_"+openid，
	// 管理员看了也认不出是谁。口径与后台各列表一致：姓名 → 昵称 → 工号。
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
	return bizErr(StaffRuleCode, "手机号已被「"+name+"」使用，请更换或先释放该账号的手机号")
}
