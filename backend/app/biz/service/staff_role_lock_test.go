package service

// 角色删除 与 员工建号 的并发一致性用例。
//
// 要验证的不是「两个方法各自能跑通」，而是它们在同一个角色行上互斥：
// sys_user.role_id 没有外键，数据库不会拦住一个指向已删角色的账号，
// 所以只能靠两边争抢同一行锁来排序。锁一旦缺失，这里就会红。
//
// 用例只碰自己建的临时角色（role_key 前缀 conc_*）和它下面的账号，
// 结束即删；4 个内置角色与既有账号一行都不动。
//
// 需要真实 MySQL（并发与行锁是数据库行为，sqlite 测不出来）：
//   GO_ADMIN_TEST_MYSQL_DSN='goadmin:pw@tcp(127.0.0.1:33068)/goadmin?charset=utf8mb4&parseTime=True&loc=Local' \
//     go test ./app/biz/service/ -run TestRoleLock -v -count=1

import (
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/casbin/casbin/v3"
	"github.com/casbin/casbin/v3/model"
	coreLogger "github.com/go-admin-team/go-admin-core/v2/logger"
	coreService "github.com/go-admin-team/go-admin-core/v2/sdk/service"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	gormLogger "gorm.io/gorm/logger"

	adminModels "go-admin/app/admin/models"
	adminService "go-admin/app/admin/service"
	adminDto "go-admin/app/admin/service/dto"
	"go-admin/app/biz/dto"
)

const roleLockDSNEnv = "GO_ADMIN_TEST_MYSQL_DSN"

func roleLockDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := os.Getenv(roleLockDSNEnv)
	if dsn == "" {
		t.Skipf("%s 未设置；行锁语义只能在真实 MySQL 上验证", roleLockDSNEnv)
	}
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: gormLogger.Default.LogMode(gormLogger.Silent),
	})
	if err != nil {
		t.Fatalf("连接 %s 失败：%v", roleLockDSNEnv, err)
	}
	if err := db.Exec("SELECT 1").Error; err != nil {
		t.Fatalf("数据库不可用：%v", err)
	}
	return db
}

func roleLockStaffSvc(db *gorm.DB) *BizStaff {
	return &BizStaff{Service: coreService.Service{Orm: db, Log: coreLogger.NewHelper(coreLogger.NewTestLogger())}}
}

func roleLockRoleSvc(db *gorm.DB) *adminService.SysRole {
	return &adminService.SysRole{Service: coreService.Service{Orm: db, Log: coreLogger.NewHelper(coreLogger.NewTestLogger())}}
}

// 最小 casbin 模型：Remove 成功路径会清理策略，传 nil 会空指针。
func roleLockEnforcer(t *testing.T) *casbin.SyncedEnforcer {
	t.Helper()
	m, err := model.NewModelFromString(`
[request_definition]
r = sub, obj, act

[policy_definition]
p = sub, obj, act

[role_definition]
g = _, _

[policy_effect]
e = some(where (p.eft == allow))

[matchers]
m = r.sub == p.sub && keyMatch2(r.obj, p.obj) && r.act == p.act
`)
	if err != nil {
		t.Fatalf("构造 casbin model：%v", err)
	}
	e, err := casbin.NewSyncedEnforcer(m)
	if err != nil {
		t.Fatalf("构造 enforcer：%v", err)
	}
	return e
}

// mkRole 建一个测试角色并登记清理。needStation 影响站点是否必填。
func mkRole(t *testing.T, db *gorm.DB, key string, needStation int) int {
	t.Helper()
	role := adminModels.SysRole{
		RoleName:    "并发用例-" + key,
		RoleKey:     key,
		Status:      adminModels.RoleStatusEnabled,
		IsStaff:     1,
		NeedStation: needStation,
		RoleSort:    999,
		DataScope:   "1",
	}
	if err := db.Create(&role).Error; err != nil {
		t.Fatalf("建测试角色 %s：%v", key, err)
	}
	t.Cleanup(func() {
		cleanupRoleStaff(db, role.RoleId)
		db.Exec("DELETE FROM sys_role_menu WHERE role_id = ?", role.RoleId)
		db.Exec("DELETE FROM casbin_rule WHERE v0 = ?", key)
		db.Exec("DELETE FROM sys_role WHERE role_id = ?", role.RoleId)
	})
	return role.RoleId
}

