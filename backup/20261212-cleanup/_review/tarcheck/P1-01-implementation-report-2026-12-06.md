# P1-01 实施记录（源码包基线 `2f4efb0`）

**状态：`PENDING`；代码审查结论：`REVIEW_BLOCKED`**  
**实施基线：** `2f4efb03a71034a179d8211f91044aea4fcbe9a6`  
**输入源码包 SHA-256：** `69d8bd01c847d7b6799fee9652e775c5676dc86bddba1f6a5431e04ea9d8a2b4`

> 本记录对应首版实施快照。该版本仅供公开审阅，不得直接应用、合并或部署。审查发现 `SysUser.Update` 的事务首读与冻结的锁序/read-view 要求冲突；错误响应描述也已在本记录中纠正。

## 1. 本轮边界

- 仅在收到的源码归档副本上修改，不访问用户主机。
- 未连接真实 MySQL、API 服务、微信或 ThingsBoard。
- 未执行真实数据写入、部署、重启或设备操作。
- 未修改 `main`，未创建或推送实施分支/提交。
- N-1（`staff_no` 空串唯一索引冲突）未纳入本轮修复。
- `station_chief` 角色定义及 Casbin policy 未修改。

## 2. 代码变更概述（待复核，不代表符合性通过）

| 文件 | 变更 |
|---|---|
| `backend/app/admin/service/sys_user.go` | `/sys-user` Insert 改为事务内锁目标角色；Update 按用户类型分流，员工本人白名单更新；系统用户角色变更增加目标角色检查。**但 Update 事务先执行普通 `First(&snapshot)`，再锁角色和用户，与冻结要求不符。** |
| `backend/app/admin/apis/sys_user.go` | 将用户类型/角色规则错误传给 `e.Error(http.StatusBadRequest, ...)`。这只是传入业务错误码 400；按项目既有响应约定，应断言 HTTP 200 + body `code:400`，不能描述为 HTTP 状态码 400。 |
| `backend/app/admin/service/dto/sys_role.go` | `SysRoleUpdateReq.IsStaff` 改为 `*int`；`nil` 保留原值，显式 `0`/`1` 生效。 |
| `backend/app/admin/apis/sys_role.go` | Update 无条件读取当前角色；`IsStaff=nil` 时使用数据库值校验。 |
| `backend/app/admin/service/sys_role.go` | MySQL 路径先 `LockRoleById`，再统计 `deleted_at=0` 的占用账号；存在有效占用时禁止翻转 `is_staff`。 |
| `backend/app/admin/service/dto/sys_role_update_test.go` | 新增 DTO 单元测试：nil 保留、显式 0、显式 1。 |
| `backend/app/admin/service/p1_01_role_guard_test.go` | 新增真实 MySQL 集成测试；未设置 `GO_ADMIN_TEST_MYSQL_DSN` 时 Skip。 |

## 3. 阻塞审查发现

### B-01：`SysUser.Update` 事务首读不是锁定读

当前代码在 `e.Orm.Transaction` 内先执行：

```go
var snapshot models.SysUser
if err := tx.Scopes(actions.Permission(snapshot.TableName(), p)).First(&snapshot, c.GetId()).Error; err != nil {
    return err
}
```

该语句是普通一致性读。之后才调用 `LockRoleById` 和对用户行执行 `FOR UPDATE`。在 MySQL `REPEATABLE-READ` 下，这会提前建立事务 read view；不能视为满足“事务第一条读为锁定读”的冻结要求。更重要的是，当前设计要求角色锁在用户锁之前，不能简单改成先锁用户行再锁角色来规避普通读。必须重新设计缺少 `RoleId` 时的目标角色解析与锁定流程，并验证锁序。

**结论：P1-01 关键锁序/read-view 约束未通过，当前补丁不得应用。**

### B-02：错误响应语义记录不准确

代码调用 `e.Error(http.StatusBadRequest, ...)`，参数值为 400。按本项目 `e.Error` 的响应约定，绿轮应检查 HTTP 200 与响应体 `code:400`，而不是断言 HTTP 状态码 400。原先“映射为 HTTP 400”的文字已更正；此处不要求改变项目既有响应协议。

## 4. 本地静态验证记录

| 检查 | 结果 |
|---|---|
| `gofmt -d`（7 个变更文件） | 无格式差异（首版实施记录） |
| 补丁可应用性 | `git apply --check` 成功（首版实施记录） |
| 补丁应用复核 | 7 个变更文件逐字节一致（首版实施记录） |
| 修改后源码 ZIP 完整性 | ZIP CRC 检查通过；无 `.git` 目录 |
| Go 测试/构建 | `NOT_COVERED`；未成功执行 |
| 设计符合性 | `REVIEW_BLOCKED`；见 B-01/B-02 |

Go 测试阻塞的直接原因：执行环境 Go `1.23.2`，源码声明 `go 1.27.1`；自动下载工具链时网络/DNS 不可达。用户已说明真实开发主机为 Go `1.27.4`，应在该主机重新运行编译和测试；本记录不把用户主机的能力当作本轮已执行证据。

## 5. 尚未覆盖，不能判 PASS

- `T1-16/T1-17/T1-18` API 级红绿回归及最终 DB 值核对。
- `T1-14` 员工个人中心真实路由、CasbinExclude 路径回归。
- `T1-21/T1-22` 完整 API 链路回归。
- `T1-23/T1-24/T1-25` 未占用角色翻转、nil 不修改、其他字段正常更新。
- `T1-26` 双连接真实并发两种时序；需现读事务隔离级别并记录 SQL/时序。
- `T1-28` 软删除唯一占用者后允许翻转、仍有其他有效占用者时拒绝。
- 微信自动建号四项行为回归。
- 全量 Go build/test、真实 MySQL 集成测试。
- 用户主机上的新分支应用与真实环境绿轮。

`data_locks` 权限限制、`Innodb_row_lock_current_waits` 等并发证据要求保持原计划；本轮没有尝试提升数据库权限，也没有用替代证据宣称等价覆盖。

## 6. 首版交付物 SHA-256

- 输入源码 ZIP：`69d8bd01c847d7b6799fee9652e775c5676dc86bddba1f6a5431e04ea9d8a2b4`
- 修改后源码 ZIP：`e033ffa57826cb8555433748b8a594a0c07a101413d2996b25debf3402e86eb2`
- 补丁：`6c05359af100e337c2036592137ace2ace9830a21a703cd0c88a21b676082e95`

本首版补丁仅用于审查问题定位。修订版应从输入基线 `2f4efb0` 重新生成，并重新计算全部哈希。
