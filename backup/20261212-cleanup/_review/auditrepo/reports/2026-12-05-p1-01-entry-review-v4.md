# P1-01 入口复核与修订 v4 —— D-5 纳入：角色属性变更保护与并发锁协议

- 项目：eco-recycling（大件垃圾清运系统）
- 基线：`main` @ `2f4efb0`（工作区 0 改动；代码、数据库、服务均未触碰）
- 版本关系：**v1 作废**｜**v2 冻结**（`audit` @ `5901756`，19537 B）｜**v3 冻结**（`audit` 新增，17768 B）｜**v4 本文档**
- 授权状态：**未授权代码修改**。本文档为设计修订，不含任何代码变更
- 本文所有"当前行为"结论均来自 `2f4efb0` 源码只读核对，未执行任何写操作

---

## 0. 本版相对 v3 的变更

| # | 变更 | 性质 |
| --- | --- | --- |
| 1 | D-5 纳入 P1-01 同批修复，不再列为"待裁定" | 范围扩展（用户裁定） |
| 2 | 保护规则定为"**被任何用户占用即不允许改 `is_staff`**"，不限定 `user_type=1` | 规则确定 |
| 3 | 补充并发保护设计：统一锁原语、统一锁序、**读视图建立时机** | 新增章节 |
| 4 | 证明现有代码结构可实现安全锁定（`LockRoleById` + `assertRoleUnused` 先例 + 三条路径锁序） | 可行性结论 |
| 5 | 新发现：`SysRoleUpdateReq.IsStaff` 漏传会被 `Generate` 静默清 0；且 `UserType` 与 `is_staff` 的值域不同，哨兵方案不通用 | 新发现 |
| 6 | 新增 T1-21 ~ T1-28 | 测试扩展 |

---

## 1. 裁定记录（本轮，用户）

- **D-5 纳入 P1-01 同批修复**，不能只记录、不能留到后续批次。理由：v3 的约束是"系统用户不能绑定 `is_staff=1` 的角色"，但若 `/role/:id` 能把**已被系统用户占用**的角色从 `is_staff=0` 改成 `1`，则 `/sys-user` 侧校验再正确，库里的身份约束仍被绕过。
- 规则：**只要角色已被任何用户占用，就不允许改变它的 `is_staff`。**
- 不得只检查 `user_type=1` 占用者——那会放过"员工角色反向变成非员工角色"，破坏另一侧约束。
- 并发不能靠普通 `COUNT(*)` 冒充；角色属性修改与角色分配必须在同一套锁规则下。

---

## 2. D-5 的威胁链（当前可成立）

`admin` 角色被 api 层拦住（`apis/sys_role.go:347`：`roleKey=="admin" || isAdmin` 时不允许 `is_staff=1`），所以不能直接拿它造洞。但**任意新建角色**可以：

```
① POST /role          建角色 R，role_key=ops，is_staff=0     ← 合法
② PUT  /sys-user      建/改系统用户 U，绑定 R                 ← v3 后仍合法（R.is_staff=0）
③ PUT  /role/{R}      R.is_staff = 1                        ← 当前**成功**，无任何校验
```

结果：U 是 `user_type=1`（员工管理查不到），却绑定 `is_staff=1` 的角色（`driver/apis/base.go` 只看 `role_key`）。幽灵账号成立，且 v3 的 `/sys-user` 校验全程被绕过——因为它校验时 R 还是 `is_staff=0`。

反向同理：`recycler` 被 `YG001` 占用，把它改成 `is_staff=0`，该角色立刻从员工管理下拉里消失，而 `YG001` 仍是员工（`user_type=2`），身份两侧再次错位。

**这两条都不需要攻击者拥有 `admin` 以外的权限**：`/role/:id` 的写权限按角色授予，拥有角色管理能力的人即可。

---

## 3. 规则

| 角色占用情况 | 请求是否改变 `is_staff` | 处理 |
| --- | --- | --- |
| 未被任何有效账号占用 | 改变（0→1 或 1→0） | 允许，按现有权限规则执行 |
| 已被 `user_type=1` 占用 | 改变 | **拒绝** |
| 已被 `user_type=2` 占用 | 改变 | **拒绝** |
| 被多种类型混合占用 | 改变 | **拒绝** |
| 任意占用情况 | **不改变**（含未提交该字段） | 不因 D-5 额外禁止，其他字段照常更新 |