// cleanupRoleStaff 删掉该角色下的临时账号及其中间表记录。
// 台账一并删：用例消耗的编号从未发给真人，不能留在正式编号序列里。
func cleanupRoleStaff(db *gorm.DB, roleId int) {
	var ids []int
	db.Raw("SELECT user_id FROM sys_user WHERE role_id = ?", roleId).Scan(&ids)
	for _, id := range ids {
		db.Exec("DELETE FROM biz_staff_station WHERE user_id = ?", id)
		db.Exec("DELETE FROM biz_staff_region WHERE user_id = ?", id)
		db.Exec("DELETE FROM biz_staff_no_ledger WHERE user_id = ?", id)
	}
	db.Exec("DELETE FROM sys_user WHERE role_id = ?", roleId)
}

func staffControl(roleKey string) *dto.BizStaffControl {
	return &dto.BizStaffControl{
		Password: "Test@12345",
		RoleKey:  &roleKey,
		Status:   "2",
	}
}

var roleLockOp = AuditOperator{UserId: 1, RoleKey: "admin"}

// holdRoleLock 在独立事务里锁住角色行，直到 t.Cleanup 回滚。
// 用它来把「谁先拿到锁」变成确定的事，而不是靠 sleep 赌时序。
func holdRoleLock(t *testing.T, db *gorm.DB, roleId int) *gorm.DB {
	t.Helper()
	holder := db.Begin()
	if holder.Error != nil {
		t.Fatalf("开启持锁事务：%v", holder.Error)
	}
	var got int
	if err := holder.Raw("SELECT role_id FROM sys_role WHERE role_id = ? FOR UPDATE", roleId).Scan(&got).Error; err != nil {
		t.Fatalf("锁定角色 %d：%v", roleId, err)
	}
	if got != roleId {
		t.Fatalf("锁定角色 %d 却读到 %d", roleId, got)
	}
	t.Cleanup(func() {
		if holder != nil {
			_ = holder.Rollback()
		}
	})
	return holder
}

// TestRoleLockDeleteFirstBlocksInsert：删除方先持锁 → 建号必须等待，且删除后拒绝建号。
func TestRoleLockDeleteFirstBlocksInsert(t *testing.T) {
	db := roleLockDB(t)
	svc := roleLockStaffSvc(db)
	roleKey := "conc_del_first"
	roleId := mkRole(t, db, roleKey, 0)
	holder := holdRoleLock(t, db, roleId)

	type outcome struct {
		item *dto.BizStaffItem
		err  error
		wait time.Duration
	}
	start := time.Now()
	ch := make(chan outcome, 1)
	go func() {
		item, err := svc.Insert(staffControl(roleKey), roleLockOp)
		ch <- outcome{item: item, err: err, wait: time.Since(start)}
	}()

	select {
	case o := <-ch:
		t.Fatalf("角色行被锁期间建号就返回了（err=%v）——说明它没等锁，读的是旧快照", o.err)
	case <-time.After(800 * time.Millisecond):
		t.Logf("建号已阻塞 800ms，符合预期：它在等角色行锁")
	}

	if err := holder.Exec("UPDATE sys_role SET deleted_at = ? WHERE role_id = ?",
		time.Now().UnixMilli(), roleId).Error; err != nil {
		t.Fatalf("软删角色：%v", err)
	}
	if err := holder.Commit().Error; err != nil {
		t.Fatalf("提交持锁事务：%v", err)
	}

	select {
	case o := <-ch:
		if o.err == nil {
			t.Fatalf("角色已被删除，建号却成功了：%+v（等待 %v）", o.item, o.wait)
		}
		t.Logf("建号被拒绝（等待 %v）：%v", o.wait, o.err)
	case <-time.After(5 * time.Second):
		t.Fatal("释放锁后建号仍未返回")
	}

	var live int64
	db.Raw(`SELECT COUNT(*) FROM sys_user WHERE role_id = ?`, roleId).Scan(&live)
	if live != 0 {
		t.Fatalf("角色已删，却留下了 %d 个指向它的账号", live)
	}
}

