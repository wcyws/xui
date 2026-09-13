# Wave 2 HTTP contract review: C02-F74 HandleUpdateCredential (2026-08-09)

## Evidence and correction

- Merged `CredentialUpdater.UpdateCredential(ctx,id,patch)` returns `CredentialView`, produced by the unique C04-F05 projection from the entity actually returned by repository Update.
- `CredentialView` has exactly JSON `name`, `type`, and `updated_at`. No `SSHCredentialView` Go type exists. Persistence ID, username, secret/ciphertext and CreatedAt remain outside the public view.
- Existing C02-F71/F72/F73 handlers all consume service-owned `CredentialView`, pass the exact request context, and use `common.WriteAPIResultContext`; none constructs a second credential projection.
- Existing C02-F72 proves a body-bearing credential handler uses `common.DecodeJSON` and stops before its service on decode failure. C02-F73 proves credential ID comes only from `r.PathValue("id")` and service/writer causes remain observable.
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
- active calls: 647 rows / 647 unique edges / zero missing endpoints; C02-F74 direct callees exact and ordered as C04-F02/C02-F02/C02-F03, with no incoming active edge.
- C02-F74 active row: PM02, exact optional path/body input, `CredentialView` output and unchanged direct calls: PASS.
- immutable source audit: 22/22 PASS; source hash manifest: 23/23 OK; `docs/source/planning_v2.0/` diff against `origin/main`: empty.
- Product tests, full/race/vet/security/build and unrelated gates were not run, as required for this docs/catalog-only correction.
