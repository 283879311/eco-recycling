# P1-01 v2.1 补正交付报告

**总体状态：`REVIEW_BLOCKED`**（v2 编译缺陷已补正；补丁应用、路径集合、格式与空白检查通过；本环境无法满足 Go 1.27.1 构建门槛，因此不得记为 build PASS，也不得标记 P1-01 PASS。）

- 基线：`2f4efb03a71034a179d8211f91044aea4fcbe9a6`
- 补丁：`2026-12-06-p1-01-v2.1.patch`
- 补丁大小：53,346 B；1,489 行
- 补丁 SHA-256：`621ad5f8622401f343137f4d108cd651c9ef1df7ded4fd4a1c9f6471dc3b525d`
- 变更路径：10 条

## 1. v2 编译缺陷与本次修正

v2 的 `backend/app/admin/service/sys_role.go` 在 `SysRole.Update` 中将 `c.IsStaff` 当作 `*int` 使用，但基线 `backend/app/admin/service/dto/sys_role.go` 中 `SysRoleUpdateReq.IsStaff` 仍为 `int`。首版补丁曾将其改为 `*int` 并在 `Generate` 中增加 nil 判断；v2 生成完整差异时漏带该文件，导致四处编译错误。

v2.1 已将该文件纳入相对基线的完整补丁，修正内容为：

- `IsStaff int` → `IsStaff *int`，表达“未提交”与显式 0/1 的区别；
- `Generate` 仅在 `IsStaff != nil` 时写入 `model.IsStaff`，nil 时保留原模型值。

本次没有改动共享 `LockRoleById` 语义，也没有改变已冻结的其他业务边界。v2 的其余实现和测试内容原样保留。

## 2. 完整路径集合自检

**检查规则：补丁中的 `diff --git` 路径集合必须与最终工作副本相对基线的变更路径集合完全相等，不能只比较补丁已声明的路径。**

本次实际输出：

```text
patch_paths = 10
worktree_changed_paths = 10
PATH_SET_EQUAL = True
missing_from_patch = []
extra_in_patch = []
```

完整路径：

- `backend/app/admin/apis/sys_role.go`
- `backend/app/admin/apis/sys_user.go`
- `backend/app/admin/service/dto/sys_role.go`
- `backend/app/admin/service/dto/sys_role_update_test.go`
- `backend/app/admin/service/dto/sys_user.go`
- `backend/app/admin/service/dto/sys_user_update_test.go`
- `backend/app/admin/service/p1_01_b01_lock_order_test.go`
- `backend/app/admin/service/p1_01_role_guard_test.go`
- `backend/app/admin/service/sys_role.go`
- `backend/app/admin/service/sys_user.go`

## 3. 应用与静态检查

| 检查 | 结果 | 证据 |
|---|---|---|
| 在全新源码 ZIP 基线上 `git apply --check` | PASS | 无冲突 |
| 实际应用补丁 | PASS | 成功应用 |
| 补丁路径集合 = 应用后工作树变更路径集合 | PASS | 10 = 10，集合相等 |
| 10 个 Go 文件 `gofmt -l` | PASS | 无输出 |
| `git diff --check` | PASS | 无输出 |

## 4. 构建门状态

**`CGO_ENABLED=0 go build ./...`：BLOCKED，未能执行到编译阶段。**

本环境实际工具链为 Go 1.23.2。使用本地工具链并禁用 cgo 执行：

```text
CGO_ENABLED=0 GOTOOLCHAIN=local go build ./...
go: go.mod requires go >= 1.27.1 (running go 1.23.2; GOTOOLCHAIN=local)
```

尝试由 Go 自动下载仓库要求的工具链时，网络 DNS 不可用，无法访问 `proxy.golang.org`。此外，提供的源码 ZIP 不包含 `backend/config/db.sql`（该文件被项目 `go:embed` 引用），本环境也没有该文件的实际字节。因此没有用空文件、占位文件或修改 `go.mod` 的方式伪造构建成功。

用户主机已报告具备 Go 1.27.4 且有真实 `db.sql`；但本次执行环境无法调用该主机工具链或读取该主机文件。故第二项自检**没有通过**，状态必须保留 `BLOCKED`，不能把路径集合检查通过等同于完整交付门通过。

## 5. 测试与真实环境边界

以下均未执行：

- `go test`（含 DTO、service 和 MySQL 集成测试）；
- MySQL SQL 探针及 B-01 `PRELOCK_CODEPATH_WAIT`；
- N-3 HTTP、500-REDACT、500-LOG、个人中心真实路由；
- journald 核对；
- 服务部署、重启或数据库写入。

本次仅在 `/mnt/data` 下的隔离源码副本生成与验证补丁；未触碰用户主机、`main`、`audit`、运行服务或真实数据库。v2.1 修正补丁尚未获得构建和集成验收，整体仍为 `REVIEW_BLOCKED`。

## 6. 交付前结论

- v2 遗漏的 `dto/sys_role.go` 已补入；
- 完整差异路径集合自检已实施并通过；
- 补丁应用、格式与空白检查通过；
- **构建成功自检未通过（环境阻塞）**，因此本交付不是可宣称“构建通过”的 v2.1，也不授权跳过该门直接进入 MySQL/HTTP 全量验收。