// TestRoleLockInsertFirstBlocksDelete：建号先持锁 → 删除必须等待，且建号成功后拒绝删除。
func TestRoleLockInsertFirstBlocksDelete(t *testing.T) {
	db := roleLockDB(t)
	roleSvc := roleLockRoleSvc(db)
	enforcer := roleLockEnforcer(t)
	roleKey := "conc_ins_first"
	roleId := mkRole(t, db, roleKey, 0)
	holder := holdRoleLock(t, db, roleId)

	start := time.Now()
	ch := make(chan error, 1)
	go func() {
		ch <- roleSvc.Remove(&adminDto.SysRoleDeleteReq{Ids: []int{roleId}}, enforcer)
	}()

	select {
	case err := <-ch:
		t.Fatalf("角色行被锁期间删除就返回了（err=%v）——说明它没等锁", err)
	case <-time.After(800 * time.Millisecond):
		t.Logf("删除已阻塞 800ms，符合预期：它在等角色行锁")
	}

	// 持锁方此刻插一个员工账号，模拟「建号事务已拿到锁、正在写 sys_user」。
	probe := adminModels.SysUser{
		Username: "conc_probe_ins_first",
		Password: "x",
		NickName: "并发探针",
		RoleId:   roleId,
		UserType: adminModels.UserTypeCompany,
		Status:   "2",
		StaffNo:  "YG99001",
	}
	db.Exec("DELETE FROM sys_user WHERE staff_no = ? OR username = ?", "YG99001", "conc_probe_ins_first")
	if err := holder.Create(&probe).Error; err != nil {
		t.Fatalf("插入占位账号：%v", err)
	}
	if err := holder.Commit().Error; err != nil {
		t.Fatalf("提交持锁事务：%v", err)
	}
	t.Cleanup(func() { db.Exec("DELETE FROM sys_user WHERE username = ?", "conc_probe_ins_first") })

	select {
	case err := <-ch:
		if err == nil {
			t.Fatalf("角色下已有员工，删除却成功了")
		}
		t.Logf("删除被拒绝（等待 %v）：%v", time.Since(start), err)
	case <-time.After(5 * time.Second):
		t.Fatal("释放锁后删除仍未返回")
	}

	var deletedAt int64
	db.Raw("SELECT deleted_at FROM sys_role WHERE role_id = ?", roleId).Scan(&deletedAt)
	if deletedAt != 0 {
		t.Fatalf("删除被拒绝，角色却已被标记删除（deleted_at=%d）", deletedAt)
	}
}

// TestRoleLockNoDanglingRoleId 并发压测：建号与删除同时起跑，
// 结果必须是「建号成功且角色还在」或「建号失败」，绝不能出现
// 活跃账号指向已删角色。
func TestRoleLockNoDanglingRoleId(t *testing.T) {
	db := roleLockDB(t)
	staffSvc := roleLockStaffSvc(db)
	roleSvc := roleLockRoleSvc(db)
	enforcer := roleLockEnforcer(t)

	const rounds = 12
	var (
		insertWon int
		deleteWon int
		bothFail  int
	)
	for i := 0; i < rounds; i++ {
		roleKey := fmt.Sprintf("conc_race_%02d", i)
		roleId := mkRole(t, db, roleKey, 0)

		var wg sync.WaitGroup
		var insertErr, deleteErr error

		runInsert := func() {
			defer wg.Done()
			_, insertErr = staffSvc.Insert(staffControl(roleKey), roleLockOp)
		}
		runDelete := func() {
			defer wg.Done()
			deleteErr = roleSvc.Remove(&adminDto.SysRoleDeleteReq{Ids: []int{roleId}}, enforcer)
		}

		// 两种先后都要跑到：只靠 goroutine 抢跑，实测总是删除方先起跑，
		// 那样「建号先赢」这条分支永远覆盖不到。按轮次交替指定先手。
		wg.Add(2)
		if i%2 == 0 {
			go runInsert()
			time.Sleep(20 * time.Millisecond)
			go runDelete()
		} else {
			go runDelete()
			time.Sleep(20 * time.Millisecond)
			go runInsert()
		}
		wg.Wait()

		var deletedAt int64
		db.Raw("SELECT deleted_at FROM sys_role WHERE role_id = ?", roleId).Scan(&deletedAt)
		var accounts int64
		db.Raw("SELECT COUNT(*) FROM sys_user WHERE role_id = ? AND deleted_at = 0", roleId).Scan(&accounts)

		switch {
		case insertErr == nil && deleteErr != nil:
			insertWon++
			if deletedAt != 0 {
				t.Fatalf("第 %d 轮：建号成功但角色已被删除", i+1)
			}
		case insertErr != nil && deleteErr == nil:
			deleteWon++
			if accounts != 0 {
				t.Fatalf("第 %d 轮：删除成功但仍有 %d 个账号指向它", i+1, accounts)
			}
		case insertErr != nil && deleteErr != nil:
			bothFail++
			t.Logf("第 %d 轮：两边都失败（建号 %v / 删除 %v）", i+1, insertErr, deleteErr)
		default:
			t.Fatalf("第 %d 轮：建号和删除同时成功——这是不可能同时成立的组合", i+1)
		}
		if accounts > 0 && deletedAt != 0 {
			t.Fatalf("第 %d 轮：出现活跃账号指向已删角色", i+1)
		}
	}

	t.Logf("并发 %d 轮：建号先赢 %d 次，删除先赢 %d 次，双方失败 %d 次",
		rounds, insertWon, deleteWon, bothFail)
	if insertWon == 0 || deleteWon == 0 {
		t.Fatalf("两种先后顺序没有都覆盖到（建号先赢 %d / 删除先赢 %d），用例失去意义", insertWon, deleteWon)
	}

	var dangling int64
	db.Raw(`SELECT COUNT(*) FROM sys_user u JOIN sys_role r ON r.role_id = u.role_id
		WHERE u.deleted_at = 0 AND u.user_type = 2 AND r.deleted_at <> 0`).Scan(&dangling)
	if dangling != 0 {
		t.Fatalf("全库存在 %d 个活跃员工指向已删角色", dangling)
	}
}

