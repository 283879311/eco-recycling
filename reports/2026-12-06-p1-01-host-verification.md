# P1-01 首版补丁：主机侧独立核验（第 1 轮）

**结论：`REVIEW_BLOCKED` 维持，但理由与首版记录不完全相同。**
**输入：** `audit` @ `e3e5938`；材料包 `5dedab67…`；补丁 `6c05359a…`；代码基线 `2f4efb0`
**核验环境：** 主机工作副本 @ `2f4efb0`、Go 1.27.4、MySQL 8.0.45、`REPEATABLE-READ`
**边界：** 未改 `main`、未建实施分支、未部署、未改服务与数据库数据（测试残留已核对为 0）

---

## 1 校验链

本报告的所有条目均在主机上重新执行，不引用他方结论。

| 项 | 结果 |
|---|---|
| `refs/heads/main` | `2f4efb0`，与冻结基线一致 |
| `refs/heads/audit` | `e3e5938` |
| `audit` 历史形态 | 纯追加：`98103a6`（红轮）仍是祖先，无 force push、无重写 |
| 材料包 SHA-256 | `5dedab67…2f51c278`，与声明一致 |
| 材料包内容 | 2 个文件：`p1-01-implementation.patch` 23433 B、`P1-01-implementation-report-2026-12-06.md` 5590 B |
| 补丁 SHA-256 | `6c05359a…6b082e95`，与声明一致 |
| 5 份历史报告 | 仅行尾由 LF 变为 CRLF（`LF=CRLF` 逐行相等），`diff --strip-trailing-cr` 全部 SAME，语义未被改写 |
| 修改后源码 ZIP `e033ffa5…` | **`NOT_VERIFIED`**：未公开，无法独立核验 |

行尾变化不影响内容判定，但它使已冻结文件的字节数与当时的交付记录不符。建议后续新增文件时不要重写既有文件，避免「证据被改过」的解释成本。

## 2 编译与测试（本轮实测，替换首版的 `NOT_COVERED`）

在一个**丢弃式 git worktree**（`2f4efb0` 的独立检出，非分支、非工作区）中应用补丁后执行：

| 检查 | 结果 |
|---|---|
| `git apply --check` | PASS |
| `git apply` 后变更 | 5 改 + 2 新增，与材料清单一致 |
| `gofmt -l`（7 个文件） | 空 |
| `CGO_ENABLED=0 go build` | 成功，95,761,269 B |
| `service/dto` 单测（3 个子用例） | PASS |
| `service` 包集成测试（6 条，真实 MySQL） | **6/6 PASS**，0.539 s |
| 测试前后数据库快照 | `sys_user` 8 行 / `sys_role` 5 行，完全一致；`p101_*` 残留 0 |

因此首版把 `Go build / go test` 记为 `NOT_COVERED` 的原因（工具链不足）在本链路不存在——`go.mod` 要求 `go 1.27.1`，主机为 `go 1.27.4`，无 `toolchain` 指令。

**但这不等于绿轮。** 本轮只跑了补丁自带的 6 条测试，`T1-01~T1-28`、并发双时序、微信建号四项均未执行。

## 3 B-01 复核

### 3.1 实际 SQL 序列（探针实测，非源码推断）

系统用户走 `PUT /sys-user` 改昵称，事务内语句顺序：

```
1  SELECT * FROM sys_user WHERE user_id = ? AND deleted_at = 0 LIMIT 1               -- 普通一致性读
2  SELECT * FROM sys_role WHERE role_id = ? AND deleted_at = 0 LIMIT 1 FOR UPDATE     -- 角色锁
3  SELECT * FROM sys_user WHERE user_id = ? AND deleted_at = 0 LIMIT 1 FOR UPDATE      -- 用户行锁
4  UPDATE sys_user SET ... WHERE user_id = ?
```

员工本人路径（`c.RoleId` 未变）为：普通读 → 用户行锁 → map 白名单 `UPDATE`，无角色锁，符合「不写 `role_id` 就不需要角色锁」。

