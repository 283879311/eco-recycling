package handler

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-admin-team/go-admin-core/v2/jwtauth/user"
	"github.com/go-admin-team/go-admin-core/v2/sdk/pkg"
	"gorm.io/gorm"
)

// 本机信任设备：让长期在同一台机器上登录的管理员不必每次都输验证码。
//
// 令牌只解决「验证码」这一道，不解决「密码」—— Authenticator 里仍然是先过
// 设备令牌再走 GetUser，密码错一样登不进去。所以它降低的是日常输入的摩擦，
// 不是认证强度。
//
// 令牌与 user_id 绑定：同一台电脑换个用户名登录，令牌对不上 id，照样要输
// 验证码。这条是给公用电脑留的底线，不能省。
const (
	// TrustedDeviceTTL 有效期。每次免验证码登录都会滑动续期，所以它约束的是
	// 「多久不用才失效」，不是「登录后最多只能用 180 天」。
	TrustedDeviceTTL = 180 * 24 * time.Hour
	// TrustedDeviceMaxPerUser 每人最多保留几台受信设备，超出时淘汰最久没用的。
	// 目的是防止换浏览器/清缓存后无限堆积，不是安全边界。
	TrustedDeviceMaxPerUser = 5
)

// hashTrustedToken 库里只存哈希：拿到数据库的人也拿不到可用的令牌。
func hashTrustedToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func newTrustedToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	// RawURLEncoding：可以安全放进 localStorage 与 URL 查询串，不带 '=' 填充。
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func truncateUA(ua string) string {
	runes := []rune(ua)
	if len(runes) <= 255 {
		return ua
	}
	return string(runes[:255])
}

// TrustedDeviceUserId 返回令牌对应的用户 id；无效、过期、已撤销一律返回 0。
func TrustedDeviceUserId(db *gorm.DB, token string) int {
	if db == nil || token == "" {
		return 0
	}
	var row struct {
		UserId int
	}
	err := db.Table("sys_trusted_device").
		Select("user_id").
		Where("token_hash = ? AND deleted_at = 0 AND expires_at > ?", hashTrustedToken(token), time.Now()).
		Scan(&row).Error
	if err != nil || row.UserId == 0 {
		return 0
	}
	return row.UserId
}

// TouchTrustedDevice 记录一次使用并滑动续期（只在密码校验通过后调用）。
func TouchTrustedDevice(db *gorm.DB, token string) {
	if db == nil || token == "" {
		return
	}
	now := time.Now()
	// 带上 expires_at > now：过期的令牌不能被一次登录「复活」成有效令牌。
	db.Table("sys_trusted_device").
		Where("token_hash = ? AND deleted_at = 0 AND expires_at > ?", hashTrustedToken(token), now).
		Updates(map[string]interface{}{
			"last_used_at": now,
			"expires_at":   now.Add(TrustedDeviceTTL),
			"updated_at":   now,
		})
}

// IssueTrustedDevice 为当前登录用户签发一枚本机信任令牌。
//
// 只应当在本机是「自己的机器」时才调用：前端把它挂在「记住本机」勾选框上，
// 默认勾选，用户可取消。
func IssueTrustedDevice(c *gin.Context) {
	uid := user.GetUserId(c)
	if uid == 0 {
		c.JSON(200, gin.H{"code": 401, "msg": "登录状态无效"})
		return
	}
	db, err := pkg.GetOrm(c)
	if err != nil {
		c.JSON(200, gin.H{"code": 500, "msg": "数据库连接获取失败"})
		return
	}

	token, err := newTrustedToken()
	if err != nil {
		c.JSON(200, gin.H{"code": 500, "msg": "令牌生成失败"})
		return
	}

	now := time.Now()
	expire := now.Add(TrustedDeviceTTL)

	// 过期行没有保留价值，直接清掉，免得表随年头增长。
	db.Exec("DELETE FROM sys_trusted_device WHERE expires_at <= ?", now)

	// 超出上限时按「最近使用」淘汰，NULL（签发后没用过）视为最旧。
	var cnt int64
	db.Table("sys_trusted_device").Where("user_id = ? AND deleted_at = 0", uid).Count(&cnt)
	if cnt >= TrustedDeviceMaxPerUser {
		excess := cnt - TrustedDeviceMaxPerUser + 1
		db.Exec(
			"DELETE FROM sys_trusted_device WHERE user_id = ? ORDER BY COALESCE(last_used_at, created_at) ASC LIMIT ?",
			uid, excess,
		)
	}

	err = db.Table("sys_trusted_device").Create(map[string]interface{}{
		"user_id":      uid,
		"token_hash":   hashTrustedToken(token),
		"user_agent":   truncateUA(c.Request.UserAgent()),
		"ip":           c.ClientIP(),
		"last_used_at": now,
		"expires_at":   expire,
		"create_by":    uid,
		"update_by":    uid,
	}).Error
	if err != nil {
		c.JSON(200, gin.H{"code": 500, "msg": "本机信任保存失败"})
		return
	}

	c.JSON(200, gin.H{
		"code": 200,
		"msg":  "已记住本机",
		"data": gin.H{
			"token":     token,
			"expiresAt": expire.Format(time.RFC3339),
		},
	})
}

// CheckTrustedDevice 让登录页在渲染前判断「要不要显示验证码」。
//
// 这是公开接口，但令牌是 32 字节随机数，无法枚举；它只回答「这枚令牌有效吗」，
// 不返回账号名，也不返回任何可用来登录的东西。
func CheckTrustedDevice(c *gin.Context) {
	db, err := pkg.GetOrm(c)
	if err != nil {
		c.JSON(200, gin.H{"code": 500, "msg": "数据库连接获取失败"})
		return
	}
	token := strings.TrimSpace(c.Query("token"))
	uid := TrustedDeviceUserId(db, token)
	c.JSON(200, gin.H{
		"code": 200,
		"data": gin.H{"trusted": uid > 0},
	})
}

// RevokeTrustedDevice 撤销一枚本机令牌（登录页「不再记住本机」）。
//
// 公开接口：令牌过期后也要能清掉本地那条记录，所以不要求登录态。
// 删的是自己那枚，没有令牌就什么也删不掉。
func RevokeTrustedDevice(c *gin.Context) {
	db, err := pkg.GetOrm(c)
	if err != nil {
		c.JSON(200, gin.H{"code": 500, "msg": "数据库连接获取失败"})
		return
	}
	var body struct {
		Token string `json:"token"`
	}
	_ = c.ShouldBindJSON(&body)
	token := strings.TrimSpace(body.Token)
	if token == "" {
		token = strings.TrimSpace(c.Query("token"))
	}
	if token == "" {
		c.JSON(200, gin.H{"code": 400, "msg": "缺少设备令牌"})
		return
	}
	db.Exec("DELETE FROM sys_trusted_device WHERE token_hash = ?", hashTrustedToken(token))
	c.JSON(200, gin.H{"code": 200, "msg": "已取消本机信任"})
}
