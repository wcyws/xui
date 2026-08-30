# C02-F09 — HandleCreateNode HTTP adapter

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

## Worker startup acceptance

- Formal Worker Session: `019ffab2-c7c4-7bd1-91dd-e945eae5f9c6`; source PM Session:
  `019ffaaf-4ba6-74c1-b9a8-c502076ed88e`.
- Creator-side metadata: model `gpt-5.6-luna`, reasoning `max`; independently visible,
  resumable, and `active`.
- Access: uid `0`, `HOME=/root`, `CODEX_HOME=/root/.codex`, unrestricted/full-access
  filesystem, approval `never`.
- cwd/worktree: `/root/.codex/worktrees/dad9/xui`; normal seed checkout is detached HEAD;
  sole branch ownership remains `pm02/c02-f09-create-node`.
- Startup Git facts: baseline/origin/main
  `c9ef35206c03fc2a86cd4f015b7f37e76871bd79`, HEAD
  `cf9a4d08ad3e5ccda49ecd8d05f9c582aea1b8b7`, clean status.
- GitHub auth: `wcyws` active over HTTPS with `gist`, `read:org`, and `repo` scopes.

任务：实现 `C02-F09 HandleCreateNode(w,r)` 的最小独立 HTTP adapter。

目标：消费已合入的 `C03-F01 CreateNode(input)`，把一个 Node create JSON request
转换为现有 service input，精确调用一次 service，并复用既有 C02 common decoder、
serializer 与 error semantics 返回现有 `nodes.Node`。

包含的 Function IDs：仅 `C02-F09`。

输入/输出与调用接口：

- body DTO 精确为 `alias`、`host`、`port`、`credential`；不接收客户端 ID 或 timestamp；
- 不读取 path/query；传递 `r.Context()` 的 exact context；
- 直接 callee 精确为 `C02-F02 common.DecodeJSON`、`C03-F01 CreateNode`、
  `C02-F03 common.WriteAPIResultContext`；
- 成功输出是 C03-F01 返回的 exact existing `nodes.Node`，不复制 persistence/service
  逻辑或 projection；
- decode 成功后 C03-F01 精确调用一次；decode 失败时零调用。

主要代码路径：

- `internal/controller/httpapi/nodes/**`
- `docs/pm/PM02/README.md`
- 本任务说明

需要保持的错误/日志行为：复用 common 的 `API_BAD_JSON`、domain-to-HTTP mapping、
request-id envelope 和 writer-error semantics；service cause 保持可观察；adapter 私有
dependency failure 使用 `API_NODE_CREATE` context。不得在 adapter 重做 service 校验、
repository 错误分类或 logging。

Reference 文件：无；现有 active catalog、C03-F01 service 与 credential create handler
已经足够。

完成后如何证明行为：

- representative success：exact DTO translation、exact context、exact-once service、
  exact returned Node envelope；
- bad JSON：零 service call 与既有 `API_BAD_JSON` mapping；
- 最小 service validation/dependency/plain error mapping 与 cause evidence；
- writer failure 保留 writer cause，并在 service failure 时同时保留 service cause；
- 必要的真实 service chain 只做最小一组；只运行当前 handler focused tests，外加必要的
  C03-F01 focused real chain；不运行 broad/race/coverage/security；
- `gofmt`、`git diff --check`、exact allowed-path audit。

修改链路、调用关系与数据流闭环：HTTP body → `CreateNodeRequest` →
`nodes.CreateNodeInput` → exact-once C03-F01 → exact returned `nodes.Node` → common result
envelope。adapter 不接触 DB、repository、migration、router 或 process。

GitHub PM issue / Worker issue：tracking #38 / Function Issue #314。

允许的临时变通和后续技术债：无。

不在本任务处理：C02-F08、C02-F10–F14、router/process、其他 Node CRUD、SSH、deploy、
probe、snapshot、shared common/service/store/migration/catalog/source-planning、Reference、
Zcode、broad/race/coverage/security。

交付：一个唯一 `pm02/c02-f09-create-node` 分支与 Ready/unmerged PR，PR `Closes #314`
并 `Refs #38`。Worker 返回 exact head、paths、tests、Standards findings 与 Spec findings；
PM 自行 fixed-head review、必要返修与 Ready handoff。

## Worker delivery handoff

- Implementation commit: `b2283859c3ab8fbb3a10a0b90c4f67fa5c751b96`.
- Ready/unmerged PR: [#315](https://github.com/wcyws/xui/pull/315), base `main`, head
  `pm02/c02-f09-create-node`; PR body contains `Closes #314` and `Refs #38`.
- Ready handoff exact local/remote/PR head at terminal review start:
  `93007c841bc5f214bf90501a737c36bb5af2b2d3`.
- Allowed paths changed exactly: `internal/controller/httpapi/nodes/**`,
  `docs/pm/PM02/README.md`, and this Worker note. No shared common/service/store/
  migration/router/process or adjacent Function changes.
- Focused evidence: `go test -count=1 ./internal/controller/httpapi/nodes` PASS;
  `go test -count=1 ./internal/controller/nodes -run
  '^TestNodeCreatorRealPersistenceCloseReopenAndGet$'` PASS; touched Go `gofmt -l`
  empty; `git diff --check` PASS; exact-path audit PASS.
- Standards self-review: `0` findings. Spec self-review: `0` findings. The Worker does
  not merge the PR, close Issue #314, or start an adjacent Function.

## Post-merge closeout

- Supervisor accepted product head `b94ef966618b9783c168e54566ee0e39851cdf06` and
  merged PR [#315](https://github.com/wcyws/xui/pull/315) as
  `e88d1aec3a999f09367e802212c1decad0fcf8bc`; Issue
  [#314](https://github.com/wcyws/xui/issues/314) is CLOSED. PM tracking
  [#38](https://github.com/wcyws/xui/issues/38) remains OPEN for PM02 remaining scope.
- Fresh merged truth: `HEAD=main=origin/main=e88d1aec3a999f09367e802212c1decad0fcf8bc`,
  main worktree clean, remote `pm02/c02-f09-create-node` deleted by GitHub.
- Supervisor merged-main evidence:
  `go test -count=1 ./internal/controller/httpapi/nodes ./internal/controller/nodes
  ./internal/controller/store/nodes ./internal/controller/app` PASS.
- Recovery terminal-review Worker Session `019ffb1d-fad8-7312-835a-fefa3a220740`
  closed its sole Standards docs-evidence finding with the same-PR docs-only accepted head;
  terminal Standards/Spec are `0/0`, and the Session is archived. The old usage-limit Worker
  was not contacted, recovered, or accepted.
- Downstream handoff: the merged package exposes `NewCreateHandler(NodeCreator)` and
  `HandleCreateNode(http.ResponseWriter,*http.Request) error`. It consumes only the exact
  four-field body `alias/host/port/credential`, passes exact request context, calls C03-F01
  exactly once after successful decode, and returns the exact service `Node` through C02 common.
  A future independently owned router/process composition slice must explicitly register it;
  this delivery does not claim user-reachable routing or any adjacent Node CRUD/SSH/deploy/probe/
  snapshot capability.
