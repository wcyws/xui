任务：C01-F49 — `RelayRepo.Delete(ctx, relayID)`（stacked on C01-F48，PM11 repository 收尾）
Worker：Zcode subagent（GLM）／PM：Zcode（PM11）
代码分支：`zcode/pm11-c01-f49-relay-repo-delete`（基于 `zcode/pm11-c01-f48-relay-repo-list`，stacked）。

## 目标

store/relay 包追加 `Delete`（按 id 删除）。镜像 C01-F44 TemplateRepo.Delete。**纯追加。PM11 repository 层（Create/Get/Update/List/Delete）至此完整。**

## Contract

- 输入 `relay_id` → 输出 `error`；错误/事件 `RELAY_REPO_DELETE` / `relay.repo_delete_failed`；不存在→`CodeNotFound`（RowsAffected==0）。

## 实现要点（PM freeze，参照 TemplateRepo.Delete）

- `repository.go` 追加：常量 `EventRelayRepoDelete`/`CodeRelayRepoDeleteFailed`/`operationDelete`、`deleteRelaySQL`（`DELETE FROM relay_links WHERE id = ?`）。
- `func (r *Repository) Delete(ctx, relayID string) error`：校验 ctx==nil/Err、`!validRelayText(relayID)`→invalid、r/db/tx nil-like→unavailable；WithTx 单次 ExecContext；RowsAffected==0→errRelayDeleteNotFound（CodeNotFound）；成功 nil；slog DebugContext（opaque relay_id）。
- 测试：Create→Delete→Get NotFound；Delete 不存在→NotFound；重复 Delete→NotFound；invalid；nil ctx/dep；事务失败不删除；重开确认删除生效。

## 边界
- 只追加 `store/relay/repository.go`（Delete 段）+ `repository_test.go`。不改 Create/Get/Update/List/migration/types。诊断 helper 用 `*Delete*` 命名段。
- stacked：PR base 为 `zcode/pm11-c01-f48-relay-repo-list`。
