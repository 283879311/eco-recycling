package middleware

import (
	"encoding/json"
	"strconv"

	"github.com/gin-gonic/gin"
	jwt "github.com/go-admin-team/go-admin-core/v2/jwtauth"
	"github.com/go-admin-team/go-admin-core/v2/response"
	"github.com/go-admin-team/go-admin-core/v2/sdk"
)

// 审核状态取值。与 sys_user.audit_status、app/biz/service 里的 AuditXxx 同意，
// 常量名带 StaffAudit 前缀是为了在 middleware 包里不与其他名字撞车。
const (
	StaffAuditPending  = 0
	StaffAuditApproved = 1
	StaffAuditRejected = 2
)

// RequireApproved 拦住尚未通过审核的回收员账号。
//
// 为什么必须放在服务端而不是靠小程序藏按钮：微信自助注册是无门槛的，注册完
// 就拿到了合法 JWT。如果只在界面上不显示业务入口，任何人拿 curl 就能绕过审核
// 直接打卡、建单。这一层是审核真正生效的地方。
//
// 每次请求查一次库，而不是把 audit_status 塞进 JWT：审核通过后管理员不该
// 要求用户「退出重新登录」才生效，而 token 有效期是 7 天。
func RequireApproved() gin.HandlerFunc {
	return func(c *gin.Context) {
		uid := staffUserId(c)
		if uid == 0 {
			response.Error(c, 401, nil, "回收员登录已失效，请重新登录")
			c.Abort()
			return
		}

		db := sdk.Runtime.GetDb()
		if db == nil {
			response.Error(c, 500, nil, "数据库连接未就绪")
			c.Abort()
			return
		}

		var row struct {
			AuditStatus int    `gorm:"column:audit_status"`
			AuditRemark string `gorm:"column:audit_remark"`
			Status      string `gorm:"column:status"`
			RoleKey     string `gorm:"column:role_key"`
		}
		err := db.Table("sys_user u").
			Select("u.audit_status, u.audit_remark, u.status, r.role_key").
			Joins("JOIN sys_role r ON r.role_id = u.role_id AND r.deleted_at = 0").
			Where("u.user_id = ? AND u.deleted_at = 0", uid).
			Take(&row).Error
		if err != nil {
			// 账号被删除时 token 还在有效期内，按登录失效处理，让小程序回到登录页。
			response.Error(c, 401, nil, "回收员登录已失效，请重新登录")
			c.Abort()
			return
		}

		// 停用优先于审核：停用的账号无论如何都不能操作，提示语也要说清是哪个原因。
		if row.Status != "2" {
			response.Error(c, 401, nil, "账号已停用，请联系管理员")
			c.Abort()
			return
		}

		// 员工审核只约束小程序自助注册的回收员；管理角色（站长/站点管理员/
		// 系统管理员）由后台创建或授权，不参与员工审核，免受 audit_status 拦截。
		switch row.RoleKey {
		case "station_chief", "station_admin", "admin":
			c.Next()
			return
		}

		switch row.AuditStatus {
		case StaffAuditApproved:
			c.Next()
			return
		case StaffAuditRejected:
			msg := "账号审核未通过"
			if row.AuditRemark != "" {
				msg += "：" + row.AuditRemark
			}
			response.Error(c, 403, nil, msg)
		default:
			response.Error(c, 403, nil, "账号待管理员审核通过后才能使用")
		}
		c.Abort()
	}
}

// staffUserId 从回收人员 JWT claim 取 user_id。
// claim 里的数字经 JSON 解析后是 float64，但同一进程内直接构造 map 时可能是 int64，
// 两种都要认，否则审核中间件会在某些调用路径上把已登录用户判成未登录。
func staffUserId(c *gin.Context) int64 {
	claims := jwt.ExtractClaims(c)
	if id := claimInt64(claims["staffId"]); id != 0 {
		return id
	}
	return claimInt64(claims[jwt.IdentityKey])
}

func claimInt64(v interface{}) int64 {
	switch x := v.(type) {
	case float64:
		return int64(x)
	case int64:
		return x
	case int:
		return int64(x)
	case json.Number:
		n, _ := strconv.ParseInt(string(x), 10, 64)
		return n
	}
	return 0
}
