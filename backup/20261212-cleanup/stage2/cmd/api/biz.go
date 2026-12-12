package api

import (
	bizrouter "go-admin/app/biz/router"
)

func init() {
	// 后台端业务路由 /api/v1/biz-order/*、/api/v1/biz-stat/*。
	// init 阶段追加，保证在 runStartupHooks 之前完成注册。
	AppRouters = append(AppRouters, bizrouter.InitBizRouter)
}