// TestRoleLockInsertRollsBackOnStationFailure：事务任一环失败必须整体回滚，
// 不留账号、不消耗编号。
func TestRoleLockInsertRollsBackOnStationFailure(t *testing.T) {
	db := roleLockDB(t)
	svc := roleLockStaffSvc(db)
	roleKey := "conc_rollback"
	roleId := mkRole(t, db, roleKey, 1) // 需要绑站点

	var ledgerBefore int64
	db.Raw("SELECT COUNT(*) FROM biz_staff_no_ledger").Scan(&ledgerBefore)
	var stationsBefore int64
	db.Raw("SELECT COUNT(*) FROM biz_staff_station").Scan(&stationsBefore)

	control := staffControl(roleKey)
	control.StationIds = []int{987654321} // 不存在的站点
	if _, err := svc.Insert(control, roleLockOp); err == nil {
		t.Fatal("站点不存在，建号却成功了")
	} else {
		t.Logf("建号被拒绝：%v", err)
	}

	var accounts, ledgerAfter int64
	db.Raw("SELECT COUNT(*) FROM sys_user WHERE role_id = ?", roleId).Scan(&accounts)
	db.Raw("SELECT COUNT(*) FROM biz_staff_no_ledger").Scan(&ledgerAfter)
	if accounts != 0 {
		t.Fatalf("事务回滚后仍留下 %d 个账号", accounts)
	}
	if ledgerAfter != ledgerBefore {
		t.Fatalf("事务回滚后编号台账从 %d 变成 %d，编号被白吃了", ledgerBefore, ledgerAfter)
	}

	// 站点绑定也要一起回滚：只查账号和台账，会漏掉「账号没建成、绑定却写进去」
	// 这种半截状态。两重断言——全表行数不变，且没有指向空用户的孤儿行。
	var stationsAfter, orphan int64
	db.Raw("SELECT COUNT(*) FROM biz_staff_station").Scan(&stationsAfter)
	db.Raw(`SELECT COUNT(*) FROM biz_staff_station s
		LEFT JOIN sys_user u ON u.user_id = s.user_id WHERE u.user_id IS NULL`).Scan(&orphan)
	if stationsAfter != stationsBefore {
		t.Fatalf("事务回滚后站点绑定从 %d 变成 %d", stationsBefore, stationsAfter)
	}
	if orphan != 0 {
		t.Fatalf("事务回滚后留下 %d 条孤儿站点绑定", orphan)
	}
	t.Logf("回滚核对：账号 0、台账 %d 未变、站点绑定 %d 未变、孤儿行 0", ledgerAfter, stationsAfter)
}

