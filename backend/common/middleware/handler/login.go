package handler

import (
	"errors"
	"strings"

	log "github.com/go-admin-team/go-admin-core/v2/logger"
	"github.com/go-admin-team/go-admin-core/v2/sdk/pkg"
	"gorm.io/gorm"
)

type Login struct {
	// Username 承载登录标识：内部账号或员工编号（YG001）。
	// 字段名不改，前端表单、登录日志与浏览器密码管理器都按 username 走。
	Username string `form:"UserName" json:"username" binding:"required"`
	Password string `form:"Password" json:"password" binding:"required"`
	// Code / UUID 刻意不设 required：本机信任令牌有效时可以不带验证码。
	// 「这次是否必须输验证码」由 Authenticator 判断，不能交给绑定层 ——
	// 绑定层只会一刀切地拒绝，免验证码就无从谈起。
	Code        string `form:"Code" json:"code"`
	UUID        string `form:"UUID" json:"uuid"`
	DeviceToken string `form:"DeviceToken" json:"deviceToken"`
}

// resolveLoginUser 把登录框输入解析成唯一一条活跃账号。
//
// 按精确度从高到低依次尝试：内部账号 → 员工编号（大小写不敏感）。
// 只支持这两种标识：
//   - 手机号不经实名/验证码核验，不能保证一人一号，不允许用来登录；
//   - 姓名不唯一（如「徐丹」对应 YG009 / YG014），按姓名查会认错人。
//
// 员工编号由系统按台账顺序分配、单列唯一索引 uk_sys_user_staff_no，
// 命中即唯一。所有查询都限定 status='2' 且 deleted_at=0
// （bigint 毫秒软删，0=未删除）。
func resolveLoginUser(tx *gorm.DB, identifier string) (SysUser, error) {
	var u SysUser
	base := func() *gorm.DB {
		return tx.Table("sys_user").Where("status = '2' AND deleted_at = 0")
	}
	tries := []struct {
		where string
		arg   interface{}
	}{
		{"username = ?", identifier},
		{"UPPER(staff_no) = ?", strings.ToUpper(identifier)},
	}
	for _, t := range tries {
		err := base().Where(t.where, t.arg).First(&u).Error
		if err == nil {
			return u, nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return u, err
		}
	}
	return u, gorm.ErrRecordNotFound
}

func (u *Login) GetUser(tx *gorm.DB) (user SysUser, role SysRole, err error) {
	identifier := strings.TrimSpace(u.Username)
	user, err = resolveLoginUser(tx, identifier)
	if err != nil {
		log.Errorf("get user error, %s (input=%q)", err.Error(), identifier)
		return
	}
	_, err = pkg.CompareHashAndPassword(user.Password, u.Password)
	if err != nil {
		log.Errorf("user login error, %s", err.Error())
		return
	}
	err = tx.Table("sys_role").Where("role_id = ? ", user.RoleId).First(&role).Error
	if err != nil {
		log.Errorf("get role error, %s", err.Error())
		return
	}
	return
}
