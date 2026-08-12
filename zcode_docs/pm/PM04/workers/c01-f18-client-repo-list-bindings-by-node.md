任务：C01-F18 — `ClientRepo.ListBindingsByNode(ctx, nodeID)`（stacked on C01-F17）
Worker：Zcode subagent（GLM）／PM：Zcode（PM04）
代码分支：`zcode/pm04-c01-f18-client-repo-list-bindings-by-node`（基于 `zcode/pm04-c01-f17-client-repo-get-binding`，stacked）。

## 目标

store/clients 包追加 `ListBindingsByNode`（列某 node 的全部 binding）。镜像 C01-F15 ClientRepo.List 加 `WHERE node_id = ?` + `ORDER BY client_id ASC`。**纯追加。**

## Contract

- 输入 `node_id` → 输出 `[]NodeClientBinding`；错误/事件 `BINDING_REPO_LIST_NODE` / `clients.binding_list_node_failed`。
- 验证：空集合（非 nil）、确定性排序、重开库后一致。

## 实现要点（PM freeze）

- `repository.go` 追加：常量 `EventBindingRepoListNode`/`CodeBindingRepoListNodeFailed`/`operationBindingListNode`、`selectBindingListNodeSQL`（`SELECT node_id, client_id, enabled, created_at, updated_at FROM node_client_bindings WHERE node_id = ? ORDER BY client_id ASC`）。
- `func (r *Repository) ListBindingsByNode(ctx, nodeID string) ([]client.Binding, error)`：对齐 client List（C01-F15）：校验 ctx/validClientText(nodeID)/r.db nil；QueryContext；`items := make([]client.Binding, 0)` 非 nil；逐行 Scan（enabled int→bool、RFC3339Nano→UTC）；纯读不走 WithTx；诊断 op/event/phase/node_id（opaque）。
- 测试：无 binding→`[]Binding{}` 非 nil；UpsertBinding 多条（同 node 不同 client + 另一 node）→ 只返回该 node、按 client_id 升序；重开一致；invalid nodeID；nil ctx/db。

## 边界

- 只追加 `store/clients/repository.go`（ListBindingsByNode 段）+ `repository_test.go`。不改其他。诊断 helper 用 `*BindingListNode*` 命名段。
- stacked：PR base 为 `zcode/pm04-c01-f17-client-repo-get-binding`（chain #195→...→#217→#219→本 PR）。
