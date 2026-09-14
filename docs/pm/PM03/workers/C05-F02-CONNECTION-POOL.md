# C05-F02 — Authenticated SSH connection pool

任务：C05-F02 `GetConnection(ctx, nodeID)`。

目标：把 PM02 已持久化的 Node、credential auth 与 host-key trust provider 绑定到 C05-F01 authenticated Dial，成功后发布到最小 per-node pool。当前没有下游 production caller；本切片只建立真实 trust → authenticated Dial → pool publish seam，供 C05-F04…C05-F10 后续消费，不宣称 SSH 用户链闭环。

包含的 Function IDs：C05-F02。

输入/输出与调用接口：

- 输入为同一个 operation `context.Context` 与 opaque `nodeID`，输出 caller-shared `*sshtransport.SSHConnection`。
- 精确调用 `storenodes.Repository.Get(ctx, nodeID)` 取得 host、SSH port、credential ID。
- 精确调用 `credentials.AuthResolver.ResolveAuth(ctx, credentials.CredentialRef{ID: node.CredentialID})` 取得 caller-owned auth material。
- 精确调用 `sshtransport.Dialer.Dial(ctx, sshtransport.Endpoint{Host: node.Host, Port: node.SSHPort, ConnectTimeout: constructorDependency}, auth)`。
- mandatory callback 捕获同一 operation ctx 与 nodeID，精确调用 `(*nodes.HostKeyProvider).VerifyHostKey(ctx, nodeID, hostPort, algorithm, marshaledKey)`；不得使用 callback 自带的其他 context，也不得替换为 accept-all、known_hosts、内存 map 或第二套 registry。

冻结行为：

- operation context 贯穿 Node/Auth/Dial/provider；cache hit 不调用任何 provider 或 Dial。
- 只有 authenticated 且成功 publish 的新物理连接计入 `connect_count`；cache hit、失败、取消、竞争后未 publish 均不计。
- 未 publish 或竞争中被替代的连接必须关闭；concurrent miss 不做 singleflight/coalescing，但只允许一个 pool owner，loser 必须清理。
- caller cancellation 只结束自己的未完成 operation，不关闭已发布连接。
- manager shutdown 停止新 publish、detach pool 并幂等关闭全部连接；保留既有 per-node `CloseConnection`。
- connection timeout 只作为 manager 构造依赖进入既有 `Endpoint`，不新增产品配置。
- 禁止 keepalive、retry/backoff、health probe、并发 miss 合并、fallback 或其他扩展。

主要代码路径：`internal/controller/sshtransport/manager.go`。

允许修改的代码路径：

- `internal/controller/sshtransport/manager.go`
- `internal/controller/sshtransport/manager_test.go`
- `internal/controller/sshtransport/manager_external_test.go`（仅确有必要时新增）

允许修改的文档路径：仅本文件。PM03 README 由 PM 维护，Worker 不修改。

禁止路径：`internal/controller/sshtransport/dial.go`、PM02 nodes/credentials/store、migrations、app/cmd composition、bootstrap/httpapi、catalog、`docs/core/PRODUCT.md`、`docs/core/STATUS.md`、其他 PM 文档及 C05-F04…F10。

需要保持的错误/日志行为：provider 与 Dial 原错误链不丢失；不得记录 auth material；`connect_count` 仅在成功 publish 后递增。不要新增无需求错误包装、防御层或 fallback。

Reference：原任务未记录独立外部源码研究。实现细节按 [参考项目与提问顺序](../../../user/USER_REQUIREMENTS.md#参考项目与提问顺序)先实际阅读适用源码、模板与调用流程，结合冻结合同择优并记录来源；已有代码或合同不构成免读依据。

完成后如何证明行为：

- 真实本地 SSH 链覆盖 Node/Auth/HostKey/Dial、首次持久化与 cache hit。
- provider/Dial/cancel 均不 publish；concurrent loser 关闭；per-node `CloseConnection` 与 manager `Close` 幂等。
- fresh 执行 `go test -count=1 ./internal/controller/sshtransport ./internal/controller/nodes ./internal/controller/store/nodes ./internal/controller/credentials`。
- 运行 `gofmt`、`git diff --check`，核对只修改 allowed paths。

Worker completion evidence (2026-08-31):

- Implemented `ConnectionManager.GetConnection(ctx, nodeID)` with caller-owned Node/Auth dependencies, a per-operation host-key callback bound to the same `ctx` and `nodeID`, authenticated Dial, race-safe per-node publication, post-publish `connect_count`, loser cleanup, and shutdown publication rejection.
- Preserved per-node `CloseConnection`; added idempotent manager `Close` that detaches and closes all published connections without holding the cache lock.
- Added package tests for the real SQLite Node/Credential/Auth path, local SSH host-key first persistence, cache hit, provider/Dial/cancellation non-publication, exact operation context propagation, concurrent loser close, `connect_count`, per-node close, and manager close idempotence.
- Verification: `go test -count=1 ./internal/controller/sshtransport ./internal/controller/nodes ./internal/controller/store/nodes ./internal/controller/credentials`; `go test -race -count=1 ./internal/controller/sshtransport`; `gofmt -d internal/controller/sshtransport/manager.go internal/controller/sshtransport/manager_test.go`; `git diff --check`.
- Changed paths: `internal/controller/sshtransport/manager.go`, `internal/controller/sshtransport/manager_test.go`, and this task file only. No known incomplete debt.

修改链路、调用关系与数据流闭环：Node metadata → decoded caller-owned auth → mandatory persistent host-key callback → authenticated Dial → race-safe pool publish → later cache hit；任何失败或未 publish 连接均不进入 pool/计数并被清理。

GitHub PM issue / Worker issue：#269 / #977。

Branch / baseline：唯一分支 `pm03/c05-f02-connection-pool`，exact base `e41ae6fbf41e6d1aa5d436636f185e5ad49019b9`，target `main`。

明确允许但尚未完成的技术债及退出条件：无。

不在本任务处理：production composition/caller、C05-F04…C05-F10、keepalive、retry/backoff、health probe、concurrent miss coalescing、产品配置。

文档整理：本文件保存 Worker 当前合同与最终证据；发现完全作废内容可在本文件删除。PM README/tracking 由 PM 收口。

上下文规则：按 [docs/README 唯一启动链](../../../README.md#唯一启动链)读取用户要求和索引，再进入 [PM 路由](../../../routes/PM_INDEX.md)、本任务及直接 provider/consumer；历史按相关性展开。

文档冲突：无；如发现 current/代码/Issue 冲突，精确报告路径、事实与影响给 PM03，不自行猜测或修改跨 ownership 内容。

冲突上报链：Worker → PM03；只有 PM03 管理、联系、返修、验收、合并与归档本 Worker。不得把问题直接上交 Supervisor/用户。

Zcode：Worker 不读取、管理或等待；发现候选只向 PM03 返回短标记。
