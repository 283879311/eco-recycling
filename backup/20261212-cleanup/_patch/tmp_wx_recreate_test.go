package service

// 临时验证脚本：删除过的微信能否重新注册（跑完即删）。
//
// 场景：同一个 openid 已有一条软删账号 → 调用 createPendingAccount 建新号。
// 索引已改成 (wx_openid, deleted_at)，这条路径必须成功且新号是「待审核」。

import (
	"fmt"
	"testing"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	adminModels "go-admin/app/admin/models"
)

func TestTmpRecreateAfterDelete(t *testing.T) {
	dsn := "goadmin:<DB_PASSWORD>@tcp(127.0.0.1:33068)/goadmin?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}

	openid := fmt.Sprintf("probe_recreate_%d", time.Now().UnixNano())
	oldName := "wx_" + openid

	old := adminModels.SysUser{
		Username:    oldName,
		Password:    "probe",
		WxOpenid:    openid,
		RoleId:      2,
		Status:      "2",
		AuditStatus: 1,
	}
	if err := db.Create(&old).Error; err != nil {
		t.Fatalf("create old: %v", err)
	}
	// 软删：模拟「后台删除了这个回收员」
	if err := db.Exec("UPDATE sys_user SET deleted_at = ? WHERE user_id = ?",
		time.Now().UnixMilli(), old.UserId).Error; err != nil {
		t.Fatalf("soft delete: %v", err)
	}

	var removed int64
	db.Unscoped().Model(&adminModels.SysUser{}).
		Where("wx_openid = ? AND deleted_at <> 0", openid).Count(&removed)
	if removed != 1 {
		t.Fatalf("前置条件不成立：软删记录数=%d", removed)
	}

	svc := NewWeChatService(db)
	created, err := svc.createPendingAccount(&WxSession{OpenId: openid})
	if err != nil {
		t.Fatalf("重新注册失败：%v", err)
	}

	if created.UserId == old.UserId {
		t.Fatalf("新号复用了已删账号的 user_id=%d", created.UserId)
	}
	if created.AuditStatus != AuditPending {
		t.Errorf("新号 auditStatus=%d，期望 %d（待审核）", created.AuditStatus, AuditPending)
	}
	if created.StaffNo == "" {
		t.Errorf("新号没有分配到员工编号")
	}
	var probe struct {
		WxOpenid string `gorm:"column:wx_openid"`
	}
	if err := db.Raw("SELECT wx_openid FROM sys_user WHERE user_id = ?", created.UserId).Scan(&probe).Error; err != nil {
		t.Fatalf("回查 openid 失败：%v", err)
	}
	if probe.WxOpenid != openid {
		t.Errorf("新号 openid=%q，期望 %q", probe.WxOpenid, openid)
	}

	var row struct {
		AuditStatus int    `gorm:"column:audit_status"`
		Status      string `gorm:"column:status"`
		StaffNo     string `gorm:"column:staff_no"`
		DeletedAt   int64  `gorm:"column:deleted_at"`
	}
	if err := db.Raw("SELECT audit_status, status, staff_no, deleted_at FROM sys_user WHERE user_id = ?",
		created.UserId).Scan(&row).Error; err != nil {
		t.Fatalf("回查新号失败：%v", err)
	}
	if row.AuditStatus != 0 || row.Status != "2" || row.DeletedAt != 0 {
		t.Errorf("落库值不对：audit_status=%d status=%q deleted_at=%d", row.AuditStatus, row.Status, row.DeletedAt)
	}

	// 同一 openid 现在应当是一活一删两行
	var alive, deleted int64
	db.Model(&adminModels.SysUser{}).Where("wx_openid = ?", openid).Count(&alive)
	db.Unscoped().Model(&adminModels.SysUser{}).
		Where("wx_openid = ? AND deleted_at <> 0", openid).Count(&deleted)
	if alive != 1 || deleted != 1 {
		t.Errorf("同 openid 行数异常：活跃=%d 软删=%d", alive, deleted)
	}

	t.Logf("OK 新号 user_id=%d staff_no=%s（旧号 user_id=%d 仍为软删）",
		created.UserId, created.StaffNo, old.UserId)

	// 清理：账号与编号台账都要删干净，否则会占掉一个真实编号
	if err := db.Exec("DELETE FROM sys_user WHERE user_id IN (?, ?)", created.UserId, old.UserId).Error; err != nil {
		t.Fatalf("清理账号失败：%v", err)
	}
	if err := db.Exec("DELETE FROM biz_staff_no_ledger WHERE staff_no = ?", created.StaffNo).Error; err != nil {
		t.Fatalf("清理台账失败：%v", err)
	}
	var leftUser, leftLedger int64
	db.Model(&adminModels.SysUser{}).Unscoped().Where("wx_openid = ?", openid).Count(&leftUser)
	db.Table("biz_staff_no_ledger").Where("staff_no = ?", created.StaffNo).Count(&leftLedger)
	if leftUser != 0 || leftLedger != 0 {
		t.Errorf("清理不彻底：账号剩余 %d 行、台账剩余 %d 行", leftUser, leftLedger)
	}
}
