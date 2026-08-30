# C03-F05 ListNodes(filter)

## PM02 accepted handoff

- Status: PM02 accepted product head `bd519c74455c1d1f0d9b41ae86ca12fa814ca212` on
  `pm02/c03-f05-list-nodes`; original PR [#1002](https://github.com/wcyws/xui/pull/1002) is ready for normal merge.
- Changed paths: `internal/controller/nodes/types.go`, `internal/controller/nodes/list.go`,
  `internal/controller/nodes/list_test.go`, and `internal/controller/nodes/list_integration_test.go`.
- Call chain verified: `context + empty NodeFilter -> C03-F05 NodeListReader.ListNodes -> exactly one C01-F10
  Repository.List -> persisted []Node -> []NodeSummary`.
- Behavior evidence: ordered persisted-field projection, dynamic multi-row provider negative control, exact provider
  input/context and call count, non-nil empty success, exact provider error identity/cause, canceled-context
  propagation, and real SQLite create/close/reopen integration all pass.
- PM fresh checks on the accepted product head pass: `go test -count=1 ./internal/controller/nodes` (`0.038s`),
  `go test -race -count=1 ./internal/controller/nodes` (`1.155s`), touched-Go `gofmt -l` empty,
  `git diff --check origin/main...HEAD` clean, exact 6-path audit clean, and forbidden defensive machinery absent.
- The sole PM finding removed uncontracted nil/typed-nil/reflection diagnostics on the same PR in `bd519c7`; frozen
  behavior is unchanged. No authorized debt. Catalog filter/sort/Snapshot drift remains unmodified and returns to
  Supervisor/future authorized catalog integration.

任务：实现 PM02 的 Node list service provider。

目标：把已交付的 C01-F10 `NodeRepo.List` 接入 PM02 service 层，为后续 C02-F08
`GET /api/v1/nodes` 和 NodesPage 提供真实持久 Node 列表；本任务不实现 consumer。

包含的 Function IDs：仅 `C03-F05`。

输入/输出与调用接口：

- 输入为 exact `context.Context` 和当前空的 `nodes.NodeFilter`；不得新增 filter/sort 字段、默认值或扩展机制。
- 输出为 PM02-owned `[]nodes.NodeSummary`。`NodeSummary` 只包含当前 persisted Node 事实：`ID`、`Alias`、
  `Host`、`SSHPort`、`CredentialID`、`CreatedAt`、`UpdatedAt`。
- provider 只允许 C01-F10 `List(context.Context, NodeFilter) ([]Node, error)`，恰好调用一次。逐项映射，不
  伪造 online/health/latency/region/Xray version/Snapshot 数据；保持 repository ID 升序和非 nil 空列表语义。
- provider 失败时保留 exact error cause/identity，不增加包装、retry 或 fallback。context cancellation 走同一
  exact provider chain。

直接 consumer：后续 `C02-F08`、`C28-F01`、`C28-F02`；下一纵向 consumer 优先 `C02-F08`。本 Worker
不得实现任何 consumer。

主要代码路径：`internal/controller/nodes/**`。

允许修改的代码路径：`internal/controller/nodes/**`。

允许修改的文档路径：本文件与 `docs/pm/PM02/README.md`。

禁止路径：`internal/controller/store/nodes/**`、HTTP/router/app composition、`web/**`、PM01/PM03、migrations、
`docs/core/**`、`docs/catalog/**` 和其他 PM 文档。

需要保持的错误/日志行为：provider error exact identity/cause；无需求新增日志。

Reference 文件：无。current 代码与冻结 Issue 足够。

完成后如何证明行为：

- focused service tests 覆盖正常映射/顺序/恰好一次、非 nil 空列表、provider exact error、context cancel；
- 真实 SQLite C01-F10 integration 贯通 C03-F05；
- 至少一个 negative control 使用多条非固定数据并核对 exact provider input/call count，能识别硬编码或未调用 provider；
- fresh `go test -count=1 ./internal/controller/nodes`、`go test -race -count=1 ./internal/controller/nodes`、
  touched Go `gofmt -l` empty、`git diff --check origin/main...HEAD` 与 exact path audit。

修改链路、调用关系与数据流闭环：`context + empty NodeFilter -> C03-F05 -> exactly one C01-F10 List ->
persisted []Node -> exact []NodeSummary mapping`。不得将 consumer 或 Snapshot 拼入此链。

GitHub PM issue / Worker issue / PR：tracking #38；Function Issue #1001；branch
`pm02/c03-f05-list-nodes`；Draft PR #1002，由 PM 创建并维护。

明确允许但尚未完成的技术债及退出条件：无。

不在本任务处理：C02-F08/C28-F01/C28-F02 consumer、HTTP/router/app、UI、store/schema/migration、catalog
修订、Snapshot/status，以及 C05-F06/PM01/C07/C06/C13/C15。

文档整理：维护本 task 的 current/证据；Ready 前把本文件改为可复查 handoff，并同步 PM02 README。
完全作废内容删除；普通生命周期不另建 archive。

上下文规则：从本文件启动，并遵守 `docs/README.md` 唯一启动链中 Worker 适用部分；完整读取
`docs/core/DELIVERY.md`、`docs/core/GITHUB.md`，再读本文件、Issue #1001、目标代码和 PR。历史读取：无。

文档冲突：catalog 的 filter/sort 与“状态来自最近 Snapshot”不符合当前空 `NodeFilter`，且缺少 C01-F36
edge/provider。不得自行改 catalog 或猜产品语义；作为精确 drift 交回 PM -> Supervisor/未来获授权 catalog 集成。

冲突上报链：Worker 只向 PM02 报告；不得向用户或 Supervisor 请求批准。

Zcode：Worker 不读取、管理或等待；发现候选只向 PM 返回短标记。

正式 Worker gate：必须为独立 `gpt-5.6-luna` / reasoning `max` Session，Linux 用户 `wcyws`，保留
`HOME=/home/wcyws` 与自己的 `CODEX_HOME`/认证/token；filesystem unrestricted、approval disabled、`sudo -n`
与 GitHub `wcyws` auth 可用。只在创建流程分配的独立 worktree/cwd 与本 branch 工作，不进入、修改或清理
`/work/xui` 或任何其他 Role worktree。启动先 fresh 报告 task/session、model/reasoning、cwd、branch、HEAD/base、
用户/HOME/CODEX_HOME、权限、sudo、GitHub auth；任一失败立即停并只报 PM。
