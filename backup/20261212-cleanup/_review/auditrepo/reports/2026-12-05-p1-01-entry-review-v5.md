# P1-01 v5 —— 实施前锁矩阵与并发测试规格（v4 增补）

- 项目：eco-recycling；基线 `main` @ `2f4efb0`（代码/数据库/服务均未触碰）
- 版本关系：v1 作废｜v2 冻结（`5901756`）｜v3 冻结（`a430eea`）｜**v4 冻结（`b391284`）**｜v5 本文档
- 定位：v4 的设计判断不再重复，本版只固化**实施前必须核对的四个边界**，把"看起来有事务"与"实际争同一把锁"区分开
- 授权状态：**未授权代码修改**

---

## 0. 本版解决的四个问题

| # | 用户要求 | 本版产出 |
| --- | --- | --- |
| 1 | 所有角色绑定入口都必须锁目标角色 | 五条写入口锁矩阵（含实测位置，非注释推断） |
| 2 | 锁顺序要检查实际 SQL，不能只看注释 | 全仓行锁清点：**不存在用户行锁**，故无反向锁序；死锁分析 |
| 3 | `IsStaff` 的 nil / 0 / 1 三态都要测 | 三态语义表 + api 层解析规则（nil 不得被判非法） |
| 4 | 并发测试必须证明两事务不能同时成功 | T1-26 事务屏障规格 + 允许结果矩阵 |

---

## 1. 五条写入口锁矩阵（实测）

"写 `sys_user.role_id`"的路径不是四条而是**五条**——微信自动建号也算一条，且它已经是合规写法。实测来源：`grep -rn 'clause.Locking' app/ common/`，全仓仅 `sys_role.go:58`（`LockRoleById`）与 `clock_service.go` 四处（打卡，与本议题无关）。

| # | 入口 | 写 `role_id` 位置 | 事务 | 角色锁 | 取值来源 | 结论 |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | `POST /sys-user` | `admin/service/sys_user.go:107` `e.Orm.Create` | ❌ 无 | ❌ 无 | 请求体 | **修**：包事务 → `LockRoleById` → 校验 → 建号 |
| 2 | `PUT /sys-user`（系统用户） | `:145` `Updates(&model)` | ❌ 无 | ❌ 无 | 请求体 | **修**：事务内先锁最终角色 → 校验 → 写 |
| 3 | `biz-staff` 建员工 | `staff_service.go:413` 之后 | ✅ `:408` | ✅ `:413` `lockAssignableRole` | 锁后行 | ✅ 合规 |
| 4 | `biz-staff` 改员工角色 | `:754` 之后 | ✅ `:749` | ✅ `:754`（仅 `roleChanged`） | 锁后行（`updates["role_id"] = locked.RoleId`） | ✅ 合规 |
| 5 | 微信自动建号 | `wechat_service.go:216 / :314` | ✅ | ✅ `:533` `lockRecyclerRole` → `LockRoleById` | 锁后行（`role.RoleId`） | ✅ 合规 |

三个已合规入口的共同点，正是 v4 要求的形态：**先按主键锁角色 → 从锁定后的行复核 `IsStaff`/`Status` → 写入值取自锁到的行**。`biz-staff` 的注释已经写明理由（"校验用 A、写入用 B 的写法经不起后续改动"），#5 的注释也写明了"只看 probe 的话，微信会建出挂在停用角色下的账号"。

所以本批不是新造范式，而是**把入口 1、2 补齐到 3、4、5 已有的水准**。

> 补充：`biz-staff` 改角色只在 `roleChanged` 时锁角色；角色未变时不写 `role_id`，不构成身份约束变更，符合 D-5 的"不改变即不拦"。

---

## 2. 锁顺序：按实际 SQL 核对

用户要求不能只看注释。核对结论：

**（1）全仓没有任何 `sys_user` / `sys_staff` 行锁。** `clause.Locking` 只出现在角色表与打卡表。因此：

