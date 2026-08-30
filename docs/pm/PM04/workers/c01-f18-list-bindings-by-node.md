# C01-F18 — ClientRepo.ListBindingsByNode

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

任务：C01-F18 `ClientRepo.ListBindingsByNode(ctx, nodeID)`。

目标：在现有 Controller SQLite repository seam 上，按 node ID 返回该节点的完整 typed
`[]NodeClientBinding`。

输入/输出与调用接口：输入 `context.Context` 与 `nodeID string`；输出 `[]clients.NodeClientBinding, error`。
直接 consumer 仅 C09-F08；本任务不实现 consumer。

冻结行为：验证 node identity；missing node 返回结构化 not-found；existing node 无 bindings 返回成功空 slice；
同一 node 的全部 bindings 完整 decode，并按稳定、可说明的键确定性排序；repository 只消费 caller-owned DB，
不拥有 open/migrate/close lifecycle。debug event：`BINDING_REPO_LIST_NODE`。

主要代码路径与允许修改：

- `internal/controller/store/clients/**`
- 仅 typed contract 或直接测试严格需要时：`internal/controller/clients/**`
- Worker current：`docs/pm/PM04/workers/**`

GitHub：PM tracking #830；Codex Function Issue #838；唯一实现 branch
`codex/pm04-c01-f18-list-bindings-by-node-838`；一个产品 PR，必须关联 #838 与 #830。

完成证明：最小 focused tests 证明 existing-node read、完整 typed decode、确定性顺序、missing node 与 empty
bindings 的区分、repository error，以及使用现有 migration 2004 的 close/reopen persistence/read；再运行直接
affected tests 与 `git diff --check`。不扩张测试矩阵。

不在本任务处理：C09-F08、C23-F09、N05-F01、compiler maps、C01-F17/F19/F20 或其他 CRUD、service/HTTP、
新 migration、DB lifecycle、额外抽象、fallback、retry、无关防御。

删除边界：不得删除业务代码、fallback、兼容或降级逻辑。如实现确需删除，立即停止并向 PM 说明当前作用、
删除原因和影响；PM 沿 Worker → PM → Supervisor 上报，等待用户确认。

文档整理：只维护本文件的 session/baseline、实现、验证、PR 与 Ready handoff 证据；不得修改 PM tracking、
PM04 README、全局 route/index 或其他 Worker 文件。发现 current 冲突、跨 ownership 或索引问题时给 PM 精确位置，
不自行猜测或越权修改。

上下文规则：严格从 `docs/README.md` 唯一启动链开始，读 Worker route 所需 current、本任务文件、目标代码、
catalog C01-F18 exact row 与现有 migration 2004；旧 seam 证据只从 Git/GitHub 与相关 Worker task 精确核对。Worker 不列举、读取、恢复、
管理或等待 Zcode，候选只报 PM。

Session / baseline：正式 Worker Session `01a04d3e-f42b-7f13-bfee-9fcbd9a686f0`，`gpt-5.6-luna/max`；
root saved project assigned worktree `/root/.codex/worktrees/6a45/xui`，`uid=0(root)`、`HOME=/root`、
`CODEX_HOME=/root/.codex`、unrestricted/full access、approval disabled。启动验收时 clean detached
`HEAD@217c7c0e42368d5ae08481f0cc1096171a5b0c67`，唯一 branch ref 与 origin 同 SHA；baseline
`origin/main@b4235916207948b290db9dc3fc2cdff1189590dd`。root GitHub token 可用；首轮只读验收通过。

## Implementation

- Fresh fetched and switched to `codex/pm04-c01-f18-list-bindings-by-node-838`; implementation baseline is
  `1c365f44e1aec5df4d487fcb611144da9cbdb084`.
- Added `Repository.ListBindingsByNode(ctx, nodeID)` under `internal/controller/store/clients/list.go`.
  It validates the node ID, verifies node identity, reads the caller-owned DB directly, returns structured
  not-found for a missing node, returns a non-nil empty slice for an existing node without bindings, decodes
  all binding fields, orders by `client_id ASC`, and emits `BINDING_REPO_LIST_NODE`. It does not open, migrate,
  close, or transact the database.
- Reused the existing typed binding decoder from `internal/controller/store/clients/binding.go`; no migration,
  contract, consumer, service, HTTP, or unrelated CRUD changes were made.
- Added focused proof in `internal/controller/store/clients/list_test.go` for complete decode/order and
  migration-2004 close/reopen persistence, missing-node versus empty-node behavior, repository failure, and the
  no-`TxRunner` read seam.

## Verification

- `go test -count=1 ./internal/controller/store/clients ./migrations/controller/clients ./internal/controller/app` — passed.
- `go test -race -count=1 ./internal/controller/store/clients` — passed.
- `git diff --check` — passed.
- No business code, fallback, compatibility, or degradation code was deleted. C09-F08, C23-F09, N05-F01,
  compiler maps, C01-F17/F19/F20, and all other out-of-scope work remain untouched.

## Ready handoff

- Implementation commit: `2b8b02ba7b6589e2f5dece235742f9ef1d5b9eb3` (`[PM04][C01-F18] list node client bindings`).
- Product PR: [#840](https://github.com/wcyws/xui/pull/840), the only PR for this task, open from
  `codex/pm04-c01-f18-list-bindings-by-node-838` to `main`; title contains `[PM04][C01-F18]`, and the body
  contains `Closes #838` plus tracking `#830`.
- Actual paths: `internal/controller/store/clients/binding.go`, `internal/controller/store/clients/list.go`,
  `internal/controller/store/clients/list_test.go`, and this task file only. No migration or PM/global document
  was modified.
- Provider/downstream boundary: this PR provides only the internal `ClientRepo.ListBindingsByNode` read for direct
  consumer C09-F08. C09-F08, C23-F09, N05-F01, compiler maps, service/HTTP, and all other adjacent functions remain
  unimplemented and out of scope; PM owns review, merge, and PM README/tracking closeout.
