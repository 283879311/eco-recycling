# 旧前缀 `/app/driver` 下线与站点积分字段删除

**总体状态：`IMPLEMENTED / VERIFIED`**（五层变更全部落地并通过运行时验证；另记 1 项低危窗口期缺陷 `N-1`、1 项接口语义瑕疵 `N-2`）

- 代码基线（父提交）：`34e796d`
- 本轮提交：`fef0583fab4fa874c0e91a198707567ec5f8f1ee`
- 变更规模：**66 个文件**（65 修改 + 1 删除），`+321 / −433`
- 忽略空白后的真实内容变更：**64 个文件**，`+251 / −363`

---

## 0. 前置决策与依据留痕

这是本次变更中最需要留痕的一点：**删掉兼容层的依据是「使用者本人确认」，不是流量数据。**

改动前的流量证据方向相反：

| 日期 | `GET /app/driver/*` 请求数 |
|---|---|
| 11-30 | 6 |
| 12-01 | 35 |
| 12-02 | 272 |
| 12-03 | 129 |
| 12-04 | 54 |
| 12-07 | 49 |
| 12-08 | 106 |
| 12-09 | 114 |
| **合计** | **765** |

最后一条为 12-09 22:30:05 的 `GET /app/driver/orders?page=1&pageSize=1`（工作台/订单页轮询特征）。仅凭日志只能得出「该前缀仍被使用」的结论；12-05、12-06 两日为 0，也不是连续 7 天。

因此：**删除判据由「新版发布覆盖 + 连续 7 天零请求」改判为「所有者确认旧版无真实使用者」**。后续若出现旧版用户报错，责任边界应回到这条决策上，而不是代码实现。

另一个有利条件：执行时 `biz_order` 表为 **0 行**（上一批测试数据已清理），列改名不存在存量数据风险，这是一次不可复制的窗口。

---

## 1. 变更分层

| 层 | 文件数 | 核心动作 |
|---|---|---|
| ① 路由 | 2 | 只挂 `/app/staff`；删后台 `driver-options` |
| ② JWT | 5 | payload 只写 `staffId`；删 4 处 `driverId` 兜底 |
| ③ 数据库 | 2（迁移，不入库） | `driver_id→staff_id`、索引改名、`DROP COLUMN points` |
| ④ 契约字段 | 6 | 删 `DriverId`/`DriverName` 与 5 处 `MarshalJSON` 双输出 |
| ⑤ 文案与资产 | 51 | 注释「司机」→「回收人员」、小程序旧前缀、死文件 |

### 1.1 路由（`backend/app/staff/router/staff_router.go`）

改动前：

```go
for _, prefix := range []string{"/app/driver", "/app/staff"} {
    registerStaffRoutes(r, mw, prefix)
}
```

改动后：

```go
registerStaffRoutes(r, mw, "/app/staff")
```

`registerStaffRoutes` 本身未改，只改调用点，因此两套前缀共用同一套中间件/限流的行为差异不存在了——只剩一套。

后台侧 `backend/app/biz/router/biz_router.go` 删除 `order.GET("/driver-options", ...)`，`staff-options` 保留在第 34 行。

### 1.2 JWT（5 个文件）

| 文件 | 改动 |
|---|---|
| `common/middleware/handler/staff_auth_handler.go` | `StaffPayloadFunc` 只写 `staffId`，不再双写 `driverId`；`StaffIdentityHandler` 删除 `driverId` 回退 |
| `app/staff/apis/base.go` | `getStaffId` 删除 `claims["driverId"]` 回退；`driverRoleKey`→`staffRoleKey`、`getDriverOperator`→`getStaffOperator` |
| `common/middleware/staff_approved.go` | `staffUserId` 删除 `driverId` 回退，保留 `staffId → jwt.IdentityKey` |
| `common/middleware/idempotent.go` | 幂等键中的 uid 来源改 `staffId`（见 N-1） |

