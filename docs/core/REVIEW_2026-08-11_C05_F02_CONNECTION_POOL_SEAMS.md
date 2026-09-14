# C05-F02 production node, trust, and pool seam review

- GitHub: [Issue #188](https://github.com/wcyws/xui/issues/188)
- Reviewer PR: [#189](https://github.com/wcyws/xui/pull/189)
- 验证基线：`1c63c0cd581a4d0549362ab2dc48a092172a2cee`
- Function: PM03 `C05-F02 GetConnection(nodeID)`

## 检查范围

- C05-F02 的 production Node endpoint/CredentialRef provider、C04-F04 ResolveAuth、C05-F01 Dial、host-key trust source、pool/keepalive/eviction/Close ownership；
- C01-F07 的现有 Node entity/schema/repository conventions和最小 focused proof；
- 相邻 C05-F03/C05-F04、C22-F02/F01、C00-F05 的依赖边界。

## 真实证据

- 基线 `Node` 与 version `2002/create_nodes` 具有 `ID/Alias/Host/SSHPort/CredentialID/CreatedAt/UpdatedAt`，可表达 endpoint 和 `CredentialRef{ID: CredentialID}`。
- C04-F04 已通过 `CredentialGetter + SecretCodec` 返回 caller-owned `AuthMaterial`，不拥有 SSH、cache 或 plaintext persistence。
- C05-F01 已接受 exact `Endpoint + AuthMaterial + mandatory HostKeyVerifier`，返回 caller-owned、并发安全、幂等 close 的 authenticated `SSHConnection`；它不读取 Node/credential repository，也不拥有 pool/keepalive。
- C05 durable contract 明确拥有连接池/会话，C05-F02 负责“复用健康连接或重连”，C05-F03 负责在 endpoint/credential 变化时关闭缓存连接；durable requirements 没有给出 health probe、keepalive interval/failure threshold、retry、并发 dial coalescing/cancellation 或 whole-pool shutdown API。

## 结论

### Node provider

PM03 的 C05-F02 必须通过一个窄 Node getter seam 消费 PM02 的 production `C01-F07 NodeRepo.Get(ctx, nodeID)`。它读取返回 Node 的 exact `Host`、`SSHPort` 和 `CredentialID`，把前两者映射为 C05-F01 Endpoint、把后者映射为 PM02 `CredentialRef` 并调用 C04-F04。PM03 不复制 Node repository、schema、in-memory registry 或 fake provider。这个窄只读 dependency只记录真实 provider/consumer关系，不转移 Node schema、CRUD或生命周期 ownership。

### Host-key trust ownership

与 Node endpoint 绑定的持久化 trust source 由 PM02 拥有。PM03 消费 verifier/trust-provider seam 并传给 C05-F01，不自行增加 DB/table/file registry。首次信任行为以 [PRODUCT](PRODUCT.md#产品裁决与边界) 为准。

### Pool lifecycle

- PM03/C05 owns the pool. C05-F01 success在交给 manager 前由直接 caller拥有；成功 publish 后转为 pool ownership。未 publish/被替代的 connection 必须 Close，不能泄漏。
- C05-F03 是 exact per-node eviction/Close seam，endpoint 或 credential invalidation 后删除该 Node cache entry并关闭其 connection。PM02/PM00 不直接操作 SSH client。
- `connect_count` 是该 pool lifetime 内某 Node 成功 Dial 且被 pool 接受的新 authenticated physical connection 数；cache hit 和 failed/cancelled attempt 不增加，不持久化。它不是 request count、retry count或全局 telemetry schema。
- cache lookup、publish、evict、Close 必须并发安全；失败不得留下可复用的 partial/closed connection，底层 Dial/ResolveAuth/NodeRepo 和 caller cancellation/deadline cause 必须保留。

pool/context/concurrency 的当前边界见 [连接与 pool 合同](REVIEW_2026-08-13_C05_F02_POST_C01_F07.md)。