// TestRoleLockDisableFirstBlocksInsert：停用方先持锁 → 建号必须等待，
// 停用提交后建号被拒。对应「停用先获得锁」这一侧。
func TestRoleLockDisableFirstBlocksInsert(t *testing.T) {
	db := roleLockDB(t)
	svc := roleLockStaffSvc(db)
	roleKey := "conc_dis_first"
	roleId := mkRole(t, db, roleKey, 0)
	holder := holdRoleLock(t, db, roleId)

	type outcome struct {
		err  error
		wait time.Duration
	}
	start := time.Now()
	ch := make(chan outcome, 1)
	go func() {
		_, err := svc.Insert(staffControl(roleKey), roleLockOp)
		ch <- outcome{err: err, wait: time.Since(start)}
	}()

	select {
	case o := <-ch:
		t.Fatalf("角色行被锁期间建号就返回了（err=%v）——说明它没等锁", o.err)
	case <-time.After(800 * time.Millisecond):
		t.Logf("建号已阻塞 800ms，符合预期：它在等角色行锁")
	}

	// 持锁方停用角色并提交，等价于 UpdateStatus 走完「锁行 → 改状态 → 提交」。
	if err := holder.Exec("UPDATE sys_role SET status = ? WHERE role_id = ?",
		adminModels.RoleStatusDisabled, roleId).Error; err != nil {
		t.Fatalf("停用角色：%v", err)
	}
	if err := holder.Commit().Error; err != nil {
		t.Fatalf("提交持锁事务：%v", err)
	}

	select {
	case o := <-ch:
		if o.err == nil {
			t.Fatal("角色已停用，建号却成功了——新账号会挂在停用角色下")
		}
		t.Logf("建号被拒绝（等待 %v）：%v", o.wait, o.err)
	case <-time.After(5 * time.Second):
		t.Fatal("释放锁后建号仍未返回")
	}

	var accounts int64
	db.Raw("SELECT COUNT(*) FROM sys_user WHERE role_id = ?", roleId).Scan(&accounts)
	if accounts != 0 {
		t.Fatalf("建号被拒却留下 %d 个账号", accounts)
	}
}

// TestRoleLockInsertFirstBlocksDisable：建号先持锁 → 停用必须等待，
// 建号提交后停用被拒（还有员工）。
//
// 这条同时盯住 UpdateStatus 里的读取顺序：它若在 assertRoleUnused 之前先做
// 一次非锁定读，RR 下 read view 就定在那一刻，等锁期间提交的员工会被 COUNT
// 漏掉，「有人在用」被判成「没人用」，停用照样成功。
func TestRoleLockInsertFirstBlocksDisable(t *testing.T) {
	db := roleLockDB(t)
	roleSvc := roleLockRoleSvc(db)
	roleKey := "conc_ins_dis"
	roleId := mkRole(t, db, roleKey, 0)
	holder := holdRoleLock(t, db, roleId)

	start := time.Now()
	ch := make(chan error, 1)
	go func() {
		ch <- roleSvc.UpdateStatus(&adminDto.UpdateStatusReq{
			RoleId: roleId,
			Status: adminModels.RoleStatusDisabled,
		})
	}()

	select {
	case err := <-ch:
		t.Fatalf("角色行被锁期间停用就返回了（err=%v）——说明它没等锁", err)
	case <-time.After(800 * time.Millisecond):
		t.Logf("停用已阻塞 800ms，符合预期：它在等角色行锁")
	}

	// 持锁方插一个员工，模拟「建号事务已拿到锁、正在写 sys_user」。
	probe := adminModels.SysUser{
		Username: "conc_probe_ins_dis",
		Password: "x",
		NickName: "并发探针",
		RoleId:   roleId,
		UserType: adminModels.UserTypeCompany,
		Status:   "2",
		StaffNo:  "YG99002",
	}
	db.Exec("DELETE FROM sys_user WHERE staff_no = ? OR username = ?", "YG99002", "conc_probe_ins_dis")
	if err := holder.Create(&probe).Error; err != nil {
		t.Fatalf("插入占位账号：%v", err)
	}
	if err := holder.Commit().Error; err != nil {
		t.Fatalf("提交持锁事务：%v", err)
	}
	t.Cleanup(func() { db.Exec("DELETE FROM sys_user WHERE username = ?", "conc_probe_ins_dis") })

	select {
	case err := <-ch:
		if err == nil {
			t.Fatal("角色下已有员工，停用却成功了——这批人会被当场摘掉权限")
		}
		t.Logf("停用被拒绝（等待 %v）：%v", time.Since(start), err)
	case <-time.After(5 * time.Second):
		t.Fatal("释放锁后停用仍未返回")
	}

	var status string
	db.Raw("SELECT status FROM sys_role WHERE role_id = ?", roleId).Scan(&status)
	if status != adminModels.RoleStatusEnabled {
		t.Fatalf("停用被拒绝，状态却已变成 %s", status)
	}
}

