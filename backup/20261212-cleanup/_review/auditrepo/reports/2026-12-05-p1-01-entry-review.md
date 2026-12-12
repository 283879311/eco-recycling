# P1-01 入口复核与方案修订（批次 0 补充 · 只读）

**审查对象**：`eco-recycling` @ `main` = `2f4efb03a71034a179d8211f91044aea4fcbe9a6`（未变更）
**执行时间**：2026-12-05 23:20–23:45
**执行性质**：只读。未修改代码、数据库、分支、服务。
**起因**：外部审查指出「B-1 只拦 `RoleOptions` + `lockAssignableRole`，未覆盖通用 `/sys-user` 入口」。本文件核实该质疑并给出修订设计。

---

## 一、结论：质疑成立，且范围比指出的大

**原 B-1 方案确实不完整。** 通用 `/sys-user` 的创建与更新入口都不经过 `lockAssignableRole`，可以产生 `user_type=2` 的账号。除质疑指出的创建路径外，**更新路径同样可把现有系统用户转成员工**，且可同时改角色 —— 这一点原报告与我都没有覆盖。

但有三条边界条件，会把风险定级从「权限绕过」下调为「数据一致性缺口」。三条都有代码或数据证据，逐条列在第二节。

**修订结论**：P1-01 不能按原 B-1 开工。新版设计见第四节，从 2 个拦截点扩为**四层约束**。

> **v2 补充（本版核心修正）**：v1 的 L2 仍不够。`SysUserUpdateReq.Generate()` 无条件执行 `model.RoleId = s.RoleId`，所以即使账号类型不变，管理员仍可改**现有员工**的角色。修复必须包含「目标记录类型检查」，而不能只检查「类型是否被改变」。详见 4.1 L2。v1 的「四条路径全封」结论**作废**。

---

## 二、证据链（逐行）

### 2.1 DTO 层：两个字段都可写

`backend/app/admin/service/dto/sys_user.go`

| 位置 | 事实 |
|---|---|
| `:98` `SysUserInsertReq.RoleId int` | 创建时可指定任意角色 |
| `:101` `SysUserInsertReq.UserType int` | 创建时可指定 `2`；`0` 时才默认 `1`（`:128-131`） |
| `:145` `SysUserUpdateReq.RoleId int` | 更新时可改角色 |
| `:147` `SysUserUpdateReq.UserType int` | 更新时非 `0` 即写入（`:173-175`） |

`:99` 的注释「这个接口只服务『用户管理』页，员工一律走 biz-staff」是**注释，不是后端规则**——这一点质疑的定性准确。

### 2.2 Service 层：完全没有角色/类型校验

`backend/app/admin/service/sys_user.go`

- `Insert`（`:92-124`）：只做「用户名重复」检查 → `c.Generate(&data)` → `Create`。**无角色校验、无类型校验、无编号生成、无站点绑定。**
- `Update`（`:125-157`）：`First` + `Permission` 范围 → `Generate` → `Updates`。**只保护「改自己」**（`:141-145` 当 `model.UserId == callerId` 时回填 roleId/deptId/status）；改别人时**不校验目标记录类型**，`user_type` 与 `role_id` 均可写（API 层的 `EnforceRoleFor` 对 admin 直接放行，见 2.6）。
- 全文件 `grep "biz\|Staff\|lockAssignableRole"` → **零命中**。admin 层与 biz 层不存在任何调用关系。

### 2.3 边界条件一：只有超级管理员可达（定级依据）

`common/middleware/permission.go:25-29`

```go
if v["rolekey"] == "admin" {
    res = true
    c.Next()
    return
}
```

`/sys-user` 在 `casbin_rule` 里 **p 策略 0 条**（实测 `v1 LIKE '%sys-user%'` 为空）。它靠上面这段硬放行通过，`station_admin` 走 `Enforce` 会直接拒绝。

**因此可达范围是 admin 一人。** admin 本就有权通过 `biz-staff` 建员工、也有权改角色数据范围，所以这不是「低权限用户越权」，而是「高权限用户缺少业务约束」。

### 2.4 边界条件二：前端 UI 不可达

`web/src/views/admin/sys-user/index.vue` 全文 `userType` 仅 2 处，都在列表查询的 `defaultQuery`（`:404` 注释 + `:406` `userType: 1`）。创建/编辑表单不提交该字段。

于是：

- Insert：`UserType = 0` → `:131` 强制 `model.UserType = 1`
- Update：`UserType = 0` → `:173` 跳过，不改类型

