# N03-F17 — Node 执行报告完整列表

## 冻结任务与直接依赖

唯一 Function 是 **N03-F17 `EnforcementRepo.List()`**：[Function #1546](https://github.com/wcyws/xui/issues/1546)、[PM10 tracking #715](https://github.com/wcyws/xui/issues/715)、[主线 #1403](https://github.com/wcyws/xui/issues/1403)。integrating PM 是 `PM10-1546`，直接上级 `SUPERVISOR`；唯一产品分支 `codex/pm10-n03-f17-enforcement-list`，assigned `/work/xui/.worktrees/pm10-n03-f17-1546`。启动基线 `43f1088363e7606a2e3a2562bf246d851b03ed25`；已实读全局 STATUS 文档 `200d5c39bcd2b4e81a0929d60b8bb804e056de6b` 并安全快进到 main `d6aceccc4bd0aa935b5876f14121aa2ae25292ff`，STATUS blob `d975da1008d8efd49d63d5fcfb163dc1c4eebb41`。正式 Worker 从包含本合同及此 STATUS 版本的干净提交 `da92bcaa198fb0c431852ec52ef456322345cb23` 以 detached 项目工作树启动；thread `01a0e33f-cb7c-70b2-b148-31d228670483`、非空 turn `01a0e340-7326-7920-a33d-8e59051e631f`，实际 Sol/high、danger-full-access/never、capi 与原生列表可见均核实。

直接 provider 是已交 [F16](n03-f16-enforcement-upsert.md) 的 `enforcement.NewEnforcementRepo(callerOwnedMigratedNodeDB)`、`EnforcementState{Scope:counters.TrafficScope{Type,ID},Allowed,Reason}`、生产 Node v7 `enforcement_states` 和 `Upsert`；[F15](n03-f15-enforcement-get.md) 已能精确读同一持久报告。调用方负责 `core.OpenStateDB`、`core.MigrateStateDB` 和 DB 生命周期。当前 `internal/node` 生产代码尚无 `EnforcementRepo` 调用方；catalog 的通用 actor 不是已接入的生产调用边，F17 也没有 active call edge。N06-F01 只生成计划，N06-F05 尚无实现；不得伪造消费或把记录当当前 Core 状态。

## 最小接口、读取与失败

```go
func (r *EnforcementRepo) List() ([]EnforcementState, error)
```

- 无业务参数，不筛选或分页。单次只读 `SELECT scope_type, scope_id, allowed, reason FROM enforcement_states ORDER BY scope_type ASC, scope_id ASC`，完整返回生产 v7 表所有 `node/inbound/client/outbound` 行。按复合键稳定升序；`Type`、`ID`、`Reason` 原样保留，`Allowed=false` 是合法结果，后一次 F16 Upsert 覆盖同 scope 后只返回最近报告。空表返回**非 nil 空切片**和 nil error。
- 与现有 `CounterRepo.List` 一致，使用 `Rows.Next/Scan/Err/Close`。真实 query、scan、iteration (`Rows.Err`) 或 close 错误均返回 **nil 列表**与保留原 cause 的领域错误，任何已扫描行不得作为部分成功。nil repository/DB 沿同包 Get/Upsert 的依赖错误风格处理。事件 `ENFORCEMENT_REPO_LIST`、失败码 `node.enforcement_repo_list_failed`；错误上下文含 `event` 与 `phase=dependencies|query|scan|rows|close`，无输入 scope 可编造。成功仅记录调试事件。扫描出错时关闭 rows，但优先返回原扫描错误。
- 只读 caller 最近报告的已完成动作，不查策略/计数/资格，不重新执行 Core，不改旧 counter、policy、执行报告或迁移，不建第二份真相。F05 后续必须在真实动作成功后决定写 F16；Core 重建后重施加全部当前限制，不能凭 List/记录相同跳过。

## Worker 精确 allowlist 与最小证明

唯一正式 Worker `WORKER-PM10-1546` 仅可新增/编辑 `internal/node/state/enforcement/list.go`、`internal/node/state/enforcement/list_test.go` 和本 task 的实施证据。PM 独占 `docs/pm/PM10/README.md`、两 catalog 的 F17 六个语义字段、Issue/tracking/唯一产品 PR、固定 head 独立验收、合并及 Worker 生命周期。无 schema/migration/core/trafficpolicy/F15/F16/F05/Apply/Agent/其他 Function 写权，不沿用 #1536 的旧测试授权，不删除业务、不增事务/缓存/policyID/恢复机制或过滤分页。发现必须越界时只报 PM，关键产品/ownership/未授权业务删除由 PM→Supervisor 处理；无获准未完成债。

Worker 的定向证明使用生产 `OpenStateDB→MigrateStateDB→F16 Upsert→F17 List`：先读空表；四种 scope、同 ID 不同 Type、含空格 ID/Reason、`false`、同 scope 最近覆盖与排序；关闭重开后相同结果；List 前后旧 Counter/Policy/执行行不变。用真实 SQLite 缺表查询错误，以及生产迁移库中实际损坏 `allowed` 列造成的扫描错误，验证 cause、phase 和扫描了先前行后仍返回 nil 列表；不为难以稳定诱发的 iteration/close 错误引入 mock/假 driver，按官方 `Rows.Err/Close` 语义和代码审查确认分支。运行本包 `^TestEnforcementRepoList`、`gofmt -l`、`git diff --check`；不做全仓/覆盖率专项。PM 在 Worker 固定产品 head 独立读差异、真实 DB 链并重跑本片最小命令，随后在唯一 PR 验收。

Worker 提交产品和本 task 实际实施/验证，用统一消息箱 `delivered` 返回精确 commit、路径、命令结果和剩余边界后自然 final。PM 发布的每个文档版本须即时给上级和 Worker 精确 commit/PR；Worker 在继续依赖工作前 fetch/read/集成并回执实际 commit/blob，由 PM 实核。Worker 不读、管理或等待 Zcode。

## 本轮实际 Reference 源码与取舍

| 来源及实核版本 | 已读源码 | 对 F17 的取舍 |
|---|---|---|
| 官方 Go `go1.25.0` | `/usr/local/go/src/database/sql/example_test.go:21-50`、`sql.go:1737-1756,3029-3148,3365-3404,3433-3470` | `Query` 给 `Rows`，`Next` 可能以错误结束，须看 `Rows.Err`；`Scan` 可把 SQLite 0/1 读成 bool，`Close` 可能有 driver 错。采用完整错误检查、无部分成功。 |
| `modernc.org/sqlite@v1.54.0`，本仓库 `go.mod` | module cache `conn.go:1096-1141`、`stmt.go:285-327,483-493`、`rows.go:85-115` | 现有 driver 查询、step 和 finalize/close 都可返回实际错误；沿用生产 driver，不造假 provider 或另一条 DB 路径。 |
| XUI 已交 `CounterRepo.List` | `internal/node/state/counters/list.go` | 沿用 caller-owned DB、非 nil 空结果、稳定排序、`Next/Scan/Err/Close` 与失败无部分结果；F17 没有 filter 输入，不复制其筛选。 |
| `XTLS/Xray-core@5ca6f4b7d4dc20a881d4330e498892697627ec0c` | `app/proxyman/command/command.go:38-102` | `AlterInbound` 才操作运行用户；只列 Node SQLite 报告不证明当前 Core。 |
| `MHSanaei/3x-ui@2730e4d071ae7d05225d44930463fccfa89b630e` | `internal/web/service/inbound_disable.go:13-130`、`inbound_traffic_apply.go:29-82` | 持久变化与 runtime 应用分开；不采用预写禁用、24 小时 freshness 或 best-effort 重启语义。 |
| `cedar2025/Xboard@4f48e61a2cbc6db5338872b6bdb45ef954ec1256` | `app/Models/User.php:159-171`、`app/Services/ServerService.php:90-110` | 中心资格筛选不等于 Node 执行列表；不在 F17 重算 B 或复制商业/传输流程。 |

上述外部源码未复制；`reference_manifest.yaml` 的 Xray/Xboard pin 与实际 checkout 一致，3x-ui 实际 HEAD 已核。

## 消息箱与实施证据

本人消息箱 `PM10-1546`，Worker `WORKER-PM10-1546`，直接上级 `SUPERVISOR`；统一入口 `/work/xui/tools/role-mailbox/role-mailbox`、唯一运行库 `/work/xui/.local/role-mailbox/state.sqlite3`。创建、回执、等待、验收和归档按 `docs/core/CODEX_ROLE_WORKFLOW.md`；Worker 首次报告真实 thread/非空 turn、[DELIVERY 指定的 Worker 模型与 effort](../../../core/DELIVERY.md#role-模型与-session-生命周期)、danger-full-access/never、自有 capi 环境、assigned cwd/HEAD 和列表可见性。PM 启动已实核 Sol/max/full/never；实际 `CODEX_HOME=/home/capi/.codex` 且认证在该目录 `auth.json`，指派中的 `/auth` 是上级确认的文字笔误，不换环境。

Worker 实施：仅新增 `internal/node/state/enforcement/list.go` 与 `list_test.go`。`List` 用生产 v7 表一次有序 SELECT，复用 F16 的 repo/类型；空表返回非 nil 切片，`query/scan/rows/close` 失败均返回 nil 且保留 cause，扫描错误时关闭 rows 并优先报告扫描原因。成功仅记录 debug 事件。无当前 Core 状态推断，也无生产 F17 caller 接线。

Worker 实核 Reference：Go `go1.25.0` 的 `database/sql/example_test.go:21-50` 与 `sql.go:1737-1756,3029-3148,3365-3404,3433-3470`；`modernc.org/sqlite@v1.54.0` 的 `conn.go:1096-1141`、`stmt.go:285-327,483-493`、`rows.go:85-115`；本仓 `counters/list.go`。外部 checkout 实核 Xray `5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `app/proxyman/command/command.go:38-102`、3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的 `inbound_disable.go:13-130`/`inbound_traffic_apply.go:29-82`、Xboard `4f48e61a2cbc6db5338872b6bdb45ef954ec1256` 的 `User.php:159-171`/`ServerService.php:90-110`。采用 Go/现有 repo 的完整 SQL 错误检查；外部执行与资格流程只用于确认持久报告不等于运行态，不复制代码或扩展 F17。

Worker 验证：`/usr/local/go/bin/go test ./internal/node/state/enforcement -run '^TestEnforcementRepoList' -count=1 -v`，4 PASS、0 FAIL/SKIP；`/usr/local/go/bin/gofmt -l` 两个新增 Go 文件与 `git diff --check` 均无输出。生产 `OpenStateDB→MigrateStateDB→Upsert→List` 证明非 nil 空表、四 scope、同 ID 不同 Type、空格原样、false、同 scope 最近覆盖和顺序，关闭重开读回，以及 List 前后旧 Counter/Policy/执行行不变。真实 SQLite 删除表产生 query 失败并保留 `sqlite.Error`；生产迁移库故意写坏第二行 `allowed` 产生 scan 失败，已读首行仍返回 nil 列表且保留 Go SQL bool 扫描原因。`Rows.Err/Close` 分支按上述官方 API 与源码检查；未造 mock/假 driver。

## 固定产品 head 与 PM 独立验收

Worker 已从冻结提交实读 task/README/STATUS blobs `ecfa8097144429c572fd775a61d85532ea5e6635` / `689964889347889f58bf27a8615bf9f07ec4ae2d` / `d975da1008d8efd49d63d5fcfb163dc1c4eebb41`。PM 的 README-only `4e0fb5aa97a457171ca8a73d9b104561205cf0f0` 发布后以消息箱通知；Worker fetch/read/安全快进回执，PM 现场核其 detached HEAD 与 task/README/STATUS blobs `ecfa8097144429c572fd775a61d85532ea5e6635` / `e8cc46b48c5993ab5074ac4506173797afac0937` / `d975da1008d8efd49d63d5fcfb163dc1c4eebb41`。Worker 仅提交两处新 Go 文件和本 task 的实施证据，固定产品 head `f3dc68b8d20e4dec95a1bde197e99c3df8562484`；原 turn 自然 `completed/error=null` 并留 final，消息箱 delivery #185 已由 PM 在[唯一 PR #1549 固定 head 验收](https://github.com/wcyws/xui/pull/1549#issuecomment-5856718523)后接受。结束后 PM 领域文档由 PM 收口，不唤醒已验收 Worker。

PM 在干净固定 `f3dc68b8d20e4dec95a1bde197e99c3df8562484` 用 `/usr/local/go/bin/go` 1.25.0 独立运行：

```sh
GOCACHE=/work/xui/.local/pm10-n03-f17-1546/gocache TMPDIR=/work/xui/.local/pm10-n03-f17-1546/tmp /usr/local/go/bin/go test -mod=readonly -count=1 -timeout=90s -v ./internal/node/state/enforcement -run '^TestEnforcementRepoList'
```

4 PASS、0 FAIL/SKIP、exit 0（package 0.085s）；实际生产 v7 DB 迁移→F16 Upsert→F17 List 验证前述完整行为，真实 SQLite query/scan 失败保原 cause 并丢弃部分列表。`gofmt -l` 与 `git diff --check origin/main HEAD` 无输出；唯一 PR 六条路径恰为两处 Go、本 task/PM10 README、两 catalog，534 行 CSV 仅 N03-F17 的 input/output/debug_event/test/responsibility/state_contract 改变；所有 ID/owner/points/paths/calls/callers/edges 不变，未改 schema/migration/core/trafficpolicy/F05/Apply/Agent。没有 F17 生产 caller；F05 仍须真实动作成功后报告，Core 重建后完整限制重施加。

Zcode 在派遣及收口 fresh 核查：四种公开 `zcode-ready`/`codex-review` OPEN Issue/PR 队列均空；#287/#288/#289/#292 仍 OPEN Reserve，本片无新 accepted Reference ID、相关稳定 UI DTO、PM16 asset brief 或 PM15 formatter/version 触发。结论 `none(quota 主线必需的持久报告读取前置不可投)`。合并 SHA、Issue/tracking、Worker 原生归档与精确资源回收的最终证据见 #1546/#715。
