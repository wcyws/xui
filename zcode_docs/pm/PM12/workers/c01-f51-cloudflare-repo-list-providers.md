任务：C01-F51 — `CloudflareRepo.ListProviders(ctx)`（stacked on C01-F50）
Worker：Zcode subagent（GLM）／PM：Zcode（PM12）
代码分支：`zcode/pm12-c01-f51-cloudflare-repo-list-providers`（基于 `zcode/pm12-c01-f50-cloudflare-repo-create-provider`，stacked）。

## 目标

store/cloudflare 包追加 `ListProviders`（列全部 provider，无 filter）。镜像 nodes list（C01-F10）。**纯追加。**

## Contract

- input `none` → output `[]CloudflareProvider`；错误/事件 `CLOUDFLARE_REPO_LIST_PROVIDERS` / `cloudflare.repo_list_providers_failed`。
- 验证：空集合（非 nil）、确定性排序（id 升序）、重开库后一致。

## 实现要点（PM freeze，参照 nodes list）

- `repository.go` 追加：常量 `EventCloudflareRepoListProviders`/`CodeCloudflareRepoListProvidersFailed`/`operationList`、`selectProviderListSQL`（`SELECT id, name, payload, created_at, updated_at FROM dns_providers ORDER BY id ASC`）；`func (r *Repository) ListProviders(ctx context.Context) ([]certificate.CloudflareProvider, error)`：校验 ctx==nil/Err、r/db nil→unavailable；QueryContext；`items := make([]certificate.CloudflareProvider, 0)` 非 nil；逐行 Scan（RFC3339Nano→UTC）；纯读不走 WithTx；诊断 op/event/phase（opaque，不输出 payload）。
- 测试：空库→`[]CloudflareProvider{}` 非 nil；Create 多个→List 返回全部、按 id 升序；重开一致；nil ctx/db。

## 边界
- 只追加 `store/cloudflare/repository.go`（ListProviders 段）+ `repository_test.go`。不改 Create/migration/types。诊断 helper 用 `*List*` 命名段避开 Create。
- stacked：PR base 为 `zcode/pm12-c01-f50-cloudflare-repo-create-provider`。