**正常页面操作建不出员工。只有手工构造 HTTP 请求才能触发。**

### 2.5 边界条件三：后果是数据残缺，不是提权

这是最关键的一条。通过手工请求把 `userType=2` 提交进去后：

| 字段 | 实际值 | 依据 |
|---|---|---|
| `user_type` | 2 | 表列存在，`:128-129` 写入 |
| `staff_no` | **NULL** | 列定义 `varchar(16) NULL`，`uk_sys_user_staff_no` 唯一索引——MySQL 允许多个 NULL 并存，故不冲突、不报错 |
| `audit_status` | **1（直接已审核）** | 列 `DEFAULT 1` + 模型 `gorm:"default:1"`（`models/sys_user.go:66`），`Generate` 不设置 |
| 站点绑定 | **无** | `biz_staff_station` 无记录；`BizStaff.Insert` 的绑定逻辑未被调用 |

该账号**会出现在员工列表**——`staffUserScope`（`staff_service.go:67`）按 `user_type = UserTypeCompany(2)` 过滤，不含编号或审核状态条件。所以管理员在「员工管理」页会看到一行**编号空白、可见即用**的员工。

**且它不会自愈。** `ensureStaffNo`（`staff_no.go:145`）只在**审核通过**流程里兜底调用（`staff_service.go:568`）。而该账号 `audit_status` 已是 1，永远不会进入审核流程。`staff_no.go:142` 的注释本身就写着「绕过建号逻辑（手工 SQL 建号、其他后台入口）产生的账号可能还没有编号」——**开发者预见过这个场景，但兜底只放在审核环节，漏了这条路径。**

**风险定级：`DESIGN_ISSUE`（接口契约缺失 + 数据一致性漏洞），非 `SECURITY_RISK`。**
理由：无可利用的越权路径（仅 admin、仅手工请求）；但会产生「免审核 + 无编号 + 无站点」的员工，且不随审核自愈。

### 2.6 原报告未覆盖的第二个入口：Update 转类型

质疑只点了 Insert，实际上 `Update` 更隐蔽：`SysUserUpdateReq.UserType != 0` 就写入；**`Generate` 里的 `model.RoleId = s.RoleId` 则是无条件执行**，与类型是否改变无关。

API 层对「改别人」确有一道 `EnforceRoleFor`（`apis/sys_user.go:164`），但该函数在 `permission.go:82` 对 `rolekey == "admin"` 直接返回 true——所以**对超级管理员等同不存在**。再叠加 `/api/v1/sys-user` PUT 本身在 `CasbinExclude` 表内，这条路对 admin 全程无角色校验。

结果：可把一个 `recycler` 直接改成 `station_chief` 并换 `role_id`，全程绕过 `lockAssignableRole` 的角色状态复核。**这是 v1 遗漏、v2 修正的核心缺口。**

这一条必须与 Insert 一并封，否则只封创建等于没封。

---

## 三、对原 B-1 / B-2 的影响

| 原方案 | 是否仍成立 |
|---|---|
| B-1（`RoleOptions` + `lockAssignableRole` 双拦截） | **不成立**。只封了 `biz-staff` 路径，`/sys-user` 两条入口仍开 |
| B-2（`station_chief.status` 置 1） | **部分成立**。禁用后 `lockAssignableRole` 会拒，但 `/sys-user` 不查角色状态，仍可分配该角色 → 账号建出来后 PC 端 403、小程序端**仍可用**（`driver/apis/base.go` 按 `role_key` 判断，不看 `status`） |
| B-3（补 Casbin 策略） | 与本问题正交，不解决入口收敛 |

**结论：B-1、B-2 都必须先补齐 `/sys-user` 约束才成立。** B-2 尤其要注意：它不能让该角色在小程序端失效，只是让分配被拒。

---

## 四、修订后的 P1-01 设计

### 4.1 四层约束（取代原「2 个拦截点」）

**L1 · DTO/Service 层：`/sys-user` 只创建系统用户**

```go
// app/admin/service/sys_user.go  Insert()
if c.UserType != 0 && c.UserType != models.UserTypeSystem {
    return errors.New("本接口只创建系统用户，公司员工请走员工管理")
}
// Generate 前把类型钉死，不依赖 DTO 语义
c.UserType = models.UserTypeSystem
```

**L2 · Service 层：目标记录必须是系统用户，否则只允许本人操作**