### 3.2 判定

| 维度 | 结论 |
|---|---|
| 是否违反冻结规则「事务第一条读必须是锁定读」 | **是**（第 1 条是普通一致性读） |
| 是否可通过该 read view 绕过 `is_staff` 守卫 | **否** |

不构成旁路的依据：该事务在普通读之后**没有任何一致性读**（无 `COUNT`）。用于安全判定的值全部来自锁定读——角色属性取自第 2 条（`FOR UPDATE`，不看 read view），被改行取自第 3 条（`FOR UPDATE`），分流依据是 `model.UserType` 而不是 `snapshot.UserType`。`snapshot` 只用于「要不要锁角色」与「要不要判并发变更」。

### 3.3 但仍必须改，两个理由

1. **规则一致性是可维护性的前提。** 现在没有 `COUNT`，不代表以后没有；一旦有人在锁后加一次一致性读，就会静默继承那个陈旧的 read view——这正是 `UpdateStatus` 当初踩过的坑。冻结规则的意义是让这条路径**结构上**不可能出错，而不是这一次碰巧没出错。
2. **这个预读本身是多余的。** 需要锁哪个角色，请求已经给了（`c.RoleId`），不需要先读库才知道。

### 3.4 替代设计：删除预读，而不是把预读换成锁定读

- `c.RoleId > 0` → 事务**第一条语句**就是 `LockRoleById(tx, c.RoleId)`，随后锁用户行；
- `c.RoleId <= 0` → 本次不写 `role_id`，**不锁角色**，首条即用户行锁（无角色写入就不会与 `role → user` 形成环）；
- 分流依据改为**锁定行**的 `model.UserType`；
- 员工分支要求 `c.RoleId == 0 || c.RoleId == model.RoleId`；
- 系统分支要求 `lockedRole != nil && lockedRole.RoleId == c.RoleId && lockedRole.IsStaff == 0`。

这样既满足「首读即锁定读」，也满足 `role → user`，且不再需要任何「快照变了请重试」的判断。

### 3.5 一个必须避免的误伤

`is_staff != 0 → 拒绝`这条如果放在**拿到角色锁的当下**执行，会打死员工本人：个人中心提交的是整表单（`userForm: { ...this.user }`），其中带着自己的 `roleId`，而员工角色本就 `is_staff=1`。

所以该拒绝只能发生在**确认目标是系统用户之后**。首版正是靠 `snapshot.UserType == System` 才没踩到，改成 3.4 的方案时必须把这条判定一起搬到系统分支里。

## 4 B-02 复核：代码无缺陷，仅描述有误

`e.Error` 最终走 `response.Error`，实现为 `AbortWithStatusJSON(http.StatusOK, res)`——**HTTP 状态恒为 200**，业务码写在响应体 `code` 字段。所以 `e.Error(http.StatusBadRequest, …)` 的写法本身正确，绿轮断言也确实应读 body `code=400`。此条按「文档已订正」关闭，不需要改代码。

## 5 本轮新发现

### N-2（必修）员工白名单 map 无条件覆盖，会清空未提交字段

白名单更新用的是 `map[string]interface{}`，四个键无条件写：`nick_name / phone / email / sex`。真实 MySQL 复现：

```
请求：{nickName: "only-nick"}          // 未带 phone / email / sex
结果：nick="only-nick" phone="" email="" sex=""
```

这与会话里反复确认的「不能仅依赖前端总是提交全部字段」直接冲突。修法：只把**请求实际提供**的字段放进 map（或读原值回填）。对应新增用例 `T1-14k`：员工只提交昵称，`phone/email/sex` 必须保持原值。

### N-3（必修）`/sys-user` Insert 缺 `roleId` 被归为 500

