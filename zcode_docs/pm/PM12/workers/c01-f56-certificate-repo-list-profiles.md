任务：C01-F56 — `CertificateRepo.ListProfiles(ctx, filter)`（stacked on C01-F55，PM12 repository 收尾）
Worker：Zcode subagent（GLM）／PM：Zcode（PM12）
代码分支：`zcode/pm12-c01-f56-certificate-repo-list-profiles`（基于 `zcode/pm12-c01-f55-certificate-repo-create-profile`，stacked）。

## 目标

store/certificates 包追加 `ListProfiles`（列全部 certificate profile）。镜像 ListProviders（C01-F51）。types.go 追加 `CertificateProfileFilter` seam。**纯追加。PM12 repository 层（Cloudflare CloudflareRepo + CertificateRepo）至此完整（C01-F50..F56）。**

## Contract（C01-F56）

- input `CertificateProfileFilter` → output `[]CertificateProfile`；错误/事件 `CERTIFICATE_REPO_LIST_PROFILES` / `certificates.repo_list_profiles_failed`。
- 验证：空集合（非 nil）、确定性排序（id 升序）、重开库后一致。

## 实现要点（PM freeze，参照 ListProviders）

- `internal/controller/certificates/types.go` 追加 `type CertificateProfileFilter struct{}`（filter seam，当前无字段）。
- `internal/controller/store/certificates/repository.go` 追加：常量 `EventCertificateRepoListProfiles`/`Code...ListProfilesFailed`/`operationList`、`selectProfileListSQL`（`SELECT id, name, payload, created_at, updated_at FROM certificate_profiles ORDER BY id ASC`）；`func (r *Repository) ListProfiles(ctx, filter <alias>.CertificateProfileFilter) ([]<alias>.CertificateProfile, error)`（alias 同 CreateProfile 的 `certmodel`）：校验 ctx==nil/Err、r/db nil→unavailable；QueryContext；`items := make([]<alias>.CertificateProfile, 0)` 非 nil；逐行 Scan（id/name/payload/created/updated）+ RFC3339Nano→UTC；纯读不走 WithTx；诊断 op/event/phase（opaque）。
- 测试：空库→`[]CertificateProfile{}` 非 nil；CreateProfile 多个→List 返回全部、按 id 升序；重开一致；nil ctx/db。

## 边界
- 只追加 `certificates/types.go`(CertificateProfileFilter) + `store/certificates/repository.go`(ListProfiles 段) + `repository_test.go`。不改 CreateProfile/migration。诊断 helper 用 `*List*` 命名段避开 CreateProfile 的 `*Create*`。
- stacked：PR base 为 `zcode/pm12-c01-f55-certificate-repo-create-profile`。
