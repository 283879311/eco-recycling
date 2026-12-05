package middleware

import (
	"github.com/gin-gonic/gin"
	jwt "github.com/go-admin-team/go-admin-core/v2/jwtauth"
	"github.com/go-admin-team/go-admin-core/v2/response"
	"github.com/go-admin-team/go-admin-core/v2/sdk"
)

// RequireFieldWorker 拦住「只看数、不干活」的管理角色调用现场作业接口。
//
// 小程序端已经把站点管理员/系统管理员分流到管理台，但接口是可以直接调的：
// 他们拿自己的 token 打卡、回场结算没有任何业务意义，还会把这些单挂到自己
// 的 driver_id 上，污染台账与排行。站长不拦——他是双身份，本来就能顶班干活。
//
// rolekey 为空时放行：那是改造前签发的老 token，持有一律是回收员。
// 为了让升级瞬间在线的回收员不被打断，宁可放这一批过去，等 token 自然过期。
func RequireFieldWorker() gin.HandlerFunc {
	return func(c *gin.Context) {
		claims := jwt.ExtractClaims(c)
		roleKey, _ := claims["rolekey"].(string)
		if roleKey == "" {
			if uid := driverUserId(c); uid > 0 {
				if db := sdk.Runtime.GetDb(); db != nil {
					db.Table("sys_user u").
						Select("r.role_key").
						Joins("JOIN sys_role r ON r.role_id = u.role_id AND r.deleted_at = 0").
						Where("u.user_id = ? AND u.deleted_at = 0", uid).
						Scan(&roleKey)
				}
			}
		}

		switch roleKey {
		case "recycler", "station_chief", "":
			c.Next()
			return
		}
		response.Error(c, 403, nil, "当前账号只能查看数据，不能执行现场作业")
		c.Abort()
	}
}
