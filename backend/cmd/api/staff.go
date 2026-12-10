package api

import (
	staffrouter "go-admin/app/staff/router"
)

func init() {
	// 回收人员端独立路由组 /app/staff/*，与 admin 的 /api/v1 平级注册
	AppRouters = append(AppRouters, staffrouter.InitStaffRouter)
	// staff 端扫码绑定：/app/staff/*，免 JWT，凭一次性绑定码授权
	AppRouters = append(AppRouters, staffrouter.InitStaffBindRouter)
}
