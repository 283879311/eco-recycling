# eco-recycling 代码审查报告

**审查对象**：`283879311/eco-recycling` @ `2f4efb03a71034a179d8211f91044aea4fcbe9a6`（1197 文件）
**审查方式**：只读。未修改仓库、未建 PR、未重启服务。
**审查日期**：2026-12-05

## 0. 方法与证据来源

与纯静态阅读不同，本次审查具备四类运行时证据：

1. 源码（服务器工作区 `2f4efb0`，`git status` 清洁）
2. 真实数据库（MySQL 8.0.45，`sys_role` / `casbin_rule` / `biz_*` 实表）
3. 框架源码（`go-admin-core/v2@v2.11.0`，用于核实 `response.Error` 与 config source 语义）
4. GitHub API（分支保护状态、公开文件树）

**分级定义**

| 级别 | 含义 |
|---|---|
| `P0` | 越权、数据损坏、认证绕过 |
| `P1` | 功能不可用、保护机制可绕过、内部信息泄露 |
| `P2` | 性能、可维护性、一致性隐患 |
| `P3` | 工程整洁度 |
| `PASS` | 有证据证明符合要求，不应为"统一风格"而改 |
| `NOT_VERIFIED` | 证据不足，需实跑 |

---

## 1. 总体判定

**架构方向正确，工程纪律高于同类项目，但不能给整体 PASS。**

正面证据：105 个测试文件；5 个 service 共 11 处显式事务；打卡链路 4 处 `SELECT ... FOR UPDATE`；API 层几乎不直连数据库；司机端三层中间件分离清晰。

未通过原因：3 个 P1 —— 角色可建但零权限（功能死路）、停用保护可绕过、内部错误大面积透出。

**本次未发现 P0 级问题**：未发现认证绕过、跨租户越权或数据损坏路径。`staffUserScope` 的 `default` 分支返回 `1=0` 而非放行，司机端三层中间件分离，这两处堵住了最常见的越权形态。

| 维度 | 判定 |
|---|---|
| 模块分层 | PASS |
| 事务与并发 | PASS（角色锁另有 8 个用例支撑） |
| 权限模型完整性 | **FAIL**（P1-01、P1-02） |
| 错误处理 | **FAIL**（P1-03） |
| 查询效率与错误检查 | **FAIL**（P2-01） |
| 前端封装 | PASS（P3-01 除外） |
| 工程化 | 部分通过（P2-04、P3-02） |

---

## 2. 对 ChatGPT 报告的核实

| 它的结论 | 核实结果 | 说明 |
|---|---|---|
| P1 `admin_api.go:38` 透出 `err.Error()` | **成立，但低估规模** | 全库 **180 处**，非"多次"。其中 `app/admin/**` 约 100 处是上游 go-admin 原生写法（含 `sys_user.go` 13 处、`sys_role.go` 12 处），属"继承的债"；`app/biz/**` + `app/driver/**` 约 30 处是本项目新增。 |
| P2 `order_service.go` N+1 + 错误被忽略 | **成立，且它低估了严重性** | 不只是性能：`Find(&goods)` 与 `First(&o)` 的返回值被完全丢弃，查询失败时接口仍返回 200，货物清单静默为空。 |
| P2 `ON DUPLICATE KEY UPDATE` 影响多库兼容 | **成立，但性质是文档缺失** | 项目实际只跑 MySQL 8.0.45。这是**合理的技术选型**，问题是没在文档/配置中声明限定。 |
| P2 DTO 目录与官方不一致 | **成立，但不是"违反规范"** | 真相更具体：仓库内**三种风格并存**。上游模块 `admin`/`other`/`jobs` 用 `service/dto`；本项目新增的 `biz`/`driver`/`address` 用 `dto/`。是内部不一致，不是违规。 |
| P2 main 分支缺保护 | **成立** | GitHub API 返回无 `protected` 字段。 |
| "biz 独立于 admin 合理" | **成立** | 认同，见 PASS-01。 |
| "复杂业务用 Service 正确" | **成立** | 认同，见 PASS-02。 |
| "混合 Actions 与自定义 Service 正确" | **成立** | `community` 走 `actions.Create` 泛型，`staff`/`order` 走自定义 API，是官方两种模式的正确搭配。 |