口径定义：

- **"占用" = 有效账号**，即 `sys_user WHERE role_id = ? AND deleted_at = 0`。与 `assertRoleUnused` 完全一致，避免出现"删除角色算没人用、改属性算有人用"的两套口径。软删账号不阻塞（其 `role_id` 不构成活跃身份）。
- **"改变" = 请求解析后的值 ≠ 锁内读到的库值**。因此必须能区分"未提交"与"提交 0"（见 4.1，`is_staff` 的值域含 0，不能用 0 当哨兵）。
- 只拦 `is_staff`。`need_station`、`data_scope`、菜单等字段不在 D-5 范围（`need_station` 已由 api 层的 `needStation=1 → isStaff=1` 约束）；不借 D-5 扩大限制。

---

## 4. 并发保护（本版核心）

用户要求：不能用一个普通 `COUNT(*)` 冒充并发保护；若现有结构无法安全实现，必须说明。**结论：可以安全实现，现有代码已具备全部原语，且有可复用的正确先例。**

### 4.1 前置：`is_staff` 必须能区分"未提交"

`SysRoleUpdateReq.IsStaff` 当前是 `int`（`dto/sys_role.go:96`），`Generate:121` 无条件写 `model.IsStaff = s.IsStaff`。

| 字段 | 合法值域 | 0 是否在值域内 | 能否用 0 当"不修改"哨兵 |
| --- | --- | --- | --- |
| `SysUserUpdateReq.UserType` | 1 / 2 | 否 | **能**（v3 结论保持不变） |
| `SysRoleUpdateReq.IsStaff` | 0 / 1 | **是** | **不能**——0 是合法值，"不提交"与"提交 0"无法区分 |

若照抄 `UserType` 的哨兵方案，会把"编辑角色但没改员工属性开关"误判成"要求 0"，于是对已占用角色一律 400，正常编辑被打死。所以 `IsStaff` 必须改成 **`*int`**（`nil` = 不修改）。这**不推翻** v3 对 `UserType` 的结论——两者值域不同，结论不同。

仓库里已有同型先例：`SysRoleUpdateReq.DataScope *string`（`dto/sys_role.go:106`），注释写明"值类型根本分不出来——漏传会变成空串"。`IsStaff` 属同一类问题，照此办理即可，不是新范式。

> 顺带修掉一个潜在的既有隐患：现在任何不带 `isStaff` 的 `PUT /role/:id` 都会把 `is_staff` 静默清 0。前端每次都传（`sys-role/index.vue` 的 `update: model => updateRole({...model})`），所以现网没炸；改成 `*int` 后这个隐患同时消失。

### 4.2 现有原语能力评估

| 原语 | 位置 | 能力 | 是否可复用 |
| --- | --- | --- | --- |
| `LockRoleById(tx, roleId)` | `admin/service/sys_role.go:50` | `SELECT ... FOR UPDATE`，**按主键**加锁，软删自动带 `deleted_at=0`，锁不到返回 `ErrRecordNotFound` | ✅ 直接复用 |
| `assertRoleUnused(tx, roleId)` | `:73` | **先锁行、再计数**，注释明确解释了"锁在手上时所有建号事务都排在锁外" | ✅ 逻辑正确，需抽出计数部分以复用 |
| `biz-staff` 锁 | `biz/service/staff_service.go:102/115` | `lockAssignableRole` → `LockRoleById`，注释写明"事务的第一条锁定读是锁角色行" | ✅ 锁序已符合 |
| `SysRole.Update` | `admin/service/sys_role.go:204` | 有事务，但 **`tx.First` 在最前，且无占用检查、无角色锁** | ❌ 本版要修的对象 |

**关键点：`UpdateStatus`（停用）已经是正确写法**——`:389` 先 `assertRoleUnused`、`:393` 才 `tx.First`，并在注释里写清了原因：