> **本节为二次修订。** 初版 L2 只校验「账号类型是否被改变」，漏掉了「**目标记录本身是员工**」的情形，因此并未封住员工角色变更。原「四条路径全封」的结论**作废**。

```go
// Update()：读目标记录之后、Generate 之前
if model.UserType != models.UserTypeSystem {
    // 员工记录不能由管理员经本接口维护：
    // 角色、站点、启用状态一律走 biz-staff（那里有 lockAssignableRole）
    if model.UserId != callerId {
        return errors.New("员工账号请在「员工管理」中维护")
    }
    // 本人改自己（个人中心）：敏感字段一律钉死为库中原值
    c.RoleId = model.RoleId
    c.UserType = model.UserType
    c.DeptId = model.DeptId
    c.Status = model.Status
}
if c.UserType != 0 && c.UserType != model.UserType {
    return errors.New("不允许修改账号类型，公司员工请走员工管理")
}
```

**为什么必须做「目标记录类型检查」，而不是只做「变更检查」：**

`SysUserUpdateReq.Generate()` 里 `model.RoleId = s.RoleId` 是**无条件执行**的。员工记录经本接口更新时，只要请求带 `userType`（或干脆不带，因为类型没变所以校验通过），`roleId` 照写。仅靠 `Omit("user_type")` 与类型变更校验，员工角色仍可被改。

这条路径的现实可达性已逐环验证：

| 环节 | 事实 | 位置 |
|---|---|---|
| 路由跳过 Casbin | `/api/v1/sys-user` PUT **在排除表内** | `middleware/settings.go` 末条 |
| 中间件特例 | `rolekey == "admin"` 直接放行，连排除判断都不到 | `permission.go:25` |
| API 层改别人 | `req.UserId != callerId` 时调 `EnforceRoleFor` | `apis/sys_user.go:164` |
| 该函数也放行 admin | `if v["rolekey"] == "admin" { return true }` | `permission.go:82` |
| Service 层无校验 | `Generate` 无条件 `model.RoleId = s.RoleId` | `dto/sys_user.go:165` |

**结论：超级管理员可通过 `PUT /sys-user` 修改任意 `user_type=2` 员工的 `roleId`，全程不经过 `lockAssignableRole`。** 这是实际可达的路径，不是理论推演。

**关于「改自己」不能一刀切拒掉：** `web/src/views/profile/userInfo.vue:73` 的个人中心编辑正是走 `PUT /sys-user`，且提交整个 `userForm` 对象。若对员工一律拒绝，员工将无法修改自己的昵称与电话——属真实误伤。因此设计为「非本人 → 拒；本人 → 允许但钉死敏感字段」。现有代码已有 `RoleId/DeptId/Status` 回填（`:141-145`），只需补 `UserType`。

**L3 · `Updates` 显式 Omit 敏感列（额外防线，不替代 L2）**

```go
update := e.Orm.Model(&model).Where("user_id = ?", &model.UserId).
    Omit("password", "salt", "user_type").Updates(&model)
```

Omit 只防「意外写入」，防不住「有意指定角色」——因为角色走的是 `model.RoleId` 主字段，不在 Omit 列表。所以它只是第二道保险，**不能当作 L2 的替代**。

**修订后的路径覆盖矩阵（六条）**

| # | 路径 | 封堵点 |
|---|---|---|
| 1 | `/sys-user` 创建 `user_type=2` | L1 拒 |
| 2 | `/sys-user` 把系统用户改成员工 | L2 类型变更拒 |
| 3 | `/sys-user` 改**员工**的 `roleId`（管理员） | **L2 目标类型检查拒（本次补充）** |
| 4 | `/sys-user` 改员工的类型/状态/部门 | L2 目标类型检查拒 |
| 5 | `/sys-user` 本人改自己（个人中心） | L2 钉死敏感字段，角色不变 |
| 6 | `/biz-staff` 任意角色变更 | `lockAssignableRole`（原有） |

**L1+L2+L3 之后，`station_chief` 的「阻止新分配」才真正覆盖全部路径。**

### 4.2 `station_chief`：阻止新分配，保留角色定义

**不做 B-2（置 `status=1`），也不做 B-3（补策略）。** 理由：

- B-2 只是让 `lockAssignableRole` 拒绝分配，但 `/sys-user` 不查角色状态；且 `driver/apis/base.go:90/99` 按 `role_key` 判断、**不看 `status`**——禁用后建出的站长在小程序端照样可用。所以「置为禁用」不能宣称安全。
- B-3 需要先有权限矩阵，否则是凭猜测授权。

