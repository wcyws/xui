任务：C01-F16 — `ClientRepo.UpsertBinding(ctx, binding)`（stacked on C01-F15，PM04 binding 链起步）
Worker：Zcode subagent（GLM）／PM：Zcode（PM04）
代码分支：`zcode/pm04-c01-f16-client-repo-upsert-binding`（基于 `zcode/pm04-c01-f15-client-repo-list`，stacked）。本任务文件在 `zcode/docs-mirror`。

## 目标

PM04 repository 的 binding 子链起步：`UpsertBinding`（写入节点-客户端绑定，存在则更新 enabled）。落新表 `node_client_bindings`（PM04 owned，产品规格关键索引 `(node_id, client_id)`）。参照已交付的 C01-F11 Create + C01-F13 Update（SELECT created_at + INSERT/UPDATE）模式。**纯追加：不改 client Create/Get/Update/Delete/List，新增 Binding 实体 + node_client_bindings migration + UpsertBinding 方法。**

## Contract

- 输入/输出 `NodeClientBinding`；职责：写入节点客户端绑定。
- 错误/事件：`BINDING_REPO_UPSERT` / `clients.binding_upsert_failed`。
- 验证：SQLite 临时库测试；唯一约束、重开库后持久化、事务、幂等（同 binding 二次 = update）。
- callee none（**不校验 node_id/client_id 存在于 nodes/global_clients**，留 service C09）；caller C09-F04/C09-F05（不实现）。

## 字段契约（PM freeze；PM04 owned 新 schema）

实体 `internal/controller/clients` 追加：

```go
// Binding 是 PM04 节点-客户端绑定。repository 拥有 CreatedAt/UpdatedAt；
// caller 提供 NodeID/ClientID 与 enabled。Inbound 关联待 PM08 inbound contract 冻结后扩展。
type Binding struct {
    NodeID    string
    ClientID  string
    Enabled   bool
    CreatedAt time.Time
    UpdatedAt time.Time
}
```

表 `node_client_bindings`（`migrations/controller/clients` 追加 version `3005` name `create_node_client_bindings`）：

```sql
CREATE TABLE node_client_bindings (
    node_id    TEXT NOT NULL,
    client_id  TEXT NOT NULL,
    enabled    INTEGER NOT NULL CHECK (enabled IN (0,1)),
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    PRIMARY KEY (node_id, client_id)
)
```

## UpsertBinding 语义（PM freeze）

单次 `WithTx` callback：
1. `SELECT created_at FROM node_client_bindings WHERE node_id = ? AND client_id = ?`
2. 命中（scan==nil）：解析 created_at（RFC3339Nano→UTC）；`UPDATE node_client_bindings SET enabled = ?, updated_at = ? WHERE node_id = ? AND client_id = ?`；返回 `Binding{NodeID, ClientID, Enabled: input.Enabled, CreatedAt: <原值>, UpdatedAt: now}`
3. 未命中（ErrNoRows）：`INSERT INTO node_client_bindings (node_id, client_id, enabled, created_at, updated_at) VALUES (?,?,?,?,?)`；created_at=updated_at=now；返回 `Binding{..., CreatedAt: now, UpdatedAt: now}`
4. 其他 scan 错 → failed
- `now := time.Now().UTC()` 一次性捕获，用于 updated_at（与 insert 分支 created_at）。
- enabled 写入：`bool → int`（true=1, false=0）。
- 校验：ctx==nil/Err、`!validClientText(nodeID) || !validClientText(clientID)`→invalid、r/db/tx nil-like→unavailable。
- 诊断 op/event/phase/node_id+client_id（opaque）；helper 用 `*Binding*` / `*UpsertBinding*` 命名段避开 client Create/Get/Update/Delete/List。

## 主要代码路径（追加，PM04 owned）

- `internal/controller/clients/types.go` 追加 `Binding`
- `migrations/controller/clients/migrations.go`：`Definitions()` 追加 3005 entry（不改 3001 global_clients entry）
- `migrations/controller/clients/migrations_test.go`：随 3005 更新数量断言（保留 3001）
- `internal/controller/store/clients/repository.go` 追加 UpsertBinding（常量 `EventBindingRepoUpsert = "BINDING_REPO_UPSERT"`、`CodeBindingRepoUpsertFailed = "clients.binding_upsert_failed"`、`operationUpsertBinding`、`selectBindingCreatedAtSQL`、`insertBindingSQL`、`updateBindingSQL`、方法 + 诊断 helper）
- `internal/controller/store/clients/repository_test.go` 追加 UpsertBinding 测试

## 必须参照模板

- `internal/controller/store/clients/repository.go` 的 Update（SELECT created_at + UPDATE 模式）与 Create（INSERT 模式）
- `internal/controller/store/clients/repository.go` 现有 helper（validClientText/isNilLike）

## 测试要求（最小集，真实 SQLite 临时库）

- UpsertBinding 新建 → 返回 enabled/时间戳；重开库后读回一致
- UpsertBinding 同 (node_id, client_id) 二次（改 enabled）→ update 分支：enabled 更新、updated_at 更新、created_at 不变
- 不同 (node_id, client_id) 各自独立
- invalid（空 node_id/client_id）→ invalid
- nil ctx/dep；事务失败（begin/commit）不落库

## 边界

- 只追加 types.go(Binding) + migrations.go(3005 entry) + migrations_test.go(数量断言) + store/clients/repository.go(UpsertBinding 段) + repository_test.go。**不改** client Create/Get/Update/Delete/List 与 3001 entry。
- stacked：PR base 为 `zcode/pm04-c01-f15-client-repo-list`（合并顺序 #195→#199→#203→#205→#207→本 PR）。
- 不校验 node_id/client_id 存在性（技术债，留 service）；不实现 GetBinding/ListBindings/DeleteBinding（后续切片）；不注册 composition；不 commit/push 由 PM 处理。

## 技术债

- Inbound 关联字段待 PM08 inbound contract 冻结后扩展（当前 Binding 只含 enabled）。
- binding 的 node_id/client_id 外键存在性校验留给 service C09。
