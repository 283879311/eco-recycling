#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""N-2 修复：driver-options 落进 /:id 返回 500 → 显式 404 兜底 + 根因收敛。
在服务器 /home/hp/go-admin/backend 下执行；幂等（重复执行会报锚点不存在而跳过）。
"""
import io
import os
import sys

ROOT = "/home/hp/go-admin/backend"
API = os.path.join(ROOT, "app/biz/apis/admin_api.go")
RT = os.path.join(ROOT, "app/biz/router/biz_router.go")


def read(p):
    with io.open(p, "r", encoding="utf-8", newline="") as f:
        return f.read()


def write(p, s):
    with io.open(p, "w", encoding="utf-8", newline="") as f:
        f.write(s)


def sub(s, old, new, label):
    n = s.count(old)
    if n != 1:
        print("[SKIP] %s: 锚点命中 %d 次（期望 1），未改动" % (label, n))
        return s, False
    print("[OK]   %s" % label)
    return s.replace(old, new), True


# ---------- admin_api.go ----------
s = read(API)
changed = False

# 1) 修正 StaffOptions 上残留的旧 swagger 路径
s, c = sub(
    s,
    "// @Router /api/v1/biz-order/driver-options [get]",
    "// @Router /api/v1/biz-order/staff-options [get]",
    "swagger 注解 driver-options -> staff-options",
)
changed = changed or c

# 2) 新增下线兜底 handler（插在 GetPage 之前）
HANDLER = '''// RetiredDriverOptions 旧回收人员下拉路径的下线兜底。
// driver -> staff 改名后该路径已下线，但路由表里仍显式登记：否则请求会落进
// /:id 被当成作业单 ID 解析，返回 500 掩盖真实的服务异常。
// @Summary 已下线接口（回收人员下拉旧路径）
// @Tags 大件垃圾清运-作业单
// @Router /api/v1/biz-order/driver-options [get]
// @Security Bearer
func (e AdminOrderApi) RetiredDriverOptions(c *gin.Context) {
	e.MakeContext(c)
	e.Error(404, nil, "接口已下线，请改用 /api/v1/biz-order/staff-options")
}

'''
s, c = sub(s, "// GetPage 台账列表\n", HANDLER + "// GetPage 台账列表\n", "新增 RetiredDriverOptions")
changed = changed or c

# 3) Get 的路径参数绑定失败不再报 500
OLD_GET = '''func (e AdminOrderApi) Get(c *gin.Context) {
	s := service.AdminService{}
	req := dto.OrderDetailReq{}
	err := e.MakeContext(c).MakeOrm().Bind(&req, nil).MakeService(&s.Service).Errors
	if err != nil {
		e.Logger.Error(err)
		e.Error(500, err, err.Error())
		return
	}
'''
NEW_GET = '''func (e AdminOrderApi) Get(c *gin.Context) {
	s := service.AdminService{}
	req := dto.OrderDetailReq{}
	err := e.MakeContext(c).MakeOrm().Bind(&req, nil).MakeService(&s.Service).Errors
	if err != nil {
		// 路径参数不是数字（例如请求了已下线/拼错的静态路径）属请求错误，
		// 报 500 会把客户端问题伪装成服务端故障。
		e.Error(400, err, "作业单 ID 必须为数字")
		return
	}
'''
s, c = sub(s, OLD_GET, NEW_GET, "Get 绑定失败 500 -> 400")
changed = changed or c

if changed:
    write(API, s)

# ---------- biz_router.go ----------
r = read(RT)
OLD_RT = '\t\torder.GET("/staff-options", api.StaffOptions)\n'
NEW_RT = (
    '\t\torder.GET("/staff-options", api.StaffOptions)\n'
    '\t\t// 旧路径 driver-options 已下线，但要显式登记且必须排在 /:id 之前：\n'
    '\t\t// 否则会落进 /:id 被当成 ID 解析，500 掩盖真实的服务异常。\n'
    '\t\torder.GET("/driver-options", api.RetiredDriverOptions)\n'
)
r2, c = sub(r, OLD_RT, NEW_RT, "路由登记 RetiredDriverOptions")
if c:
    write(RT, r2)

print("done")
