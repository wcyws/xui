# C05-F02 production node, trust, and pool seam review

- Reviewer Session: `019ff086-d9a9-72a0-bd73-3a2784620575`
- GitHub: [Issue #188](https://github.com/wcyws/xui/issues/188)
- Reviewer PR: [#189](https://github.com/wcyws/xui/pull/189)
- Baseline: `main == origin/main == 1c63c0cd581a4d0549362ab2dc48a092172a2cee`
- Function: PM03 `C05-F02 GetConnection(nodeID)`

## 检查范围

- C05-F02 的 production Node endpoint/CredentialRef provider、C04-F04 ResolveAuth、C05-F01 Dial、host-key trust source、pool/keepalive/eviction/Close ownership；
- C01-F07 的现有 Node entity/schema/repository conventions和最小 focused proof；
- C05-F03/C05-F04、C22-F02/F01、C00-F05 只用于保存真实 blocker。

未读取 Reference。当前 durable requirements、active catalog 和 merged code 已足以确认依赖缺口；外部项目不能替 XUI 发明 host-key enrollment、rotation 或 persistence schema。

## 真实证据

- `Node` 与 version `2002/create_nodes` 精确只有 `ID/Alias/Host/SSHPort/CredentialID/CreatedAt/UpdatedAt`；现有 schema 可表达 C05-F02 所需 endpoint 和 `CredentialRef{ID: CredentialID}`，但没有 host-key、fingerprint、known-hosts reference、trust state 或 rotation metadata。
- C04-F04 已通过 `CredentialGetter + SecretCodec` 返回 caller-owned `AuthMaterial`，不拥有 SSH、cache 或 plaintext persistence。
- C05-F01 已接受 exact `Endpoint + AuthMaterial + mandatory HostKeyVerifier`，返回 caller-owned、并发安全、幂等 close 的 authenticated `SSHConnection`；它不读取 Node/credential repository，也不拥有 pool/keepalive。
- active graph 只列出 C05-F02→C04-F04/C05-F01，却没有任何 production Node provider。`nodeID` 本身无法生成 host、port 或 credential reference。
- C05 durable contract 明确拥有连接池/会话，C05-F02 负责“复用健康连接或重连”，C05-F03 负责在 endpoint/credential 变化时关闭缓存连接；durable requirements 没有给出 health probe、keepalive interval/failure threshold、retry、并发 dial coalescing/cancellation 或 whole-pool shutdown API。
- active Function label仍是 `GetConnection(nodeID)`，没有 context 参数；但 C01-F07、C04-F04与C05-F01都需要 context。durable requirements 没有裁决 C05-F02 应接收每次 caller context、使用 manager/process lifetime context，或如何处理共享 dial 的 waiter cancellation。

## 结论

### 1. active graph 必须增加 C05-F02→C01-F07

PM03 的 C05-F02 必须通过一个窄 Node getter seam 消费 PM02 的 production `C01-F07 NodeRepo.Get(ctx, nodeID)`。它读取返回 Node 的 exact `Host`、`SSHPort` 和 `CredentialID`，把前两者映射为 C05-F01 Endpoint、把后者映射为 PM02 `CredentialRef` 并调用 C04-F04。PM03 不复制 Node repository、schema、in-memory registry 或 fake provider。这个窄只读 dependency只记录真实 provider/consumer关系，不转移 Node schema、CRUD或生命周期 ownership。

本 review 只修正 active catalog；immutable source planning 保持不变。active edge count 从 647 增为 648，Function/point/ownership 不变。

### 3. host-key trust source/persistence 归 PM02，但 concrete schema 仍未冻结

Host-key trust 是一个与 Node endpoint 身份绑定、需随 Node inventory 生命周期持久化的产品事实，因此 persistent trust source 的领域/persistence owner 是 PM02。PM03 只消费 mandatory verifier/trust-provider seam并把决定传给 C05-F01；PM03 不写 known_hosts、不自动 TOFU、不静默接受，也不新增自己的 DB/table/file registry。

现有 Node schema和 durable requirements **不能** 表达该事实。它们没有规定 raw key、fingerprint、algorithm、known-hosts line、首次 enrollment、用户确认、rotation/revocation 或 endpoint-change behavior。因而本 review 不新增字段/table/migration/API，不选择格式，也不把任意 host key 当作可信。C01-F07 合入后，C05-F02 仍需一个 PM02-owned concrete trust contract；若 Supervisor 无法从产品要求取得该决定，应作为产品方向 blocker处理，不能由 PM03 Worker猜测。

### 4. pool lifecycle 归 PM03；只冻结已有要求能支持的语义

- PM03/C05 owns the pool. C05-F01 success在交给 manager 前由直接 caller拥有；成功 publish 后转为 pool ownership。未 publish/被替代的 connection 必须 Close，不能泄漏。
- C05-F03 是 exact per-node eviction/Close seam，endpoint 或 credential invalidation 后删除该 Node cache entry并关闭其 connection。PM02/PM00 不直接操作 SSH client。
- `connect_count` 是该 pool lifetime 内某 Node 成功 Dial 且被 pool 接受的新 authenticated physical connection 数；cache hit 和 failed/cancelled attempt 不增加，不持久化。它不是 request count、retry count或全局 telemetry schema。
- cache lookup、publish、evict、Close 必须并发安全；任何失败不能留下可复用的 partial/closed connection，底层 Dial/ResolveAuth/NodeRepo cause 必须保留。若 operation context 已被合同传入，cancellation/deadline cause 也必须保留；本 review 不伪造当前缺失的 context ownership。

以下行为没有 durable support，保持未冻结并继续阻塞 C05-F02 product implementation：

- “healthy”的具体 probe 和失效判断；
- keepalive request、interval、failure threshold与何时 reconnect；
- concurrent misses是 single-flight还是允许并行 Dial、waiter cancellation如何传播；
- `GetConnection(nodeID)` 如何取得传给 NodeRepo/ResolveAuth/Dial 的 context，以及 caller cancellation 与 manager/process shutdown的边界；
- retry/backoff/maximum attempts；
- process shutdown时 whole-pool Close 的 exact public method/signature和编排 edge。

不得用 lock/map 的偶然实现、`SSHConnection` 尚未 Close、隐藏 goroutine 或测试 fake冒充上述产品合同。
