# P1-01 入口复核与修订 v3 —— `/sys-user` 身份边界封堵（含角色绑定约束）

- 项目：eco-recycling（大件垃圾清运系统）
- 基线：`main` @ `2f4efb0`（工作区 0 改动，代码/数据库/服务均未触碰）
- 分支说明：本文档上传至 `audit` 分支，供外部评审读取
- 版本关系：**v1 作废**（"四条路径全封"结论错误）｜**v2 冻结**（`audit` @ `5901756`，19537 B，保留不覆盖）｜**v3 本文档**（在 v2 范围内追加角色绑定约束与 DTO 存在性核查）
- 授权状态：**未授权代码修改**。本文档只记录设计与核查结果，不含任何代码变更

---

## 0. 本版相对 v2 的变更

| # | 变更 | 性质 |
| --- | --- | --- |
| 1 | 范围从"禁止创建员工类型账号"提升为"系统用户入口不得创建或维护绑定员工角色的账号" | 范围扩展（用户裁定，同批修复） |
| 2 | 新增 `is_staff` 校验：Insert 与系统用户 Update 都必须校验**最终写入的角色** | 新增约束 |
| 3 | 完成 `SysUserUpdateReq.UserType` 反序列化语义核查，给出"未提交/提交 0/提交 1"的可判定边界 | 核查补充 |
| 4 | 完成存量 `user_type=1 AND is_staff=1` 核查：**0 行** | 核查补充 |
| 5 | 新证据：当前代码 `self-pin` 不含 `UserType`，员工本人可直接把自己升格为系统用户 | 新发现（实测可行） |
| 6 | 新增测试 T1-16 ~ T1-20（角色绑定红绿、角色不存在、回归） | 测试扩展 |
| 7 | 新增待裁定项 D-5：`PUT /role/:id` 可把 `is_staff` 0→1，反向绕过本次校验 | 待裁定 |

---

## 1. 裁定记录（本轮，用户）

- **D-4 纳入 P1-01，同批修复，不另立独立问题延期。** 理由：`user_type` 决定账号是否进入员工管理体系，`role_key` 决定小程序司机端身份；两者错位即产生"后台按系统用户管理、前台按员工角色授权"的幽灵账号。同根因，同批修。
- 核心约束提升为：**系统用户入口不得创建或维护绑定员工角色的账号；员工角色只能通过员工管理入口（`biz-staff`）分配。**
- `station_chief`：保留角色定义、阻止新分配，不把 `status` 当作小程序侧的禁用手段。
- 执行前必须只读核查存量异常，**不擅自改数据**；不能让新校验上线后存量异常被遗漏或被解释为已修复。

---

## 2. 缺口模型：两层身份，两把钥匙

系统里"这个人是不是员工"由两个互不校验的字段分别回答：

| 层 | 字段 | 谁在用 | 后果 |
| --- | --- | --- | --- |
| 后台管理身份 | `sys_user.user_type`（1 系统用户 / 2 员工） | 员工管理列表与 8 个员工接口的 `staffUserScope` 按 `user_type=2` 过滤 | `user_type=1` 的账号在员工管理里**看不见** |
| 小程序授权身份 | `sys_role.role_key` / `is_staff` | `driver/apis/base.go` 按 `role_key` 判断 `isManagerRole` / `isFieldWorker` | 绑了 `recycler` 就能拿司机端能力，**不看 `user_type`，也不看 `role.status`** |

因此只禁止 `user_type=2` 是不够的：造一个 `user_type=1` + `role_id=recycler` 的账号，后台当系统用户管、员工管理查不到、小程序端照常以回收员身份工作。这就是 D-4 必须同批修的原因。

角色表现状（只读，`deleted_at=0`）：

| role_id | role_key | 名称 | is_staff | need_station | status | data_scope |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | admin | 系统管理员 | 0 | 0 | 2 | 1 |
| 2 | recycler | 回收员 | 1 | 1 | 2 | 1 |
| 3 | station_chief | 回收站长 | 1 | 1 | 2 | 1 |
| 4 | station_admin | 站点管理员 | 1 | 0 | 2 | 1 |

