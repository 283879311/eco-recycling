# -*- coding: utf-8 -*-
"""让 PUT /api/v1/role/:id 把「角色下还有人」的错误回给前端。

改前 handler 里 s.Update 出错只写日志不返回，客户端拿到的是 200 空响应：
管理员把状态改成停用、点保存，页面看起来成功，实际事务回滚了什么也没变。
"""
import shutil, time, sys

P = "/home/hp/go-admin/backend/app/admin/apis/sys_role.go"

OLD = """\terr = s.Update(&req, cb)
\tif err != nil {
\t\te.Logger.Error(err)
\t\treturn
\t}
"""

NEW = """\terr = s.Update(&req, cb)
\tif err != nil {
\t\te.Logger.Error(err)
\t\t// 停用被拒必须回给前端：不回就等于点了保存什么也没发生，
\t\t// 页面还显示成功，现场只会以为「改不动」。
\t\tvar inUse *service.RoleInUseError
\t\tif errors.As(err, &inUse) {
\t\t\te.Error(400, err, inUse.Error())
\t\t\treturn
\t\t}
\t\te.Error(500, err, "更新失败,"+err.Error())
\t\treturn
\t}
"""

s = open(P, encoding="utf-8").read()
n = s.count(OLD)
print("命中次数:", n)
if n != 1:
    print("ABORT —— 期望 1 次")
    sys.exit(1)

s2 = s.replace(OLD, NEW)
# 原有两处（Delete、Update2Status），加这处共 3 处
if s2.count("var inUse *service.RoleInUseError") != 3:
    print("ABORT —— 改后应有 3 处 inUse，实际", s2.count("var inUse *service.RoleInUseError"))
    sys.exit(1)

bak = P + ".bak-a8b-" + time.strftime("%Y%m%d%H%M%S")
shutil.copy2(P, bak)
open(P, "w", encoding="utf-8").write(s2)
print("已写入，备份:", bak)
