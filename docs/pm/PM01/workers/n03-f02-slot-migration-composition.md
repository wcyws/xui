# Worker Task — N03-F02 production Slot migration composition correction

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

- 状态：PM01 accepted / PR merged / Function Issue closed；Worker lifecycle 待最终 archive/worktree/branch 回收记录
- Function ID：`N03-F02` correction（不新增 Function/points）
- PM / tracking：PM01 / #21
- Function Issue：#794
- 产品 PR：#795（kickoff 时为 Draft）
- 唯一产品分支：`pm01/n03-f02-slot-composition`
- baseline：`768acbe759ebf386060d7f545b3f32044a583f47`
- PM Session：`01a040ac-445f-7de2-82b6-82e1075eabf0`
- Worker Session：`01a040b0-621b-7da1-8ef6-9b20aba3bbfe`（`gpt-5.6-luna / max`）
- Worker cwd/worktree：`/root/.codex/worktrees/706d/xui`；root 自有环境；完全访问；sandbox unrestricted；approval never
- implementation commits：`a03e414685292c5ca1eefe8689e23cba326ca7cd`
  （`fix(node): compose slot migrations in state runner`）与
  `35446c3a1ffb8c1a0f7a61ca590c5754f91c7490`
  （`test(node): cover legacy slot migration upgrade`）
- stable handoff evidence commit：`5017c8f0104f63dd2ed9b574aa8113c7e7f85d4e`；PR #795 仍为 OPEN Draft，
  exact PR head 由 PM01 按 fresh GitHub metadata 固定，本文件不记录会随后续提交变化的 PR head

## 唯一启动链与环境

Worker 必须从系统实际分配 cwd/worktree 中的 `docs/README.md` 开始，依次读取
`docs/user/USER_REQUIREMENTS.md`、`docs/user/USER_DIALOGUE.md` 索引、`docs/archive/README.md` 索引、
`docs/routes/PM_INDEX.md`，再只读本任务文件及精确相关 code/catalog；按 route 读取
`docs/core/DELIVERY.md` 与 `docs/core/GITHUB.md`。不得递归读历史、不得 `cd`、不得切到共享 `/work/xui`，
不得读取/恢复/联系任何旧 Worker；Worker 不读取、管理或等待 Zcode，候选只报 PM。

正式 Worker 固定使用 `gpt-5.6-luna / max`、完全访问、当前 root saved project 系统分配的独立 worktree，
并只使用当前 Linux root 用户自己的 `HOME=/root`、Codex HOME、公共配置、认证与 token，不得跨用户 fallback。
启动后先 fresh 核验 cwd/worktree、权限、branch/HEAD、origin/main、Issue #794、PR 与实际代码；发现 prompt/current/
代码/合同冲突时立即写明精确路径、影响和选择并报告 PM Session，不自行扩大范围或猜测业务行为。

## 目标与真实数据流

保持 `internal/node/state/core.MigrateStateDB(db)` 为唯一 Node migration runner。在它的 production explicit
composition 中组合：

1. PM01-owned `migrations/node/core.Definitions()`；
2. 已合入的 PM08 public provider `migrations/node/slots.Definitions()`。

fresh/replayed caller-owned Node DB 必须由真实 public `core.MigrateStateDB(db)` 应用并记录 core + slot migrations，
创建/seed `core_slots`；seed A/B 必须可由 PM08 public `internal/node/state/slots.SlotRepo.GetPair()` 读取。

## 冻结行为

- 保留既有 definitions 写前校验、按 version 排序、逐 migration transaction、schema 与 metadata 同事务、
  report/current version、重复执行幂等、version/name conflict、nil/closed DB 与错误/cause 语义。
- 只显式组合已有 providers；不得复制、修改或重新解释 slot schema/seed。
- repository 不得隐式 migrate/seed/repair；不得新增第二 runner/metadata、registry、`init()`、fallback、配置或抽象层。

## 允许路径

- 产品与测试：`internal/node/state/core/**`
- Worker 文档：本文件
- 只读依赖：`migrations/node/core/**`、`migrations/node/slots/**`、`internal/node/state/slots/**`

不得修改：PM08 路径、active catalogs、global current/routes、`go.mod`/`go.sum`、其他 Function、Xray/systemd/IPC、
Controller 或 Zcode。若 fresh 代码证明必须扩大路径或合同冲突，停止并报告 PM，不得自行扩大。

## 最小证据

- 真实 `core.MigrateStateDB` fresh DB：core v1 与 slot v4 均在 report/metadata，CurrentVersion 自洽，
  `core_slots` 存在且 `slots.NewSlotRepo(db).GetPair()`（按 fresh public constructor 签名）读到 A/B empty seed。
- replay：Applied 为空、CurrentVersion/metadata 与 A/B seed 保持自洽，既有数据不被重置。
- 既有 core migration 的排序、冲突、transaction rollback/retry、nil/closed DB 与 node_meta persistence 测试不回归。
- 只执行直接相关 focused tests、focused race、affected package vet、gofmt、`git diff --check` 与 strict path diff。
  全仓 root-only N02-F01 IPC permission-probe baseline 只在实际遇到时 fresh 复现并记录，不扩张修复或测试矩阵。

## 不在本任务处理

N07-F01 或 callers；slot schema/repository 行为改动；implicit migrate/seed；其他 Node domain migrations；新 Function；
fallback/registry/init/抽象层；Xray/systemd/IPC；全仓安全/审计/覆盖率工程。

## Current evidence