> 顺序上必须先检查、后读行。`assertRoleUnused` 的 COUNT 依赖"它自己那条快照读是事务里的第一次"……若在它之前先 `tx.First` 一次，read view 就在这里定下来（RR 下整事务复用），之后即使等到锁，COUNT 也看不见等锁期间提交的新员工。

这正是 D-5 需要的顺序。**`SysRole.Update` 的修法就是"改成 `UpdateStatus` 的顺序"**，不是引入新机制。

### 4.3 锁序与读视图规则（三条路径必须一致）

```
统一锁序：先锁角色行（按主键 role_id）→ 再动 sys_user
统一约束：事务内第一条读必须是锁定读（LockRoleById），
          任何一致性读（First / Count）都排在锁之后
```

| 路径 | 事务 | 角色锁 | 位置 | 现状 |
| --- | --- | --- | --- | --- |
| `PUT /role/:id`（改 `is_staff`） | ✅ 有 | `LockRoleById` 提到第一句 | `SysRole.Update` | ❌ 需改 |
| `PUT /role/:id`（停用） | ✅ 有 | 已有且顺序正确 | `UpdateStatus:389` | ✅ 不动 |
| `DELETE /role` | ✅ 有 | 已有且顺序正确 | `Remove` → `assertRoleUnused` | ✅ 不动 |
| `PUT /sys-user`（角色绑定） | v3 已要求单事务 | 需 `LockRoleById` | `SysUser.Update` | ❌ v3 已列入 |
| `POST /sys-user`（建号） | **当前无事务** | 需 `LockRoleById` | `SysUser.Insert:92` | ❌ **v3 遗漏，本版补** |
| `biz-staff` 建号/改角色 | ✅ 有 | 已有且顺序正确 | `staff_service.go:409` | ✅ 不动 |

**`SysUser.Insert` 必须补事务**：它现在是 `e.Orm.Create(&data)` 裸调用。若只加"查角色 `is_staff`"而不进事务、不锁行，则 `POST /sys-user` 与 `PUT /role/:id` 之间存在同一竞态：A 读到 `is_staff=0`，B 改成 1 并提交，A 再插入——幽灵账号照样成立。这是 v3 遗漏的一处，本版补入范围。

### 4.4 为什么这样能真正串行化

- `PUT /role/:id` 要改 `is_staff` → 必须先拿角色行写锁。
- 任何把用户绑到该角色的路径（`/sys-user` Insert/Update、`biz-staff`）→ 也必须先拿同一行的写锁。
- 两者争同一行，必然串行：要么改属性先成功、绑定方随后读到 `is_staff=1` 而拒绝；要么绑定先成功、改属性方随后数到占用而拒绝。**不存在两边都成功的时序。**
- 计数用的一致性读排在锁之后 → read view 在拿到锁之后才建立 → 等锁期间提交的绑定必然可见（与 `UpdateStatus` 同理）。
- 锁按主键、不按 `role_key`：`role_key` 是二级唯一索引，走它会先锁索引项再锁主键，与只锁主键的路径形成两种加锁顺序——这条纪律 `LockRoleById` 的注释里已经写明，本版只是沿用。

### 4.5 失败关闭

以下任一情况一律返回业务错误（不落 500、不放行）：

- `LockRoleById` 返回 `ErrRecordNotFound`（角色被删/不存在）；
- 加锁语句本身报错；
- 占用计数查询报错；
- 事务 `Begin` 失败。

不允许"查不到就当作没人用"。

---

## 5. 实施形态

### 5.1 DTO

```go
// IsStaff 用指针：0 是合法值，"不提交"与"提交 0"必须分得开。
// 与 DataScope 同因同治；与 SysUserUpdateReq.UserType 的 0 哨兵不同，
// 那是因为 UserType 的值域是 1/2，0 不在值域内。
IsStaff *int `form:"isStaff" comment:"1可分配为公司员工 0仅系统用户；不提交=不修改"`

func (s *SysRoleUpdateReq) Generate(model *models.SysRole) {
    ...
    if s.IsStaff != nil {            // 未提交 → 保留库值，不再无条件覆盖
        model.IsStaff = *s.IsStaff
    }
    ...
}
```

