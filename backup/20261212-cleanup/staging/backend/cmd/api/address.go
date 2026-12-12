package api

import (
	addressrouter "go-admin/app/address/router"
)

func init() {
	// APP 端地址四级接口 /app/address/*（垃圾分类-APP 文档「区域站点」，公共头鉴权），
	// 与司机端 /app/driver 平级注册，不走 admin JWT / Casbin。
	AppRouters = append(AppRouters, addressrouter.InitAddressRouter)
}
