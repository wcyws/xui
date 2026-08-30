# Worker Task — N03-F02 production traffic migration composition correction

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

- 状态：PM01 accepted / PR merged / Issue closed / Worker lifecycle closed
- Function ID：`N03-F02` correction（不新增 Function/points）
- PM / tracking：PM01 / #21
- Function Issue：#817
- 唯一产品分支：`pm01/n03-f02-traffic-composition`
- baseline：`21ea2876378f9487a9d803eea0b43cdf18f5d282`
- recovery commit：`2bb348aa0d9171fb3ab0d70efeee11b1b01e34be`
- implementation commit：`629cc40` (`fix(pm01): compose node traffic migrations`)
- evidence commit before this current refresh：`b738030e5d371fe38f619df8456dd5d66fbdf0ee` (`docs(pm01): record n03-f02 migration evidence`)
- 产品 PR：`#818`（MERGED；final reviewed head `a94e49ffbbb7e05834bfc1023664b1cffb88ca8e`；
  merge `89f97d2650d6f725aea598f609fb693605fec255`；关联 #817 与 #21）
- Worker Session：`01a047f1-fdfa-7040-a971-7eb35fa6b0dd`（`gpt-5.6-luna / max`）
- Worker cwd/worktree：`/root/.codex/worktrees/b3e3/xui`；root/uid 0；`HOME=/root`；
  `CODEX_HOME=/root/.codex`；danger-full-access / filesystem unrestricted / approval never
- implementation branch：`pm01/n03-f02-traffic-composition`；implementation commit `629cc40` and evidence commit `b738030e5d371fe38f619df8456dd5d66fbdf0ee` were merged through PR #818；local/remote branch removed
- fresh closeout：Issue #817 CLOSED，tracking #21 OPEN，PR #818 MERGED；Worker Session archived，clean assigned worktree removed，Active Worker none
- Startup recovery：创建流程首次给 Worker materialize 为 clean detached
  `3cec6aa873011a4896d7c3d5d233f31e9229c2f1`，原因是唯一分支仍被 PM 的 clean worktree 占用；Worker 按
  DELIVERY 停止且未修改文件。PM 释放分支占用后只恢复本 Session，不创建替代 Worker/branch/PR。

## 唯一启动链与环境

Worker 只从创建流程实际分配的 cwd/worktree 中读取 `docs/README.md`，依次完整读取
`docs/user/USER_REQUIREMENTS.md`、`docs/user/USER_DIALOGUE.md` 索引、`docs/archive/README.md` 索引、
`docs/routes/PM_INDEX.md`，再只进入本任务文件；按本文件精确读取 `docs/core/DELIVERY.md`、
`docs/core/GITHUB.md`、相关 catalog 行与允许代码。不得 `cd`、切换其他 Role worktree/branch 或写共享
`/work/xui`；共享仅可 fresh 只读核验。不得跨 Linux 用户 fallback；保持 root saved project/host、当前 root
用户自己的 HOME、Codex HOME、配置、认证和 token。Worker 不读取、管理、评审或等待 Zcode，候选只报 PM。

正式 Worker 必须是独立可见可恢复的 Codex Session，固定 `gpt-5.6-luna / max`、完全访问、创建流程分配的
独立 worktree。启动后先向 PM 回报 exact Session ID、真实 cwd/worktree、用户/HOME、filesystem/sandbox、
approval、branch/HEAD/baseline、Issue/PR 和 dirty 状态；未 materialize 或出现 prompt/current/code 冲突时停止，
保全现场并报告 PM，不创建替代 Role。

## 目标与数据流

保持 `internal/node/state/core.MigrateStateDB(db)` 为唯一 Node migration runner。它继续接收 caller-owned open
SQLite DB，显式组合已有 provider：

1. PM01 `migrations/node/core.Definitions()`：v1 `create_node_meta`；
2. PM10 `migrations/node/traffic.Definitions()`：v2 `create_traffic_counters`、v3
   `create_current_traffic_policy`；
3. PM08 `migrations/node/slots.Definitions()`：v4 `create_core_slots`。

把组合结果交给现有 normalize/sort、逐 migration transaction 与 metadata 流程；返回既有
`MigrationReport`，完成后 `CurrentVersion=4`。active catalog 的直接边保持 `N00-F01 -> N03-F02` 与
`N01-F01 -> N03-F02`，本任务不实现或改动 callers。

## 冻结行为

- 不复制或修改 SQL；不改变任何 migration version/name、版本语义、排序、逐项事务、metadata、冲突、错误或
  cause 行为。
- repository 继续只绑定 caller-owned、already-open/migrated DB；不得隐式 migrate/repair/seed/close。
- 不新增 runner、registry、`init()`、fallback、配置、抽象层或兼容路径。

## 允许路径