`NeedStation` 本版不动（保持 `int`），但 api 层 `needStation=1 → isStaff=1` 的校验要改成用"解析后的 is_staff"，见 5.2。

### 5.2 api 层职责收敛

`validateRoleStaffFlags(roleKey, isAdmin, isStaff, needStation)`（`apis/sys_role.go:338`）现在接收值类型 `int`，改指针后必须适配。职责划分：

| 校验 | 放哪 | 为什么 |
| --- | --- | --- |
| `isStaff ∈ {0,1}`、`needStation ∈ {0,1}` | api 层 | 请求自洽，与库无关 |
| `admin` 角色/`admin` 开关不得为员工角色 | api 层 | 请求自洽（`roleKey` 已兜底取库值） |
| `needStation=1` 时 `isStaff` 必须 1 | api 层，但用**解析后**的值 | 需要"未提交时的库值"，api 已读 `cur`，可复用 |
| **占用检查 + 是否变更** | **service 锁内** | 依赖锁后状态，api 层读库在锁外，正是 D-5 要消除的竞态 |

即：api 层继续做"请求自身说不说得通"，service 层做"与库里的占用事实是否冲突"。不要把占用检查搬到 api 层——那会重演 D-5。

### 5.3 service 层骨架

```go
func (e *SysRole) Update(c *dto.SysRoleUpdateReq, cb *casbin.SyncedEnforcer) error {
    var err error
    tx := e.Orm
    if config.DatabaseConfig.Driver != "sqlite3" {
        tx = e.Orm.Begin()
        defer func() { if err != nil { tx.Rollback() } else { tx.Commit() } }()
    }

    // ① 第一句就是锁定读：锁在手上，后续一致性读才看得到等锁期间提交的绑定
    locked, err := LockRoleById(tx, c.GetId())
    if err != nil { return 角色不存在/锁定失败 }

    // ② 只有请求明确要求改变 is_staff 时才检查占用
    if c.IsStaff != nil && *c.IsStaff != locked.IsStaff {
        total, sysCnt, staffCnt, cerr := countRoleUsers(tx, locked.RoleId)
        if cerr != nil { return cerr }              // 失败关闭
        if total > 0 {
            return &RoleFlagLockedError{Total: total, System: sysCnt, Staff: staffCnt}
        }
    }

    // ③ 原有流程：Preload → Association 删除 → Generate → Save
    ...
}
```

`countRoleUsers` 抽自 `assertRoleUnused` 的计数段：

```go
// 按 user_type 分开计数只用于错误文案与留档，判定一律用 total。
func countRoleUsers(tx *gorm.DB, roleId int) (total, systemCnt, staffCnt int64, err error)
```

`assertRoleUnused` 改为调用它，行为不变（删除/停用仍按 total 判定）。

新增错误类型（与 `RoleInUseError` 并列，api 层据此返回 400）：

```go
type RoleFlagLockedError struct{ Total, System, Staff int64 }
// "该角色已被 3 个账号占用（系统用户 1、员工 2），不能修改「可作为员工角色」属性；
//  如确需调整，请先把这些账号换到其他角色"
```

### 5.4 `/sys-user` 侧的前置补齐（v3 范围 + 本版补漏）

- `Insert`：包事务 → `LockRoleById(c.RoleId)` → `IsStaff` 必须 0 → 建号。
- `Update`（系统用户路径）：事务内 `LockRoleById(最终角色)` → `IsStaff` 必须 0 → 更新。
- 员工本人路径：不碰角色行，不参与锁序（v3 已定）。

### 5.5 sqlite3 限制（明确不宣称）

`SysRole.Update` / `UpdateStatus` 对 `sqlite3` 走 `tx = e.Orm`，无事务、无行锁。生产是 MySQL，本方案的并发保证**只在 MySQL 的 InnoDB 行锁语义下成立**；sqlite 下只保证逻辑检查，不保证并发。此点写进注释，避免后来者误读。

---

## 6. 测试矩阵（T1-21 ~ T1-28，先红后绿）

