# N02-F07 — HandleAgentHealth(req)

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

## 任务与状态

- Role：PM01 创建并独占管理的唯一正式 Worker。
- Function ID：N02-F07（3 points）。
- GitHub：Function Issue #677；PM tracking #21。
- 产品分支：`pm01/n02-f07-agent-health-handler`；一任务一分支一 PR，PR 必须关联 `Closes #677` 和 tracking #21。
- 状态：Completed；产品实现 commit `df93c5d0cbb7930c2258c82806fa34916e505280`、accepted head `c114b28ba163aead269c6da0c4f415cab7ce1bec` 已由 PR #678 以 merge commit `ead4967999aabede16ae13c9d16c056aa51f6f79` 合入 `main`，Issue #677 已关闭。baseline 为 `7c3563baa6e80aec93fd53edc3669bf1611720a1`。

## PM01 acceptance / closeout（2026-08-23）

- Fixed-head Standards/Spec 双轴 review：0 个 hard findings / 0 个 judgement-call smells；0 个 Spec findings，无返修。
- PM fresh verification：focused handler tests、affected package tests、focused race、affected vet、gofmt、`git diff --check`、strict allowlist、`go test ./... -count=1` 全部 PASS。
- GitHub：PR #678 MERGED，merge commit `ead4967999aabede16ae13c9d16c056aa51f6f79`；Issue #677 CLOSED，tracking #21 保持 OPEN。
- Lifecycle：Worker Session `01a02e42-336a-77e3-96bb-2b10755b0346` 已停止并归档；worktree `/home/capi/.codex/worktrees/2880/xui` 已删除；local/remote `pm01/n02-f07-agent-health-handler` 已删除；Active Worker 为 none。
- Provider/consumer：N01-F04 provider → N02-F07 adapter 已由真实 boundary test 证明；未来 N02-F03 consumer 尚未实现。本 Function 不声称 framing、serve loop、registry/startup composition、lifecycle、CLI 或用户可达 IPC 完成。
- Blocker：无。本 Worker 不启动下一 Function。

## Ready handoff（2026-08-23）