**兼容性结论**：`getStaffId` 与 `staffUserId` 都保留了 `jwt.IdentityKey` 回退。`IdentityKey` 自双写之前就存在于 payload，因此 **12-09 之前签发的旧 token 仍能解析出用户 ID**，不会因本次改动整体失效。真正被删除的是「只认 `driverId` 的代码路径」，该路径已无调用方。

### 1.3 数据库（两个迁移，均在 `version-local/`，按仓库约定不入库）

**`1796300000000_rename_staff_id.go`**

- 幂等实现：先查 `information_schema.columns`，判断列名是 `driver_id` 还是 `staff_id`；已是新名则跳过
- `ALTER TABLE biz_order RENAME COLUMN driver_id TO staff_id`
- 索引 `idx_driver_status` → `idx_staff_status`（MySQL 8 对 `RENAME COLUMN` 自动改写索引引用，索引名需单独改）
- Down：反向改名
- 已执行：`1796300000000 @ 2026-12-10 00:28:06`

**`1796400000000_drop_community_points.go`**

- 幂等实现：`information_schema` 查到列才执行
- `ALTER TABLE biz_community DROP COLUMN points`
- Down：`ADD COLUMN points int NOT NULL DEFAULT 0`
- 已执行：`1796400000000 @ 2026-12-10 19:21:02`

核对结果：

```text
biz_order columns (staff_id|driver_id) : staff_id
columns like '%driver%'                : 0
indexes like '%driver%'                : 0
```

### 1.4 契约字段（6 个文件）

删除的兼容层：

- `app/biz/dto/admin_dto.go`：`AdminOrderItem.DriverId/DriverName`、`StaffOptionReq/StaffOption` 注释、`AdminOrderItem.MarshalJSON`、`TraceResp.MarshalJSON`、`WeightStat` 注释；SQL 别名 `column:driver_id`→`staff_id`、`driver_name`→`staff_name`；筛选参数 `form:"driverId" search:"...column:driver_id"`→`staffId`/`staff_id`
- `app/biz/models/biz_order.go`：`BizOrder.MarshalJSON` 双输出删除；GORM tag `column:staff_id;index:idx_staff_status`；常量注释
- `app/biz/dto/{order,clock,staff_dashboard,staff,wechat}_dto.go` + `models/biz_order_{load,settle}_record.go`：标识符与注释同步

`encoding/json` 在三个文件里因 `MarshalJSON` 删除而不再使用，已一并移除依赖，否则编译失败。

### 1.5 站点「积分」字段

| 层 | 位置 |
|---|---|
| 后台列表 | `web/src/views/biz/setting/community.vue` 删除「积分」列（原文在「编号」右侧） |
| 词条 | `web/src/lang/{zh-CN,en-US}/biz.ts` 删除 `setting.stationPoints` |
| 前端类型 | `web/src/api/bizSetting.ts` 删除 `CommunityItem.points`、`CommunityForm.points`（表单自 12-02 起已不提交） |
| 后端 | `models/biz_community.go` 删 `Points *int`；`dto/community_dto.go` 删 `Points` 与 `ToModel` 赋值 |
| 数据库 | 见 1.3 第二个迁移 |

删除前确认全表 30 条站点 `points` 均为 0，该字段从未参与计费、统计、抵扣。小程序零引用（其 `points` 均为「打卡点位数」，语义无关，未动）。

### 1.6 文案与资产（51 个文件）

- 后端 **40 个 `.go`、127 处**「司机」→「回收人员」，逐条确认只落在注释、struct tag 的 `comment:"…"`、swagger `@Param` 描述，**无字符串字面量**，无运行时影响
- `miniprogram/api/driver.js` 整文件删除（11 个页面已全切 `api/staff.js`，全仓零引用）
- 小程序 4 处 `staffName || driverName` 兜底去掉后半段；7 处注释旧前缀改 `/app/staff`
- `deploy/deploy.sh` 冒烟 URL 改 `/app/staff/login`
- `config/extend.go`、`cmd/api/{address,staff}.go` 等注释同步

**命名残留边界**：`common/database/driver.go`、`go-sql-driver/mysql`、`file_store.DriverType`、`config.ExtConfig.Driver`（`extend.driver.redis`）属数据库/存储驱动，与回收人员无关，未动。

