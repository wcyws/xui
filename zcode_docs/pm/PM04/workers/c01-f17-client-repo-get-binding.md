任务：C01-F17 — `ClientRepo.GetBinding(ctx, nodeID, clientID)`（stacked on C01-F16）
Worker：Zcode subagent（GLM）／PM：Zcode（PM04）
代码分支：`zcode/pm04-c01-f17-client-repo-get-binding`（基于 `zcode/pm04-c01-f16-client-repo-upsert-binding`，stacked）。本任务文件在 `zcode/docs-mirror`。

## 目标

store/clients 包追加只读 `GetBinding`（按复合键 node_id+client_id 读绑定）。镜像已落地的 C01-F12 ClientRepo.Get（纯读 by id），改为复合键。**纯追加：不改 client 方法与 UpsertBinding，只新增 GetBinding 与测试。**

## Contract

- 输入 `node_id/client_id` → 输出 `NodeClientBinding`；职责：读取节点独立策略（绑定）。
- 错误/事件：`BINDING_REPO_GET` / `clients.binding_get_failed`；not-found → `CodeNotFound`。
- 验证：SQLite 临时库测试；not-found、重开库后读取一致、timestamp 解析。
- callee none；caller C09-F07/C09-F11 等（不实现）。

## 实现要点（PM freeze）

- `internal/controller/store/clients/repository.go` 追加：
  - 常量 `EventBindingRepoGet = "BINDING_REPO_GET"`、`CodeBindingRepoGetFailed = "clients.binding_get_failed"`、`operationBindingGet`、`selectBindingGetSQL`（`SELECT node_id, client_id, enabled, created_at, updated_at FROM node_client_bindings WHERE node_id = ? AND client_id = ?`）。
  - `func (r *Repository) GetBinding(ctx, nodeID, clientID string) (client.Binding, error)`：对齐 client Get：
    - 校验：ctx==nil→invalid；ctx.Err()→failed；`!validClientText(nodeID) || !validClientText(clientID)`→invalid；r/db nil→unavailable
    - `r.db.QueryRowContext(ctx, selectBindingGetSQL, nodeID, clientID).Scan(&got.NodeID, &got.ClientID, &enabledInt, &createdRaw, &updatedRaw)`；`sql.ErrNoRows`→notFound；其他→failed(getQueryFailurePhase)
    - enabled int→bool（`got.Enabled = enabledInt == 1`）；解析 timestamps（RFC3339Nano→UTC）
    - **不走 WithTx**（纯读）；诊断 op/event/phase/node_id+client_id（opaque）
- `repository_test.go` 追加 GetBinding 测试：UpsertBinding 后 GetBinding 一致、重开库后一致、not-found、invalid nodeID/clientID、nil ctx、nil db。复用现有 helper。

## 边界

- 只追加 `store/clients/repository.go`（GetBinding 段）+ `repository_test.go`。**不改** client 方法/UpsertBinding/migration/types。
- 诊断 helper 用 `*BindingGet*` 命名段避开 client Get 与 UpsertBinding。
- stacked：PR base 为 `zcode/pm04-c01-f16-client-repo-upsert-binding`（合并顺序 #195→...→#207→#217→本 PR）。
- 不实现 ListBindings/DeleteBinding；不注册 composition；不 commit/push 由 PM 处理。
