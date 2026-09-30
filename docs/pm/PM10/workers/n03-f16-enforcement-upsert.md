# N03-F16 — Node 执行状态持久写入

## 冻结任务与 Role

唯一 Function 为 **N03-F16 `EnforcementRepo.Upsert(state)`**。来源 [#1536](https://github.com/wcyws/xui/issues/1536)，领域 [#715](https://github.com/wcyws/xui/issues/715)，持续主线 [#1403](https://github.com/wcyws/xui/issues/1403)。integrating PM 为 `PM10-1536`（thread `01a0e302-b536-7461-b170-cd2bae26a7e4`），直接上级是 `SUPERVISOR`；唯一产品分支 `codex/pm10-n03-f16-enforcement-upsert`，原基线 `1e1340792322f886364baedd7456dd6b65c31b87`。全局 STATUS `a605275522764612ab0d893aa17f9f4b5df06660` 已实读并随 main `70a8eb5116a375340f4207093e41334d8b69a647` 快进集成，本分支 STATUS blob 为 `11f021912fb0dabcfc14860697912b3b3ed6e145`。

本 task 的最小合同从 `44bd4122337d4bfd582ca9ae2d612b6f1cfc36e1` 发布至唯一 [draft PR #1539](https://github.com/wcyws/xui/pull/1539)。唯一正式 Worker 标识 `WORKER-PM10-1536`，由 PM 从本 task 和 README 已提交的冻结 HEAD 分配独立 `/work/xui/.worktrees/pm10-n03-f16-worker-1536`，使用干净 detached HEAD 返回提交，不另建产品分支/PR。实际 thread/turn、冻结 SHA 与回执启动后补记。Worker 按 `docs/README.md` 唯一链和本 task 作为 route 启动；正式职责/模型/权限只认 `docs/core/DELIVERY.md`。Worker 按 [DELIVERY](../../../core/DELIVERY.md#role-模型与-session-生命周期) 设置模型与 effort，权限为 `danger-full-access/never`，使用 capi 自有 HOME/CODEX_HOME/auth 与现有 App Server，不换用户/daemon/模型。

## 完整输入输出与直接依赖

已交 N06-F01 只产生 `quota.EnforcementPlan` 判定、稳定 NodeID/ClientID/InboundID 和 final Core 目标，不含 UUID/Flow，不代表 Core 已执行。后继 N06-F05 才调用 F06/F07/F08/F09/F10 执行动作、在 Core 重建后重施加全部限制并向 F16 报告实际完成的一个 scope 结果。F15 Get/F17 List 是另两个未实现的读取 Function；本片测试可直接 SQL 读表，不借机实施它们。Node 的 `counters.TrafficScope` 已有 `Type/ID`，scope type 沿既有 Node counter 的 `node/inbound/client/outbound` 命名，ID 必须原样保存，不 trim/case-fold、不以 Xray tag/email 代替稳定 ID。F16 不检查 F01、策略、Counter、Core 或 runtime，也不做额度/资格判定。

在 `internal/node/state/enforcement/repository.go` 冻结最小公开 API：

```go
type EnforcementState struct {
    Scope   counters.TrafficScope
    Allowed bool
    Reason  string
}
type EnforcementRepo struct { /* caller-owned *sql.DB */ }
func NewEnforcementRepo(db *sql.DB) *EnforcementRepo
func (r *EnforcementRepo) Upsert(state EnforcementState) error
```

`Allowed` 与 `Reason` 是 caller 报告的最近**已执行**允许/阻断结果，仓库不从 `quota.Decision` 自行转换或校验 Core。成功返回仅证明该报告在 Node SQLite 提交；并非当前运行 Core 认证/限制已确认。F05 必须在目标动作成功后决定具体 scope 和写入；动作失败不得把目标计划写成已执行。即使记录存在，Core 重建后仍须重施加，不能以相同记录跳过。`Reason` 原样替换，不额外制造状态、policyID、第二 truth、时间线、缓存、回滚或恢复机制。

## Schema、错误与最小实现

只在 `migrations/node/traffic/migrations.go` 的 `Definitions()` 尾部追加 **Node migration v7** `create_enforcement_states`，表 `enforcement_states(scope_type TEXT, scope_id TEXT, allowed INTEGER, reason TEXT)`；复合主键 `(scope_type,scope_id)`，四种已有 scope type 的 CHECK 和 `allowed IN (0,1)` CHECK，列均 NOT NULL。保持既有 v2/v3/v5 traffic 与 v1/v4/v6 core/slot 历史定义和现存 counter/policy 数据；`internal/node/state/core.MigrateStateDB` 已自动 append traffic `Definitions()` 并排序，无须改 PM01 装配路径。Repository 接收 caller 已打开、已生产迁移的 `*sql.DB`，不拥有开关库/迁移。一个参数化 `INSERT ... ON CONFLICT(scope_type,scope_id) DO UPDATE` 仅替换 `allowed/reason`；不需要额外事务、读前查或第二表。

错误使用本领域 `CodeEnforcementRepoUpsertFailed = "node.enforcement_repo_upsert_failed"` 与 `ENFORCEMENT_REPO_UPSERT`，保留 `scope_type/scope_id` 和 `phase`；nil receiver/DB 给明确依赖错误，真实 `Exec` 失败保底层 cause（`errors.As/Is` 可追溯），成功以该 event 调试记录。不得吞错误、改 ID 或把失败落成允许/阻断。无需状态内容的理论性校验；SQLite schema 已守住 scope type/布尔值。

## Worker 精确 allowlist 与证明

Worker 仅可编辑 `internal/node/state/enforcement/repository.go`、`internal/node/state/enforcement/repository_test.go`、`migrations/node/traffic/migrations.go` 和本 task 文件中的实施证据。PM 独占 README、两 catalog、Issue/tracking、唯一 PR、固定 head 独立验收/合并及生命周期。不得改 `internal/node/state/core`、其他 Node/Controller/PM 路径、全局 STATUS、旧 migration、F15/F17/F05、policy/Counter/Core/Apply/Agent 或删除既有业务。需跨路径先给 PM 精确原因；关键产品/ownership/未授权业务删除由 PM→Supervisor 上报。无获准未完成债。

集成时的精确补充授权只给 PM：在唯一 PR #1539 内机械更新 `internal/node/state/core/migrate_test.go` 和 `internal/node/state/trafficpolicy/repository_test.go` 因新增 v7 直接失效的版本、迁移记录、表清单、定义数量及断言信息；保留既有历史升级、失败回滚/重试和数据保持验证。PM01 对 Core 的永久 ownership 不变，Worker 原 allowlist 不变；不改 Core/trafficpolicy 生产代码、旧 migration 或其他测试行为。授权和产品 head 上复现的具体失败见 [#1536 精确路径说明](https://github.com/wcyws/xui/issues/1536#issuecomment-5856252257)。

最小验证用生产 `core.OpenStateDB(path)` → `core.MigrateStateDB(db)` 自动取得 v7 → 真实 `NewEnforcementRepo(db).Upsert`。写入同 scope 阻断再允许并替换 Reason，另一个同 ID 不同 type 和另一个 ID 均不受影响，含首尾空格的稳定 ID 原样保留。关闭并重开真实 SQLite 后以直接 SQL 查询三行与 schema migration；不实施 F15/F17。通过既有真实 CounterRepo 和 trafficpolicy Repository 种入并读回旧 counter/collection policy，证明 F16 和重复 `MigrateStateDB` 不改它们。用生产表的 scope CHECK 触发真实 SQLite constraint 写失败，`errors.As` 见到底层 driver cause，旧已提交行不变。Worker 运行本包 `^TestEnforcementRepoUpsert` 定向测试、`gofmt -l` 与 `git diff --check`，不做全仓/覆盖率/专项。

Worker 提交产品与本 task 的实际实施、Reference 复核、验证命令/结果，用统一消息箱 `delivered` 返回 commit、路径和剩余边界。PM 在唯一 PR 固定 head 独立读 diff/生产迁移装配/真实数据流并跑本片最小证明后验收；Node 状态记录不计 F05 或当前 Core 已限制。文档一经发布由 PM 立即通知 Supervisor，并把精确 task/README/STATUS commit 给 Worker；Worker fetch/read/集成后回执版本，PM 实核 HEAD/blob，不能只凭通知。

## 本轮实际 Reference 源码与取舍

| Repository / commit | 已读文件 | 采用 / 拒绝 |
|---|---|---|
| `XTLS/Xray-core@5ca6f4b7d4dc20a881d4330e498892697627ec0c` | `app/proxyman/command/command.go:38-102`；`app/stats/command/command.go:30-60` | `AlterInbound` 才改运行认证用户，Stats 可读也可 reset；F16 只存 caller 报告，不调用 Core/Stats 或把落库当作运行证明。 |
| `MHSanaei/3x-ui@2730e4d071ae7d05225d44930463fccfa89b630e` | `internal/web/service/inbound_disable.go:13-130`、`inbound_traffic.go:28-100`、`inbound_traffic_apply.go:29-100` | 观察其 DB 状态改变与后续 runtime 操作分开；本片保留“持久结果与 Core 结果不同”的边界，不照搬其预先禁用记录、best-effort 重启、独立 inbound 额度或 24 小时 freshness 解禁。 |
| `cedar2025/Xboard@4f48e61a2cbc6db5338872b6bdb45ef954ec1256` | `app/Models/User.php:159-171`、`app/Services/ServerService.php:90-109` | 中心筛资格而节点执行是不同职责；不复制商业 plan、HTTP/WS 拓扑或在 F16 本地重算 B。 |
| `modernc.org/sqlite@v1.54.0`（Go module cache） | `conn.go:1049-1063,1314-1322`、`stmt.go:95-125` | 实际 driver 的 `ExecContext` 执行绑定语句并返回底层错误；沿 XUI 既有 driver 用单条 SQLite UPSERT/原 cause，不另加事务或手工 schema。 |

未复制外部代码；`docs/catalog/reference_manifest.yaml` 的 pinned Xray/Xboard 与本次实际 checkout 一致，3x-ui 本地 HEAD 已另核。

## 消息箱、启动与实施记录

PM 收件箱 `PM10-1536`，Worker `WORKER-PM10-1536`；统一入口 `/work/xui/tools/role-mailbox/role-mailbox`、唯一 DB `/work/xui/.local/role-mailbox/state.sqlite3`。双方按 `docs/core/CODEX_ROLE_WORKFLOW.md` 的“通信等待与续跑/收口与自动交接”报告、回执、验收，不启动父 turn。Worker 首次核原生 thread/非空 turn、模型/effort/权限/cwd/HEAD/自有环境和独立列表可见并 report status；不读/管理/等待 Zcode，不展开 #1535 或归档 Role。

## Worker 实施证据

- 原生独立 Worker thread `01a0e308-b4a2-7241-9514-86a2d9b0e737`、非空 turn `01a0e309-1b21-7df0-86a7-c78a817f69cf`，实际 `gpt-6-sol/high`、完全访问/never；`capi` 自有 HOME/CODEX_HOME/auth、列表可见。启动时干净 detached HEAD `fb6cadac599d963d77c3db03d08c11d2823f1fcf`，task/README/STATUS blob 分别为 `35b2cad3fc3b36a28a5dfb2a163b8ca3bb172f55` / `c9c0ec75fad2d7d001fbe4ca2aaf8f57b94586df` / `11f021912fb0dabcfc14860697912b3b3ed6e145`。收到 PM 发布的 README commit `5658c9e82b69ee860a9fefa123f8a8befbc9a85b` 后 fetch、实读并在不丢未提交产品文件的前提下快进原 detached HEAD；集成后 README blob `20dd7e88f6fd3da5a9d28e50b985d61de2effc5d`，task/STATUS blob 不变；消息箱已回执版本。
- `migrations/node/traffic/migrations.go` 在既有 v2/v3/v5 定义尾部追加 v7 `create_enforcement_states`；`internal/node/state/enforcement/repository.go` 用 caller-owned `*sql.DB` 执行一条参数化 SQLite UPSERT，按原样复合 scope 仅替换 `allowed/reason`，结构化失败保 scope/phase/底层 cause，成功记录 `ENFORCEMENT_REPO_UPSERT`。
- 实际 Reference 复核：`Xray-core@5ca6f4b7d4dc20a881d4330e498892697627ec0c` 的 `app/proxyman/command/command.go:38-102` 与 `app/stats/command/command.go:30-60` 证明运行用户修改和 Stats 读取属 Core 操作，F16 不调用它们；`3x-ui@2730e4d071ae7d05225d44930463fccfa89b630e` 的 `internal/web/service/inbound_disable.go:13-130`、`inbound_traffic.go:28-100`、`inbound_traffic_apply.go:29-100` 将持久变化与后续 runtime 操作分开，本片不采用其预写禁用、best-effort 重启或 freshness 解禁；`Xboard@4f48e61a2cbc6db5338872b6bdb45ef954ec1256` 的 `app/Models/User.php:159-171`、`app/Services/ServerService.php:90-109` 仅说明中心资格筛选，本片不重算 B；`modernc.org/sqlite@v1.54.0` 的 `conn.go:1049-1063,1314-1322`、`stmt.go:95-125` 支持绑定单语句并保实际 driver 错误。未复制外部代码。
- `/usr/local/go/bin/go test ./internal/node/state/enforcement -run '^TestEnforcementRepoUpsert' -count=1 -v`：三项 PASS、零 FAIL/SKIP。生产 `OpenStateDB→MigrateStateDB→Upsert` 覆盖同 scope 阻断后允许、不同 type/ID 隔离、首尾空格 ID 原样、关闭重开后直接 SQL 读三行和 v7 迁移记录；真实 CounterRepo、trafficpolicy Repository 种入并在重复迁移与重开后读回原值；生产 CHECK 触发的写错经 `errors.As` 到 `modernc.org/sqlite.Error`，既有行不变；nil 依赖返回结构化错误。
- v7 使旧 `internal/node/state/core/migrate_test.go` 的 v1-v6 固定期望及 `internal/node/state/trafficpolicy/repository_test.go` 的 traffic 三定义/CurrentVersion=6 固定期望过时。Worker 在原 allowlist 内报告；PM 在 Worker 产品 head `b64e84e9d83b38d3686f438d7536db694ae8b134` 定向复现 core 五项、trafficpolicy 两项旧期望失败，然后按补充授权在 `4cdef08253c854013daa0aaf1243f4e63910ece3` 仅修这两处测试。v6 历史 fixture 排除新增 v7，保持其原本的 v4/v5→v6 失败与重试语义；历史升级、迁移记录、重开与旧数据保持测试继续运行。F15/F17 读取、F05 真实动作、Core/Apply/Agent 接入仍为后继；本片落库只证明 caller 报告已提交。

## PM 固定产品 head 验收

Worker detached 提交 `b64e84e9d83b38d3686f438d7536db694ae8b134`、自然 turn `completed/error=null`、消息箱 delivered #163；PM 快进集成并独立读产品/测试/迁移/文档差异。两项补充测试经 `4cdef08253c854013daa0aaf1243f4e63910ece3` 推到唯一 PR。在该干净固定 head 上，PM 用 `GOCACHE=/work/xui/.local/pm10-n03-f16-1536/gocache TMPDIR=/work/xui/.local/pm10-n03-f16-1536/tmp /usr/local/go/bin/go test -mod=readonly -count=1 -timeout=90s ./internal/node/state/core ./internal/node/state/trafficpolicy ./internal/node/state/enforcement` 验证三个受影响包全部 PASS；定向 9 项迁移、2 项策略迁移、3 项 Upsert 全部 PASS、零 FAIL/SKIP。`gofmt -l`、`git diff --check` 均空；正常 CSV 解析证明只有 N03-F16 的 `input/output/debug_event/test/responsibility/state_contract` 六字段改变。验收证据见 [PR #1539 固定 head 评论](https://github.com/wcyws/xui/pull/1539#issuecomment-5856291828)，PM 已在消息箱接受 Worker #163。合并及资源收口由 PM 执行，最终结果见 #1536/#715。