---

## 2. 验证证据

以下为改动部署后的实测输出（非静态检查）。

| # | 检查 | 期望 | 实际 |
|---|---|---|---|
| 1 | `GET /app/driver/me`（带合法 staff JWT） | 404 | **404** |
| 2 | `GET /app/driver/orders`（无 JWT） | 404 | **404** |
| 3 | `GET /app/staff/me`（带 staff JWT） | 200 | **200** |
| 4 | `GET /app/staff/orders` | 200 | **200** |
| 5 | `GET /api/v1/biz-order/staff-options` | 200 | **200** |
| 6 | `GET /api/v1/biz-order/driver-options` | 非 200 | **500**（见 N-2） |
| 7 | 订单列表响应中 `"driverId"`/`"driverName"` 出现次数 | 0 | **0** |
| 8 | 站点列表响应中 `"points"` 出现次数 | 0 | **0** |
| 9 | 全库 `columns/indexes like '%driver%'` | 空 | **0 / 0** |
| 10 | 站点表总行数（删列前后） | 30 不变 | **30** |
| 11 | 后台 `/#/biz/order`、`/#/biz/stat`、`/#/biz/staff`、`/#/biz/setting` | 正常、无原始 key、无 JS 异常 | **符合** |

写路径回归（站点接口）：

```text
POST   /api/v1/biz-community                     → 200（新建探针站点）
PUT    /api/v1/biz-community/{id}  body 带 points:99 → 200，points 被忽略
DELETE /api/v1/biz-community  {ids:[...]}        → 200
探针站点已物理清除，站点表恢复 30 行
```

订单写路径回归（列改名后）：

```text
POST   /api/v1/biz-order (staffId=117)  → 建单成功，staffId 正确落库
GET    /api/v1/biz-order?staffId=117    → 筛选命中
DELETE /api/v1/biz-order?ids=…          → 删除成功，biz_order / biz_record_goods 归零
```

构建：后端 `CGO_ENABLED=0 go build` 通过、`gofmt -l` 无输出；前端 `vite build`（`NAPI_RS_FORCE_WASI=1`）通过；服务重启后 `active`，`journalctl` 无 error/panic。

---

## 3. 影响分析

| 对象 | 影响 | 严重度 |
|---|---|---|
| 旧版小程序（`/app/driver`） | 所有请求 **404**，无降级提示 | 已确认无真实使用者 |
| 12-09 前签发的 token | `getStaffId`/`staffUserId` 走 `IdentityKey` 回退，可正常识别；**幂等键受影响**（N-1） | 低 |
| 旧后台缓存页面 | `driverId`/`driverName` 字段消失，若页面未刷新会读到 `undefined` | 低（刷新即恢复） |
| 小程序 | 需重新编译，旧编译产物若写死旧前缀会 404 | 需操作 |
| 站点积分 | 无使用者，零损失 | 无 |

---

## 4. 本轮新发现

### N-1（低危，窗口期）`idempotent.go` 未保留 `IdentityKey` 回退

`common/middleware/idempotent.go`（改动后约 32-34 行）取 uid 的方式是：

```go
claims := jwt.ExtractClaims(c)
staffId := claims["staffId"]
rk := keyPrefix + "idem:" + toString(staffId) + ":" + key
```

`toString(nil)` 返回 `"0"`。对于 **12-09 双写之前签发、尚未过期的 token**（`staffId` claim 不存在），幂等键前缀退化为 `idem:0:`，与其它同类用户共享同一槽位。

- 受影响接口仅两个：`POST /app/staff/load`、`POST /app/staff/orders/:id/settle`（`staff_router.go` 约 90 行挂载）
- 实际碰撞概率极低：客户端 key 为 `wx-<base36 时间戳>-<12 位随机 hex>`，跨用户同 key 需时间戳与随机串同时相同
- 同一用户重复点击不受影响（其 `staffId` 与 `IdentityKey` 一致或同为缺失，槽位稳定）
- 窗口自然关闭：旧 token 有效期 7 天，最迟 **2026-12-15** 全部过期