`LockRoleById` 对 `roleId <= 0` 返回普通 `error`（「角色标识无效」），不是 `gorm.ErrRecordNotFound`，调用方只把后者映射为 `SysUserRuleError`，于是这条请求落到 `e.Error(500, …)`，响应体 `code=500`。属请求错误，应为 400。静态确认，运行时在绿轮复核。

### N-4（记录）存量系统用户绑员工角色时会被全面拒写

若某系统用户当前绑定 `is_staff=1` 角色，`candidateRoleId` 回落到该角色 → `role.IsStaff != 0` → 连改昵称都拒。当前存量为 0 行；且管理员可在同一接口一次改到合法角色，能自愈。仅需在文档写明，不阻塞。

### N-5（记录）系统用户分支仍走 struct `Updates`

实测 SET 子句含 `created_at`、`audit_status`、`staff_no`、`username`（零值跳过规则所致）。这是既有行为，本次未被扩大，也不是本次引入。真正的白名单语义只落在员工分支。

### N-6（记录）`RoleInUseError` 文案变更外溢

`Error()` 文案改为「仍被 N 个有效账号占用」，该类型同时被 `Remove`、`UpdateStatus` 使用，提示语随之变化。断言只看 `code`，不受影响；但对外提示的措辞变化应知情。

## 6 对 v2 补丁的要求

1. B-01 按 §3.4 重写，且按 §3.5 放置 `is_staff` 判定位置。
2. N-2 修：部分字段请求不得清空未提交列。
3. N-3 修：`roleId` 缺失归 400。
4. N-4 / N-5 / N-6 只需在实施记录中写明，不改代码。
5. 重新计算补丁与源码包哈希；`T1-01~T1-20` 不得因新增用例而删减。

## 7 主机状态与未覆盖项

- `main` 仍 `2f4efb0`，工作区 0 改动；丢弃式 worktree 已删除并 `prune`；运行中的二进制仍是修复前版本，服务 `active`，8000/18000 健康检查 200。
- 数据库已回到核验前状态（8 / 5 行），探针与测试残留 0。
- `NOT_COVERED`：`performance_schema.data_locks`（应用账号 1142 拒绝，按约定不申请权限）；**修改后源码 ZIP 的独立核验**（未公开）。
- `NOT_RUN`：`T1-01~T1-28`、`T1-26` 双时序并发、微信自动建号四项回归——均属绿轮，待 v2 补丁。

---

## 8 勘误（发布后自查，撤回 §1 中一项判断）

§1 表内「5 份历史报告：仅行尾由 LF 变为 CRLF」**判断错误，撤回**。

**原因：** 我方在 Windows 侧 clone 时 `core.autocrlf=true`，是**检出阶段**把 LF 转成了 CRLF（`7611 → 7763` B），仓库内存储的 blob 从未改变。把本地检出产物当成了远端存储事实。

**实测证据（仓库内文件 vs 本人最初上传原件）：**

| 文件 | 仓库内 bytes | 仓库内 sha256 | 原件 sha256 | 结论 |
|---|---|---|---|---|
| `reports/2026-12-06-p1-01-red-round.md` | 7611 | `ec8e581c…c6ca` | `ec8e581c…c6ca` | 一致 |
| `reports/2026-12-05-p1-01-entry-review-v5.md` | 9950 | `0147396e…9bd2` | `0147396e…9bd2` | 一致 |
| `reports/2026-12-05-eco-recycling.md` | 14521 | `79f95dc4…0d86` | `79f95dc4…0d86` | 一致 |

**更正结论：** `audit` 分支上 5 份历史报告与最初上传字节**完全相同**，不存在「证据被改写」，也不存在「冻结文件被重写」。§1 该项应记为 `PASS：字节级一致`。

本报告其余结论（§2 编译与测试、§3 B-01、§4 B-02、§5 N-2/N-3）不依赖行尾判定，不受影响；§1 中「建议后续不要重写既有文件」一句同样作废。

勘误以追加方式发布，不回写已发布内容——与「不覆盖冻结版本」的规则一致。
