package service

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
	"time"

	mysqlClient "github.com/go-sql-driver/mysql"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"github.com/go-admin-team/go-admin-core/v2/logger"

	adminModels "go-admin/app/admin/models"
	"go-admin/common/actions"
)

// 扫码绑定微信：后台出码、员工用微信扫、小程序提交 code 完成绑定。
//
// 为什么必须扫码而不是后台直接填 openid：openid 只有「小程序的 wx.login +
// code2Session」这一条路能拿到，后台管理员手里没有、也不该有。所以流程反过来：
// 后台只发一张一次性的码，openid 由员工自己的微信扫码时产生，服务端再把
// 这个 openid 写到指定员工账号上。
const (
	// staffBindTTL 绑定码有效期。管理员当面出码、员工当面扫，15 分钟足够；
	// 越短越安全，太长会留下「截图转发给别人」的窗口。
	staffBindTTL = 15 * time.Minute

	// CodeWxBindRule 绑定业务规则不满足（已绑定、被占用等）。
	CodeWxBindRule = "WX_BIND_RULE"
	// CodeWxBindExpired 绑定码不存在或已过期。
	CodeWxBindExpired = "WX_BIND_EXPIRED"
	// CodeWxQRCodeFailed 生成小程序码失败。
	CodeWxQRCodeFailed = "WX_QRCODE_FAILED"
)

// StaffBindQR 生成绑定码的结果。
type StaffBindQR struct {
	// Scene 一次性凭证，写在小程序码里，小程序扫码后可读回。
	Scene string `json:"scene"`
	// ImageBase64 图片的 base64，不含 data URI 前缀，前端自己拼。
	ImageBase64 string `json:"imageBase64"`
	// ImageMime 图片真实类型。微信这个接口实测返回 JPEG 而不是文档里写的 PNG，
	// 前端按这个值拼 data URI，别写死 image/png。
	ImageMime string `json:"imageMime"`
	// ExpireAt 过期时间，前端用来显示倒计时。
	ExpireAt time.Time `json:"expireAt"`
}

// StaffBindTarget 扫码确认页要展示的目标员工。
type StaffBindTarget struct {
	UserId   int    `json:"userId"`
	StaffNo  string `json:"staffNo"`
	Name     string `json:"name"`
	RoleName string `json:"roleName"`
	Bound    bool   `json:"bound"`
}

// StaffBindResult 绑定成功返回的信息。
type StaffBindResult struct {
	UserId   int    `json:"userId"`
	StaffNo  string `json:"staffNo"`
	Name     string `json:"name"`
	RoleName string `json:"roleName"`
}

// CreateBindQR 给指定员工生成一张绑定微信的小程序码。
//
// 前提：
//  1. 操作者必须在自己的数据范围内（站长只能给自己站点的人出码）；
//  2. 目标必须是员工角色（is_staff=1）——后台出码入口面向员工；
//     管理账号（含系统管理员）可在小程序「个人中心」自助绑定当前微信；
//  3. 目标当前未绑定。已绑定要先解绑，避免「悄悄换掉别人的微信」。
func (e *BizStaff) CreateBindQR(id int, op AuditOperator, p *actions.DataPermission) (*StaffBindQR, error) {
	user, _, err := e.bindableStaff(id, op, p)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(user.WxOpenid) != "" {
		return nil, bizErr(CodeWxBindRule, "该员工已绑定微信，如需更换请先解绑")
	}

	scene, err := newBindScene()
	if err != nil {
		return nil, err
	}

	rdb := staffRedis()
	ctx := context.Background()
	key := staffBindKeyPrefix() + scene
	if err := rdb.Set(ctx, key, user.UserId, staffBindTTL).Err(); err != nil {
		logger.Logf(logger.ErrorLevel, "staff bind scene set failed: %v", err)
		return nil, bizErr(CodeWxQRCodeFailed, "绑定服务暂不可用，请稍后重试")
	}

	img, err := NewWeChatService(e.Orm).UnlimitedQRCode(ctx, scene, "")
	if err != nil {
		// 码生成失败就把刚写下的凭证删掉，避免留下一个「永远扫不到」的悬空 token。
		_ = rdb.Del(ctx, key).Err()
		return nil, err
	}

	return &StaffBindQR{
		Scene:       scene,
		ImageBase64: base64.StdEncoding.EncodeToString(img),
		ImageMime:   qrMime(img),
		ExpireAt:    time.Now().Add(staffBindTTL),
	}, nil
}

// qrMime 按内容嗅探二维码图片的真实类型。
//
// 微信 getwxacodeunlimit 的文档写的是 PNG，实测返回 JPEG（FF D8 FF E0）。
// 前端若写死 image/png，部分环境会解码失败、弹窗一片空白。
func qrMime(b []byte) string {
	if len(b) == 0 {
		return "image/png"
	}
	if ct := http.DetectContentType(b); strings.HasPrefix(ct, "image/") {
		return ct
	}
	return "image/png"
}

