package service

import (
	"errors"
	"strings"

	coreService "github.com/go-admin-team/go-admin-core/v2/sdk/service"
	"gorm.io/gorm"

	adminModels "go-admin/app/admin/models"
	"go-admin/app/biz/dto"
	"go-admin/app/biz/models"
	"go-admin/common/actions"
	cDto "go-admin/common/dto"
)

// BizStaff 站点员工（司机/工作人员）维护。
//
// 人员不另建表：员工就是 sys_user 中 role_id 指向 role_key='driver' 的账号，
// 司机端登录（DriverAuthenticator）也正是按这个关系判定身份。这里只提供
// 「员工范围内的增删改查」，避免后台用全量用户管理去手工挑角色。
//
// 与站点的归属关系放在关联表 biz_staff_station：一个员工可属于多个站点。
//
// 四处硬约束：
//  1. 新增必须带密码，且落库前由 models.SysUser 的 BeforeCreate 走 bcrypt；
//  2. 修改不允许改账号，密码留空表示不变；
//  3. 删除前检查是否有未完成作业单（status 10/20），有则拒绝，提示改为停用——
//     否则员工的历史趟次会挂在已删除的账号上；
//  4. 状态切换即停用/启用：停用后司机端登录立刻失效（DriverAuthenticator 校验 status）。
type BizStaff struct {
	coreService.Service
}

// StaffRuleCode 人员维护的业务规则错误码。带业务码的错误由 writeError 映射成
// HTTP 200 + body.code=400；沿用 500 会让前端把「校验没过」当成服务端崩溃。
const StaffRuleCode = "STAFF_RULE_VIOLATION"

// DriverRoleKey 员工角色标识，与司机端 DriverAuthenticator 使用同一常量语义。
const DriverRoleKey = "driver"

// staffSelect 列表与详情共用的字段。sex 复用 sys_user 已有列，不新增表。
const staffSelect = "user_id, username, nick_name, phone, sex, status, remark, created_at"

// driverRoleId 读取员工角色 id。角色缺失时直接报错，而不是退化成「查到 0 个人」——
// 后者会让前端看到一个空列表，误以为没人。
func (e *BizStaff) driverRoleId() (int, error) {
	var role adminModels.SysRole
	err := e.Orm.Where("role_key = ? AND deleted_at = 0", DriverRoleKey).First(&role).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, bizErr(StaffRuleCode, "未找到「站点员工」角色（role_key=driver），请先在角色管理中创建")
		}
		e.Log.Errorf("query staff role error: %s", err)
		return 0, err
	}
	return role.RoleId, nil
}

// roleName 取角色显示名，列表里作为「角色」列返回。
func (e *BizStaff) roleName(roleId int) string {
	var role adminModels.SysRole
	if err := e.Orm.Where("role_id = ? AND deleted_at = 0", roleId).First(&role).Error; err != nil {
		e.Log.Errorf("query role %d error: %s", roleId, err)
		return ""
	}
	return role.RoleName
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
	roleId, err := e.driverRoleId()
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
			Where("role_id = ?", roleId),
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
			Where("role_id = ?", roleId),
		req.StationId,
	).Count(&count).Error
	if err != nil {
		e.Log.Errorf("count staff error: %s", err)
		return nil, 0, err
	}

	if err := e.fillStations(list); err != nil {
		return nil, 0, err
	}
	roleName := e.roleName(roleId)
	for i := range list {
		list[i].RoleName = roleName
	}
	return list, count, nil
}

// Get 单个员工详情
func (e *BizStaff) Get(id int, p *actions.DataPermission) (*dto.BizStaffItem, error) {
	roleId, err := e.driverRoleId()
	if err != nil {
		return nil, err
	}

	item := dto.BizStaffItem{}
	db := e.Orm.Model(&adminModels.SysUser{}).
		Select(staffSelect).
		Scopes(actions.Permission("sys_user", p)).
		Where("user_id = ? AND role_id = ?", id, roleId).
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
	item = rows[0]
	item.RoleName = e.roleName(roleId)
	return &item, nil
}

// Insert 新增员工账号
func (e *BizStaff) Insert(c *dto.BizStaffControl) (*dto.BizStaffItem, error) {
	username := strings.TrimSpace(c.Username)
	if username == "" {
		return nil, bizErr(StaffRuleCode, "登录账号不能为空")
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
		return nil, bizErr(StaffRuleCode, "登录账号已存在：" + username)
	}

	roleId, err := e.driverRoleId()
	if err != nil {
		return nil, err
	}

	user := adminModels.SysUser{
		Username: username,
		Password: c.Password, // BeforeCreate 会做 bcrypt，此处必须是明文
		NickName: strings.TrimSpace(c.NickName),
		Phone:    strings.TrimSpace(c.Phone),
		Sex:      normalizeSex(c.Sex),
		RoleId:   roleId,
		Status:   normalizeStaffStatus(c.Status),
		Remark:   c.Remark,
	}
	if err := e.Orm.Create(&user).Error; err != nil {
		e.Log.Errorf("create staff error: %s", err)
		return nil, err
	}

	if err := e.replaceStations(user.UserId, c.StationIds); err != nil {
		return nil, err
	}

	return &dto.BizStaffItem{
		UserId:       user.UserId,
		Username:     user.Username,
		NickName:     user.NickName,
		Phone:        user.Phone,
		Sex:          user.Sex,
		RoleName:     e.roleName(roleId),
		StationIds:   uniqueIds(c.StationIds),
		StationNames: []string{},
		Status:       user.Status,
		Remark:       user.Remark,
		CreatedAt:    user.CreatedAt,
	}, nil
}

// Update 修改员工资料。账号与角色不可改；密码留空表示不变。
func (e *BizStaff) Update(id int, c *dto.BizStaffControl, p *actions.DataPermission) error {
	roleId, err := e.driverRoleId()
	if err != nil {
		return err
	}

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
	if user.RoleId != roleId {
		return bizErr(StaffRuleCode, "该账号不是站点员工，不能在此维护")
	}

	updates := map[string]interface{}{
		"nick_name": strings.TrimSpace(c.NickName),
		"phone":     strings.TrimSpace(c.Phone),
		"sex":       normalizeSex(c.Sex),
		"status":    normalizeStaffStatus(c.Status),
		"remark":    c.Remark,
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

	if err := e.Orm.Model(&adminModels.SysUser{}).Where("user_id = ?", id).Updates(updates).Error; err != nil {
		e.Log.Errorf("update staff %d error: %s", id, err)
		return err
	}

	return e.replaceStations(id, c.StationIds)
}

// UpdateStatus 行内开关：2 正常 / 1 停用。停用后该员工无法再登录司机端。
func (e *BizStaff) UpdateStatus(id int, status string, p *actions.DataPermission) error {
	roleId, err := e.driverRoleId()
	if err != nil {
		return err
	}

	var user adminModels.SysUser
	db := e.Orm.Scopes(actions.Permission("sys_user", p)).First(&user, id)
	if db.Error != nil {
		if errors.Is(db.Error, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		return db.Error
	}
	if user.RoleId != roleId {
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
	roleId, err := e.driverRoleId()
	if err != nil {
		return err
	}

	var user adminModels.SysUser
	db := e.Orm.Scopes(actions.Permission("sys_user", p)).First(&user, id)
	if db.Error != nil {
		if errors.Is(db.Error, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		return db.Error
	}
	if user.RoleId != roleId {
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

	roleId, err := e.driverRoleId()
	if err != nil {
		return err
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
		if u.RoleId != roleId {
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
