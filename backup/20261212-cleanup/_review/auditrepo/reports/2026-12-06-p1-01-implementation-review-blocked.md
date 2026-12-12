# P1-01 首版实施交付审查记录

**状态：PENDING；审查结论：REVIEW_BLOCKED**  
**代码基线：** 2f4efb03a71034a179d8211f91044aea4fcbe9a6  
**记录日期：** 2026-12-06

> 本页记录首版实施快照，只供公开审阅与问题定位。当前补丁不得直接应用、合并或部署。

## 1. 交付物校验值

| 交付物 | SHA-256 |
|---|---|
| 输入源码 ZIP | 69d8bd01c847d7b6799fee9652e775c5676dc86bddba1f6a5431e04ea9d8a2b4 |
| 修改后源码 ZIP | e033ffa57826cb8555433748b8a594a0c07a101413d2996b25debf3402e86eb2 |
| 首版补丁 | 6c05359af100e337c2036592137ace2ace9830a21a703cd0c88a21b676082e95 |

本分支公开提供补丁文本与本审查记录。修改后源码 ZIP 为二进制归档，本次 GitHub 文件写入通道仅支持 UTF-8 文本，未将 ZIP 伪装成文本文件上传；其 SHA-256 已列于上表。

## 2. 阻塞项

### B-01：SysUser.Update 事务首读不是锁定读

首版实现的事务先执行普通一致性读：

    var snapshot models.SysUser
    if err := tx.Scopes(actions.Permission(snapshot.TableName(), p)).
        First(&snapshot, c.GetId()).Error; err != nil {
        return err
    }

随后才锁目标角色、锁用户行。该普通读可能在 MySQL REPEATABLE-READ 下提前建立事务 read view，不符合冻结要求“事务第一条读必须是锁定读”。不能简单改成先锁用户再锁角色，因为这又违反 role → user 锁序。必须重新设计缺少 RoleId 时目标角色解析与锁定流程，并验证实际 SQL/时序。

**结论：锁序/read-view 关键约束未通过，补丁不可应用。**

### B-02：错误响应说明曾不准确

代码传入 e.Error(http.StatusBadRequest, ...)，参数值为 400。按项目既有约定，绿轮断言应为 HTTP 200 + 响应体 code:400，不能将其描述为 HTTP 状态码 400。不得为配合补丁而改变既有响应协议。

## 3. 首版实现范围摘要

首版修改涉及 7 个文件：
- backend/app/admin/apis/sys_role.go
- backend/app/admin/apis/sys_user.go
- backend/app/admin/service/dto/sys_role.go
- backend/app/admin/service/dto/sys_role_update_test.go
- backend/app/admin/service/p1_01_role_guard_test.go
- backend/app/admin/service/sys_role.go
- backend/app/admin/service/sys_user.go

首版尝试实现 /sys-user Insert 事务与目标角色锁、员工本人资料白名单、系统用户角色限制、IsStaff *int 语义，以及角色占用时禁止翻转 is_staff。这些仅是代码变更摘要，不代表完整设计验收通过。

## 4. 验证状态

| 项目 | 状态 |
|---|---|
| 输入源码 ZIP SHA-256 | 与交付值一致 |
| 首版补丁 SHA-256 | 与交付值一致 |
| 修改后源码 ZIP SHA-256 | 与交付值一致 |
| 首版补丁 git apply --check | 首版记录为 PASS |
| 首版 7 文件应用后逐字节复核 | 首版记录为 PASS |
| Go build / go test | NOT_COVERED（本轮执行环境工具链不足） |
| 设计符合性 | REVIEW_BLOCKED（B-01、B-02） |
| 真实 MySQL/API 绿轮 | NOT_RUN |

用户已说明真实主机为 Go 1.27.4；这不是本轮已执行构建/测试的证据。真实环境测试须由用户主机完成并保留输出。

## 5. 明确边界

- 未修改 main，未部署，未操作真实数据库或服务。
- 未创建实施分支。
- N-1（staff_no 空串唯一索引冲突）继续独立立项。
- T1-14、T1-16/17/18、T1-21/22、T1-23/24/25、T1-26、T1-28 与微信自动建号四项回归均未在本轮真实环境验证。
- 并发证据仍须按冻结要求现读隔离级别、记录事务时序和 SQL；无权限读取的 data_locks 仍标记 NOT_COVERED，不以替代证据宣称等价。

修订版必须从基线 2f4efb0 重新生成，并重新计算 ZIP、补丁和报告的哈希。

## 6. GitHub 审阅入口

- 本审阅记录：reports/2026-12-06-p1-01-implementation-review-blocked.md
- 审阅材料包：artifacts/p1-01-review-artifacts.tar.gz（包含首版 patch 与修订后的实施记录）
- 材料包 SHA-256：5dedab671daae6c667fef9f9ec872eac3903f7e6f348a9ed6b374dc12f51c278
- Git blob SHA：0ed246526bd5657b27302edc1f23d5d646798dad

材料包二进制已按 Base64 写入 Git blob，并以本地 git hash-object 与 GitHub 返回的 blob SHA 比对一致。修改后源码 ZIP 未包含在材料包中；其 SHA-256 在第 1 节列明。
