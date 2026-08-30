# Wave 2 HTTP contract review: C02-F74 HandleUpdateCredential (2026-08-09)

> **Historical Review evidence; not current.** Task-era status, blocker, ownership, next-step and dispatch instructions below are inactive. Confirm retained contract evidence against current canonical, active catalog and code.

## Reviewer output

- 检查范围：`origin/main@c333053ef0ca1ec7314480d75f3f6552e93c5850`、Reviewer route、XUI delivery skill、最新用户规则、PM02 README、tracking [#38](https://github.com/wcyws/xui/issues/38)、Reviewer issue [#120](https://github.com/wcyws/xui/issues/120)、C02-F74/C04-F02/C02-F02/C02-F03 active rows/edges、immutable source contracts、merged C04-F02 与现有 C02-F71/F72/F73/common handler 代码和 focused tests。
- 结论：active C02-F74 的 `SSHCredentialView` 不存在，必须纠正为唯一真实 `CredentialView{Name, Type, UpdatedAt}`。C02-F74 只负责 HTTP patch DTO、path ID、exact request context、一次 C04-F02 调用和既有 C02-F03 serializer；不接收 entity、不重做 masking。
- PM/Wave 建议：本 docs/catalog PR 合并后 C02-F74 可由一个新的正式 PM02/Worker 链实现。Reviewer 不创建 PM/Worker、不启动相邻 Function、不合并本 PR。
- 接口或路径决定：JSON body 只识别 independently optional `name/type/username/secret`；credential ID 只取 `r.PathValue("id")`。handler 精确调用 `common.DecodeJSON` 一次、C04-F02 一次，再调用 context-aware `common.WriteAPIResultContext` 写 `CredentialView` envelope。
- Reference 动作：无。merged provider、common adapter 与同包三个既有 handler 已足以裁决。
- 真实阻塞：C02-F74 isolated handler 本身无 provider blocker；router/Controller process 尚未闭合，因此完成 handler 不等于用户可访问 REST。SSH invalidation/event-source、credential-to-node mapping、C00-F08/C05-F03 仍是后续 PM00/PM03 integration boundary，不属于本 Function。
- 下一步：Supervisor 合并 sole Ready PR 后创建新的 PM02 Session；PM 只冻结 C02-F74 Worker task，Worker 只实现该 handler 和最小 focused tests。

## Evidence and correction

- Merged `CredentialUpdater.UpdateCredential(ctx,id,patch)` returns `CredentialView`, produced by the unique C04-F05 projection from the entity actually returned by repository Update.
- `CredentialView` has exactly JSON `name`, `type`, and `updated_at`. No `SSHCredentialView` Go type exists. Persistence ID, username, secret/ciphertext and CreatedAt remain outside the public view.
- Existing C02-F71/F72/F73 handlers all consume service-owned `CredentialView`, pass the exact request context, and use `common.WriteAPIResultContext`; none constructs a second credential projection.
- Existing C02-F72 proves a body-bearing credential handler uses `common.DecodeJSON` and stops before its service on decode failure. C02-F73 proves credential ID comes only from `r.PathValue("id")` and service/writer causes remain observable.
- Active C02-F74 direct edges are already correct and remain exactly `C04-F02`, `C02-F02`, and `C02-F03`. No edge is added or removed; active totals stay 541 Functions / 1598 points / 647 unique edges.
- Immutable `docs/source/planning_v2.0/` remains unchanged historical planning evidence, including its legacy `SSHCredentialView` spelling.

## Frozen handler contract

The HTTP request DTO is exactly:

```go
type UpdateCredentialRequest struct {
	Name     *string                           `json:"name"`
	Type     *credentials.CredentialKind       `json:"type"`
	Username *string                           `json:"username"`
	Secret   *string                           `json:"secret"`
}
```

The narrow service seam is exactly compatible with merged C04-F02:

```go
type CredentialUpdater interface {
	UpdateCredential(context.Context, string, credentials.CredentialUpdatePatch) (credentials.CredentialView, error)
}
```

1. Reject nil/unusable response writer or nil request without panic. For a valid request, retain the exact `r.Context()`; do not substitute `context.Background()`.
2. Require a non-nil/non-typed-nil updater dependency using the established credential-handler pattern. Dependency failure writes the safe `CredentialView` error envelope and preserves writer failure observability.
3. Call `common.DecodeJSON(r,&request)` exactly once. Empty, malformed, oversized, wrong-type or multiple-value bodies keep C02-F02 `API_BAD_JSON`; decode failure performs zero C04-F02 calls.
4. The only recognized logical body fields are `name`, `type`, `username`, and `secret`. Existing C02-F02 uses the standard JSON decoder without `DisallowUnknownFields`, so unknown keys retain that common behavior and are not independently parsed by C02-F74.
5. Pointer fields preserve omitted versus present non-null values, including explicitly present empty strings for service validation. Under standard `encoding/json`, explicit JSON `null` decodes to nil and therefore has the same preserve/no-change meaning as omission; this handler does not introduce a custom presence wrapper.
6. Read the credential ID only from `r.PathValue("id")`, without trim, normalization, query fallback or body field. C04-F02 owns ID and patch validation.
7. Translate the DTO field-for-field to `CredentialUpdatePatch`. A present secret becomes a newly allocated `[]byte` referenced by `Patch.Secret`; omitted/null secret remains nil. Do not log, persist, echo or place plaintext into diagnostics.
8. Call C04-F02 exactly once with the exact request context, exact path ID and translated patch. Do not call repositories, codec, C04-F05, SSH, event or invalidation code from the HTTP adapter.
9. On service success, pass the exact returned `CredentialView` to `common.WriteAPIResultContext(w,ctx,result.Ok(view))` once and return its writer error, if any.
10. On decode, dependency or service failure, write exactly one typed `result.Err[CredentialView]` through the same context-aware serializer. Return the original primary cause unchanged when writing succeeds; if writing also fails, preserve both causes with the package's existing `errors.Join` pattern. Never return a partial view.
11. Keep stable event `API_CREDENTIAL_UPDATE` and a handler-specific operation/phase context for adapter-owned dependency errors. Provider errors remain provider-owned and are not reclassified by this handler.

Constructor/`ServeHTTP` selection mechanics may follow the existing package pattern, but cannot change the observable contract above. C02-F74 completion only proves the isolated handler; it does not claim route registration or Controller startup.

## Explicit remaining boundaries

- No SSH pool invalidation, credential event-source, credential-to-node mapping, C00-F08 or C05-F03.
- No router/process/app registration and no public REST closure claim.
- No other credential/Node CRUD, repository, schema, migration, codec or projection change.
- No PM00 common refactor, immutable source rewrite, new shared DTO system or custom JSON presence framework.
- No product/test code in this Reviewer PR; a future Worker owns the smallest focused handler implementation and tests.

## Allowed paths and minimal verification

This Reviewer delivery changes only:

- `docs/catalog/active_function_ownership.csv`
- `docs/core/REVIEW_2026-08-09_WAVE2_STAGE_C02_F74.md`
- `docs/core/STATUS.md`
- `docs/pm/PM02/README.md`

Required checks are limited to `git diff --check`, exact four-path audit, active ownership/call integrity and exact C02-F74 row/edges, immutable source diff/audit/hash integrity. No product tests, full/race/vet/security/build or unrelated gates.

Fresh Reviewer results:

- `git diff --check`: PASS; exact changed-path set is the four paths above.
- active ownership: 541 rows / 541 unique IDs / 1598 points / zero missing PM.
- active calls: 647 rows / 647 unique edges / zero missing endpoints; C02-F74 direct callees exact and ordered as C04-F02/C02-F02/C02-F03, with no incoming active edge.
- C02-F74 active row: PM02, exact optional path/body input, `CredentialView` output and unchanged direct calls: PASS.
- immutable source audit: 22/22 PASS; source hash manifest: 23/23 OK; `docs/source/planning_v2.0/` diff against `origin/main`: empty.
- Product tests, full/race/vet/security/build and unrelated gates were not run, as required for this docs/catalog-only correction.

## Ready handoff

- Reviewer issue: [#120](https://github.com/wcyws/xui/issues/120).
- Sole Ready PR: [#121](https://github.com/wcyws/xui/pull/121), branch `codex/reviewer-c02-f74-contract`.
- Reviewer returns the terminal exact head after this handoff sync; Reviewer does not merge.
- Supervisor owns merge and branch/session lifecycle, then may create the next formal PM02 Session from merged main.
