# N03-F15 — Node 执行状态精确读取

## 冻结任务与 Role

唯一 Function 是 **N03-F15 `EnforcementRepo.Get(scope)`**，来源 [#1540](https://github.com/wcyws/xui/issues/1540)，领域 [#715](https://github.com/wcyws/xui/issues/715)，持续主线 [#1403](https://github.com/wcyws/xui/issues/1403)。integrating PM `PM10-1540` 的原生 thread 是 `01a0e315-8597-7c22-a901-e386c39f924f`；直接上级 `SUPERVISOR` 的 thread 是 `01a0e2fe-a753-73a1-b7b2-2506245e005a`。唯一分支 `codex/pm10-n03-f15-enforcement-get`，原基线 `bd3911f09b16ac1792e919659d048d1a4859e47b`。#1541 的 STATUS 文档提交 `e9a17cde0a000690eded77648c777eaad363b0a1` 已实读，并随 main merge `766624e4fb7ea685c132644c1b1cfb4635b0e752` 快进集成；本分支 STATUS blob 为 `2de137fabc6dd1b4e61498d1f4396efc2f725125`。PM 从已提交的本合同分配唯一干净 detached Worker 工作树 `/work/xui/.worktrees/pm10-n03-f15-worker-1540`，实际冻结 HEAD、thread/turn 与配置回执见文末。

Worker 按 `docs/README.md` 唯一链，以本文件为 route；职责、模型、权限与并发只认 `docs/core/DELIVERY.md`。Worker 按 [DELIVERY](../../../core/DELIVERY.md#role-模型与-session-生命周期) 设置模型与 effort，权限为 `danger-full-access/never`，使用 `capi` 自有 HOME/CODEX_HOME/auth 与现有 App Server。本人消息箱 `WORKER-PM10-1540`，直接上级消息箱 `PM10-1540`；入口 `/work/xui/tools/role-mailbox/role-mailbox`，唯一 DB `/work/xui/.local/role-mailbox/state.sqlite3`。首次核原生独立 thread/非空 turn、实际模型/effort/权限、cwd/HEAD、自有环境和列表可见后 `report --kind status`。通信、文档回执、等待和收口按 `docs/core/CODEX_ROLE_WORKFLOW.md` 对应章节；不启动父 turn。不读、管理或等待 Zcode。

## 完整输入输出与直接依赖

已交 [N03-F16 provider](n03-f16-enforcement-upsert.md) 定义 `EnforcementState{Scope counters.TrafficScope{Type,ID}, Allowed bool, Reason string}`、`NewEnforcementRepo(callerOwnedMigratedNodeDB)` 和生产 Node v7 `enforcement_states`。`core.OpenStateDB(path)` → `core.MigrateStateDB(db)` 自动装配 v7；caller 持有已打开、已迁移的 `*sql.DB` 并管理生命周期。F16 的 `Upsert` 按原样 `(scope_type,scope_id)` 提交最近调用方报告的已执行结果；F15 只读这一条记录。`Type` 沿既有 `node/inbound/client/outbound`，`ID` 是稳定身份，含首尾空格时也原样读，不 trim、case-fold 或以 Xray email/tag 替换。

冻结公开接口为：

```go
func (r *EnforcementRepo) Get(scope counters.TrafficScope) (EnforcementState, error)
```

用现有 `r.db` 的一条参数化 `SELECT scope_type, scope_id, allowed, reason FROM enforcement_states WHERE scope_type = ? AND scope_id = ?` 和 `QueryRow(...).Scan(...)`，从行中重建完整 `EnforcementState`。成功返回最近**调用方报告**的原样 Scope/Allowed/Reason，并记录 `ENFORCEMENT_REPO_GET` 调试事件；读取不写库或改变时间、Counter、Policy、Core。缺行返回零 `EnforcementState` 加 `derrors.NotFound`，包裹 `sql.ErrNoRows`，使 `errors.Is(err, derrors.ErrNotFound)` 与 `errors.Is(err, sql.ErrNoRows)` 均成立。缺行不是 `Allowed=false` 记录，不补默认允许/阻断，不建行。非缺行的真实数据库/扫描失败返回零状态、`node.enforcement_repo_get_failed` DomainError，保留原始 cause；nil receiver/DB 依现有 F16/CounterRepo.Get 风格报明确依赖错误。错误上下文保留原样 `scope_type/scope_id`、`phase` 和 event，不吞错或返回部分状态。

当前 catalog 把 F15 caller 写为 `node modules through state interfaces`，尚无 production F15 caller。后继 N06-F05 仍负责真实动作和 F16 写入，Core 重建后必须重施加全部已知限制；F15 记录不能证明当前 Core 认证/限制已执行，也不能代替计划、策略或应用结果。F17 List、F05 执行、Core/maps 配对及 Apply/Agent 均不在本片，不造第二 truth、policyID、缓存、时间线、恢复或额外 schema。

## Worker 精确 allowlist 与最小证明

Worker 只编辑 `internal/node/state/enforcement/repository.go`、`internal/node/state/enforcement/repository_test.go` 和本 task 的实施证据；PM 独占 `docs/pm/PM10/README.md`、#1540/#715、唯一 PR 及两 catalog 的 **N03-F15 六个语义字段** `input/output/responsibility/state_contract/debug_event/test`。catalog 的 identity/name/owner/points/paths/calls/callers/edges 和其他 Function 行保持原值。不得改 migration、其他包、前片额外两测试路径、全局 STATUS、F16 既有含义、F17/F05 或删业务代码。确需越界先给 PM 精确路径、原因和影响；关键产品/ownership/未授权业务删除才由 PM→Supervisor 上报。无获准未完成债。

最小证明使用生产 `core.OpenStateDB` → `core.MigrateStateDB` → 真实 F16 `Upsert` → F15 `Get`。至少证明：同 scope 阻断后允许只读最新完整值；同 ID 不同 Type、同 Type 不同 ID 相互隔离，含首尾空格的 ID 原样；缺行以 NotFound/`sql.ErrNoRows` 区别合法 `Allowed=false`；关闭重开后仍读同值；读前后实际行、旧 Counter/Policy 或数据库变更计数不变。用独立真实 SQLite 故障场景使 SELECT 返回 driver 错误，`errors.As` 追到原 `*sqlite.Error` 且结果为零；不以 mock、手建 schema 或假返回代替生产路径。定向运行 `go test ./internal/node/state/enforcement -run '^TestEnforcementRepoGet' -count=1 -v`、`gofmt -l` 和 `git diff --check`，不扩全仓/覆盖率/专项。PM 在唯一 PR 固定产品 head 独立审阅实际 diff、生产迁移/调用链和上述证据后验收。

Worker 提交仅允许文件，用消息箱 `delivered` 返回精确 commit、路径、测试结果和未完成边界，并自然 final。PM 发布文档时立即告知 Supervisor 精确 commit/PR，也传给 Worker；Worker fetch/read/集成并回执实际 commit/blob，由 PM 核实。目录/索引跨 owner 只给精确交接，不越权编辑。

## 本轮实际 Reference 源码与取舍

| 来源及版本 | 实读文件 | 本片取舍 |
|---|---|---|
| 官方 Go `database/sql` 1.25.0 | `/usr/local/go/src/database/sql/sql.go:490-493,1838-1860,3485-3527` | `QueryRow` 将查询错误延迟到 `Scan`；无行是 `sql.ErrNoRows`。沿 XUI `CounterRepo.Get` 返回可识别缺行与零结果，保真实查询/扫描错误。 |
| `modernc.org/sqlite@v1.54.0`，现有 module cache | `conn.go:1096-1141,1324-1335`；`stmt.go:285-327,483-493`；`rows.go:85-115` | 实际 driver 经参数化 QueryContext/Rows.Next 返回 SQLite 错误；使用现有驱动及单次精确 SELECT，不加事务或额外驱动。 |
| `XTLS/Xray-core@5ca6f4b7d4dc20a881d4330e498892697627ec0c` | `app/proxyman/command/command.go:38-102`；`app/stats/command/command.go:30-60` | 修改运行认证用户和读取/清零 Stats 是独立 Core 操作；F15 只读 Node SQLite 的调用方报告，不将持久行当运行证明。 |
| `MHSanaei/3x-ui@2730e4d071ae7d05225d44930463fccfa89b630e` | `internal/web/service/inbound_disable.go:13-130`；`inbound_traffic.go:28-100`；`inbound_traffic_apply.go:29-100` | 观察 DB 变化与后续 runtime 维护分开；不复制其预写禁用、best-effort 重启、24 小时 freshness 或独立 inbound 额度。 |
| `cedar2025/Xboard@4f48e61a2cbc6db5338872b6bdb45ef954ec1256` | `app/Models/User.php:159-171`；`app/Services/ServerService.php:90-109` | 中心资格筛选与节点执行职责分离；不复制商业 plan、HTTP/WS 同步或让 F15 重算 B。 |

未复制外部代码。Reference manifest 的 pinned Xray/Xboard 与实读 commit 一致，3x-ui checkout HEAD 已核；官方 Go/driver 与 `go.mod` 版本已核。

## Worker 实施与 PM 验收

- 正式 Worker 原生 thread `01a0e31d-b6a5-74c0-bedb-dd39b8d3330a`、非空 turn `01a0e31e-7a58-7c82-b0d3-65d4e5354658`，实际 `gpt-6-sol/high`、完全访问/never、`capi` 自有 HOME/CODEX_HOME/auth、assigned cwd 和原生列表可见。启动时干净 detached HEAD `79fa252f1a42d06c5b599911b1b4e10236a7a4a2`，实读冻结 task/README/STATUS，blob 分别为 `e00fa02af33fc7d8ac4aa3bd604ad7f83f734c53` / `8b728a6617db040318847176d6847f161684faa9` / `2de137fabc6dd1b4e61498d1f4396efc2f725125`。收到 PM 的 README-only 发布 `5d2d6abd5384db3cb1b973a90ef27b687657ca99` 后 fetch/实读，在保留两处未提交实现文件下快进原 detached HEAD；README/task/STATUS blob 变为 `59971531a25b202b0f6ff69f07010d486658a6bd` / `e00fa02af33fc7d8ac4aa3bd604ad7f83f734c53` / `2de137fabc6dd1b4e61498d1f4396efc2f725125`，消息箱指令 `f15-readme-start-5d2d6abd` 已显式回执。
- `repository.go` 复用 F16 的 caller-owned DB、类型和 v7 表，用单条参数化 `QueryRow(...).Scan(...)` 从行中返回完整原样 `Scope/Allowed/Reason`。缺行返回零状态、`derrors.NotFound` 包 `sql.ErrNoRows`；依赖/SELECT 错误返回零状态和含原样 scope、event、phase、原 cause 的领域错误。成功仅记录读取调试事件，不改变 Core 或持久状态。
- 实际 Reference 复核与上表取舍一致：Go 1.25.0 `database/sql` 的 `QueryRow/Scan` 延迟错误与 `ErrNoRows`，`modernc.org/sqlite@v1.54.0` 的 `QueryContext/Rows.Next` 支持真实底层错误；pinned `Xray-core@5ca6f4b7` 的 AlterInbound/Stats、`3x-ui@2730e4d` 的持久变化及后续 runtime 操作、`Xboard@4f48e61` 的中心资格筛选均与本仓库只读报告边界分开。采用现有 CounterRepo.Get 错误风格；拒绝从持久行推断当前 Core 已执行、3x-ui 的预写禁用/freshness、Xboard 的商业 plan 或同步拓扑。未复制外部代码。
- `/usr/local/go/bin/go test ./internal/node/state/enforcement -run '^TestEnforcementRepoGet' -count=1 -v`：3 项 PASS、零 FAIL/SKIP。生产 `OpenStateDB→MigrateStateDB→F16 Upsert→F15 Get` 证明原样含空格 scope、阻断后允许的最近结果、不同 Type/ID 隔离、合法 false 与缺行区别、重开读回及读前后执行行/旧 Counter/Policy 不变。独立生产迁移库在真实已建表上诱发 SELECT 错，零状态且 `errors.As` 可见 `*sqlite.Error`；nil 依赖保结构化错误。`gofmt -l` 和 `git diff --check` 均无输出。

Worker 的实现/证据提交 `481d517e51a5ec0ff7fa7834636eedcd4fa0206c`，随后在原干净 detached 工作树 fetch/实读 PM 的 README-only `23a927e23e32759a98c64ce6d783fbd14f24b01f` 并合入，最终交付 HEAD `cd0e55e26885eb8632e388da6fe30fab9ad81cd9`。PM 核对其 README/task/STATUS blobs 为 `b0038e91cf8a9cb54dbdd5cf30f7501d38a747b3` / `0d3d5d292f833e5183d3ad7cdead631f9e6f86fb` / `2de137fabc6dd1b4e61498d1f4396efc2f725125`；两处 Go blob 与原实现提交一致。Worker 最新 turn 自然 `completed/error=null`，消息箱交付 #178 已由 PM 接受。

PM 在唯一 [PR #1543 固定产品 head 验收](https://github.com/wcyws/xui/pull/1543#issuecomment-5856487441) `cd0e55e26885eb8632e388da6fe30fab9ad81cd9` 独立审阅六条允许路径、两 catalog 仅 F15 六语义字段及生产读链；在 PM 工作树定向重跑 `TestEnforcementRepoGet` 三项 PASS、零 FAIL/SKIP，复核 `gofmt -l` 与 `git diff --check` 均空。完整证据和原始命令见该验收评论。合并、Issue 与资源终态在 [tracking #715](https://github.com/wcyws/xui/issues/715) 收口；F17 List、N06-F05 实际执行和当前 Core 状态仍属后继。
