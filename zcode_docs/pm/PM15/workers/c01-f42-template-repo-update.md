任务：C01-F42 — `TemplateRepo.Update(ctx, template)`（stacked on C01-F41）
Worker：Zcode subagent（GLM）／PM：Zcode（PM15）
代码分支：`zcode/pm15-c01-f42-template-repo-update`（基于 `zcode/pm15-c01-f41-template-repo-get`，stacked）。

## 目标

store/templates 包追加 `Update`（更新 name+payload）。镜像 `C01-F13 ClientRepo.Update`（事务内 SELECT created_at + UPDATE）。**纯追加：不改 Create/Get。**

## Contract

- 输入/输出 `Template`；职责：更新 template；错误/事件 `TEMPLATE_REPO_UPDATE` / `templates.repo_update_failed`；id 不存在→`CodeNotFound`。
- 验证：not-found、重开库后持久化、事务。

## Update 语义（PM freeze，参照 ClientRepo.Update）

- 事务内（单次 WithTx）：`SELECT created_at FROM templates WHERE id = ?` → ErrNoRows→NotFound；再 `UPDATE templates SET name = ?, payload = ?, updated_at = ? WHERE id = ?`。
- mutable：name、payload（opaque 克隆）；`updated_at = now`（一次性 UTC）；**不改 created_at**（返回 SELECT 原值）。
- 校验：ctx/validate（id/name 非空、payload 非空）/dep。
- 返回 `Template{ID, Name, Payload: <克隆>, CreatedAt: <SELECT>, UpdatedAt: now}`。
- 诊断 op/event/phase/template_id（opaque）；helper 用 `*Update*` 命名段避开 Create/Get。

## 实现要点

- `repository.go` 追加：常量 `EventTemplateRepoUpdate`/`CodeTemplateRepoUpdateFailed`/`operationUpdate`、`selectTemplateCreatedAtSQL`、`updateTemplateSQL`；`func (r *Repository) Update(ctx, input) (template.Template, error)`，参照 client Update（C01-F13）结构。
- 测试：Create 后 Update 改 name/payload→重开库 Get 读回新值、created_at 不变；Update 不存在 id→NotFound；invalid；nil ctx/dep；事务失败不改既有行。

## 边界
- 只追加 `store/templates/repository.go`（Update 段）+ `repository_test.go`。不改 Create/Get/migration/types。
- stacked：PR base 为 `zcode/pm15-c01-f41-template-repo-get`。
