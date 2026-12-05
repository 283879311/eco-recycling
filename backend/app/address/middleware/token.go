package middleware

import (
	"crypto/md5"
	"encoding/hex"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"go-admin/app/address/response"
	ext "go-admin/config"
)

// BeijingZone 文档口径 C-DG-TIME 为北京时间（Y-m-d H:i:s）。
// 与部署机时区无关，固定按东八区解析/比较。
var BeijingZone = time.FixedZone("CST", 8*3600)

// DGTokenMaxSkew C-DG-TIME 与服务器时间的最大允许偏差。
// 文档要求 token「有效期 5 分钟」，即 C-DG-TIME 落在 [now-5m, now+5m] 内有效。
const DGTokenMaxSkew = 5 * time.Minute

// DefaultDGKey 文档公开的商户密钥；settings.yml 未配置 extend.address.key 时兜底，
// 生产环境应在配置里显式设置并在泄密时轮换。
const DefaultDGKey = "wquy76ewiuqwerfghjyu12oopiumnbvg"

// dgTimeLayout 文档 C-DG-TIME 格式：Y-m-d H:i:s。
const dgTimeLayout = "2006-01-02 15:04:05"

// CalcDGToken 计算 C-DG-TOKEN = md5(key + C-DG-TIME)，无分隔符直接拼接。
func CalcDGToken(key, dgTime string) string {
	sum := md5.Sum([]byte(key + dgTime))
	return hex.EncodeToString(sum[:])
}

// CheckDGHeader 校验公共头，返回 0 表示通过；否则为文档业务码：
// 10002 token超时（C-DG-TIME 缺失/格式错/超出 ±5 分钟）、10001 无效token（C-DG-TOKEN 不匹配）。
func CheckDGHeader(key, dgTime, dgToken string, now time.Time) int {
	bt, err := time.ParseInLocation(dgTimeLayout, dgTime, BeijingZone)
	if err != nil {
		return 10002
	}
	offset := now.In(BeijingZone).Sub(bt)
	if offset > DGTokenMaxSkew || offset < -DGTokenMaxSkew {
		return 10002
	}
	if !strings.EqualFold(strings.TrimSpace(dgToken), CalcDGToken(key, dgTime)) {
		return 10001
	}
	return 0
}

func tokenErrMsg(code int) string {
	if code == 10002 {
		return "token超时"
	}
	return "无效token"
}

// DGToken APP 端公共头校验中间件。
//
// 对齐「垃圾分类-APP」文档总述：C-DG-TOKEN = md5(商户密钥 + C-DG-TIME)，
// C-DG-TIME 为北京时间、有效期 5 分钟。地址四级接口数据公开且只读，
// 该中间件只做防滥用验签，不做用户实名（userkey 仅在业务层校验非空，
// 待 APP 用户体系落地后再接入实名）。
func DGToken() gin.HandlerFunc {
	key := ext.ExtConfig.Address.Key
	if key == "" {
		key = DefaultDGKey
	}
	return func(c *gin.Context) {
		code := CheckDGHeader(key, c.GetHeader("C-DG-TIME"), c.GetHeader("C-DG-TOKEN"), time.Now())
		if code != 0 {
			c.Abort()
			response.Write(c, code, tokenErrMsg(code), nil)
			return
		}
		c.Next()
	}
}