选定做法：**保留角色定义（`status` 维持 2），阻止新分配**，两处拦截：

```
app/biz/service/staff_service.go
  :155  RoleOptions 查询       → 排除 station_chief（带注释：权限矩阵未确认，暂不开放分配）
  :71   lockAssignableRole     → 复核分支拒绝 station_chief
```

配合 L1/L2 封住 `/sys-user`，共六条路径（见 4.1 矩阵）全部收敛。

**遗留待查（不在本批代码修改内）：** 已有的 `user_type=2`、`role_id=3` 账号在小程序端的授权行为需单独审查。当前存量 **0 个站长账号**，所以本批无迁移成本，但该项须写入 P1-01 关闭证据的核查清单。

### 4.3 不建议的做法

- **不建议在 `/sys-user` 里调 `lockAssignableRole`**：依赖方向会反转（`app/admin` → `app/biz`），而当前是单向 `app/biz` → `app/admin`。为堵一个口子引入循环依赖不值得。
- **不建议给 `sys_user` 加 DB CHECK 约束**：`user_type=2` 与 `staff_no IS NULL` 的组合有历史合法行（老数据可能如此），加约束要写数据修复脚本，超出本批范围。
- **不建议静默忽略 `user_type`**：静默会把「设置成功」的错误信号返回给调用方，属同类问题（与 P1-03 的「静默失败」同源）。用 400 明确拒绝。

---

## 五、补充测试矩阵（在 C.2 基础上）

| ID | 用例 | 断言 | 说明 |
|---|---|---|---|
| T1-6 | `POST /sys-user` 带 `userType=2` + `roleId=<员工角色>` | **400**，且 `sys_user` 无新行 | 直接 HTTP，绕过前端 |
| T1-7 | `POST /sys-user` 不传 `userType` | 201/200，落库 `user_type=1` | 回归，确认默认值不受影响 |
| T1-8 | `PUT /sys-user` 把 `user_type=2` 账号改为 `1` | **400**，类型不变 | Update 反向 |
| T1-9 | `PUT /sys-user` 把 `user_type=1` 账号改为 `2` + 换员工角色 | **400**，类型与角色均不变 | 质疑未覆盖的入口 |
| T1-10 | `PUT /sys-user` 改自己的角色 | 角色不变（现有保护回归） | 已有逻辑，防回退 |
| T1-11 | 正常改昵称/手机号（不传 `userType`） | 200，`user_type` 与原角色不变 | 防误伤 |
| **T1-12** | **admin 改现有 `user_type=2` 员工的 `roleId`，请求不传 `userType`** | **拒绝**（400），`role_id` 不变 | **本次补充：类型没变，旧 L2 会放行** |
| **T1-13** | **admin 改现有员工的 `roleId`，同时传 `userType=2`（类型未变）** | **拒绝**，`role_id` 不变 | 同上，换个写法再打一次 |
| **T1-14** | **员工本人经个人中心改昵称/电话** | 200，`role_id`/`user_type`/`status` 均不变 | 防误伤，必须验证 |
| **T1-15** | admin 改**系统用户**的 `roleId`（`user_type=1`） | 200，角色生效 | 保留合法能力，防过度收紧 |

**T1-12 / T1-13 是本轮发现的缺口，必须在修复前先跑出「成功改掉角色」的红，再验证修复后变绿。** 这是 P1-01 的缺陷复现证据。

**T1-6 / T1-12 / T1-13 必须用手工构造的 HTTP 请求**，不能走页面——否则只验证了前端有没有藏字段。

### 存量数据核查（新增，必做）

修复前先查一次是否存在历史残留的残缺员工：

```sql
SELECT user_id, username, role_id, audit_status, staff_no
FROM sys_user
WHERE user_type = 2 AND (staff_no IS NULL OR staff_no = '');
```

预期 0 行（当前 `sys_user` 仅 2 行：admin + 1 个 recycler）。若有行，需单独决定回填编号还是转类型，**不并入代码修复批次**。

**修复完成后必须重新执行一次，不能用修复前的快照当修复结果。** 同时复跑：

```sql
-- 确认没有员工被改到未开放角色
SELECT user_id, username, role_id FROM sys_user
WHERE user_type = 2 AND deleted_at = 0 AND role_id = 3;
```

---