**它没看到的问题**（本次新增）：P1-01 站长角色零权限、P1-02 角色停用保护可绕过、P2-05 幂等降级、P3-01 源码目录混入 11 个备份文件。

---

## 3. 问题清单

### P1-01 · 站长角色可被创建，但零权限，属功能死路

- **证据**：`sys_role` 实表 `station_chief` = `is_staff=1, need_station=1, status=2`，因此会出现在 `GET /api/v1/biz-staff/role-options`（筛选条件正是 `is_staff=1 AND status='2'`）。而 `casbin_rule` 中该角色 **`p` 策略数量为 0**（只有 `station_admin` 38 条、`admin` 7 条）。
- **实际行为**：管理员可以创建站长账号、绑定站点、把账号发给对方；对方登录后访问任何 `/api/v1/biz-*` 接口都会被 `AuthCheckRole()` 拒绝。
- **为什么不合理**：系统对外呈现"支持站长"，实际是建完即废。比不提供更糟——使用者会以为是故障。
- **建议（二选一，不能维持现状）**：
  - A. 补齐站长的 Casbin 策略与菜单，让角色真正可用；
  - B. 在 `role-options` 与前端下拉中排除 `station_chief`，等策略就绪再开放。
- **需迁移**：选 A 需 `casbin_rule` + `sys_role_menu` 数据；选 B 无。
- **需补测试**：`role-options` 的返回集合断言。

> 此前业务侧已裁定"不为让接口返回 200 而加策略"。本报告尊重该裁定，但审查结论是：**若维持零策略，则不应允许创建该角色**，否则用户侧必然产生"配了不能用"的工单。

### P1-02 · `PUT /api/v1/role/:id` 可绕过"有员工禁止停用"

- **证据**：`app/admin/service/dto/sys_role.go:42` 的 `SysRoleUpdateReq` 含 `Status` 字段；`app/admin/service/sys_role.go:204` 的 `Update()` 流程是 `First` → `Generate` → `Save`，**没有调用 `assertRoleUnused`，也没有 `LockRoleById`**。该函数仅在 `Remove`（:287）与 `UpdateStatus`（:389）中被调用。
- **实际行为**：前端角色编辑弹框里的"状态"单选走这条路径。对一个有 50 名员工的角色提交 `status=1`（禁用），会成功。
- **后果**：这些员工下次登录即被中间件拦下，而管理员在员工列表里看不出任何异常原因——这正是 `staff_service.go` 注释里描述并被专门防护的场景。
- **建议**：`Update()` 中若 `Status` 由 `2` 变为 `1`，走与 `UpdateStatus` 相同的 `LockRoleById` + `assertRoleUnused`，并且"先检查、后读行"（避免 RR 下 read view 提前建立导致 COUNT 漏数）。
- **需迁移**：无。
- **需补测试**：`Update` 携带 `status=1` 且角色有员工时应被拒绝。

### P1-03 · 内部错误详情透出客户端（180 处）

- **证据**：`grep "e.Error(500" | grep "err.Error()"` = 180 处。`common/apis/api.go:118` → 框架 `response.Error`，其中 `if err != nil { res.SetMsg(err.Error()) }`，随后 `if msg != "" { res.SetMsg(msg) }`。
- **关键机制**：框架本身**已带 `SetTraceID`**，所以"用 requestId 追踪"这条建议框架已内置，不需要额外实现。真正的问题是把 `err.Error()` 当作 `msg` 传入，导致 SQL 错误、表名、字段名原样返回。
- **分布**：`app/other/apis/tools/gen.go` 40、`sys_user.go` 13、`sys_role.go` 12、`community_api.go` 11、`admin_api.go` 11、`staff_api.go` 9…… 其中 admin 系为上游遗传。
- **建议**：优先处理 `app/biz/**` 与 `app/driver/**`（公网可达的司机端最需要）；admin 系可随重构逐步收敛。统一改为固定文案（如"数据操作失败"），错误原文仅落日志。
- **需迁移**：无。
- **需补测试**：断言 500 响应体不含 `sql:`、表名、`Error 1xxx` 等特征。