- Worker Session：`01a02e42-336a-77e3-96bb-2b10755b0346`，`gpt-5.6-luna / max`，当前用户 `capi` 的完全访问环境；cwd/worktree `/home/capi/.codex/worktrees/2880/xui`。
- Branch：`pm01/n02-f07-agent-health-handler`；PM kickoff/current head `4746386f1829e2ed9f4986fb5ea148e445c4d6ba`；产品实现 commit：`df93c5d0cbb7930c2258c82806fa34916e505280`；产品 PR：[PR #678](https://github.com/wcyws/xui/pull/678)，标题 `[PM01][N02-F07] Add Agent health command handler`，描述含 `Closes #677` 并关联 tracking #21。
- Worker changed paths：`internal/node/ipc/common/agent_health_handler.go`、`internal/node/ipc/common/agent_health_handler_test.go`、本 Worker 文档 `docs/pm/PM01/workers/n02-f07-handle-agent-health.md`；未修改 `internal/contracts/command`、tracking/core/catalog/source/其他 PM 文档或任何 Zcode 路径。PR diff 中另有 PM01 启动时要求 fast-forward 的 PM-owned `docs/pm/PM01/README.md` 提交（`4746386f1829e2ed9f4986fb5ea148e445c4d6ba`），Worker 未编辑其内容。
- Provider / adapter / consumer：已完成 N01-F04 `internal/node/agent.HealthService.AgentHealth(ctx)` → 本任务 `common.AgentHealthProvider` / `NewAgentHealthHandler` → 未来 N02-F03 dispatch/registration。生产 handler 只 import `internal/contracts/command` 与 shared errors；N01 agent 仅在真实 boundary test 中组装。
- 行为证据：请求只用 `encoding/json.Unmarshal` 解码 `command.CommandRequest`，不重复 N02-F04 version validation；成功与 partial `command.AgentHealth` 均按现有 DTO JSON 返回；provider 调用一次；partial structured provider error identity 原样返回；malformed JSON 返回 nil response 与 `node.ipc_agent_health_request_invalid` / `CMD_AGENT_HEALTH` / `ipc.HandleAgentHealth`，保留 JSON cause、不调用 provider、不回显 payload。
- Verification（均 PASS）：
  - `go test ./internal/node/ipc/common -run 'TestNewAgentHealthHandler' -count=1`
  - `go test ./internal/contracts/command ./internal/node/ipc/common ./internal/node/agent -count=1`
  - `go test -race ./internal/contracts/command ./internal/node/ipc/common ./internal/node/agent -count=1`
  - `go vet ./internal/contracts/command ./internal/node/ipc/common ./internal/node/agent ./internal/node/state/core`
  - `gofmt -l`（目标 Go 文件无输出）与 `git diff --check`
  - strict allowlist（仅上述两个 common 代码文件及本 Worker 文档）
  - `go test ./... -count=1`
- 未实现边界：N02-F03、framing/envelope、connection serve loop、registry composition/startup wiring、N01 lifecycle/scheduler/CLI、用户可达 IPC、DB/Xray/schema/migration/HTTP/streaming/retry/fallback/config 改造均未触及。
- Blocker：无产品/合同 blocker。PM01 仍需在该 branch/PR 的最终 head 做固定 head Standards/Spec 双轴 review、普通验收与 merge/closeout；Worker 不自行合并或修改 PM-owned 文档。

## 唯一启动链

Worker 必须按顺序完整读取并 fresh 核验：

1. `docs/README.md`
2. `docs/user/USER_REQUIREMENTS.md`
3. `docs/user/USER_DIALOGUE.md` 索引
4. `docs/archive/README.md` 索引
5. 本任务文件（Worker route/current）
6. `docs/core/DELIVERY.md`、`docs/core/PRODUCT.md`、`docs/core/STATUS.md`、`docs/core/GITHUB.md`
7. `docs/pm/PM01/README.md`、active catalog/call edge、Issue #677、tracking #21，以及 fresh Session/Git/GitHub/worktree/branch/code facts

历史 `source` 中 PM00 interface-owner 只作 provenance；active ownership 以 PM01 为准。只按索引展开与 N02-F07 直接相关的历史，不得读取、恢复或管理 Zcode。

## 精确合同

目标是最小 read-only Agent health command handler：

- 在 `internal/node/ipc/common` 定义窄 `AgentHealthProvider` callback：接收 `context.Context`，返回现有 `command.AgentHealth` 和 `error`。
- constructor 返回现有 `command.Handler`；生产 N02 只依赖 callback 与 `internal/contracts/command`，绝不 import `internal/node/agent`。
- handler payload 是单个 JSON `command.CommandRequest`。本 leaf 只确定请求可解码，不检查 `SchemaVersion`，因为 N02-F04 已独占 version validation，未来 N02-F03 负责组合调用。
- JSON 解码成功后恰好调用 provider 一次，再用现有 `command.AgentHealth` 字段/JSON 名称编码响应；同一 DTO 得到确定性 JSON。
- provider 返回成功时返回 health JSON 与 nil error；provider 返回 partial health + error 时仍返回 partial health JSON，并保持原 error identity，不包裹、不改码。
- malformed request JSON 时不调用 provider，返回 nil response 与稳定 PM01-owned structured invalid-request error：code `node.ipc_agent_health_request_invalid`、event `CMD_AGENT_HEALTH`、op `ipc.HandleAgentHealth`，保留 JSON cause，不回显 payload。
- handler 自身无状态、只读、无 retry/fallback/config/logging/lifecycle 行为。

普通技术裁决：使用 `encoding/json.Unmarshal` 解码现有 request struct；未知字段按 Go 默认 JSON 语义忽略。payload 不要求 HTTP、stream 或 socket framing 语义。`json.Marshal(command.AgentHealth)` 对当前固定基础字段不会失败，但实现保持标准错误返回，不增加理论性兜底层。

## Provider / consumer

- Provider：已完成的 N01-F04 `internal/node/agent.HealthService.AgentHealth(ctx)`。
- Adapter：本任务 `internal/node/ipc/common` handler constructor。
- Consumer：未来 N02-F03 command dispatch/registration；本任务不实现该 consumer。
- Boundary proof：至少一项测试真实组装 N01-F04 provider method 与本 handler，证明 provider → shared DTO → JSON response 链路；生产 N02 仍不得 import Agent package。

## 允许路径

优先实际产品修改仅限：

- `internal/contracts/command`
- `internal/node/ipc/common`

只有真实合同或编译需要才可触及以下其他 PM01 产品路径：

- `cmd/xnode`
- `cmd/xnode-agent`
- `internal/node/install`
- `internal/node/agent`
- `internal/node/state/core`
- `migrations/node/core`

允许文档路径仅限：

- `docs/pm/PM01/workers/n02-f07-handle-agent-health.md`

PM01 README、tracking issue、最终领域 current/history/index 与 closeout 由 PM 管理，Worker 不修改。

## 明确禁止

- N02-F03、socket framing/serialization envelope、connection serve loop、registry composition/startup wiring。
- 重复实现 N02-F04 version validation 或 N02-F06 panic recovery。
- N01-F01/Agent lifecycle、scheduler、CLI、用户可达 IPC。
- DB/Xray provider 实现改造、schema、migration、HTTP server、stream disconnect/replay。
- 新增无需求抽象、配置、fallback、retry、复杂兜底或与本 leaf 无关的测试矩阵。
- 修改其他 PM、core/catalog/source/global docs 或越过允许路径。

## 最小验证与完成证据

- Focused unit tests：provider 成功、provider partial structured error 原样透传、malformed JSON 稳定映射且 provider 未调用、确定性 response JSON、provider 只调用一次。
- 至少一个 provider-to-handler boundary/integration test，组装现有 N01-F04 provider，证明只读健康查询与 shared DTO JSON 链路；不得扩成 HTTP/连接测试。
- 运行 affected focused tests、focused race、affected `go vet`、`gofmt`、`git diff --check`、严格允许路径检查，以及一次 `go test ./... -count=1`。
- Worker 更新本文件记录 exact commit、PR、changed paths、命令/结果、provider/consumer、未实现边界与 blocker，然后向 PM Ready handoff；PM 在 fixed accepted head 做 Standards/Spec 双轴 review。

## 冲突与上报

当前无合同冲突。若必须新增 shared schema/API/DB ownership/cross-PM path，或关键业务错误/请求语义无法由本合同确定，立即停止实现并只上报 PM01；PM01 再上报 Supervisor。Worker 不直接联系 Supervisor 或用户，也不自行扩大边界。

## 文档整理责任

本文件保存本任务 current、实现证据和 handoff。Worker 在启动、关键修改和收口时去重并修正本文件；只有出现与本任务直接相关且 current 不再消费的历史时，才向 PM 提出具体迁移/索引建议，不越权修改 archive 索引。保留原始合同与关键纠正，不用一句“已完成”替换可恢复证据。
