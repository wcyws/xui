# C04-F02 Worker Handoff — UpdateCredential

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

- Function: C04-F02 `UpdateCredential(id, patch)` only
- Native issue: [#117](https://github.com/wcyws/xui/issues/117); PM tracking [#38](https://github.com/wcyws/xui/issues/38)
- Formal Worker task: `019fe635-73ba-7ff3-8d27-ce57e313c0cb`
- Baseline: `origin/main@23c91ca3f4df56354c2f1d7dfd628d5c6c567218`
- Branch: `codex/pm02-c04-f02-update-credential`
- Product commit: `96a60cd4bb8599d28e4bd55f33c1d6e1949ea1ad`
- Ready PR: [#118](https://github.com/wcyws/xui/pull/118), `OPEN / non-draft / CLEAN / MERGEABLE`

## Delivered

`CredentialUpdatePatch` uses pointers for independently optional `name`, `type`, `username`, and `secret`; nil is absent and non-nil is present. `CredentialUpdater.UpdateCredential` validates the patch, calls the exact caller context and ID through C01-F58 `Get` once, preserves a copied ciphertext when `secret` is absent, or copies and sends a present non-empty secret to C04-F06 `Encode` exactly once. It then calls C01-F59 `Update` once with the complete merged entity and projects only the exact returned entity through C04-F05 `MaskCredential`.

Focused tests cover representative single/combined patches, copied ciphertext and plaintext boundaries, exact call order/context/ID, validation and dependency/not-found/Encode/Update causes, zero writes on pre-Update failure, zero view on Update failure, and safe view/diagnostics. Service diagnostics contain no persistence identity or credential material.

## Verification

- `go test ./internal/controller/credentials -run '^TestCredentialUpdater' -count=1` — PASS (single focused run)
- touched Go files formatted with `gofmt`
- product commit `git diff --cached --check` — PASS
- No full, race, vet, security, source/catalog, repetition, coverage, or unrelated gates were run.

## Handoff and limitations

- Initial PM fixed-head review at `8bf612324ad7fd2708b5c29d2cf865946fcc53ca`: Standards 1 actionable P2 / Spec 0; product behavior and scope pass. PM terminal re-review at reviewed head `0dc6760b5c46136cc420435a7351e82cca103e84`: Standards 0 / Spec 0 / Fowler smells 0; the initial P2 is resolved. The fresh PM focused gate passed at `8bf612324ad7fd2708b5c29d2cf865946fcc53ca`; no tests or other gates were rerun for this docs remediation/acceptance sync. This final sync changes only this Worker note and `docs/pm/PM02/README.md`; no product/test changes. PR #118 is Ready for Supervisor, Worker stopped, and no next Function is active.
- The reviewed head is `0dc6760b5c46136cc420435a7351e82cca103e84`; the final delivery head after this docs-only sync is authoritative via live PR metadata and is intentionally not recorded as the reviewed head.
- PM owns fixed-head Standards/Spec review, any remediation routing, and acceptance; Worker does not merge and stops after the single Ready PR. PR #118 is the sole handoff; its live PR metadata is authoritative for the terminal head.
- SSH invalidation, credential event source, credential-to-node mapping, C00-F08, C05-F03, C02-F74, HTTP/router/process, repository/schema/migration/codec behavior, other CRUD, and shared catalogs remain out of scope.
- Until the later event-source/C00-F08/C05-F03 integration exists, already-pooled SSH connections may remain alive through their normal lifecycle; this service does not fake or directly call SSH pool invalidation.