## 五之二、P1-01 关闭标准

| # | 测试 | 预期 |
|---|---|---|
| 1 | `/sys-user` 创建 `user_type=1` | 正常 |
| 2 | `/sys-user` 创建 `user_type=2` | 拒绝 |
| 3 | `/sys-user` 将系统用户改为员工 | 拒绝 |
| 4 | `/sys-user` 更新现有员工角色 | **拒绝** |
| 5 | `/sys-user` 正常更新系统用户角色 | 正常 |
| 6 | `/biz-staff` 创建员工并分配允许角色 | 正常 |
| 7 | `/biz-staff` 分配 `station_chief` | 拒绝（按产品决策） |
| 8 | `/biz-staff` 修改员工角色 | 经过角色锁 |
| 9 | 非超级管理员调用 `/sys-user` | 仍然拒绝 |
| 10 | 员工本人经个人中心改资料 | 正常，角色/类型不变 |

第 9 条是回归项：`/sys-user` PUT 在 Casbin 排除表内，非 admin 改别人靠 `EnforceRoleFor` 的 `e.Enforce` 拦住（零策略 → false）。修复不得把这条排除项一并移除，否则非 admin 会失去「改自己」的能力。

---

## 六、对另外两项意见的采纳

### P1-02

- 采纳 T2-9（普通更新不改状态，含改名称/菜单/数据范围后原状态保持）
- 采纳 T2-10（状态唯一入口，含列表开关、编辑弹框、其他客户端）
- 采纳「`is_staff`/`need_station`/`role_key` 与员工分配的并发」独立立项，**并在报告中明确记为未解决风险，不因 P1-02 关闭而整体标 PASS**

### P1-03

- 采纳「130 处是已知遗留风险，不得整体标 PASS」，将在报告的遗留清单里逐模块列出处数
- 采纳 AST 守卫需覆盖间接引用：除字面 `err.Error()`，还要匹配「赋值给中间变量后再传入」「`fmt.Sprintf("%s", err)`」「`errors.Wrap` 后取 `.Error()`」
- 采纳 HTTP 状态码语义改善另立任务，T3-5 保持现状仅记录

---

## 七、报告自身需修正的记录

| 项 | 修正 |
|---|---|
| Part A 写 `audit HEAD=9e27e88、2 文件` | 那是**审查执行时快照**。报告上传后 audit 已到 `e0c6181`、3 文件。下一版须标注「分支状态为执行时快照，不代表发布后的最新状态」 |
| Part A 的 DB 快照与二进制版本 | 是**服务器上取得的运行时证据**，外部审查者仅凭公开仓库无法独立复现。下一版须标注证据来源与不可独立性 |
| 本文件的 DB 列约束（`staff_no NULL UNI`、`audit_status DEFAULT 1`） | 同上，属运行时证据 |

---

## 八、决策状态

| # | 决策点 | 状态 | 结论 |
|---|---|---|---|
| 1 | `/sys-user` 怎么封 | **已定** | L1+L2（含目标记录类型检查）+ L3 Omit 作额外防线；400 明确拒绝，不静默 |
| 2 | `station_chief` 去留 | **已定** | **阻止新分配，保留角色定义**（不置 `status=1`、不补策略）。见 4.2 |
| 3 | 是否同批 | **已定** | 同批。创建、更新、角色分配必须一起封闭 |
| 4 | 存量残缺员工 | **已查** | 0 行；修复后须重新核对，不得复用修复前快照 |
| 5 | 代码修改授权 | **未授权** | 方案冻结后才可申请 |

---

## 九、修订记录

| 版本 | 变更 | 原因 |
|---|---|---|
| v1（23:45） | L1+L2+L3 三层约束，结论「四条路径全封」 | 初版 |
| **v2（本版）** | **L2 增加「目标记录必须是系统用户，否则仅限本人」检查**；新增 L2b 钉死敏感字段；结论改为「六条路径」；补 T1-12～T1-15、关闭标准 10 条 | **v1 的 L2 只校验类型是否被改变，未校验目标记录本身是员工。`Generate` 无条件写 `model.RoleId`，管理员改现有员工角色可绕过 `lockAssignableRole`。v1「四条路径全封」的结论作废** |

---

## 十、本文件未做的事

未改代码、未改数据库、未建分支、未 push、未重启服务。`main` 仍是 `2f4efb0`，工作区 0 改动。所有结论来自只读 grep/sed 与只读 SQL。