// TestWeChatLockRejectsInvalidRecycler：微信自动建号加锁后必须复核角色是否
// 仍然可用，规则要和后台建号的 lockAssignableRole 一致。
// 前置状态在事务内构造、结束回滚——不落库，也不改变内置角色的真实状态。
func TestWeChatLockRejectsInvalidRecycler(t *testing.T) {
	db := roleLockDB(t)
	svc := &WeChatService{}

	// 正向对照：未改动时应能取到角色，证明下面的拒绝不是恒返回错误。
	t.Run("正常状态可取到角色", func(t *testing.T) {
		tx := db.Begin()
		if tx.Error != nil {
			t.Fatalf("开启事务：%v", tx.Error)
		}
		defer func() { _ = tx.Rollback() }()

		id, err := svc.lockRecyclerRole(tx)
		if err != nil {
			t.Fatalf("recycler 正常时取角色失败：%v", err)
		}
		var want int
		db.Raw("SELECT role_id FROM sys_role WHERE role_key = 'recycler' AND deleted_at = 0").Scan(&want)
		if id != want {
			t.Fatalf("取到的角色 id %d 与库里 %d 不一致", id, want)
		}
	})

	cases := []struct {
		name string
		sql  string
	}{
		{"角色已停用", "UPDATE sys_role SET status = '1' WHERE role_key = 'recycler'"},
		{"已取消员工角色标记", "UPDATE sys_role SET is_staff = 0 WHERE role_key = 'recycler'"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			tx := db.Begin()
			if tx.Error != nil {
				t.Fatalf("开启事务：%v", tx.Error)
			}
			defer func() { _ = tx.Rollback() }()

			if err := tx.Exec(c.sql).Error; err != nil {
				t.Fatalf("构造前置状态：%v", err)
			}
			if _, err := svc.lockRecyclerRole(tx); err == nil {
				t.Fatal("角色已不可用，微信建号仍取到了角色 id")
			} else {
				t.Logf("按预期拒绝：%v", err)
			}
		})
	}
}

// TestRoleLockSeparateConnections：并发用例必须真的用两条连接争同一行锁——
// 同一连接上的「等待」只是 golang 层面的串行，证明不了数据库行锁语义。
// 顺带打印数据库版本与隔离级别，作为本组用例结论的适用前提。
func TestRoleLockSeparateConnections(t *testing.T) {
	db := roleLockDB(t)

	var version, iso string
	db.Raw("SELECT VERSION()").Scan(&version)
	db.Raw("SELECT @@transaction_isolation").Scan(&iso)
	t.Logf("数据库 %s，隔离级别 %s", version, iso)

	tx1 := db.Begin()
	defer func() { _ = tx1.Rollback() }()
	tx2 := db.Begin()
	defer func() { _ = tx2.Rollback() }()

	var c1, c2 int
	tx1.Raw("SELECT CONNECTION_ID()").Scan(&c1)
	tx2.Raw("SELECT CONNECTION_ID()").Scan(&c2)
	if c1 == c2 {
		t.Fatalf("两个事务共用连接 %d——并发用例测的是 golang 串行，不是数据库行锁", c1)
	}
	t.Logf("两个并发事务使用独立连接：%d / %d", c1, c2)

	if sqlDB, err := db.DB(); err == nil {
		st := sqlDB.Stats()
		t.Logf("连接池 MaxOpen=%d Open=%d InUse=%d", st.MaxOpenConnections, st.OpenConnections, st.InUse)
	}
}
