任务：C01-F54 — `CloudflareRepo.ListHostnames(ctx, filter)`（stacked on C01-F53）
Worker：Zcode subagent（GLM）／PM：Zcode（PM12）
代码分支：`zcode/pm12-c01-f54-cloudflare-repo-list-hostnames`（基于 `zcode/pm12-c01-f53-cloudflare-repo-update-hostname`，stacked）。

## 目标

store/cloudflare 包追加 `ListHostnames`（列全部 hostname）。镜像 ListProviders（C01-F51）。types.go 追加 `HostnameFilter` seam。**纯追加。**

## Contract（C01-F54）

- input `HostnameFilter` → output `[]Hostname`；错误/事件 `CLOUDFLARE_REPO_LIST_HOSTNAMES` / `cloudflare.repo_list_hostnames_failed`。
- 验证：空集合（非 nil）、确定性排序（id 升序）、重开库后一致。

## 实现要点（PM freeze，参照 ListProviders）

- `internal/controller/certificates/types.go` 追加 `type HostnameFilter struct{}`（filter seam，当前无字段）。
- `repository.go` 追加：常量 `EventCloudflareRepoListHostnames`/`Code...ListHostnamesFailed`/`operationListHostnames`、`selectHostnameListSQL`（`SELECT id, provider_id, payload, created_at, updated_at FROM hostnames ORDER BY id ASC`）；`func (r *Repository) ListHostnames(ctx, filter certificate.HostnameFilter) ([]certificate.Hostname, error)`：校验 ctx==nil/Err、r/db nil→unavailable；QueryContext；`items := make([]certificate.Hostname, 0)` 非 nil；逐行 Scan（id/provider_id/payload/created/updated）+ RFC3339Nano→UTC；纯读不走 WithTx；诊断 op/event/phase（opaque）。
- 测试：空库→`[]Hostname{}` 非 nil；CreateHostname 多个→List 返回全部、按 id 升序；重开一致；nil ctx/db。

## 边界
- 只追加 `certificates/types.go`(HostnameFilter) + `store/cloudflare/repository.go`(ListHostnames 段) + `repository_test.go`。不改 CreateProvider/ListProviders/CreateHostname/UpdateHostname/migration。诊断 helper 用 `*ListHostnames*` 命名段避开 ListProviders 的 `*List*`。
- stacked：PR base 为 `zcode/pm12-c01-f53-cloudflare-repo-update-hostname`。