| 编号 | 场景 | 红（`2f4efb0`） | 绿（修复后） |
| --- | --- | --- | --- |
| T1-21 | `recycler`（`is_staff=1`，被 `YG001` 占用）改 `is_staff=0` | **成功**，该角色从员工下拉消失，`YG001` 仍是员工 | 拒绝，`is_staff` 仍 1 |
| T1-22 | 两步链：建角色 R(`is_staff=0`) → 系统用户绑 R → 改 R `is_staff=1` | **整链成功**，幽灵账号成立 | 第③步拒绝，R 仍 0 |
| T1-23 | 未占用角色 `is_staff` 0→1 | 成功 | 成功（正向不误伤） |
| T1-24 | 未占用角色 `is_staff` 1→0 | 成功 | 成功 |
| T1-25 | 已占用角色**不传** `isStaff`，只改名称/菜单 | 成功但 `is_staff` 被静默清 0（隐患） | 成功且 `is_staff` 不变 |
| T1-26 | 并发：A 改 `is_staff`、B 绑用户，两种时序各跑一次 | 可双双成功，终态违规 | 必有一方失败；终态永不违规 |
| T1-27 | 三入口组合回归：`/sys-user` 建号绑 `is_staff=0` 角色 → `/role` 改 1 被拒 → `biz-staff` 下拉/建号不受影响 | 第②步成功 | 全链符合规则 |
| T1-28 | 软删用户不阻塞：软删唯一占用者后改 `is_staff` | 成功（当前无校验） | 成功（口径 = 有效账号） |

补充：

- T1-26 必须真的并发（两个连接、显式事务），不能用顺序调用冒充。判定方式：记录两方结果组合 + 终态 SQL 快照，断言"不存在 `user_type=1` 且 `is_staff=1` 的组合"。
- 每条都做**数据库终态断言**（`SELECT role_id, is_staff, need_station FROM sys_role WHERE role_id=?` 前后快照），不以 HTTP 响应代替。
- 不删减既有 T1-01 ~ T1-20。

---

## 7. 关闭标准增补（在原 12 条之外）

13. T1-21、T1-22 红轮在 `2f4efb0` 上复现（能改掉 `is_staff` / 能造出幽灵角色）。
14. T1-23、T1-24、T1-25 绿轮通过，证明未占用角色与"不提交"路径未被误伤。
15. T1-26 并发实跑通过（两连接），且终态无违规组合。
16. T1-27 三入口组合回归通过，`biz-staff` 锁序未破坏、无死锁。
17. 存量两条核查 SQL（`user_type=1 AND is_staff=1` / `user_type=2 AND is_staff=0`）在修复后重跑，均为 0。
18. `SysUser.Insert` 已包事务并加角色锁（本版补漏项），T1-18 绿轮仍通过。

---

## 8. 边界与明确不做的事

| 项 | 结论 |
| --- | --- |
| `PUT /role/:id` 停用（`UpdateStatus`） | 已有正确顺序与占用检查，**不动**（其自身"锁前快照读"的历史疑点已在代码注释中解释并已按正确顺序实现） |
| `need_station` 变更 | 不在 D-5 范围；继续由 api 层 `needStation=1 → isStaff=1` 约束 |
| `data_scope` 变更 | 不在 D-5 范围（已用指针保护，`UpdateDataScope` 独立接口只写两列） |
| `Remove` 批量只删第一条 | 既有独立问题，**不并入本轮** |
| `is_staff` / `need_station` 与分配的并发 | 本版已覆盖（同一把角色锁） |
| sqlite3 | 无事务无行锁，不宣称并发安全 |
| 前端改动 | **不需要**：表单本来就提交 `isStaff`（`sys-role/index.vue` `update: model => updateRole({...model})`），改指针后行为不变 |

---

## 9. 变更记录

| 版本 | 内容 | 结论 |
| --- | --- | --- |
| v1 | 初版入口清单与六条路径 | 作废 |
| v2 | L2 改为"目标记录类型检查" | 冻结（`5901756`） |
| v3 | 追加角色绑定（D-4）、DTO 存在性核查、存量 0 行、T1-16~T1-20、D-5 待裁定 | 冻结 |
| v4 | D-5 纳入同批；占用规则与并发锁协议；`IsStaff *int`；补 `SysUser.Insert` 事务缺口；T1-21~T1-28 | 当前候选，待代码授权 |