---

## 3. 存量核查（只读，未改任何数据）

查询口径：`sys_user u JOIN sys_role r ON r.role_id = u.role_id AND r.deleted_at = 0 WHERE u.deleted_at = 0 AND u.user_type = 1 AND r.is_staff = 1`

| 项 | 结果 |
| --- | --- |
| `sys_user` 有效行 | 2 行 |
| `user_type=1 AND is_staff=1` 的账号 | **0 行** |
| 反向异常 `user_type=2 AND is_staff=0` | **0 行** |
| 结论 | **纯预防性修复**，无存量数据需处理，也无需数据迁移脚本 |

现存两行明细（用于验证核查口径本身有效，不是"查不到"）：

| user_id | username | user_type | role_id | role_key | is_staff | status | staff_no |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | admin | 1 | 1 | admin | 0 | 2 | NULL |
| 2 | YG001 | 2 | 2 | recycler | 1 | 2 | YG001 |

两行都落在合法象限（1↔is_staff=0、2↔is_staff=1），说明口径能正确区分，不是恒为 0 的空查询。

**关闭要求：修复上线后必须用同一条 SQL 重跑一次并留档**，且再补一条 `user_type=2 AND is_staff=0` 的反向核查——两条都为 0 才算通过。

---

## 4. DTO 字段存在性核查（回答 v2 遗留问题）

问题：请求未提供 `userType` 时，能否保持 0？会不会被 DTO 默认值或初始化逻辑变成 1，导致无法区分"没提交"与"明确提交 1"？

### 4.1 代码事实

| 位置 | 事实 |
| --- | --- |
| `dto/sys_user.go:147` | `UserType int \`json:"userType" ... 0不修改"\`` —— **普通 `int`，无 `default` tag，无 `vd` tag** |
| `dto/sys_user.go:158-176` | `Generate` 只在 `s.UserType != 0` 时覆盖 `model.UserType`（`:174`），0 视为"不改" |
| `dto/sys_user.go:101`（Insert） | `SysUserInsertReq.UserType` 同样无 `default`；默认 1 由 `Generate:129` 的 `else` 分支在**服务层显式**给出，不是框架注入 |
| `dto/sys_user.go:154` | `Status string ... default:"1"` —— 但见 4.3，该 tag **无效** |

### 4.2 结论：三分语义可判定

| 请求体 | `c.UserType` | 语义 | 是否可判定 |
| --- | --- | --- | --- |
| 不含 `userType` | `0` | 不修改 | ✅ |
| `"userType": 0` | `0` | 不修改 | ✅（与"不含"不可区分，但语义等价，无害） |
| `"userType": 2`（员工提交） | `2` | 明确声明类型 | ✅ |
| `"userType": 1`（员工提权） | `1` | 明确声明变更 | ✅ **可拦截** |

因此 v2 伪代码里的 `if c.UserType != 0 && c.UserType != target.UserType` 是**成立且可测**的：T1-14c（员工提交 `userType=1` 必须拒绝）能真正验证类型篡改，不会因为"未提交=1"而误判。

**唯一无法区分的是"未提交"与"提交 0"，而这两者语义相同（都不修改），不构成漏洞。** 不需要引入指针字段或存在性标记——引入反而要连带改前端（`userInfo.vue` 提交整个 `userForm`）。

### 4.3 两个必须写进实现注意事项的坑

1. **`default:"1"` 是死标签。** 全仓 `go.mod`/`go.sum` 无 `creasty/defaults`，代码里无 `defaults.Set` 调用，框架不处理 `default` tag。所以不能把 `default:"1"` 当作"请求带了该字段"的证据；将来若把 `Status` 改成指针区分存在性，这个 tag 必须一并清理，否则会误导下一个人。
2. **`Updates(&model)` 是 struct 更新，零值被 GORM 跳过。** `service/sys_user.go:145` 用 `Omit("password","salt").Updates(&model)`，意味着 `user_type=0`、`role_id=0`、`dept_id=0`、`status=""` 这些零值**永远不会进入 SET**。这既解释了当前"改不动 0"，也说明：**要让"写回 0/空"生效，必须改用 `map[string]interface{}`**。本方案的员工白名单路径正是用 map，所以不受此限。

