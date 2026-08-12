任务：C01-F41 — `TemplateRepo.Get(ctx, templateID)`（stacked on C01-F40）
Worker：Zcode subagent（GLM）／PM：Zcode（PM15）
代码分支：`zcode/pm15-c01-f41-template-repo-get`（基于 `zcode/pm15-c01-f40-template-repo-create`，stacked）。

## 目标

store/templates 包追加只读 `Get`（按 templateID 纯读）。镜像 `C01-F12 ClientRepo.Get`。**纯追加：不改 Create。**

## Contract

- 输入 `template_id` → 输出 `Template`；错误/事件 `TEMPLATE_REPO_GET` / `templates.repo_get_failed`；not-found→`CodeNotFound`。
- 验证：not-found、重开库后读取一致、timestamp 解析。

## 实现要点（PM freeze）

- `repository.go` 追加：常量 `EventTemplateRepoGet`/`CodeTemplateRepoGetFailed`/`operationGet`、`selectTemplateGetSQL`（`SELECT id, name, payload, created_at, updated_at FROM templates WHERE id = ?`）。
- `func (r *Repository) Get(ctx, templateID string) (template.Template, error)`：对齐 client Get（C01-F12）：校验 ctx/validTemplateText(templateID)/r.db nil；QueryRowContext；ErrNoRows→notFound；解析 RFC3339Nano→UTC；纯读不走 WithTx；诊断 op/event/phase/template_id（opaque）。
- 测试：Create 后 Get 一致、重开后一致、not-found、invalid、nil ctx/db。

## 边界
- 只追加 `store/templates/repository.go`（Get 段）+ `repository_test.go`。不改 Create/migration/types。诊断 helper 用 `*Get*` 命名段避开 Create。
- stacked：PR base 为 `zcode/pm15-c01-f40-template-repo-create`。
