# Wave 2 contract/catalog conflict review: C04-F02 UpdateCredential (2026-08-09)

> **Historical Review evidence; not current.** Task-era status, blocker, ownership, next-step and dispatch instructions below are inactive. Confirm retained contract evidence against current canonical, active catalog and code.

## Reviewer output

- 检查范围：`origin/main@8c4aa44f7787fb854229cded8e46e430b8ddcef2`、Reviewer route、XUI delivery skill、最新用户规则、PM02 README、tracking [#38](https://github.com/wcyws/xui/issues/38#issuecomment-5231154692)、Reviewer issue [#115](https://github.com/wcyws/xui/issues/115)、C04-F02/C04-F05/C04-F06/C01-F58/C01-F59/C02-F74/C00-F08/C05-F03 source 与 active catalogs/edges，以及真实 credentials/provider 代码。
- 结论：这是 active catalog drift。C04-F02 成功返回现有三字段 `CredentialView`，不是 persistence `SSHCredential`；服务严格执行 `Get -> optional Encode -> Update -> MaskCredential`，active graph 新增唯一 `C04-F02 -> C04-F05` edge。
- PM/Wave 建议：现有正式 PM02 task `019fe620-8217-7741-8f0b-74b41d242902` 保持 active/contract-blocked 并等待本纯 docs/catalog PR。合并后 Supervisor 恢复同一 PM Session，由该 PM 冻结一个 C04-F02 Worker contract 并创建唯一 Worker；不创建替代 PM，不提前启动 C02-F74、router/process 或其他 CRUD。
- 接口或路径决定：patch 字段全部 optional；secret absent 保留既有 ciphertext，secret present 必须为非空并先 Encode。成功 Update 返回的 entity 交给唯一 C04-F05 projection；失败不返回 partial view。
- Reference 动作：无。当前 source/active contracts、已合并 provider 代码和 #38 live evidence 足以裁决。
- 真实阻塞：SSH pool invalidation 不属于 C04-F02 的可实现直连。唯一登记路径是 C00-F08 `WireCredentialInvalidation` 调用 C05-F03 `CloseConnection(nodeID)`；C05-F03 未实现且不存在已登记/已实现的 credential event-source。禁止 fake/no-op/direct pool call；该端到端副作用保留为后续 PM00/PM03 integration blocker。
- 下一步：Supervisor 合并本 PR 后恢复同一 PM02 task。PM 只创建 C04-F02 Worker；后续另行实现 event-source、C05-F03 与 C00-F08，并用真实 credential-to-node mapping 证明 affected connections 被关闭。

## Evidence and conflict

```text
UpdateCredential(id, optional patch)
  -> C01-F58 Repository.Get(id)
  -> overlay optional name/type/username
  -> if secret present: C04-F06 SecretCodec.Encode(secret)
     else: preserve existing EncryptedSecret
  -> C01-F59 Repository.Update(merged entity)
  -> C04-F05 MaskCredential(updated entity)
  -> CredentialView{Name, Type, UpdatedAt}

Later integration, not this service slice:
credential event-source -> C00-F08 WireCredentialInvalidation -> C05-F03 CloseConnection(nodeID)
```

- Immutable source C04-F02 and pre-ruling active C04-F02 both returned `SSHCredential`, while C02-F74 already requires `SSHCredentialView`. The HTTP-facing seam therefore could not consume the service without exposing or independently filtering an entity.
- Real `SSHCredential` necessarily contains ID, Username, EncryptedSecret and CreatedAt. Real C04-F05 is the sole entity-to-public projection and returns exactly `CredentialView{Name, Type, UpdatedAt}`.
- C01-F58 provides the current complete entity; C01-F59 preserves ID/CreatedAt, updates the four mutable persisted fields and owns the new UTC UpdatedAt. Masking the entity returned by C01-F59 therefore exposes the actual committed timestamp without re-reading.
- Active C04-F02 registered only Encode/Get/Update. Returning the safe view requires the missing direct C04-F05 edge; this is an active implementation-contract correction, not a source rewrite.
- The catalog's legacy debug statement “通知 SSH Pool 丢弃相关连接” describes an end-to-end intention, not an available C04-F02 callee. Active edges register only C00-F08 -> C05-F03 for invalidation. PM03 is still unstarted, C05-F03 has no implementation, and no credential event-source Function or code exists.

## Frozen optional patch semantics

1. The logical patch contains optional `name`, `type`, `username`, and `secret`. Omitted means preserve the corresponding persisted field; an explicitly present value is not treated as omission.
2. C04-F02 passes the exact caller context and credential ID to C01-F58 once. Invalid/dependency/Get/not-found failure stops before Encode or Update and preserves the underlying cause according to existing PM02 conventions.
3. A missing secret preserves a fresh copy of the existing `EncryptedSecret` bytes. C04-F06 is not called.
4. A present secret must be non-empty after the PM-owned input validity checks, is copied into the codec boundary, and is encoded exactly once before Update. Plaintext does not enter the entity, repository, returned view, diagnostics, or logs.
5. Name/type/username present values replace the corresponding current values after validation. ID and CreatedAt always come from Get and cannot be patched. UpdatedAt remains repository-owned; caller patch timestamps are not accepted.
6. Encode or validation failure stops before Update. C01-F59 is called exactly once only after a complete merged entity exists. Its error/cause is returned without MaskCredential or a partial view.
7. On Update success, C04-F02 passes the exact returned entity to C04-F05 and returns that exact `CredentialView`. It does not re-read, construct a parallel DTO, or expose entity fields.
8. Patch DTO spelling, pointer/optional representation, constructor seams and the smallest focused tests remain PM/Worker implementation details, provided absent versus present is unambiguous.

## Frozen return and invalidation boundaries

1. C04-F02's exact successful return type is existing `credentials.CredentialView`; legacy `SSHCredentialView` denotes the same unique public realization, not another Go type.
2. The view remains exactly JSON `name/type/updated_at`; no ID, username, plaintext, ciphertext/encrypted secret, CreatedAt or parallel projection is added.
3. C02-F74 will consume C04-F02's view and the existing PM00 common serializer. It must not receive/redact an entity or directly call C04-F05.
4. C04-F02 must not import PM03 SSH packages, receive an SSH pool, call C05-F03, publish to an invented bus, or claim invalidation through a fake/no-op seam.
5. Updating a credential before the later integration exists can leave already-pooled connections alive until their normal lifecycle ends. This is an honest known product limitation, not a completed side effect.
6. The integration blocker closes only when a real credential-change event source and credential-to-affected-node mapping feed C00-F08, C05-F03 is implemented, and focused integration evidence proves the actual pool connections are discarded. Those functions/ownerships remain PM00/PM03 work and are not absorbed into PM02.

## Active versus immutable source catalog

- Correct active C04-F02 output from `SSHCredential` to canonical `CredentialView`.
- Add C04-F05 to C04-F02 active callees and C04-F02 to C04-F05 active callers.
- Add the single active edge `C04-F02 -> C04-F05`; C02-F74 remains a caller of C04-F02 and gains no projection edge.
- Clarify the active C04-F02 debug/integration note so it does not claim an unavailable direct pool side effect.
- Active totals become **541 rows / 541 unique Functions / 1598 points / 647 rows / 647 unique edges**, with zero missing PM and zero missing endpoint.
- `docs/source/planning_v2.0/` remains the immutable original snapshot at 641 source edges, 22/22 audit checks and 23/23 hash entries. Its entity output and high-level pool note remain historical planning evidence.

## Allowed paths and handoff

This Reviewer delivery may change only:

- `docs/catalog/active_function_ownership.csv`
- `docs/catalog/active_call_edges.csv`
- `docs/core/REVIEW_2026-08-09_WAVE2_STAGE_C04_F02.md`
- `docs/core/STATUS.md`
- `docs/pm/PM02/README.md`

No product code, tests, immutable source planning, hash manifest, user/route/skill, PM03, Worker note, dependency, migration, router or process path is authorized.

After merge, the PM/Worker scope is C04-F02 only under `internal/controller/credentials/**` plus its PM-owned note/status. It must not implement C02-F74, change codec/repository/projection behavior, invent invalidation/event infrastructure, modify PM00/PM03 paths, add router/process wiring, or start another Function.

## Minimal verification

- `git diff --check` and exact five-path audit.
- Source audit 22/22; source hash manifest 23/23; source planning diff empty.
- Active ownership: 541 rows / 541 unique IDs / 1598 points / zero missing PM.
- Active calls: 647 rows / 647 unique edges / zero duplicates / zero missing endpoints.
- C04-F02 output/callees exact; C04-F05 callers include C04-F01/C04-F02/C04-F08/C04-F09; C02-F74 still calls C04-F02 and has no C04-F05 edge; C00-F08 -> C05-F03 remains the only registered invalidation edge.
- No product, full repository, race, security, vet or build gate: this PR changes only docs/catalog.

## Ready handoff

- Reviewer issue: [#115](https://github.com/wcyws/xui/issues/115).
- Sole Ready PR: [#116](https://github.com/wcyws/xui/pull/116), branch `codex/reviewer-c04-f02-contract`; exact terminal head is authoritative in live PR metadata and the final Reviewer handoff.
- Reviewer does not merge. This formal Reviewer Session ends after exact-head/minimal-gate handoff; Supervisor owns merge and branch lifecycle, then resumes existing PM02 task `019fe620-8217-7741-8f0b-74b41d242902`.
