任务：C01-F47 — `RelayRepo.Update(ctx, link)`（stacked on C01-F46）
Worker：Zcode subagent（GLM）／PM：Zcode（PM11）
代码分支：`zcode/pm11-c01-f47-relay-repo-update`（基于 `zcode/pm11-c01-f46-relay-repo-get`，stacked）。

## 目标

store/relay 包追加 `Update`（更新 source_node_id/landing_node_id/payload）。镜像 C01-F42 TemplateRepo.Update（事务内 SELECT created_at + UPDATE）。**纯追加：不改 Create/Get。**

## Contract

- 输入/输出 `RelayLink`；职责：更新 relay link；错误/事件 `RELAY_REPO_UPDATE` / `relay.repo_update_failed`；id 不存在→`CodeNotFound`。

## Update 语义（PM freeze，参照 TemplateRepo.Update）

- 事务内（单次 WithTx）：`SELECT created_at FROM relay_links WHERE id = ?` → ErrNoRows→NotFound；再 `UPDATE relay_links SET source_node_id = ?, landing_node_id = ?, payload = ?, updated_at = ? WHERE id = ?`。
- mutable：source_node_id、landing_node_id、payload（opaque 克隆）；`updated_at = now`（一次性 UTC）；**不改 created_at**（返回 SELECT 原值）。
- 校验：ctx/validate（id/source/landing 非空、payload 非空）/dep。
- 返回 `RelayLink{ID, SourceNodeID, LandingNodeID, Payload: <克隆>, CreatedAt: <SELECT>, UpdatedAt: now}`。
- 诊断 op/event/phase/relay_id（opaque）；helper 用 `*Update*` 命名段避开 Create/Get。

## 实现要点

- `repository.go` 追加：常量 `EventRelayRepoUpdate`/`CodeRelayRepoUpdateFailed`/`operationUpdate`、`selectRelayCreatedAtSQL`、`updateRelaySQL`；`func (r *Repository) Update(ctx, input) (relay.RelayLink, error)`，参照 Template Update（C01-F42）/credentials update.go 结构。
- 测试：Create 后 Update 改 source/landing/payload→重开库 Get 读回新值、created_at 不变；Update 不存在 id→NotFound；invalid；nil ctx/dep；事务失败不改既有行。

## 边界
- 只追加 `store/relay/repository.go`（Update 段）+ `repository_test.go`。不改 Create/Get/migration/types。
- stacked：PR base 为 `zcode/pm11-c01-f46-relay-repo-get`。
