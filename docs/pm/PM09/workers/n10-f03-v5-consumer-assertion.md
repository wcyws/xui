# PM09 Worker task — N10-F03 production migration v5 consumer assertion correction

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

任务：维护既有 N10-F03 production composition test，使其准确消费现有 state migration v5 contract；不计为
N10-F03 新能力。

- 目标：只修 `TestSlotSnapshotCollectorUsesProductionStateComposition` 的旧断言，准确证明 production
  `MigrateStateDB` 应用 core v1、traffic v2/v3、slots v4、traffic full-policy v5，current version 为 v5，
  并继续经真实 `SlotRepo`、`SlotService` 验证 fresh A/B slot snapshot。
- Function ID：N10-F03（既有能力的 consumer assertion correction；不新增 Function/points）。
- 输入/输出与调用链：`statecore.MigrateStateDB(db)` → N03-F06 `SlotRepo.GetPair()` → N07-F01
  `SlotService.GetSlots()` → N10-F03 `CollectSlotSnapshot()` → exact fresh empty A/B `SlotPair`。
- 允许修改的代码路径：仅 `internal/node/metrics/slot_snapshot_test.go`。
- 允许修改的文档路径：仅本文件，用于记录 committed Ready handoff 和验证证据。PM09 README、archive/index、
  tracking #805、Issue #806 与 PR lifecycle 由 PM 管理；如发现需要改动，给 PM 精确建议，不越权落盘。
- 只读依赖：`internal/node/state/core/migrate.go`、`migrations/node/{core,traffic,slots}/**`、PM01/PM10 current、
  active N10-F03/N03-F02 catalog/call edges。
- 实现边界：优先引用已有 migration version/name constants；只纠正 applied v1→v5/current v5 断言，不修改
  production code、migration definitions、schema、PM01 state/core、PM10 contract/migrations、PM08 deploy、
  IPC permission probe或其他 Function。
- 完成证据：non-cached focused metrics test；相关 state/slots/traffic migration consumer tests；affected
  package build/vet/race；gofmt 与 `git diff --check`；提交后报告 exact commit、diff paths、命令与结果。
- 明确不做：N05-F01、C23-F09、PM04 identity/compiler maps、N10-F06 与其他 metrics/telemetry collectors、
  scheduler/quota、其他 Function、跨 PM 代码、global canonical、Zcode；不得因 `go test ./...` 的 IPC
  permission probe 扩大范围。
- 删除边界：不得删除业务、fallback、备用、降级或兼容逻辑；若意外发现确需删除，立即停止并向 PM 报告
  作用、原因和影响，由 PM 上报 Supervisor 等待用户确认。本任务预计无需删除。
- GitHub：PM tracking #805；复用的 Function correction Issue #806；一个实现 branch、一个产品 PR。
- 文档整理：本文件只保留本次 active/Ready handoff；PM 在验收时完成 PM09 current、相关历史迁移与
  archive index 收口。发现重复、过时或冲突时给出精确路径和建议。
- 上下文：严格从 `docs/README.md` 唯一启动链开始，依次读 USER_REQUIREMENTS、USER_DIALOGUE 索引、archive
  索引、`docs/routes/PM_INDEX.md`，再读 PM09 README 和本文件；按任务精确读取 DELIVERY、GITHUB、catalog、
  provider code/tests。source/archive/STATUS 只作线索，动态事实 fresh 核验。
- 环境：只在创建流程实际分配的 root saved project 独立 cwd/worktree 工作；不得 `cd` 到 `/work/xui`、
  Supervisor/PM/旧 Worker 或其他 Role worktree，不得跨 Linux 用户/HOME/Codex HOME/认证/token fallback。
  启动时 fresh 报告 user/HOME/CODEX_HOME/cwd、完全访问/filesystem/approval、Git/origin/main、GitHub auth、
  assigned baseline 和实际 failing test。
- 冲突上报：任何 current/code/GitHub/ownership 冲突立即报唯一 PM09；不自行猜测合同或扩大范围。

## Worker handoff

Ready handoff — committed implementation:

