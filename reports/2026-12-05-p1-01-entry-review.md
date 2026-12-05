# P1-01 入口复核与方案修订（批次 0 补充 · 只读）

**审查对象**：`eco-recycling` @ `main` = `2f4efb03a71034a179d8211f91044aea4fcbe9a6`（未变更）
**执行时间**：2026-12-05 23:20–23:45
**执行性质**：只读。未修改代码、数据库、分支、服务。
**起因**：外部审查指出「B-1 只拦 `RoleOptions` + `lockAssignableRole`，未覆盖通用 `/sys-user` 入口」。本文件核实该质疑并给出修订设计。

---

## 一、结论：质疑成立，且范围比指出的大

**原 B-1 方案确实不完整。** 通用 `/sys-user` 的创建与更新入口都不经过 `lockAssignableRole`，可以产生 `user_type=2` 的账号。除质疑指出的创建路径外，**更新路径同样可把现有系统用户转成员工**，且可同时改角色 —— 这一点原报告与我都没有覆盖。

但有三条边界条件，会把风险定级从「权限绕过」下调为「数据一致性缺口」。三条都有代码或数据证据，逐条列在第二节。

**修订结论**：P1-01 不能按原 B-1 开工。新版设计见第四节，从 2 个拦截点扩为 3 层约束。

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
- `Update`（`:125-157`）：`First` + `Permission` 范围 → `Generate` → `Updates`。**只保护「改自己」**（`:141-145` 当 `model.UserId == callerId` 时回填 roleId/deptId/status），**改别人不保护 `user_type` 与 `role_id`**。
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

质疑只点了 Insert，实际上 `Update` 更隐蔽：`SysUserUpdateReq.UserType != 0` 就写入，且改别人时**没有任何保护**。可把一个 `recycler` 直接改成 `station_chief`，同时改 `role_id`，全程绕过 `lockAssignableRole` 的角色状态复核。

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

### 4.1 三层约束（取代原「2 个拦截点」）

**L1 · DTO/Service 层：`/sys-user` 只创建系统用户**

```go
// app/admin/service/sys_user.go  Insert()
if c.UserType != 0 && c.UserType != models.UserTypeSystem {
    return errors.New("本接口只创建系统用户，公司员工请走员工管理")
}
// Generate 前把类型钉死，不依赖 DTO 语义
c.UserType = models.UserTypeSystem
```

**L2 · Service 层：`/sys-user` 禁止改变账号类型**

```go
// Update()：只禁止"改变"，回传原值放行，避免误伤
if c.UserType != 0 && c.UserType != model.UserType {
    return errors.New("不允许修改账号类型，公司员工请走员工管理")
}
// Updates 时显式 Omit("user_type")，双保险
```

选择「改变才拒」而非「一律拒 0」，是因为前端编辑表单目前不传该字段（实测），若以后改成回传原值也不会误伤。

**L3 · 入口收敛：`/sys-user` 的 `role_id` 不额外限制（刻意不做）**

不限制 `role_id` 的理由：`user_type`（人的归属）与 `is_staff`（角色能否作员工角色）是两个正交维度，二者组合的语义在现有设计里**没有定义**。`station_admin` 是 `is_staff=1` 但 `need_station=0`，若按 `is_staff` 拦会误伤；若按 `role_key` 白名单拦，等于又引入新的硬编码，与「角色解耦」方向相悖。

只约束 `user_type` 已能切断「从用户接口造员工」这条路径——因为员工列表、派单、审核全部以 `user_type=2` 为入口条件。

**L1/L2 之后，`station_chief` 的 B-1/B-2 决策才真正覆盖全部路径。**

### 4.2 若选 B-1，仍保留原两处拦截

```
app/biz/service/staff_service.go
  :155  RoleOptions 查询       → 排除 station_chief（带注释：策略未就绪，临时闸门）
  :71   lockAssignableRole     → 复核分支拒绝 station_chief
```

即：**L1 + L2（堵 `/sys-user`）+ B-1 两处（堵 `biz-staff`）= 四条路径全封**。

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

**T1-6 与 T1-9 必须用手工构造的 HTTP 请求**，不能走页面——否则只验证了前端有没有藏字段。

### 存量数据核查（新增，必做）

修复前先查一次是否存在历史残留的残缺员工：

```sql
SELECT user_id, username, role_id, audit_status, staff_no
FROM sys_user
WHERE user_type = 2 AND (staff_no IS NULL OR staff_no = '');
```

预期 0 行（当前 `sys_user` 仅 2 行：admin + 1 个 recycler）。若有行，需单独决定回填编号还是转类型，**不并入代码修复批次**。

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

## 八、待决策

| # | 决策点 | 选项 | 建议 |
|---|---|---|---|
| 1 | `/sys-user` 怎么封 | **L1+L2 拒绝（推荐）** / 仅静默钉死类型 / 不封只记录 | L1+L2，400 明确拒绝 |
| 2 | `station_chief` 去留 | B-1 代码闸门 / B-2 置 status=1 / B-3 补策略 | B-2（零代码、可逆、当前 0 账号），但须知 B-2 不影响小程序端可用性 |
| 3 | 两项是否同批 | P1-01 含 `/sys-user` 一起做 / 拆两批 | **同批**。不封 `/sys-user`，B-1 就是假闭环 |
| 4 | 存量残缺员工 | 先查再定 | 先执行第五节的核查 SQL |

---

## 九、本文件未做的事

未改代码、未改数据库、未建分支、未 push、未重启服务。`main` 仍是 `2f4efb0`，工作区 0 改动。所有结论来自只读 grep/sed 与只读 SQL。
