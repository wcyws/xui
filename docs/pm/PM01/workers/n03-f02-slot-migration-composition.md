# Worker Task — N03-F02 production Slot migration composition correction

- 状态：唯一正式 Worker 已 materialize；首次 detached-head startup RED 后由 PM 释放分支，等待同一 Session 复验
- Function ID：`N03-F02` correction（不新增 Function/points）
- PM / tracking：PM01 / #21
- Function Issue：#794
- 产品 PR：#795（kickoff 时为 Draft）
- 唯一产品分支：`pm01/n03-f02-slot-composition`
- baseline：`768acbe759ebf386060d7f545b3f32044a583f47`
- PM Session：`01a040ac-445f-7de2-82b6-82e1075eabf0`
- Worker Session：`01a040b0-621b-7da1-8ef6-9b20aba3bbfe`（`gpt-5.6-luna / max`）
- Worker cwd/worktree：`/root/.codex/worktrees/706d/xui`；root 自有环境；完全访问；sandbox unrestricted；approval never

## 唯一启动链与环境

Worker 必须从系统实际分配 cwd/worktree 中的 `docs/README.md` 开始，依次读取
`docs/user/USER_REQUIREMENTS.md`、`docs/user/USER_DIALOGUE.md` 索引、`docs/archive/README.md` 索引、
`docs/routes/PM_INDEX.md`，再只读本任务文件及精确相关 code/catalog；按 route 读取
`docs/core/DELIVERY.md` 与 `docs/core/GITHUB.md`。不得递归读历史、不得 `cd`、不得切到共享 `/work/xui`，
不得读取/恢复/联系任何旧 Worker；Zcode 未启用。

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

## 文档与 handoff 责任

Worker 在 Ready handoff 前把本文件从 kickoff 整理为 current evidence：exact commits/PR head、实际修改路径、
验证命令与结果、调用链与数据流闭环、遗留 blocker/技术债；去重并标明需要 PM 迁移到 PM01 current/archive/index
的精确内容。不要修改 PM README、tracking issue 或全局/PM08 文档。需要追溯时只读旧
`workers/n03-f02-migrate-state-db.md`、Issue #57、PR #58，以及 PM08 #790/#791/#792；不得通读其他历史。

Worker 在唯一分支/PR 上提交并 push，实现完成后向 PM 返回 exact head，不自行合并/关闭 Issue/PR，不启动下一个
Function。PM01 负责 fixed-head Standards/Spec review、联系同一 Worker返修、最终合并和全 lifecycle 回收。
