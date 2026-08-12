任务：C01-F44 — `TemplateRepo.Delete(ctx, templateID)`（stacked on C01-F43，PM15 repository 收尾）
Worker：Zcode subagent（GLM）／PM：Zcode（PM15）
代码分支：`zcode/pm15-c01-f44-template-repo-delete`（基于 `zcode/pm15-c01-f43-template-repo-list`，stacked）。

## 目标

store/templates 包追加 `Delete`（按 id 删除）。镜像 `C01-F14 ClientRepo.Delete`。**纯追加。PM15 repository 层（Create/Get/Update/List/Delete）至此完整。**

## Contract

- 输入 `template_id` → 输出 `error`；错误/事件 `TEMPLATE_REPO_DELETE` / `templates.repo_delete_failed`；不存在→`CodeNotFound`（RowsAffected==0）。
- 验证：not-found、重开库后持久化（删除生效）、事务。

## 实现要点（PM freeze，参照 ClientRepo.Delete）

- `repository.go` 追加：常量 `EventTemplateRepoDelete`/`CodeTemplateRepoDeleteFailed`/`operationDelete`、`deleteTemplateSQL`（`DELETE FROM templates WHERE id = ?`）。
- `func (r *Repository) Delete(ctx, templateID string) error`：校验 ctx==nil/Err、`!validTemplateText(templateID)`→invalid、r/db/tx nil-like→unavailable；WithTx 单次 ExecContext；RowsAffected==0→errTemplateDeleteNotFound（CodeNotFound）；成功 nil；slog DebugContext（opaque template_id）。
- 测试：Create→Delete→Get NotFound；Delete 不存在→NotFound；重复 Delete→NotFound；invalid；nil ctx/dep；事务失败不删除；重开确认删除生效。

## 边界
- 只追加 `store/templates/repository.go`（Delete 段）+ `repository_test.go`。不改 Create/Get/Update/List/migration/types。诊断 helper 用 `*Delete*` 命名段。
- stacked：PR base 为 `zcode/pm15-c01-f43-template-repo-list`。