- 不存在"先锁用户行、再等角色锁"的入口 → **不会与"先锁角色、后写用户"形成反向锁序**；
- 新增入口 1、2 只要保持 `role → user`，不引入新的加锁顺序；
- `SysRole.Update`（锁角色 → `COUNT sys_user`）与 `biz-staff`（锁角色 → `UPDATE sys_user`）争同一行角色锁，串行；`COUNT` 是 MVCC 快照读、不加锁，不会与用户行的 X 锁形成等待环 → **无死锁环**。

**（2）`SysRole.Update` 的读序必须改。** 现状 `:204` 起是 `tx.Preload(...).First(&model, c.GetId())` 在最前——这是一致性读，会把 RR 的 read view 定死；其后即使补上锁再 `COUNT`，也看不见等锁期间提交的绑定。正确顺序在 `UpdateStatus`（`:389` 先 `assertRoleUnused`、`:393` 才 `tx.First`），代码注释已写明同一原因。**照抄该顺序，不另立机制。**

**（3）`SysUser.Update` 的读用户可以先做。** 普通查询不加锁、不构成锁序；关键约束是"**在写 `role_id` 之前**必须已持有目标角色锁"。因此实现顺序为：

```
BEGIN → 读目标用户（普通读，判身份用） → 若涉及角色：LockRoleById → 校验 → 写用户行 → COMMIT
```

**（4）`SysUser.Insert` 的读序注意点**：现有 `:96` 的"用户名查重"是事务外一致性读。包进事务后，它若排在第一句，read view 会先定下来——对本路径无影响（校验只依赖锁定读返回的角色行，且锁定读不受 read view 约束），但需在实现时把 `LockRoleById` 放在建号之前、用户名查重之后，并在注释里写明"此处一致性读不参与角色有效性判断"，避免后人误以为它可以替代锁。

---

## 3. `IsStaff` 三态语义

| 请求 | `c.IsStaff` | `Generate` 行为 | 库中结果 | 占用检查 |
| --- | --- | --- | --- | --- |
| 不带 `isStaff` / `null` | `nil` | 不赋值，保留锁后读到的 `model.IsStaff` | 原值不变 | **不触发** |
| `"isStaff": 0` | 指向 0 | 写 0 | 变 0 | 触发；有占用则拒绝 |
| `"isStaff": 1` | 指向 1 | 写 1 | 变 1 | 触发；有占用则拒绝 |

**api 层必须保证 nil 不被判成非法值。** 现状 `validateRoleStaffFlags(roleKey, isAdmin, isStaff, needStation int)`（`apis/sys_role.go:340`）接收值类型，改指针后：

- `IsStaff` 字段上**没有 `vd` tag**，`nil` 能正常通过绑定，不会被 `api.Bind` 打回；
- 但校验函数签名必须改：先解析 `resolved := cur.IsStaff; if req.IsStaff != nil { resolved = *req.IsStaff }`，再传 `resolved`；
- 解析用的 `cur` 读取：现有代码只在 `req.RoleKey == ""` 时才读 `cur`（`:181`），需改为**总是读一次**，否则 `roleKey` 已传时 `cur` 是零值，`admin` 角色校验会用错值；
- 该读在事务外，仅用于"请求自身说不说得通"的判断；**占用检查一律在 service 锁内**，不得搬到 api 层（搬过去就重演 D-5）。

---

## 4. T1-26 并发规格（必须真并发）

要求：两个事务、明确屏障，不许两个 goroutine 顺序调用。

**准备**：角色 R（`is_staff=0`，未占用）、系统用户 U（`user_type=1`，现绑其他角色）、两个独立 MySQL 连接（非连接池同一连接）。

| 时序 | 先获得角色锁的一方 | 后到的一方 | 允许结果 |
| --- | --- | --- | --- |
| A | 绑定 U → R | 把 R 改 `is_staff=1` | 绑定成功；属性修改**拒绝** |
| B | 把 R 改 `is_staff=1` | 绑定 U → R | 属性修改成功；绑定**拒绝** |

