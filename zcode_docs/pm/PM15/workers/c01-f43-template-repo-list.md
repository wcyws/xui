任务：C01-F43 — `TemplateRepo.List(ctx, filter)`（stacked on C01-F42）
Worker：Zcode subagent（GLM）／PM：Zcode（PM15）
代码分支：`zcode/pm15-c01-f43-template-repo-list`（基于 `zcode/pm15-c01-f42-template-repo-update`，stacked）。

## 目标

store/templates 包追加 `List`（查询全部 template）。镜像 `C01-F15 ClientRepo.List`。types.go 追加 `TemplateFilter` seam（空）。**纯追加。**

## Contract

- 输入 `TemplateFilter` → 输出 `[]Template`；错误/事件 `TEMPLATE_REPO_LIST` / `templates.repo_list_failed`。
- 验证：空集合（非 nil）、确定性排序、重开库后一致。

## 实现要点（PM freeze，参照 ClientRepo.List）

- `internal/controller/templates/types.go` 追加 `type TemplateFilter struct{}`（doc：filter seam，当前无字段）。
- `repository.go` 追加：常量 `EventTemplateRepoList`/`CodeTemplateRepoListFailed`/`operationList`、`selectTemplateListSQL`（`SELECT id, name, payload, created_at, updated_at FROM templates ORDER BY id ASC`）；`func (r *Repository) List(ctx, filter template.TemplateFilter) ([]template.Template, error)`：校验 ctx/r.db nil；QueryContext；`items := make([]template.Template, 0)` 非 nil；逐行 Scan（RFC3339Nano→UTC）；纯读不走 WithTx；诊断 op/event/phase（opaque）。
- 测试：空库→`[]Template{}` 非 nil；Create 多个→List 返回全部、按 id 升序；重开一致；nil ctx/db。

## 边界
- 只追加 `templates/types.go`(TemplateFilter) + `store/templates/repository.go`(List 段) + `repository_test.go`。不改 Create/Get/Update/migration。诊断 helper 用 `*List*` 命名段。
- stacked：PR base 为 `zcode/pm15-c01-f42-template-repo-update`。