---

## 5. 目标规则（v3 完整范围）

| 入口 | 约束 |
| --- | --- |
| `/sys-user` Insert | 只允许创建系统用户；目标角色必须 `is_staff=0`；角色必须存在 |
| `/sys-user` Update 系统用户 | 允许改角色，但**最终写入的角色**必须 `is_staff=0`；原角色已非法则整次拒绝（失败关闭） |
| `/sys-user` Update 员工本人 | 只允许白名单资料字段；`role_id`/`user_type`/`dept_id`/`status` 不进入 SET |
| `/sys-user` Update 其他员工 | 拒绝（含超管），提示走员工管理 |
| `/sys-user` Update 账号类型 | 任何 `userType` 变更一律拒绝（含员工→系统用户的自我升格） |
| `biz-staff` | 员工角色分配的唯一合法入口，保留 `lockAssignableRole` 与使用人数规则 |
| `station_chief` | 保留定义、阻止新分配；不以 `status` 作小程序侧禁用手段 |

三条实现铁律（用户要求）：

1. **角色属性必须从数据库读取**，不信任请求体的 `is_staff`，不依赖前端下拉过滤；角色不存在或读取失败 → 失败关闭。
2. **校验覆盖最终写入的角色**，不只是 Insert；不能因为原角色合法就允许更新成员工角色。
3. **目标类型必须服务端读取后判断**（`target.UserType`），不看 `c.UserType`，不看 DTO 默认值。

---

## 6. 实施形态

### 6.1 分支顺序（顺序即安全）

```
Update(c, p, callerId):
  tx := Orm.Begin()                                     // 单一事务边界
  target := tx.Scopes(Permission).First(&model, c.GetId())   // 错误必须 return，不得忽略
  [1] 类型变更意图检查：c.UserType != 0 && != target.UserType → 拒
  [2] 按 target.UserType 分支（DB 为准）：
      员工 → 非本人拒；本人 → 白名单 map 写（敏感列不进 SET）→ 提交
      系统用户 → 继续
  [3] 角色合法性检查（见 6.2）
  [4] 其余字段按现有逻辑生成并更新
  commit
```

`[1]` 必须在 `[2]` 之前：否则员工提交 `userType=1` 时会先走"员工本人"分支，被白名单挡住字段但请求被当成成功，攻击者拿不到 200 以外的信号，排障时也难以定位。先拒后分支，错误信息才准确。

### 6.2 角色校验（DB 读取 + 锁序一致）

```
target.UserType == System 时：
  newRoleId := c.RoleId
  if newRoleId == 0 { newRoleId = target.RoleId }        // 未改角色
  role := LockRoleById(tx, newRoleId)                    // SELECT ... FOR UPDATE，锁不到 = 失败关闭
  if role.IsStaff == 1 → 拒：员工角色只能在员工管理中分配
  // 注意：newRoleId == target.RoleId 时也校验，使存量异常在下次更新时暴露而非被静默放过
```

- 复用 `adminService.LockRoleById`（按**主键**加锁，不按 `role_key`），与 `BizStaff.Insert/Update`、`lockRecyclerRole` 的加锁顺序保持一致：**先角色行、后用户行**，避免与 `biz-staff` 路径形成反向锁序死锁。
- 员工本人路径不触碰角色行，不参与锁序，天然安全。
- `LockRoleById` 返回 `gorm.ErrRecordNotFound` 时一律拒绝（角色被删/不存在），并把该错误转成业务错误，不落 500。

### 6.3 员工本人白名单字段

只 `SET` 资料型列，逐项从 `SysUserUpdateReq` 现有字段列（`nick_name`、`phone`、`email`、`sex`、`avatar`、`remark` 等，实施时以代码为准逐项核对，**不整对象 `Save`**）：

