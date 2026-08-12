任务：C01-F48 — `RelayRepo.List(ctx, filter)`（stacked on C01-F47）
Worker：Zcode subagent（GLM）／PM：Zcode（PM11）
代码分支：`zcode/pm11-c01-f48-relay-repo-list`（基于 `zcode/pm11-c01-f47-relay-repo-update`，stacked）。

## 目标

store/relay 包追加 `List`（查询全部 relay link）。镜像 C01-F43 TemplateRepo.List。types.go 追加 `RelayFilter` seam（空）。**纯追加。**

## Contract

- 输入 `RelayFilter` → 输出 `[]RelayLink`；错误/事件 `RELAY_REPO_LIST` / `relay.repo_list_failed`。
- 验证：空集合（非 nil）、确定性排序（id 升序）、重开库后一致。

## 实现要点（PM freeze，参照 TemplateRepo.List）

- `internal/controller/relay/types.go` 追加 `type RelayFilter struct{}`（filter seam，当前无字段）。
- `repository.go` 追加：常量 `EventRelayRepoList`/`CodeRelayRepoListFailed`/`operationList`、`selectRelayListSQL`（`SELECT id, source_node_id, landing_node_id, payload, created_at, updated_at FROM relay_links ORDER BY id ASC`）；`func (r *Repository) List(ctx, filter relay.RelayFilter) ([]relay.RelayLink, error)`：校验 ctx/r.db nil；QueryContext；`items := make([]relay.RelayLink, 0)` 非 nil；逐行 Scan（RFC3339Nano→UTC）；纯读不走 WithTx；诊断 op/event/phase（opaque）。
- 测试：空库→`[]RelayLink{}` 非 nil；Create 多个→List 返回全部、按 id 升序；重开一致；nil ctx/db。

## 边界
- 只追加 `relay/types.go`(RelayFilter) + `store/relay/repository.go`(List 段) + `repository_test.go`。不改 Create/Get/Update/migration。诊断 helper 用 `*List*` 命名段。
- stacked：PR base 为 `zcode/pm11-c01-f47-relay-repo-update`。
