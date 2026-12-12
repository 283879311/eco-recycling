package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	jwt "github.com/go-admin-team/go-admin-core/v2/jwtauth"
	"github.com/go-admin-team/go-admin-core/v2/response"
	"github.com/redis/go-redis/v9"
)

const (
	idemPending   = "PENDING"
	idemTTL       = 24 * time.Hour
	idemResultKey = ":result"
)

// Idempotent Redis 打卡幂等中间件（3.5/3.6 专用）。
// 重放检查先于业务校验：同 Key 重放直接返回首次结果，不受状态机约束。
// 响应统一走 response.OK/Error（HTTP 200 + body code），与框架契约一致。
// 约定：首次请求成功后，handler 通过 c.Set("idemResult", data) 提供要缓存的 data 对象；
// 重放时中间件取出缓存 JSON，用统一响应体写回。
func Idempotent(rdb *redis.Client, keyPrefix string) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := c.GetHeader("Idempotency-Key")
		if key == "" {
			response.Error(c, 400, nil, "MISSING_IDEMPOTENCY_KEY")
			c.Abort()
			return
		}

		claims := jwt.ExtractClaims(c)
		driverId := claims["driverId"]
		rk := keyPrefix + "idem:" + toString(driverId) + ":" + key

		ctx := c.Request.Context()
		ok, err := rdb.SetNX(ctx, rk, idemPending, idemTTL).Result()
		if err != nil {
			// Redis 故障不阻断打卡：降级为不幂等直接放行（可用性优先，方案降级路径）
			c.Next()
			return
		}
		if !ok {
			// 已有 Key：重放检测
			if cached := rdb.Get(ctx, rk+idemResultKey).Val(); cached != "" {
				response.OK(c, jsonRaw(cached), "IDEMPOTENT_REPLAY")
				c.Abort()
				return
			}
			// 首次仍在处理中
			response.Error(c, 409, nil, "IDEM_IN_PROGRESS")
			c.Abort()
			return
		}

		// 首次请求
		c.Next()

		// response.Error 会把业务码写进 context 的 "status"（HTTP 仍为 200），
		// 因此幂等是否缓存不能只看 c.Writer.Status()。
		failed := c.Writer.Status() >= 400
		if v, exists := c.Get("status"); exists {
			if code, ok := v.(int); ok && code >= 400 {
				failed = true
			}
		}
		if !failed {
			if v, exists := c.Get("idemResult"); exists {
				body, _ := jsonMarshal(v)
				rdb.Set(ctx, rk+idemResultKey, string(body), idemTTL)
			} else {
				// handler 未显式提供结果，删除 Key 避免永久 PENDING
				rdb.Del(ctx, rk)
			}
		} else {
			// 业务失败：删除 Key 允许重试
			rdb.Del(ctx, rk)
		}
	}
}

func toString(v interface{}) string {
	if v == nil {
		return "0"
	}
	switch x := v.(type) {
	case int64:
		return fmtInt(x)
	case float64:
		return fmtInt(int64(x))
	case string:
		return x
	default:
		return "0"
	}
}