- 提交链：基线为 `768acbe759ebf386060d7f545b3f32044a583f47`；PM startup recovery 为
  `6425b7dde8a8b7dd5e6d77e6c4db160478fd9282`；composition implementation 为
  `a03e414685292c5ca1eefe8689e23cba326ca7cd`；legacy upgrade/replay focused test 为
  `35446c3a1ffb8c1a0f7a61ca590c5754f91c7490`；稳定 handoff evidence 为
  `5017c8f0104f63dd2ed9b574aa8113c7e7f85d4e`。exact PR head 由 PM fresh GitHub 固定。
- 实际修改路径：`internal/node/state/core/migrate.go`、
  `internal/node/state/core/migrate_test.go`；本任务文件同步整理。未修改 PM08 路径、catalog、global
  current/routes、`go.mod`/`go.sum` 或其他 Function。
- 调用链/数据流：catalog 的 `N01-F01 RunAgent`/`N00-F01 InitNode` 调用 `N03-F02
  core.MigrateStateDB(db)`；runner 显式取得 `migrations/node/core.Definitions()` v1 和
  `migrations/node/slots.Definitions()` v4，交给既有 normalize/sort、逐 migration transaction 与
  `schema_migrations` 写入流程。v4 provider 在同一 transaction 创建并 seed `core_slots`；随后
  caller-owned `db` 可由 PM08 public `internal/node/state/slots.NewSlotRepo(db).GetPair()` 读取 A/B
  empty seed。没有新增 runner、registry、隐式 repository 行为或 slot schema 副本。
- fresh evidence：`core.MigrateStateDB` report 为 v1 `create_node_meta`、v4 `create_core_slots`，
  `CurrentVersion=4`；`schema_migrations` 含相同两条记录；`core_slots` 存在，`GetPair()` 返回 A/B
  Xray empty rows 且 `Active=nil`。
- replay/persistence evidence：再次执行 report `Applied=[]`、`CurrentVersion=4`，A/B seed 保持；
  reopen 保留既有 `node_meta` 数据；既有 v1 rollback/retry 仍能回滚并重试，retry 一次完成 v1+v4。
- legacy upgrade evidence：从仅有 core v1 `schema_migrations` + `node_meta`（含既有 `legacy.key`）的真实
  state 开始，首次仅应用 slot v4，metadata 精确为 v1/v4、`CurrentVersion=4`，legacy value 与 A/B
  empty seed 保持；第二次 `Applied=[]` 且 metadata、value、seed 不变。
- 验证结果：
  `go test ./internal/node/state/core ./migrations/node/slots ./internal/node/state/slots` 通过；
  `go test -race ./internal/node/state/core ./migrations/node/slots ./internal/node/state/slots` 通过；
  `go vet ./internal/node/state/core ./migrations/node/slots ./internal/node/state/slots` 通过；
  gofmt、`git diff --check` 和允许路径检查通过。未遇到 N02-F01 permission-probe，因此未扩张复现或修复。
- 遗留 blocker/技术债：实现无 blocker、无新增技术债；等待 PM01 按 fresh GitHub metadata 确认新的 fixed
  head、完成 Standards/Spec review、更新 PR 状态并合并。N07-F01/callers 仍不在本任务内，须待本 PR 合入
  后由 PM08 按其既有 lifecycle 继续。
- PM01 current/archive/index 建议：PM01 在 `docs/pm/PM01/README.md` 与 tracking #21 记录本次两个
  implementation commits、PM fresh GitHub 查得的 exact PR head、实际两条代码路径、验证和 N07-F01 gate，
  并收口 Active Worker；本任务仍保留在 current，
  暂无需新增 archive 文件。若 PM 在合并收口后归档本 lifecycle，再按 `docs/archive/README.md` 维护规则
  为本任务关键词/Issue #794/PR #795/两个 implementation commits 建立历史索引；active catalog 不需改动。

## 文档与 handoff 责任

Worker 在 Ready handoff 前把本文件从 kickoff 整理为 current evidence：exact commits/PR head、实际修改路径、
验证命令与结果、调用链与数据流闭环、遗留 blocker/技术债；去重并标明需要 PM 迁移到 PM01 current/archive/index
的精确内容。不要修改 PM README、tracking issue 或全局/PM08 文档。需要追溯时只读旧
`workers/n03-f02-migrate-state-db.md`、Issue #57、PR #58，以及 PM08 #790/#791/#792；不得通读其他历史。

Worker 在唯一分支/PR 上提交并 push，实现完成后向 PM 返回 exact head，不自行合并/关闭 Issue/PR，不启动下一个
Function。PM01 负责 fixed-head Standards/Spec review、联系同一 Worker返修、最终合并和全 lifecycle 回收。

## PM acceptance and merge

- 首轮 fixed head `c30ac607856dbaf4b1fcad371df5d699c0bdf55a`：Standards 产品代码 0 hard/0 smells；
  Spec 发现 legacy core-only production DB replay 未被真实证明，另有任务文件自引用 PR head 漂移。
- 同一 Worker/Session/branch/PR 返修：commit `35446c3a1ffb8c1a0f7a61ca590c5754f91c7490` 增加 legacy
  v1 → slot v4 upgrade/replay public-seam proof；任务文件移除不可能稳定的自引用 head。
- accepted/final head：`3d3f486b2c0ec140205a4337f7e94a1da1aa58fa`；Standards 0 hard/0 smells，
  Spec 0 findings。
- PM fresh：focused core/slot migration/repository tests、对应 race、affected vet、gofmt、diff-check、strict path
  audit 全部 PASS；未运行无关全仓矩阵，未触发 N02-F01 root-only baseline。
- PR #795 已以 merge commit `fff482d9266e1b9135f38a83b372804ce68e6435` 合入 `main`；Issue #794
  自动关闭；产品远端 branch 已删除。完整 lifecycle/回收状态见 PM01 archive index。
