# C01-F16 — ClientRepo.UpsertBinding

[领域入口](../README.md) · [Tracking #830](https://github.com/wcyws/xui/issues/830) · [Issue #836](https://github.com/wcyws/xui/issues/836) · [PR #837](https://github.com/wcyws/xui/pull/837)

已合并：`b4235916207948b290db9dc3fc2cdff1189590dd`。以下保存接口与交付时验证证据；当前消费关系见领域入口。

## 接口与合同

- 后继[#1962 Copy](../../PM15/workers/cross-node-inbound-copy.md)增加 `UpsertBindingTx(ctx context.Context,tx *sql.Tx,input clients.NodeClientBinding)(clients.NodeClientBinding,error)`：仅依赖传入tx，复用原Node/Client检查、完整数组/Enabled写入、UTC时间及readback，失败零结果/保cause；不Begin/Commit/Rollback。原standalone输入/依赖顺序、一次WithTx及callback检查全部保持。PM15 F08合并目标关联后经原F04窄adapter调用，合并不是F16责任；Copy同事务失败回滚全部写入。下方原交付证据不冒称本次重新验收。

- 输入/输出：`clients.NodeClientBinding` → `clients.NodeClientBinding`。
- 最小字段：`NodeID string`、`ClientID string`、`InboundIDs []string`、`Enabled bool`、
  `CreatedAt time.Time`、`UpdatedAt time.Time`。`ClientID` 即 stable ClientRef；不得加入 GlobalClient
  credentials、`xray_user_stat_identity`、Traffic Policy、quota、expiry、reset 或 compiler/map 字段。
- 规划 service callers：C09-F04、C09-F05（尚未实现）；直接 callee：无；debug event：`BINDING_REPO_UPSERT`。
- 表唯一键：`(node_id, client_id)`；两个字段分别外键引用 `nodes(id)` / `clients(id)`，保持 RESTRICT/no-cascade
  语义；`inbound_ids` 必须无损保存/恢复 slice，`enabled` 必须保存/恢复布尔值。
- 合法调用只进入一次现有 caller-owned `TxRunner`。同一事务内确认 node/client 引用存在并执行 upsert；
  insert 生成同一 UTC created/updated time，update 只替换 `inbound_ids/enabled`、保留 created time、刷新
  updated time。返回值保持本次持久行的时间字段；任何失败不产生部分状态。
- 最小错误语义：nil context 或空白 node/client/inbound ID 为 invalid；取消 context 返回 persistence failure 并保留 cause；repository/DB/TxRunner 不可用为
  unavailable；缺 node 或 client 为 not_found；事务/编码/SQL/commit failure 使用 domain-specific persistence
  failure 并保留 cause。日志/错误上下文只允许 opaque node/client ID，不得输出 credential/stat identity。

## 交付验证

- Implementation commit: `298cb2964eb123421568915ce4c8c2e57e34cac0` (`[PM04][C01-F16] upsert node client bindings`); product PR [#837](https://github.com/wcyws/xui/pull/837) is the only PR for this task and its description contains `Closes #836` and tracking `#830`.
- Actual paths: `internal/controller/clients/types.go`; `internal/controller/store/clients/binding.go`; `internal/controller/store/clients/binding_test.go`; `migrations/controller/clients/migrations.go`; `migrations/controller/clients/migrations_test.go`; and the directly affected production-composition assertions in `internal/controller/app/migrations_test.go`. PM README/tracking were not modified by this Worker.
- Migration/data evidence: `2004/create_node_client_bindings` is consumed by the existing `migrations/controller/clients.Definitions()` composition. The table stores only `node_id`, `client_id`, JSON `inbound_ids`, integer boolean `enabled`, and UTC `created_at`/`updated_at`; `(node_id, client_id)` is the composite primary key, and both references use `ON UPDATE RESTRICT`/`ON DELETE RESTRICT`.
- Verification passed: `go test ./internal/controller/store/clients ./migrations/controller/clients ./internal/controller/app`; `go test -race ./internal/controller/store/clients ./migrations/controller/clients ./internal/controller/app`; `git diff --check`.

本 provider 已交付；绑定编辑服务/API 不因此视为完成。
