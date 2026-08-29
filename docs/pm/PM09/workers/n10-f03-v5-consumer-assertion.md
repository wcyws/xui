# PM09 Worker task — N10-F03 production migration v5 consumer assertion correction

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

尚未启动；materialize 后由 PM 记录 exact Session、权限、cwd/worktree 与 baseline。Worker Ready handoff
必须在提交后更新本节。
