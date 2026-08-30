# C02-F75 — HandleDeleteCredential

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

- PM: PM02
- Worker issue: [#161](https://github.com/wcyws/xui/issues/161)
- PM tracking: [#38](https://github.com/wcyws/xui/issues/38)
- Branch: `pm02/c02-f75-delete-credential`
- Baseline: `e2146a6cd98337fb79f89425885897a98ac60339`
- Formal Worker Session: `019fefa7-bcad-7990-8e15-51ec07dd8597`
- Status: merged and post-merge verified; Worker Session archived; no Active Worker

## Goal and direct flow

Implement only C02-F75 for canonical bodyless
`DELETE /api/v1/credentials/{id}`:

```text
exact r.Context() + exact r.PathValue("id")
  -> C04-F03 DeleteCredential(ctx, id) exactly once
  -> C02-F03 WriteAPIResultContext with typed DeleteReport
```

The handler reads no body and calls no decoder. It does not trim or normalize
the ID, inspect query parameters, accept a body ID, or add fallback extraction.

## Interfaces and error behavior

- Add the narrow `CredentialDeleter` seam:
  `DeleteCredential(context.Context, string) (credentials.DeleteReport, error)`.
- Success serializes the exact returned `DeleteReport` once through the existing
  context-aware serializer.
- Dependency and service failures serialize one typed `result.Err[DeleteReport]`.
  If writing succeeds, return the original primary error; if writing also fails,
  preserve both causes with the existing package `joinErrors`.
- Nil/typed-nil deleter dependency diagnostics use event
  `API_CREDENTIAL_DELETE`, operation
  `httpapi.credentials.HandleDeleteCredential`, phase `dependencies`, and safe
  `credential_id` context.
- Service errors, including `CREDENTIAL_IN_USE`, pass through unchanged. The
  adapter does not access or classify repository, DB, SQLite, driver, or node
  reference details.

## Allowed paths

- `internal/controller/httpapi/credentials/handler.go`
- `internal/controller/httpapi/credentials/handler_test.go`
- `docs/pm/PM02/README.md`
- this Worker note

## Minimal proof

Run exactly the focused C02-F75 handler test command needed to prove:

- request body is never read, exact context/path ID reach C04-F03 once, and the
  exact success `DeleteReport` is serialized;
- nil and typed-nil dependency diagnostics match the frozen event/op/phase;
- representative service errors retain identity/cause, including
  `CREDENTIAL_IN_USE`;
- one service plus broken-writer case preserves both causes.

Do not repeat repository/FK integration or add generic stream, replay, broad
error, race, full-suite, vet, coverage, security, or governance matrices.

## Out of scope and remaining blocker

No router/process/C02-F01, route registration, SSH, event wiring,
credential-to-node lookup, common refactor, DTO framework, other CRUD, catalog,
global docs, or next Function. Even when C02-F75 is complete, the user-visible
credential REST route remains blocked by C02-F01 router/process composition.

## Handoff evidence

- Startup accepted by PM in the existing Worker worktree on branch
  `pm02/c02-f75-delete-credential`, with baseline `ddbdd80950640faa69d82c013917badb36c437bd`
  descending from `e2146a6cd98337fb79f89425885897a98ac60339`.
- Product changes are limited to `internal/controller/httpapi/credentials/handler.go`
  and `internal/controller/httpapi/credentials/handler_test.go`.
- The handler adds the narrow C04-F03 deleter seam and canonical bodyless delete
  flow; tests cover body unread, exact path/context delegation and typed report,
  nil/typed-nil diagnostics, unchanged `CREDENTIAL_IN_USE` service identity/cause,
  and service-plus-writer dual causes.
- Focused verification: `go test ./internal/controller/httpapi/credentials -run '^TestHandleDeleteCredential' -count=1`
  — PASS (exit 0, `0.005s`). Post-test `git diff --check` — PASS.
- No repository/FK integration, generic stream/replay matrix, full/race/vet/security/
  coverage/governance gate, router/process, or next Function work was performed.
- Product commit: `cb89c9e94bf5424bf1e45cb05841282e945a6726`.
- Product PR [#162](https://github.com/wcyws/xui/pull/162) exact head
  `5ff4bc638d68e40d79080c7c69cf3b5decc1ce13` was merged to `main` as
  `d4555de64bea562e2d150562bd86273a5a7edd02`; issue
  [#161](https://github.com/wcyws/xui/issues/161) is CLOSED.
- PM terminal docs-truth re-review after same-PR remediation commit
  `9a4aa8d643e01b975abd8104128e3f68fd7bee7e`: Standards 0 / Spec 0.
  Product-equivalent focused PASS remains from `b3a59008d6649b7f0fe5e43a0d792d874c3d6a1f`;
  PM did not rerun product tests after the pre-merge docs-only sync.
- Same-PR remediation commit `9a4aa8d643e01b975abd8104128e3f68fd7bee7e` is
  complete. PM terminal acceptance changes only PM02 lifecycle/handoff truth and
  this Worker note. Supervisor independently ran the focused handler command on
  exact merged `main@d4555de64bea562e2d150562bd86273a5a7edd02`: PASS
  (`0.004s`). The remote and local product branches are deleted; Worker Session
  `019fefa7-bcad-7990-8e15-51ec07dd8597` is archived and there is no Active
  Worker. No product test was rerun during docs-only closeout, and no next
  Function started. The isolated handler is complete; the user-visible
  credential REST route remains blocked by C02-F01 router/process composition.
