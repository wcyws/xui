任务：C01-F53 — `CloudflareRepo.UpdateHostname(ctx, hostname)`（stacked on C01-F52）
Worker：Zcode subagent（GLM）／PM：Zcode（PM12）
代码分支：`zcode/pm12-c01-f53-cloudflare-repo-update-hostname`（基于 `zcode/pm12-c01-f52-cloudflare-repo-create-hostname`，stacked）。

## 目标

store/cloudflare 包追加 `UpdateHostname`（更新 provider_id/payload）。镜像 C01-F42 TemplateRepo.Update（事务内 SELECT created_at + UPDATE）。**纯追加：不改 CreateProvider/ListProviders/CreateHostname。**

## Contract（C01-F53）

- input/output `Hostname`；错误/事件 `CLOUDFLARE_REPO_UPDATE_HOSTNAME` / `cloudflare.repo_update_hostname_failed`；id 不存在→`CodeNotFound`。

## Update 语义（参照 TemplateRepo.Update / CreateProvider）

- 事务内：`SELECT created_at FROM hostnames WHERE id = ?` → ErrNoRows→NotFound；再 `UPDATE hostnames SET provider_id = ?, payload = ?, updated_at = ? WHERE id = ?`。
- mutable：provider_id、payload（opaque 克隆）；`updated_at = now`（一次性 UTC）；**不改 created_at**（返回 SELECT 原值）。
- 校验：ctx/validate（id/provider_id 非空、payload 非空）/dep。**不校验 provider_id 存在**（callee none）。
- 返回 `Hostname{ID, ProviderID, Payload: <克隆>, CreatedAt: <SELECT>, UpdatedAt: now}`。
- 诊断 op/event/phase/hostname_id（opaque）；helper 用 `*UpdateHostname*` 命名段避开既有。

## 实现要点

- `repository.go` 追加：常量 `EventCloudflareRepoUpdateHostname`/`Code...UpdateHostnameFailed`/`operationUpdateHostname`、`selectHostnameCreatedAtSQL`、`updateHostnameSQL`；`func (r *Repository) UpdateHostname(ctx, input) (certificate.Hostname, error)`，参照 Template Update（C01-F42）/credentials update.go 结构。
- 测试：Create 后 Update 改 provider_id/payload→重开库读回新值、created_at 不变；Update 不存在 id→NotFound；invalid；nil ctx/dep；事务失败不改既有行。

## 边界
- 只追加 `store/cloudflare/repository.go`（UpdateHostname 段）+ `repository_test.go`。不改 CreateProvider/ListProviders/CreateHostname/migration/types。
- stacked：PR base 为 `zcode/pm12-c01-f52-cloudflare-repo-create-hostname`。
