package middleware

import (
	"github.com/gin-gonic/gin"
	jwt "github.com/go-admin-team/go-admin-core/v2/jwtauth"
	"github.com/go-admin-team/go-admin-core/v2/response"
	"github.com/go-admin-team/go-admin-core/v2/sdk"
)

// RequireFieldWorker 拦住不能执行现场回收的角色调用现场回收接口。
//
// 小程序里管理角色（站长 / 站点管理员 / 系统管理员）与回收员共用同一账号，
// 可在管理台与工作台之间切换视图，所以管理角色按「视图切换」语义放行现场
// 回收接口（上传、装车打卡、回场结算）——订单会挂到该管理账号的 staff_id 上。
// 其他非现场角色（例如自定义角色）仍拒绝。
//
// rolekey 为空时放行：那是改造前签发的老 token，持有一律是回收员。
// 为了让升级瞬间在线的回收员不被打断，宁可放这一批过去，等 token 自然过期。
func RequireFieldWorker() gin.HandlerFunc {
	return func(c *gin.Context) {
		claims := jwt.ExtractClaims(c)
		roleKey, _ := claims["rolekey"].(string)
		if roleKey == "" {
			if uid := staffUserId(c); uid > 0 {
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
		case "recycler", "station_chief", "station_admin", "admin", "":
			c.Next()
			return
		}
		response.Error(c, 403, nil, "当前账号只能查看数据，不能执行现场回收")
		c.Abort()
	}
}
