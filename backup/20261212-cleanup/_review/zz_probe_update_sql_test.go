package service

import (
	"os"
	"testing"
	"time"

	adminModels "go-admin/app/admin/models"
	adminDto "go-admin/app/admin/service/dto"

	coreLogger "github.com/go-admin-team/go-admin-core/v2/logger"
	coreConfig "github.com/go-admin-team/go-admin-core/v2/sdk/config"
	coreService "github.com/go-admin-team/go-admin-core/v2/sdk/service"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	gormLogger "gorm.io/gorm/logger"
)

// 临时探针：只用于打印 SysUser.Update / SysRole.Update 的真实 SQL 序列。
// 不属于补丁内容，跑完即删。
func TestZZProbeUpdateSQLOrder(t *testing.T) {
	dsn := os.Getenv("GO_ADMIN_TEST_MYSQL_DSN")
	if dsn == "" {
		t.Skip("no dsn")
	}
	coreConfig.DatabaseConfig.Driver = "mysql"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: gormLogger.Default.LogMode(gormLogger.Info),
	})
	if err != nil {
		t.Fatalf("open: %v", err)
	}

	role := &adminModels.SysRole{
		RoleName:  "probe role",
		RoleKey:   "zzprobe_" + time.Now().Format("150405.000000"),
		Status:    adminModels.RoleStatusEnabled,
		IsStaff:   0,
		DataScope: "1",
	}
	if err := db.Create(role).Error; err != nil {
		t.Fatalf("create role: %v", err)
	}
	user := &adminModels.SysUser{
		Username: "zzprobe_" + time.Now().Format("150405.000000"),
		NickName: "before",
		Phone:    "13700000001",
		Email:    "a@example.invalid",
		Sex:      "0",
		RoleId:   role.RoleId,
		UserType: adminModels.UserTypeSystem,
		DeptId:   17,
		Status:   "1",
		StaffNo:  "ZZP" + time.Now().Format("050405000"),
	}
	if err := db.Create(user).Error; err != nil {
		t.Fatalf("create user: %v", err)
	}
	defer func() {
		db.Exec("DELETE FROM sys_user WHERE user_id = ?", user.UserId)
		db.Exec("DELETE FROM sys_role WHERE role_id = ?", role.RoleId)
	}()

	svc := &SysUser{Service: coreService.Service{
		Orm: db,
		Log: coreLogger.NewHelper(coreLogger.NewTestLogger()),
	}}

	t.Log("========== PROBE-A: SysUser.Update 系统用户改昵称 ==========")
	if err := svc.Update(&adminDto.SysUserUpdateReq{
		UserId:   user.UserId,
		Username: user.Username,
		NickName: "after",
		Phone:    user.Phone,
		Email:    user.Email,
		Sex:      "0",
	}, nil, 1); err != nil {
		t.Logf("Update 返回：%v", err)
	}

	t.Log("========== PROBE-B: SysUser.Update 员工本人改资料 ==========")
	user2 := &adminModels.SysUser{
		Username: "zzprobe2_" + time.Now().Format("150405.000000"),
		NickName: "before",
		Phone:    "13700000002",
		Email:    "b@example.invalid",
		Sex:      "0",
		RoleId:   role.RoleId,
		UserType: adminModels.UserTypeCompany,
		DeptId:   17,
		Status:   "1",
		StaffNo:  "ZZQ" + time.Now().Format("050405000"),
	}
	if err := db.Create(user2).Error; err != nil {
		t.Fatalf("create user2: %v", err)
	}
	defer db.Exec("DELETE FROM sys_user WHERE user_id = ?", user2.UserId)
	// 员工本人：只提交昵称，phone/email/sex 完全不带
	if err := svc.Update(&adminDto.SysUserUpdateReq{
		UserId:   user2.UserId,
		Username: user2.Username,
		NickName: "only-nick",
	}, nil, user2.UserId); err != nil {
		t.Logf("Update2 返回：%v", err)
	}
	var after adminModels.SysUser
	db.First(&after, user2.UserId)
	t.Logf("PROBE-B 结果：nick=%q phone=%q email=%q sex=%q", after.NickName, after.Phone, after.Email, after.Sex)

	t.Log("========== PROBE-C: SysRole.Update 占用时翻转 is_staff ==========")
	rsvc := &SysRole{Service: coreService.Service{
		Orm: db,
		Log: coreLogger.NewHelper(coreLogger.NewTestLogger()),
	}}
	one := 1
	if err := rsvc.Update(&adminDto.SysRoleUpdateReq{RoleId: role.RoleId, IsStaff: &one}, nil); err != nil {
		t.Logf("RoleUpdate 返回：%v", err)
	}
}