// UnbindWechat 解绑微信。幂等：本来就没绑也返回成功。
//
// 解绑后该员工只能用账号/手机号+密码登录，直到重新扫码绑定。
// 这一步不改审核状态、不动角色，只清 openid。
func (e *BizStaff) UnbindWechat(id int, op AuditOperator, p *actions.DataPermission) error {
	user, _, err := e.bindableStaff(id, op, p)
	if err != nil {
		return err
	}
	if strings.TrimSpace(user.WxOpenid) == "" {
		return nil
	}
	if err := e.Orm.Model(&adminModels.SysUser{}).
		Where("user_id = ? AND deleted_at = 0", user.UserId).
		Updates(map[string]interface{}{"wx_openid": nil, "wx_unionid": nil}).Error; err != nil {
		return err
	}
	logger.Logf(logger.InfoLevel, "staff wx unbind: user_id=%d staff_no=%s operator=%d/%s",
		user.UserId, user.StaffNo, op.UserId, op.RoleKey)
	return nil
}

// WxBindStatus 查询绑定状态，供后台弹窗轮询。
func (e *BizStaff) WxBindStatus(id int, op AuditOperator, p *actions.DataPermission) (bool, error) {
	user, _, err := e.bindableStaff(id, op, p)
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(user.WxOpenid) != "", nil
}

// BindQRInfo 扫码后、确认前的目标员工信息。不消费凭证，可以重复读。
func (e *BizStaff) BindQRInfo(scene string) (*StaffBindTarget, error) {
	scene = strings.TrimSpace(scene)
	if scene == "" {
		return nil, bizErr(CodeWxBindExpired, "绑定码无效，请让管理员重新生成")
	}
	uid, err := staffRedis().Get(context.Background(), staffBindKeyPrefix()+scene).Int()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, bizErr(CodeWxBindExpired, "绑定码已过期，请让管理员重新生成")
		}
		return nil, bizErr(CodeWxQRCodeFailed, "绑定服务暂不可用，请稍后重试")
	}

	var user adminModels.SysUser
	if err := e.Orm.Where("user_id = ? AND deleted_at = 0", uid).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, bizErr(CodeWxBindExpired, "绑定码对应的员工已不存在，请让管理员重新生成")
		}
		return nil, err
	}
	return &StaffBindTarget{
		UserId:   user.UserId,
		StaffNo:  user.StaffNo,
		Name:     displayNameOf(user),
		RoleName: e.roleNameOf(user.RoleId),
		Bound:    strings.TrimSpace(user.WxOpenid) != "",
	}, nil
}

