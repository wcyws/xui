任务：C01-F14 — `ClientRepo.Delete(ctx, clientID)`（stacked on C01-F13）
Worker：Zcode subagent（GLM）／PM：Zcode（PM04）
代码分支：`zcode/pm04-c01-f14-client-repo-delete`（基于 `zcode/pm04-c01-f13-client-repo-update`，stacked）。本任务文件在 `zcode/docs-mirror`。

## 目标

在 store/clients 包追加 `Delete`（按 id 删除 client）。参照 `C01-F61 CredentialRepo.Delete` 的 WithTx+DELETE 结构（但 client 无 in-use 外键检查——binding 表 C01-F16..F20 尚未实现）。**纯追加，不改 Create/Get/Update。**

## Contract

- 输入 `client_id` → 输出 `error`（无实体返回）；职责：删除客户端及受控关联。
- 错误/事件：`CLIENT_REPO_DELETE` / `clients.repo_delete_failed`；id 不存在→`CodeNotFound`（RowsAffected==0）。
- 验证：SQLite 临时库测试；not-found、重开库后持久化（删除生效）、事务。
- callee none；caller C09-F03（不实现）。

## Delete 语义（PM freeze）

- `DELETE FROM global_clients WHERE id = ?`，单次 `WithTx`，参数 `input.ID`。
- `RowsAffected==0` → NotFound（id 不存在）。
- 成功返回 `nil`。
- **不检查 binding 级联**：`node_client_bindings` 表（C01-F16..F20）尚未实现，本切片只删 `global_clients` 行；binding 级联清理留给 binding 实现后的后续切片（技术债，在本任务与 PR 注明）。
- 校验：ctx==nil/Err、`!validClientText(clientID)`→invalid、r/db/tx nil-like→unavailable。
- 诊断 op/event/phase/client_id（opaque）；helper 用 `*DeleteError` 后缀避开 Create/Get/Update。

## 实现要点

- `internal/controller/store/clients/repository.go` 追加：
  - 常量 `EventClientRepoDelete`/`CodeClientRepoDeleteFailed`/`operationDelete`、`deleteClientSQL`。
  - `func (r *Repository) Delete(ctx, clientID string) error`：校验 → WithTx 单次 → ExecContext DELETE → RowsAffected==0→errClientDeleteNotFound（NotFound）；成功 nil；slog DebugContext（opaque client_id）。
- `repository_test.go` 追加 Delete 测试：Create→Delete→Get 读回 NotFound；Delete 不存在 id→NotFound；重复 Delete→NotFound；invalid clientID；nil ctx/dep；事务失败不删除；重开库后确认删除生效。复用现有 helper。

## 边界

- 只追加 `store/clients/repository.go` + `repository_test.go`。**不改** Create/Get/Update/migration/types。
- stacked：PR base 为 `zcode/pm04-c01-f13-client-repo-update`（合并顺序 #195→#199→#203→本 PR）。
- 不做 binding 级联；不实现 List；不注册 composition；不 commit/push 由 PM 处理。

## 技术债

- binding 级联删除（`node_client_bindings`）待 C01-F16..F20 实现后补；本切片仅删 client 主行。