建议（可选）：把 `staffId` 取值改为与 `staffUserId` 同构的「`staffId` → `IdentityKey`」回退，一次性消除该窗口。本轮未改，因为会扩大改动面且窗口即将自然关闭。

### N-2（瑕疵）`driver-options` 现在返回 500 而非 404

删除路由后，请求落进 `biz-order` 分组的 `/:id` 路由，`strconv.ParseInt: parsing "driver-options": invalid syntax` → body `code:500`。

- 不影响正确性：不返回任何业务数据
- 影响可观测性：若旧后台页面仍调用，会在日志里留下 500，容易被误判为服务异常
- 若要更干净，可在分组内显式 `order.GET("/driver-options", 404 handler)` 或调整 `/:id` 的顺序/正则约束。本轮未做

### N-3（记录纠正）此前对「纯行尾噪声文件」的判断有误

变更前曾判断 `models/biz_staff_station.go`、`service/community_service_test.go` 是「CRLF→LF 行尾变化」。本轮复核 diff 后确认实际是 **gofmt 对齐空白**：

- `biz_staff_station.go`：struct tag 从单空格对齐变为双空格（`int` → `int `），语义不变
- `community_service_test.go`：`cases` 匿名结构体字段名缩进修正

两者在 `git diff -w` 下均消失，属纯格式；`file` 检测显示两者改前改后都是 LF（非 CRLF）。

唯一的 CRLF→LF 文件是 `backend/app/biz/models/biz_community.go`（改前 CRLF，改后 LF），因此该文件在 diff 中呈整文件重写，真实内容变更为 `+2 / −4`（删 `Points` 字段与其注释、改一处「司机」）。

---

## 5. 回滚

| 层 | 方式 |
|---|---|
| 二进制 | `backend/go-admin.bak-pre-purge-20261210`（91.5 MB，本轮变更前） |
| 源码 | `_backup_driver_purge_20261210/backend_src.tar.gz`、`web_src.tar.gz`、`miniprogram_src.tar.gz` |
| 表结构 | `_backup_driver_purge_20261210/full_schema.sql`、`biz_order_schema.sql` |
| 列改名 | 迁移 Down 或手工 `RENAME COLUMN staff_id TO driver_id` + 索引名回改 |
| 积分列 | 迁移 Down 或 `ALTER TABLE biz_community ADD COLUMN points int NOT NULL DEFAULT 0` |
| 站点数据 | `_backup_community_points_20261210/biz_community_data.sql`（30 行，`--complete-insert`） |

注意：回滚二进制**必须同时回滚数据库列名**，否则旧二进制查 `driver_id` 会全表报错；两者顺序建议为「先改列名 → 再换二进制」，中间不可留长窗口。

---

## 6. 不入库清单（换机部署必须单独拷贝）

| 文件 | 说明 |
|---|---|
| `backend/cmd/migrate/migration/version-local/1796300000000_rename_staff_id.go` | 列改名 |
| `backend/cmd/migrate/migration/version-local/1796400000000_drop_community_points.go` | 删积分列 |
| `backend/cmd/migrate/migration/version-local/1796220000000_staff_options_api.go` | 上一批：`staff-options` 接口与 Casbin 授权 |
| `backend/config/settings.yml` | 真身，含运行配置 |

`version-local/` 被 `backend/.gitignore` 排除，仓库中只保留 `doc.go`。新建库按新代码建表不受影响；**老库重建**若缺这两个迁移，会保留 `driver_id` / `points` 旧列。

---

## 7. 可复现性说明

- 路由 404、`staff-options` 200、响应字段缺失（第 2 节 #1-#8）可用任意合法 JWT 在 `main` 分支上复现。
- 数据库列/索引状态（#9）、迁移版本（`sys_migration`）、`points` 行数（#10）取自服务器运行时环境，**外部审查者无法仅凭本仓库独立验证**。
- 第 0 节的流量数字来自服务器 `journalctl` 历史，同理不可外部复现；此处仅用于说明决策依据发生过反转。
- 本报告不写入任何凭据、连接串、地址与密钥。