- 产品与测试：`internal/node/state/core/**`
- Worker 文档：本文件
- 只读依赖：`migrations/node/{core,traffic,slots}/**`、
  `internal/node/state/{counters,trafficpolicy}/**`

不得修改 traffic schema/repository/policy、PM08 slot provider、catalog、global canonical/routes、其他 PM、
`go.mod`/`go.sum`、N05-F01、full policy、PM04 identity、compiler、scheduler、telemetry、quota、Agent startup 或
其他 Function。若必须越权，保持 blocked 并向 PM 返回精确路径、原因和影响，不自行扩权。

## 最小验收证据

- fresh DB 经真实 `core.MigrateStateDB` 后，report/metadata 精确为 v1/v2/v3/v4，`CurrentVersion=4`，且存在
  `node_meta`、`traffic_counters`、`current_traffic_policy`、`core_slots`。
- 从 production historical shape v1+v4 DB 开始，真实 runner 只补应用缺失 v2/v3，保留既有 node meta 和
  slot state；再次执行及 reopen/replay 为 metadata/data-stable no-op。
- 同一真实 migrated DB 上，PM10 public `counters.NewCounterRepo(db).Get(scope)` 对缺失 row 返回正常
  not-found（不是 SQLite `no such table`）；必要时以 public `AddDelta/Get` 证明正常 read。public
  `trafficpolicy.NewRepository(db).ReplaceCurrentTrafficPolicy(ctx, policy)` 后
  `CurrentNodeUsageMode(ctx)` 成功返回同一 mode。
- 只运行 focused core migration 与必要 repository-shaped integration tests、affected race/vet、gofmt、
  `git diff --check`、strict allowed/forbidden path checks。

## Current evidence

- 修改路径：`internal/node/state/core/migrate.go`、`internal/node/state/core/migrate_test.go`；本 task 文件为唯一文档修改路径。
- 调用链/数据流：caller-owned open `*sql.DB` → `core.Definitions()` v1 → `traffic.Definitions()` v2/v3 → `slots.Definitions()` v4 → 既有 `normalizeMigrations`/version sort → 既有 per-migration transaction and metadata flow → `MigrationReport{CurrentVersion: 4}`。未复制 SQL，未修改 provider、version/name、排序或事务语义。
- Fresh proof：真实 runner 产生 `node_meta`、`traffic_counters`、`current_traffic_policy`、`core_slots` 和精确 v1-v4 metadata；counter public `Get` returns `errors.Is(ErrNotFound)` plus `sql.ErrNoRows` rather than `no such table`; public `AddDelta/Get` and policy `ReplaceCurrentTrafficPolicy/CurrentNodeUsageMode` succeed on the same DB。
- Historical proof：v1+v4 database applies only v2/v3；existing node metadata and active A/B slot state survive；replay and reopen are metadata/data-stable no-ops。
- Verification (all PASS): `gofmt -w internal/node/state/core/migrate.go internal/node/state/core/migrate_test.go`；`go test ./internal/node/state/core`；`go test -race ./internal/node/state/core`；`go vet ./internal/node/state/core`；`git diff --check`；strict allowed/forbidden path check。
- Blocker/technical debt：none。Initial branch materialization conflict was resolved by PM01 recovery commit `2bb348a`；no schema/repository/policy or other-PM change remains。Final closeout head is the exact commit pushed with this current evidence refresh and returned directly to the replacement PM Session。
- PM closeout：PM01 README 与 tracking #21 已同步 Worker Session、accepted/final/merge heads、验证和 lifecycle；
  #817/#818 已关闭/合并，Worker Session、clean worktree 与 local/remote branch 已回收。

## 不在本任务处理

traffic schema/repository/policy 行为，N05-F01/full policy/PM04 identity/compiler/scheduler/telemetry/quota/Agent
startup，其他 Node domain migration，新的 Function/points，fallback/repair/seed/registry/init/配置/抽象层，以及
无关全仓测试、覆盖率、安全或审计工程。

## 文档、GitHub 与 handoff

Worker 在 Ready handoff 前把本文件整理为 current evidence：exact implementation/final head、实际修改路径、
验证命令与结果、调用链/数据流、blocker/技术债和需要 PM 同步的 current/archive/index 位置；不得只追加日志。
只有相关内容真实迁为历史时才建议 PM 更新 archive index。文档冲突须写明精确路径、冲突事实、影响和已上报
对象，不自行猜测。

继续使用唯一 Issue #817、唯一分支 `pm01/n03-f02-traffic-composition` 和唯一产品 PR；不创建旁支/第二 PR，
不复用历史 #794/#795。实现和最小验证完成后 commit/push，并向 PM 返回 exact head；不得自行合并、关闭 Issue、
启动其他 Function 或修改 PM tracking/README。PM01 是唯一控制者，负责联系、返修、fixed-head review、验收、
合并及 Session/Issue/branch/worktree lifecycle 回收。