// BindByQR 用绑定码 + 微信 code 完成绑定。
//
// 顺序刻意安排成「先验 code、再消费凭证」：code 无效是最常见的失败（用户网络
// 抖动、code 被重复使用），若先消费凭证，员工就得让管理员重新出码，白白浪费
// 一次。反过来，凭证的原子消费放在真正写库之前，保证并发两次扫码只有一次成功。
func (e *BizStaff) BindByQR(scene, code string) (*StaffBindResult, error) {
	scene = strings.TrimSpace(scene)
	code = strings.TrimSpace(code)
	if scene == "" {
		return nil, bizErr(CodeWxBindExpired, "绑定码无效，请让管理员重新生成")
	}
	if code == "" {
		return nil, bizErr(CodeWxAuthFailed, "缺少微信登录凭证，请重试")
	}

	sess, err := NewWeChatService(e.Orm).code2Session(code)
	if err != nil {
		return nil, err
	}

	ctx := context.Background()
	key := staffBindKeyPrefix() + scene
	uid, err := staffRedis().Get(ctx, key).Int()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, bizErr(CodeWxBindExpired, "绑定码已过期或已被使用，请让管理员重新生成")
		}
		return nil, err
	}

	var user adminModels.SysUser
	if err := e.Orm.Where("user_id = ? AND deleted_at = 0", uid).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, bizErr(CodeWxBindExpired, "绑定码对应的员工已不存在，请让管理员重新生成")
		}
		return nil, err
	}

	// 同一个微信是否已经挂在某个活跃账号上。
	var owner adminModels.SysUser
	err = e.Orm.Where("wx_openid = ? AND deleted_at = 0", sess.OpenId).First(&owner).Error
	switch {
	case err == nil && owner.UserId != user.UserId:
		// 待审核的微信自助号就是典型的「幽灵号」：员工先点过微信一键登录，
		// 系统当场给他建了一个待审核账号。此时不能自动合并——两个账号各有
		// 自己的回收记录，合并归属风险太大，交给管理员删干净再绑。
		if owner.AuditStatus == AuditPending {
			return nil, bizErr(CodeWxBindRule,
				"该微信已注册过一个待审核账号（编号 "+
					strings.TrimSpace(owner.StaffNo)+"），请管理员先在员工列表删除它，再重新扫码绑定")
		}
		return nil, bizErr(CodeWxBindRule, "该微信已绑定其他账号，请先在原账号解绑后再试")
	case err == nil && owner.UserId == user.UserId:
		// 已经绑的就是本人：直接算成功，避免重复扫码报错。
		return &StaffBindResult{UserId: user.UserId, StaffNo: user.StaffNo,
			Name: displayNameOf(user), RoleName: e.roleNameOf(user.RoleId)}, nil
	case !errors.Is(err, gorm.ErrRecordNotFound):
		return nil, err
	}

	// 原子消费凭证：前面都只是读，走到这里才真正「用掉」这次授权。
	// 拿不到说明另一个并发请求已经用过了。
	if _, err := staffRedis().GetDel(ctx, key).Result(); err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, bizErr(CodeWxBindExpired, "绑定码已被使用，请让管理员重新生成")
		}
		return nil, err
	}

	updates := map[string]interface{}{"wx_openid": sess.OpenId}
	if sess.UnionId != "" {
		updates["wx_unionid"] = sess.UnionId
	}
	if err := e.Orm.Model(&adminModels.SysUser{}).
		Where("user_id = ? AND deleted_at = 0", user.UserId).
		Updates(updates).Error; err != nil {
		// 并发下两个账号可能同时抢同一个微信：唯一索引 (wx_openid, deleted_at) 兜底。
		var mysqlErr *mysqlClient.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			return nil, bizErr(CodeWxBindRule, "该微信已被其他账号绑定，请刷新后重试")
		}
		return nil, err
	}

	logger.Logf(logger.InfoLevel, "staff wx bind: user_id=%d staff_no=%s", user.UserId, user.StaffNo)
	return &StaffBindResult{UserId: user.UserId, StaffNo: user.StaffNo,
		Name: displayNameOf(user), RoleName: e.roleNameOf(user.RoleId)}, nil
}

// bindableStaff 取目标员工并校验：在数据范围内、是员工角色、账号可用。
func (e *BizStaff) bindableStaff(id int, op AuditOperator, p *actions.DataPermission) (*adminModels.SysUser, *adminModels.SysRole, error) {
	var user adminModels.SysUser
	db := e.staffUserScope(e.Orm.Scopes(actions.Permission("sys_user", p)), op).First(&user, id)
	if db.Error != nil {
		if errors.Is(db.Error, gorm.ErrRecordNotFound) {
			// 用业务错误而不是 ErrNotFound：后者会被 writeError 映射成
			// 「回收单不存在」，文案与场景完全不符。
			return nil, nil, bizErr(StaffRuleCode, "员工不存在或已被删除")
		}
		return nil, nil, db.Error
	}
	if db.RowsAffected == 0 {
		return nil, nil, bizErr(StaffRuleCode, "无权操作该员工")
	}

	var role adminModels.SysRole
	if err := e.Orm.Where("role_id = ? AND deleted_at = 0", user.RoleId).First(&role).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, bizErr(CodeWxBindRule, "该员工未分配有效角色，无法绑定微信")
		}
		return nil, nil, err
	}
	if role.IsStaff != 1 {
		return nil, nil, bizErr(CodeWxBindRule,
			"只有员工角色可以通过后台绑定码绑定微信；管理账号请在小程序个人中心自助绑定微信")
	}
	if user.Status != "2" {
		return nil, nil, bizErr(CodeWxBindRule, "该员工已停用，请先启用再绑定微信")
	}
	return &user, &role, nil
}

func (e *BizStaff) roleNameOf(roleId int) string {
	var role adminModels.SysRole
	if err := e.Orm.Select("role_name").Where("role_id = ? AND deleted_at = 0", roleId).First(&role).Error; err != nil {
		return ""
	}
	return role.RoleName
}

// displayNameOf 与小程序 /me、后台列表同一口径：姓名 → 微信昵称 → 工号。
func displayNameOf(u adminModels.SysUser) string {
	if n := strings.TrimSpace(u.NickName); n != "" {
		return n
	}
	if n := strings.TrimSpace(u.WxNickName); n != "" {
		return n
	}
	if n := strings.TrimSpace(u.StaffNo); n != "" {
		return n
	}
	return "未填姓名"
}

// newBindScene 生成 32 位十六进制一次性凭证。
//
// 32 恰好是小程序码 scene 的上限，128 bit 随机量足够防猜；
// 只用 [0-9a-f]，不需要再做 URL 转义。
func newBindScene() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", bizErr(CodeWxQRCodeFailed, "生成绑定码失败，请重试")
	}
	return hex.EncodeToString(b), nil
}
