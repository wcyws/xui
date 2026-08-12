任务：C01-F46 — `RelayRepo.Get(ctx, relayID)`（stacked on C01-F45）
Worker：Zcode subagent（GLM）／PM：Zcode（PM11）
代码分支：`zcode/pm11-c01-f46-relay-repo-get`（基于 `zcode/pm11-c01-f45-relay-repo-create`，stacked）。

## 目标

store/relay 包追加只读 `Get`（按 relayID 纯读）。镜像 C01-F41 TemplateRepo.Get。**纯追加：不改 Create。**

## Contract

- 输入 `relay_id` → 输出 `RelayLink`；错误/事件 `RELAY_REPO_GET` / `relay.repo_get_failed`；not-found→`CodeNotFound`。

## 实现要点（PM freeze，参照 TemplateRepo.Get）

- `repository.go` 追加：常量 `EventRelayRepoGet`/`CodeRelayRepoGetFailed`/`operationGet`、`selectRelayGetSQL`（`SELECT id, source_node_id, landing_node_id, payload, created_at, updated_at FROM relay_links WHERE id = ?`）。
- `func (r *Repository) Get(ctx, relayID string) (relay.RelayLink, error)`：校验 ctx/validRelayText(relayID)/r.db nil；QueryRowContext；ErrNoRows→notFound；解析 RFC3339Nano→UTC；纯读不走 WithTx；诊断 op/event/phase/relay_id（opaque）。
- 测试：Create 后 Get 一致、重开后一致、not-found、invalid、nil ctx/db。

## 边界
- 只追加 `store/relay/repository.go`（Get 段）+ `repository_test.go`。不改 Create/migration/types。诊断 helper 用 `*Get*` 命名段避开 Create。
- stacked：PR base 为 `zcode/pm11-c01-f45-relay-repo-create`。
