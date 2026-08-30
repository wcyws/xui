# C02-F74 `HandleUpdateCredential` — Worker handoff

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

- PM: PM02 — Node Inventory, Credentials & Repositories
- Function: `C02-F74 HandleUpdateCredential(w,r)` only
- Worker issue: [#122](https://github.com/wcyws/xui/issues/122); PM tracking: [#38](https://github.com/wcyws/xui/issues/38)
- Formal Worker task: `019fe658-af73-7592-9201-8be60359d9f4`
- Model/reasoning: `gpt-5.6-luna` / `max`
- Identity: `wcyws`, `HOME=/home/wcyws`, `CODEX_HOME=/home/wcyws/.codex`
- Worktree: `/home/wcyws/.codex/worktrees/b826/xui`
- Baseline: `origin/main@a7cb841804eaddb24b5e2b6fd16742897a5ccf25`
- Branch: `codex/pm02-c02-f74-update-credential`
- Product commit: `01f1eb6` (`feat(pm02): add credential update HTTP handler`)
- Ready PR: [#123](https://github.com/wcyws/xui/pull/123), `OPEN / non-draft / CLEAN / MERGEABLE / unmerged`

## Delivered

The handler owns the exact optional pointer DTO with JSON fields `name`, `type`, `username`, and `secret`; reads the credential ID only from `r.PathValue("id")`; retains the exact request context; calls `common.DecodeJSON` once; translates field-for-field to the merged C04-F02 `CredentialUpdatePatch`; and calls `CredentialUpdater.UpdateCredential` once. A present non-null secret is copied into freshly allocated bytes, while omission and explicit JSON `null` remain nil. Unknown keys retain the common decoder behavior.

Success and typed failures use the existing context-aware `common.WriteAPIResultContext` with the existing three-field `CredentialView{Name, Type, UpdatedAt}`. Decode, dependency, and service failures stop later business calls. The original primary cause is returned when writing succeeds; `errors.Join` preserves primary and writer causes when both fail. Adapter-owned dependency errors retain `API_CREDENTIAL_UPDATE` and `httpapi.credentials.HandleUpdateCredential` context.

Allowed product paths were only:

- `internal/controller/httpapi/credentials/handler.go`
- `internal/controller/httpapi/credentials/handler_test.go`

## Verification

- `go test ./internal/controller/httpapi/credentials -run '^TestHandleUpdateCredential' -count=1` — PASS (single required run)
- touched Go files formatted with `gofmt`
- `git diff --check` — PASS
- product commit `git diff --cached --check` — PASS
- no full, race, vet, security, source/catalog, repetition, coverage, build, or unrelated gate was run

Focused tests cover exact patch/path/context/service-call behavior, unknown-key acceptance, fresh present-secret bytes, omitted/null secret semantics, exact three-field result serialization, bad-JSON short-circuiting, typed dependency context, service error mapping, and joined writer/service causes.

## Handoff and boundaries

- The required Worker note and PM02 README are the only documentation changes. PR #123 is the sole non-draft Ready PR and includes `Closes #122` and `Refs #38`; PM owns fixed-head Standards/Spec review and any same-branch remediation. Worker does not merge and does not start another Function.
- Initial PM fixed-head review at `532749e9e532053f9e97f32feabd4ff469ffd1a4`: Standards `0` documented-standard violations, Spec `0` actionable product behavior/scope findings, and Fowler baseline smells `0`.
- PM waived two helper-only, nonactionable evidence-expansion judgments: (1) duplicate nil-request/writer and decode/dependency-plus-writer permutations are unnecessary because the handler uses the established preamble/common serializer/`joinErrors` shape and the current-function suite directly proves bad-JSON short-circuit, typed dependency mapping, service-error mapping, and joined service-plus-writer causes; (2) exhaustive empty/omitted permutations for every pointer field are unnecessary because the suite proves present non-nil pointers and omitted/null secret nil behavior while the implementation directly assigns the standard pointer DTO field-for-field, and adding them would violate the minimum/simple/current-function single focused-run budget.
- The focused command `go test ./internal/controller/httpapi/credentials -run '^TestHandleUpdateCredential' -count=1` ran exactly once at product-equivalent head `532749e9e532053f9e97f32feabd4ff469ffd1a4` and passed; it was not rerun after this docs-only sync.
- PM terminal acceptance is complete and PR #123 is Ready for Supervisor. This sync does not merge the PR or start the next Function. The final delivery head remains authoritative from live PR metadata after this sync.
- No router/process/app registration, SSH invalidation/event source/credential-to-node mapping, C00-F08/C05-F03, repository/schema/migration/codec/projection/common refactor, other CRUD, or adjacent Function was changed.
