package api

import (
	driverrouter "go-admin/app/driver/router"
)

func init() {
	// 司机端独立路由组 /app/driver/*，与 admin 的 /api/v1 平级注册
	AppRouters = append(AppRouters, driverrouter.InitDriverRouter)
}
