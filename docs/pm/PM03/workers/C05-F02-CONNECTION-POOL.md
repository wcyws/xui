# C05-F02 — Authenticated SSH connection pool

任务：C05-F02 `GetConnection(ctx, nodeID)`。

目标：把 PM02 已持久化的 Node、credential auth 与 host-key trust provider 绑定到 C05-F01 authenticated Dial，成功后发布到最小 per-node pool。现已被 C05-F04 Run、C05-F05 RunStream、C05-F06 Upload 与 C05-F07 Download 消费；Run 已经由 Controller 装配供 SSH 测试和内核列表 HTTP 使用。C05-F08…F10 仍为规划。catalog 的健康复用/重连目标保留，当前 cache hit 先核同DB Node/trust snapshot，pending或endpoint/key/version/credential_id变化不能复用；尚无完整健康探测或健康失效重连。


#1817 在 callback 验证后捕获同源已确认 snapshot；authenticated dial 发布前再次读取并与实际握手key、Node endpoint/credential及开始时generation比较。CloseConnection 即使无cache也递增generation，阻断late dial重新入池；loser/shutdown/close失败、connect_count原语义保持。uncached `ObserveHostKey` 复用现Dialer，在key callback捕获后停止，不认证、不命令、不写信任。合同与真实CAS/late-dial证明见 [PM02唯一任务](../../PM02/workers/node-onboarding.md)。

包含的 Function IDs：C05-F02。

输入/输出与调用接口：

- 输入为同一个 operation `context.Context` 与 opaque `nodeID`，输出 caller-shared `*sshtransport.SSHConnection`。
- 精确调用 `storenodes.Repository.Get(ctx, nodeID)` 取得 host、SSH port、credential ID。
- 精确调用 `credentials.AuthResolver.ResolveAuth(ctx, credentials.CredentialRef{ID: node.CredentialID})` 取得 caller-owned auth material。
- 精确调用 `sshtransport.Dialer.Dial(ctx, sshtransport.Endpoint{Host: node.Host, Port: node.SSHPort, ConnectTimeout: constructorDependency}, auth)`。
- mandatory callback 捕获同一 operation ctx 与 nodeID，精确调用 `(*nodes.HostKeyProvider).VerifyHostKey(ctx, nodeID, hostPort, algorithm, marshaledKey)`；不得使用 callback 自带的其他 context，也不得替换为 accept-all、known_hosts、内存 map 或第二套 registry。

冻结行为：

- operation context 贯穿 Node/Auth/Dial/provider；cache hit 经 HostKeyProvider.ReadSSHTrust 读取同DB状态，不重新 Dial。
- 只有 authenticated 且成功 publish 的新物理连接计入 `connect_count`；cache hit、失败、取消、竞争后未 publish 均不计。
- 未 publish 或竞争中被替代的连接必须关闭；concurrent miss 不做 singleflight/coalescing，但只允许一个 pool owner，loser 必须清理。
- caller cancellation 只结束自己的未完成 operation，不关闭已发布连接。
- manager shutdown 停止新 publish、detach pool 并幂等关闭全部连接；保留既有 per-node `CloseConnection`。
- connection timeout 只作为 manager 构造依赖进入既有 `Endpoint`，不新增产品配置。
- 禁止 keepalive、retry/backoff、health probe、并发 miss 合并、fallback 或其他扩展。

主要代码路径：`internal/controller/sshtransport/manager.go`。

需要保持的错误/日志行为：provider 与 Dial 原错误链不丢失；不得记录 auth material；`connect_count` 仅在成功 publish 后递增。不要新增无需求错误包装、防御层或 fallback。

Reference：原任务未记录独立外部源码研究。实现细节按 [参考项目与提问顺序](../../../user/USER_REQUIREMENTS.md#参考项目与提问顺序)先实际阅读适用源码、模板与调用流程，结合冻结合同择优并记录来源；已有代码或合同不构成免读依据。

完成后如何证明行为：

- 真实本地 SSH 链覆盖 Node/Auth/HostKey/Dial、首次持久化与 cache hit。
- provider/Dial/cancel 均不 publish；concurrent loser 关闭；per-node `CloseConnection` 与 manager `Close` 幂等。
- fresh 执行 `go test -count=1 ./internal/controller/sshtransport ./internal/controller/nodes ./internal/controller/store/nodes ./internal/controller/credentials`。
- 运行 `gofmt`、`git diff --check`，核对原交付 changed paths。

原交付验证证据（2026-08-31 记录）：

- Implemented `ConnectionManager.GetConnection(ctx, nodeID)` with caller-owned Node/Auth dependencies, a per-operation host-key callback bound to the same `ctx` and `nodeID`, authenticated Dial, race-safe per-node publication, post-publish `connect_count`, loser cleanup, and shutdown publication rejection.
- Preserved per-node `CloseConnection`; added idempotent manager `Close` that detaches and closes all published connections without holding the cache lock.
- Added package tests for the real SQLite Node/Credential/Auth path, local SSH host-key first persistence, cache hit, provider/Dial/cancellation non-publication, exact operation context propagation, concurrent loser close, `connect_count`, per-node close, and manager close idempotence.
- Verification: `go test -count=1 ./internal/controller/sshtransport ./internal/controller/nodes ./internal/controller/store/nodes ./internal/controller/credentials`; `go test -race -count=1 ./internal/controller/sshtransport`; `gofmt -d internal/controller/sshtransport/manager.go internal/controller/sshtransport/manager_test.go`; `git diff --check`.
- Changed paths: `internal/controller/sshtransport/manager.go`, `internal/controller/sshtransport/manager_test.go`, and this task file only. No known incomplete debt.

修改链路、调用关系与数据流闭环：Node metadata → decoded caller-owned auth → mandatory persistent host-key callback → authenticated Dial → race-safe pool publish → later cache hit；任何失败或未 publish 连接均不进入 pool/计数并被清理。

GitHub PM issue / Worker issue：#269 / #977。

交付基线：`e41ae6fbf41e6d1aa5d436636f185e5ad49019b9`；[PR #978](https://github.com/wcyws/xui/pull/978) 已合并。原切片未修改上层装配；后续真实 consumer 见上方目标。

验证仅对应所列原交付版本；本轮为文档修复，未重跑产品测试。当前状态与入口见 [PM README](../README.md)。