### P2-01 · 作业单查询 N+1 且查询错误被吞

- **位置**：`app/biz/service/order_service.go`
  - `GetDetail` :143–149 —— 循环内 `s.db.Where(...).Find(&goods)`，**返回的 error 未接收**
  - `CheckRecords` :195–203 —— 循环内查 goods、再循环查 `biz_order.source`，**两处 error 均未接收**
- **量级**：`CheckRecords` 每页上限 100 条，最坏 1 + 100 + 100 ≈ 201 次往返。
- **数据完整性影响**：DB 抖动时货物清单为空但 HTTP 200，前端展示为"该点位无货物"，无任何提示。
- **建议**：
  1. 先取全部 `record_id`，用 `WHERE record_id IN ?` 一次取回，内存按 `record_id` 分组；
  2. `source` 通过已有的 `JOIN biz_order o` 一并 SELECT，去掉二次查询；
  3. 每个查询都检查 error 并向上返回；
  4. 为详情接口加"查询次数"断言测试（GORM 的 callback 计数或 sqlmock）。
- **需迁移**：无。
- **需补测试**：查询计数测试 + 注入 DB 错误时接口应返回 5xx 而非 200。

### P2-02 · 单 MySQL 依赖未在文档声明

- **位置**：`order_service.go:29` 的 `INSERT ... ON DUPLICATE KEY UPDATE`。
- **判定**：**技术选型合理，不是缺陷**。项目只需 MySQL 8.0.45。
- **问题**：仓库根无 README，配置模板也不写限定，后来者会按 GoAdmin "支持四种数据库"的前提去尝试切换，然后踩空。
- **建议**：README 或 `settings.example.yml` 顶部注明"本项目仅支持 MySQL 8.0+，业务代码使用 MySQL 方言"。

### P2-03 · DTO 三种风格并存

| 模块 | DTO 位置 | 来源 |
|---|---|---|
| `admin` / `other` / `jobs` | `service/dto/` | 上游规范 |
| `biz` / `driver` / `address` | `dto/` | 本项目新增 |

- **判定**：非违规。官方 `standard-module.md` 本身标注为 Beta，`service/dto` 只是示例布局。
- **风险**：新人不知道新模块该放哪；代码生成器的路径约定也可能对不上。
- **建议**：**先定规范再重构**，不要为了目录整齐立即搬迁（会污染 diff、增加回归面）。若定 `service/dto`，按模块分批迁移并保持包名不变。

### P2-04 · main 分支无保护

- **证据**：GitHub API `branches/main` 无 `protected` 字段。
- **建议**：至少开启两项：禁止直推、要求 CI（`go.yml`）通过。`go.yml` 自带 mysql:8/redis/postgres 服务容器并注入 `GO_ADMIN_TEST_MYSQL_DSN`，具备作为门禁的条件。

### P2-05 · 幂等在 Redis 故障时降级放行

- **位置**：`common/middleware/idempotent.go:37-41`。`SetNX` 出错时直接 `c.Next()`，注释写明"可用性优先，方案降级路径"。
- **风险**：Redis 不可用期间，重复提交的打卡请求会各自执行，可能造成重复记账。
- **建议**：确认数据库层存在业务唯一约束兜底（如 `(order_id, point_seq)` 唯一索引）；若无，应在降级时打 WARN 并纳入监控，而不是静默放行。
- **状态**：唯一约束是否存在**未核实**，列为 NOT_VERIFIED。

### P3-01 · 源码目录混入备份文件

- `web/src/api/` 下有 **11 个 `.bak-*`**（`bizOrder.ts.bak-20261203-0735`、`bizSetting.ts.bak-20261202` 等）。被 `.gitignore` 挡住未进仓库，但目录本身很脏，IDE 索引与全量搜索都会被污染。
- `app/driver/service/` 是空目录（Git 不保留，公开仓库里已无此目录）。

### P3-02 · 仓库无 README

- public 仓库首页无说明，外部读者（含 AI 审核工具）缺少技术栈、目录、启动方式的入口。

---

## 4. PASS 清单（有证据，不要为了"统一风格"改）

