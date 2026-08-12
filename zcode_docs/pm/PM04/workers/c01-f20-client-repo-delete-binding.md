任务：C01-F20 — `ClientRepo.DeleteBinding(ctx, nodeID, clientID)`（stacked on C01-F19，PM04 repository 收尾）
Worker：Zcode subagent（GLM）／PM：Zcode（PM04）
代码分支：`zcode/pm04-c01-f20-client-repo-delete-binding`（基于 `zcode/pm04-c01-f19-client-repo-list-bindings-by-client`，stacked）。

## 目标

store/clients 包追加 `DeleteBinding`（按复合键删除绑定）。镜像 C01-F14 ClientRepo.Delete 加复合键。**纯追加。PM04 repository 层（client + binding）至此完整（C01-F11..F20）。**

## Contract

- 输入 `node_id/client_id` → 输出 `error`；职责：删除节点绑定。
- 错误/事件：`BINDING_REPO_DELETE` / `clients.binding_delete_failed`；不存在→`CodeNotFound`（RowsAffected==0）。
- 验证：not-found、重开库后持久化（删除生效）、事务。

## 实现要点（PM freeze）

- `repository.go` 追加：常量 `EventBindingRepoDelete`/`CodeBindingRepoDeleteFailed`/`operationBindingDelete`、`deleteBindingSQL`（`DELETE FROM node_client_bindings WHERE node_id = ? AND client_id = ?`）。
- `func (r *Repository) DeleteBinding(ctx, nodeID, clientID string) error`：对齐 client Delete（C01-F14）：校验 ctx==nil/Err、`!validClientText(nodeID) || !validClientText(clientID)`→invalid、r/db/tx nil-like→unavailable；WithTx 单次 ExecContext(deleteBindingSQL, nodeID, clientID)；RowsAffected==0→errBindingDeleteNotFound（CodeNotFound）；成功 nil；slog DebugContext（opaque node_id+client_id）。
- 测试：UpsertBinding→DeleteBinding→GetBinding 读回 NotFound；DeleteBinding 不存在→NotFound；重复 Delete→NotFound；invalid；nil ctx/dep；事务失败不删除；重开库确认删除生效。

## 边界

- 只追加 `store/clients/repository.go`（DeleteBinding 段）+ `repository_test.go`。**不改** 其他方法/migration/types。
- 诊断 helper 用 `*BindingDelete*` 命名段避开既有。
- stacked：PR base 为 `zcode/pm04-c01-f19-client-repo-list-bindings-by-client`（chain #195→...→#221→#223→本 PR）。
- 不注册 composition；不 commit/push 由 PM 处理。

## 完成意义

本切片后 PM04 repository 层（client Create/Get/Update/Delete/List + binding Upsert/Get/ListByNode/ListByClient/Delete，C01-F11..F20，共 10 片 stacked chain）完整。