```
Updates(map[string]interface{}{
  "nick_name": ..., "phone": ..., "email": ...,
  "sex": ..., "avatar": ..., "remark": ...,
  "update_by": callerId, "updated_at": now,
})
```

敏感四列 `role_id` / `user_type` / `dept_id` / `status` **不出现在 map 里**。这是结构性保证：未来给 DTO 加字段也不会自动开口子；同时因为不整对象写回，不会覆盖管理员经 `biz-staff` 刚做的合法变更（避免丢更新）。

> 不删 `dto/sys_user.go:170` 那行 `model.RoleId = s.RoleId`。它是系统用户路径改角色的正常通道，删了会让"管理员改系统用户角色"失效，属于超出范围的破坏。

---

## 7. 测试矩阵（先红后绿）

红 = 在 `2f4efb0` 上必须失败的断言（证明漏洞存在）；绿 = 修复后通过的断言。**每条都断言数据库最终值，不以 HTTP 状态码代替。**

| 编号 | 场景 | 红（当前） | 绿（修复后） |
| --- | --- | --- | --- |
| T1-12 | admin 经 `/sys-user` 改现有员工 `roleId` → 站长 | 成功改掉 | 拒绝，`role_id` 不变 |
| T1-13 | 同上但**不传** `userType` | 成功改掉 | 拒绝，`role_id` 不变 |
| T1-14a | 员工本人改昵称+手机 | 成功 | 成功，资料列更新 |
| T1-14b | 员工本人提交 `roleId=站长` | 成功改掉（当前 self-pin 已挡住，需复核） | `role_id` 不变 |
| T1-14c | 员工本人提交 `userType=1` | **成功升格为系统用户**（self-pin 不含 UserType） | 拒绝，`user_type` 仍为 2 |
| T1-14d | 员工本人提交 `deptId=其他部门` | 被 self-pin 挡住 | `dept_id` 不变 |
| T1-14e | 员工本人提交 `status=0` | 被 self-pin 挡住 | `status` 不变（不能自锁） |
| T1-14f | **原始载荷：四敏感字段+昵称一次提交** | 昵称变，`user_type` 变 1 | 昵称变，四列全不变 |
| T1-14g | 员工本人改他人 `userId` | 走 `EnforceRoleFor` 被拒 | 拒绝，**被改人整行无变化** |
| T1-14h | 非超管（`station_admin`）改本人 | 可用（`CasbinExclude` 排除 PUT） | 仅资料列生效 |
| T1-14i | admin 经 `/sys-user` 改员工（带/不带 `userType`） | 成功 | 拒绝 |
| T1-14j | admin 经 `biz-staff` 改员工角色 | 成功 | 成功（回归不误伤） |
| **T1-16** | Insert `user_type=1` + `roleId=recycler`（`is_staff=1`） | **成功创建幽灵账号** | 拒绝，`sys_user` 无新增行 |
| **T1-17** | Update 系统用户改成 `roleId=recycler` | **成功** | 拒绝，`role_id` 不变 |
| **T1-18** | Insert `roleId=99999`（角色不存在） | **成功创建悬挂角色账号** | 拒绝，无新增行 |
| **T1-19** | 系统用户 Update 不改角色，但原角色已被置 `is_staff=1` | 成功 | 失败关闭（拒绝并提示走员工管理） |
| **T1-20** | `biz-staff` 建号/改角色 + `lockAssignableRole` 规则 | 正常 | 正常（锁序未破坏，无死锁） |

补充断言（每条都加）：

- **非目标行不变**：改 A 不影响 B 的任意列。
- **逐列比对**：`SELECT role_id, user_type, dept_id, status FROM sys_user WHERE user_id=?` 改前改后取快照对比，而非只看响应。
- 所有"拒绝"用例同时记录响应 `code` 与数据库快照，两者都要对。

---

## 8. 证据四线（分别留档，不可互相代替）