| ID | 项 | 证据 |
|---|---|---|
| PASS-01 | 模块划分合理 | `app/{admin,biz,driver,address,jobs,other}` 职责清晰，业务未污染 admin |
| PASS-02 | Service 不依赖 `gin.Context` | 全模块仅 4 处命中，均为 DTO 的 `Bind(ctx)`（上游标准模式）；`admin_service.go:21` 有显式注释约束 |
| PASS-03 | 混合使用 Actions 与自定义 Service | `community` 用 `actions.Create/Update/Delete`，`staff`/`order` 用专用 API |
| PASS-04 | API 层不直连数据库 | `app/biz/apis/` 0 处；`app/driver/apis/` 仅 `dict_api.go:38` 一处货物分类下拉，可接受 |
| PASS-05 | 司机端权限分层 | `/app/driver` 三层：仅 JWT（看自己审核状态）→ JWT+审核通过 → +现场作业角色 |
| PASS-06 | 员工数据范围覆盖完整 | `staffUserScope` 被 7 处调用，覆盖列表/详情/改/状态/审核/单删/批删；`default` 分支返回 `1=0` 而非放行 |
| PASS-07 | 角色并发保护 | `LockRoleById` 按主键 `FOR UPDATE`，`staff_role_lock_test.go` 8 个用例；建号/删除双向先手均覆盖 |
| PASS-08 | 微信建号审核状态 | 事务内 `Create` 后紧跟 `Update("audit_status", 0)`，绕开 GORM `default:1` 零值剔除 |
| PASS-09 | 打卡并发 | `clock_service.go` 4 处 `SELECT ... FOR UPDATE`（Load 3 处、Settle 1 处） |
| PASS-10 | 前端请求封装 | `utils/request` 统一 `axios.create({ baseURL: VUE_APP_BASE_API })` |
| PASS-11 | 错误响应自带 traceID | 框架 `response.Error` 已 `SetTraceID`，无需另造 |
| PASS-12 | CI 具备门禁能力 | `go.yml` 自带 mysql/redis/postgres 服务容器并注入测试 DSN |

---

## 5. 已修复项（避免重复劳动）

以下问题在本项目历史中已修复并有测试支撑，审查未发现回退：

1. **dataScope 编辑放大**：`SysRoleUpdateReq.DataScope` 为 `*string`，`nil` 不覆盖；不再兜底 `"1"`。
2. **`UpdateStatus` read view 顺序**：读行移到 `assertRoleUnused` 之后，避免 RR 下 COUNT 复用旧快照。
3. **`lockRecyclerRole` 锁后复核**：补 `role_key/is_staff/status` 三项校验。
4. **员工角色分配锁**：`lockAssignableRole` 先解析 id 再按主键加锁，锁后复核。
5. **微信注册审核状态**：见 PASS-08。

---

## 6. NOT_VERIFIED（需实跑才能定论）

| 项 | 原因 |
|---|---|
| CI 是否真的全绿 | `go.yml` 会在 `push master` 触发，当前分支为 `main`，尚未产生运行记录 |
| 迁移脚本在空库上的完整执行 | 30 个版本脚本靠版本表跳过，未在空库验证 |
| 幂等的 DB 唯一约束兜底 | P2-05 的前提未核实 |
| 小程序真机链路 | 需 HTTPS 域名，未验证 |
| 前端 e2e / Playwright | 未运行 |

---

## 7. 建议修复顺序

1. **P1-01**（站长角色）——产品决策优先，要么补策略，要么在 UI 隐藏
2. **P1-02**（角色停用绕过）——改动集中在 `SysRole.Update`，风险可控，须补测试
3. **P2-01**（N+1 + 错误吞掉）——数据完整性问题，改完补查询计数测试
4. **P1-03**（错误透出）——先做 `biz`/`driver` 30 处，admin 系随后
5. **P2-04 / P3-02**（分支保护、README）——零代码风险，可立即做
6. **P2-02 / P2-03 / P2-05 / P3-01**——写入规范，排期处理

---

## 8. 审查范围声明

本报告覆盖：架构分层、权限模型、数据范围、事务并发、查询效率、错误处理、前后端封装、工程化状态。

未覆盖（需专项）：订单金额计算正确性、前端页面级交互、小程序 UI、渗透测试级别的安全验证。