**屏障做法**（任一）：

1. 手工持锁：连接 A `BEGIN; SELECT * FROM sys_role WHERE role_id=R FOR UPDATE;` 停在此处 → 连接 B 发起业务请求（阻塞，等待 `innodb_lock_wait_timeout` 之前完成）→ A 提交或回滚 → 观察 B 的结果；
2. 业务侧断点：在锁点后加可关闭的测试钩子（构建期注入，不进主线二进制）。

**必须留证的中间状态**：阻塞期间用 `performance_schema.data_locks` / `information_schema.innodb_trx` 证明 B 确实在等 A 的行锁（"真的阻塞"，不是"跑得快所以没撞上"）。

**终态断言**（两时序都要）：`SELECT role_id, is_staff FROM sys_role WHERE role_id=R` 与 `SELECT user_id, user_type, role_id FROM sys_user WHERE user_id=U` 不得同时形成 `user_type=1` + 绑定 `is_staff=1` 角色的组合。

---

## 5. T1-21 / 22 / 25 / 28 断言补强

| 编号 | 追加断言 |
| --- | --- |
| T1-21 | 拒绝后，`recycler` 仍在员工管理角色下拉里；`YG001` 仍可正常编辑（资料与站点保存成功），证明未被误伤 |
| T1-22 | **红轮必须整链成功**：建 R → 系统用户绑 R → 改 R 为 1，三步全部 200 且终态 `user_type=1 AND is_staff=1`；绿轮第③步拒绝、R 仍 0 |
| T1-25 | 不传 `isStaff` 改名称/菜单后，`SELECT is_staff` 等于改前原值（同时覆盖 v4 指出的"漏传静默清 0"隐患） |
| T1-28 | 软删唯一占用者后可改 `is_staff`；但若该角色还有**其他有效占用者**（另一 `user_type=2` 账号），仍必须拒绝——两个用例分开做，不能互相覆盖 |

T1-01 ~ T1-20 **不删减、不降断言强度**；D-5 新增测试只做叠加。

---

## 6. 关闭标准增补（在 v4 的 18 条之外）

19. 五条写入口锁矩阵逐条核对完成，入口 1、2 达到 3、4、5 的同等形态（事务 + 主键角色锁 + 锁后复核 + 写入取锁后值）。
20. `SysRole.Update` 的读序已改为"锁在前、一致性读在后"，并有注释说明原因。
21. `IsStaff` 三态各有用例；api 层对 `nil` 不判非法，且 `cur` 读取已改为总是执行。
22. T1-26 两时序均留下"真阻塞"证据（锁等待观测）与终态快照，且没有任何一次出现两边同时成功。

---

## 7. 不变项

v4 的全部设计与规则原样保留：占用即禁改 `is_staff`（不分 `user_type`）、占用口径 `deleted_at=0`、`role → user` 锁序、失败关闭、`SysUser.Insert` 包事务、前端不需改动、sqlite 不宣称并发安全。

---

## 8. 勘误（针对已冻结版本，不覆盖原文）

| 文档 | 原文 | 更正 |
| --- | --- | --- |
| v4 §5.2 | `validateRoleStaffFlags` 位于 `apis/sys_role.go:338` | 应为 **`:340`** |

v4 已冻结在 `b391284`，不回写；以本表为准。其余行号（`sys_role.go:50/73/204/366/389/393`、`dto/sys_role.go:96/106/121`、`sys_user.go:107/145`、`staff_service.go:408/413/749/754`、`wechat_service.go:216/314/533`）已按下述清单逐条复核：`main` @ `2f4efb0`，行号以该提交为准。

冻结版本的不覆盖规则：v2/v3/v4 保持各次提交原样，勘误只在本版追加，避免"报告被改过、结论无法追溯"。