| 线 | 内容 | 判据 |
| --- | --- | --- |
| 构建 | `CGO_ENABLED=0 go build -o go-admin .` 输出 | 退出码 0，产物时间戳 |
| 测试 | `go test` 原始日志（红/绿两轮） | 红轮失败用例名与预期一致；绿轮全通过 |
| 数据库 | 改前/改后 `SELECT` 快照（四列）+ 存量两条核查 SQL | 逐列相等；两条计数为 0 |
| 服务 | `restart` + 18000 端口探活 + 一次真实请求 | 探活 200，请求落到新二进制 |

**Host 侧单测通过不等于运行时验收**：跑的是编译后的二进制，只传源码不生效，必须确认进程已重启。四条线各自带时间戳与 commit 号。

---

## 9. 关闭标准

1. T1-12、T1-13 红轮在 `2f4efb0` 上复现成功（先红）。
2. T1-14a~j 全绿，且逐列断言通过。
3. T1-16、T1-17、T1-18 红轮复现（能造出幽灵账号/悬挂角色），绿轮拒绝。
4. T1-19 失败关闭生效。
5. T1-20 回归通过，`biz-staff` 建号与改角色无死锁。
6. 存量两条核查 SQL 重跑，计数均为 0 并留档。
7. 证据四线齐全，服务已重启且跑的是新二进制。
8. `CasbinExclude` 中 `/api/v1/sys-user` 的 PUT 排除项**保留**，T1-14h 证明非超管本人资料更新仍可用。
9. 原有测试无删减（新增约束不得以减少覆盖为代价）。
10. 未引入对 `biz-staff` 的依赖倒置（`app/biz/service` → `app/admin/service` 单向不变）。
11. 代码注释同步更新：`Update` 头部注释需说明"员工路径走白名单、系统用户路径校验角色"。
12. 本文档的 v3 结论与实际代码一致（行号/字段名以合并后的 `main` 为准复核）。

---

## 10. 待裁定与已知风险

**D-5（新，需裁定）：`is_staff` 可被角色更新反向改动。**
`dto/sys_role.go:96` 的 `SysRoleUpdateReq.IsStaff` 在 `:121` 无条件写入，即 `PUT /role/:id` 可以把 `admin` 角色的 `is_staff` 从 0 改成 1。一旦改成 1，所有绑该角色的系统用户瞬间"变成绑定员工角色"，本次新增校验被反向绕过（校验只看角色当前 `is_staff`，而它可被改）。已知 `SysRole.Update` 本身不锁、不查占用人数，是既有的未修项。建议：把 `is_staff` 纳入角色更新的占用校验——存在 `user_type=1` 用户占用时禁止置 1；或 `is_staff` 仅允许创建时设置。**是否纳入 P1-01 同批，请裁定。**

**R-1：员工本人读自己被数据范围挡住的风险。**
`service/sys_user.go:129` 的 `First` 带 `actions.Permission`。当前四个角色 `data_scope` 全为 1（全部数据），所以不阻塞；但若某员工角色被设为 `data_scope=5`（仅本人，且按 `create_by` 匹配），员工本人可能读不到自己那行，T1-14a 会以"无权更新"假失败。实施时验证：若命中该情况，白名单路径应改用 `GetSelf` 同款无 scope 读（id 来自 token，无越权面），系统用户/改他人路径保持 `Permission`。

**R-2：`Updates` 零值跳过（见 4.3）**，凡需写回 0/空的字段必须用 map，不能靠 struct。

**R-3：并发**。角色校验收在事务内并按"先角色后用户"加锁；员工白名单路径不写敏感列，不会覆盖并发合法变更。

---

## 11. 变更记录

| 版本 | 时间 | 内容 | 结论 |
| --- | --- | --- | --- |
| v1 | 2026-12-05 | 初版入口清单与六条路径 | **作废**（"四条路径全封"错误） |
| v2 | 2026-12-05 | L2 改为"目标记录类型检查"、T1-14 扩展 | 冻结（`audit` @ `5901756`） |
| v3 | 2026-12-05 | 范围追加角色绑定（D-4）；DTO 存在性核查；存量核查 0 行；新增 T1-16~T1-20；新增 D-5 | 当前候选，待代码授权 |
