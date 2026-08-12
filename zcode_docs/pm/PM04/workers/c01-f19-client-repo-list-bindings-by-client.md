任务：C01-F19 — `ClientRepo.ListBindingsByClient(ctx, clientID)`（stacked on C01-F18）
Worker：Zcode subagent（GLM）／PM：Zcode（PM04）
代码分支：`zcode/pm04-c01-f19-client-repo-list-bindings-by-client`（基于 `zcode/pm04-c01-f18-client-repo-list-bindings-by-node`，stacked）。

## 目标

store/clients 包追加 `ListBindingsByClient`（列某 client 的全部 binding）。镜像 C01-F18 ListBindingsByNode，改 `WHERE client_id = ?` + `ORDER BY node_id ASC`。**纯追加。**

## Contract

- 输入 `client_id` → 输出 `[]NodeClientBinding`；错误/事件 `BINDING_REPO_LIST_CLIENT` / `clients.binding_list_client_failed`。
- 验证：空集合（非 nil）、确定性排序（node_id 升序）、重开库后一致。

## 实现要点（PM freeze）

- `repository.go` 追加：常量 `EventBindingRepoListClient`/`CodeBindingRepoListClientFailed`/`operationBindingListClient`、`selectBindingListClientSQL`（`SELECT node_id, client_id, enabled, created_at, updated_at FROM node_client_bindings WHERE client_id = ? ORDER BY node_id ASC`）。
- `func (r *Repository) ListBindingsByClient(ctx, clientID string) ([]client.Binding, error)`：对齐 ListBindingsByNode（C01-F18）：校验 ctx/validClientText(clientID)/r.db nil；QueryContext；`items := make([]client.Binding, 0)` 非 nil；逐行 Scan（enabled int→bool、RFC3339Nano→UTC）；纯读不走 WithTx；诊断 op/event/phase/client_id（opaque）。
- 测试：无 binding→`[]Binding{}` 非 nil；UpsertBinding 多条（同 client 不同 node + 另一 client）→ 只返回该 client、按 node_id 升序；重开一致；invalid clientID；nil ctx/db。

## 边界

- 只追加 `store/clients/repository.go`（ListBindingsByClient 段）+ `repository_test.go`。不改其他。诊断 helper 用 `*BindingListClient*` 命名段。
- stacked：PR base 为 `zcode/pm04-c01-f18-client-repo-list-bindings-by-node`（chain #195→...→#219→#221→本 PR）。