- Session: `01a04aec-6925-7f70-9b20-7c9936c3b8d3`; model/reasoning `gpt-5.6-luna / max`; user `root`; HOME
  `/root`; CODEX_HOME `/root/.codex`; full access, no filesystem sandbox, approval disabled.
- Assigned cwd/worktree: `/root/.codex/worktrees/6666/xui`; unique branch
  `pm09/n10-f03-v5-consumer-assertion`; pre-Worker docs HEAD and branch baseline
  `865fa6107c32ade9ce779d0a9af63c6d78ee1628`; product baseline
  `origin/main@cae81c5fb438eefeb993737ff769f912f6064a0d`.
- Startup conflict: the unique branch was initially attached to the PM worktree. PM detached that worktree at the
  same baseline without changes; this Worker then attached the branch only in the assigned cwd. No other worktree
  was entered, migrated, or cleaned.
- Initial focused failure: `go test -count=1 ./internal/node/metrics -run
  '^TestSlotSnapshotCollectorUsesProductionStateComposition$' -v` reported production Applied v1/v2/v3/v4/v5
  and CurrentVersion 5 while the test expected only core v1 and slots v4.
- Implementation commit: `d4d11d4` (`test(node): align slot snapshot migration assertion with v5`). Product path changed:
  `internal/node/metrics/slot_snapshot_test.go`; this task file is the only documentation path changed.
- Correction: the existing consumer assertion now uses the core/traffic/slots migration constants to require the
  exact applied v1/core, v2/traffic counters, v3/current traffic policy, v4/core slots, and v5/full traffic policy
  version/name sequence, plus current v5. It still constructs the real `SlotRepo` → `SlotService` →
  `SlotSnapshotCollector` chain and requires the fresh empty A/B `SlotPair`.
- Verification passed non-cached:
  - `go test -count=1 ./internal/node/metrics -run '^TestSlotSnapshotCollectorUsesProductionStateComposition$' -v`
  - `go test -count=1 ./internal/node/metrics ./internal/node/slots ./internal/node/state/core ./internal/node/state/slots ./internal/node/state/trafficpolicy ./internal/node/state/counters ./migrations/node/slots ./migrations/node/core ./migrations/node/traffic`
  - `go test -race -count=1 ./internal/node/metrics ./internal/node/slots ./internal/node/state/core ./internal/node/state/slots ./internal/node/state/trafficpolicy ./internal/node/state/counters ./migrations/node/slots ./migrations/node/core ./migrations/node/traffic`
  - `go build ./internal/node/metrics ./internal/node/slots ./internal/node/state/core ./internal/node/state/slots ./internal/node/state/trafficpolicy ./internal/node/state/counters ./migrations/node/slots ./migrations/node/core ./migrations/node/traffic`
  - `go vet ./internal/node/metrics ./internal/node/slots ./internal/node/state/core ./internal/node/state/slots ./internal/node/state/trafficpolicy ./internal/node/state/counters ./migrations/node/slots ./migrations/node/core ./migrations/node/traffic`
- `gofmt -w internal/node/metrics/slot_snapshot_test.go`
- No production code, migration implementation, PM01/PM10 contract, fallback, compatibility, or business logic was
  changed or deleted; no blocker or technical debt remains. PR lifecycle remained with PM09.
- Product PR: [#828](https://github.com/wcyws/xui/pull/828), created on the same branch with head
  `d3b325d16f4ec135480ee8abe9b5a4f4f05cb2be`; it links Function Issue #806 and PM tracking #805. The final handoff
  document update is pushed to this same PR; no second PR or branch exists.

## PM closeout

- PM final reviewed head: `cff49ef04fa073c89be8d6f8ce275ba4eb45fcec`; fixed-head review had no findings.
- Product PR #828 merged as `7c5667065044834496bfc10f691fcbbeba33da3e`; Function Issue #806 is CLOSED;
  tracking #805 remains OPEN for the PM09 domain.
- Worker Session is archived. Its assigned worktree was verified clean and removed; the merged local branch and
  GitHub remote head were deleted. No replacement Worker, second implementation branch, or second product PR existed.
