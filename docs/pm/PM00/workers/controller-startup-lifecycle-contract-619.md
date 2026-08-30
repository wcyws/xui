# PM00 Worker — Controller startup/lifecycle contract (#619)

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

## Task identity

- PM tracking: [#17](https://github.com/wcyws/xui/issues/17)
- Task issue: [#619](https://github.com/wcyws/xui/issues/619)
- Branch: `codex/pm00-controller-startup-lifecycle-619`
- Baseline: `75f10bf985328e5b8d18e7846c3d32ee8a6c66d5`
- Function scope: C00-F04 consumer correction; C00-F05/C00-F06 contract and only the minimum code justified by current seams; existing C02-F01 consumer; PM09-owned C22-F01 provider boundary.

## Goal

Allow the real Controller HTTP/API and SPA lifecycle to start before polling or telemetry exists. Polling is optional for process startup. Missing, initialization-failed, or temporarily unavailable polling must stay visibly unavailable/not-ready; it must never be replaced by a production fake/no-op provider, fabricated snapshot, or false ready state.

## Frozen provider/consumer contract

### Dependency classification

- Hard build/start dependencies: caller-owned migrated `*sql.DB`, real `SecretCodec`, concrete SPA `http.Handler`, and PM00-owned `HTTPServer`.
- Optional dependency: PM09-owned `NodePollingScheduler`. `nil` means not configured/not implemented and is valid composition, not `APP_BUILD_FAILED`.
- PM00 does not implement C22-F01, polling timers, snapshot schema, parser/store, SSH, telemetry, or offline policy.

### Startup order and failure semantics

1. Reject an invalid Controller or hard dependency before side effects.
2. Build the existing C02-F01 router exactly once from `Controller.Services`.
3. Create one child context for all started components.
4. If a scheduler exists, invoke `ScheduleNodePolling(childCtx)` once. Missing scheduler or a synchronous scheduler initialization error marks polling unavailable/not-ready but does **not** prevent HTTP startup.
5. Invoke `HTTPServer.Start(childCtx, handler)` once. HTTP start/runtime failure is hard: cancel the child context and return a structured error with event `APP_START`, phase/component `http_server`, and the original cause reachable through `errors.Is`/`errors.As`.
6. Parent cancellation is normal process shutdown, not a startup failure. Do not wrap it as a fake `APP_START` incident.

Do not rebuild repositories/services, add retries, add a registry/plugin/generic lifecycle framework, or add a second router.

### Ready/unavailable semantics

- HTTP readiness and polling readiness are separate. HTTP may be serving while polling is unavailable.
- Polling states needed by consumers are only: ready after successful scheduler registration; unavailable/not-ready when absent or initialization failed. Preserve the initialization cause internally when one exists.
- Never encode unavailable as an empty successful snapshot, zero metrics, offline node proof, or stale/mock data.
- Existing PM00 HTTP common behavior is canonical: a polling/telemetry API handler returns shared `errors.CodeUnavailable`, which maps to HTTP 503 with wire code `UNAVAILABLE`.
- No telemetry endpoint/DTO exists yet, so this task must not invent one. PM09 owns the future provider/API data contract. PM16 must make the production `ApiProvider` use the real REST client and render 503/unavailable/not-ready; the current mock client is foundation/demo behavior and is not production readiness evidence.

### Context cancellation and shutdown

- The child context is the sole cancellation boundary for HTTP and optional polling.
- Any hard HTTP failure cancels that child context. Optional polling has no separate `Close`; the PM09 provider must stop from context cancellation.
- C00-F06 `ShutdownController(ctx)` is idempotent cancel-once plus a bounded wait for the active start lifecycle to finish. If the current minimal code cannot implement that without extending `HTTPServer`, stop and report the exact seam gap rather than inventing a framework.
- The Controller never closes caller-owned DB, codec, SPA, listener, or provider resources.

## Allowed paths

- `internal/controller/app/**`
- `docs/pm/PM00/README.md`
- this Worker note

Do not modify global governance/status/catalog/source planning, PM09/PM16 paths, `cmd/`, polling/telemetry, Web code, N02, PM06 transport/model, N08-F03, or unrelated tests.

## Minimum proof

- `BuildController` succeeds with `NodePollingScheduler == nil` while continuing to reject each missing hard dependency.
- If C00-F05 is implemented within the existing seam: missing and initialization-failed polling both still reach HTTP exactly once; scheduler success and HTTP receive the same child context; HTTP hard failure preserves cause and cancels polling; parent cancellation is normal.
- If C00-F06 is implemented: repeated shutdown is safe and waiting is bounded by the caller context.
- Run only: focused `go test ./internal/controller/app -run '<exact affected tests>' -count=1`, `gofmt -l` on changed Go files, `git diff --check`, and strict allowed-path audit.

## Worker result

- First startup gate attempt stopped before any repository change because the worktree was detached at `50964ba2ad42d340ed5cc69c3386dd8e90f28581`; PM then checked out `codex/pm00-controller-startup-lifecycle-619` in the same clean worktree, preserving the kickoff HEAD and upstream branch.
- C00-F04 is implemented minimally: `NodePollingScheduler` may be nil or typed-nil while DB, SecretCodec, SPA, and HTTPServer validation remains unchanged. No scheduler/provider, fake/no-op, router, or caller-owned resource lifecycle was added.
- C00-F05 and C00-F06 remain contract-frozen but code-blocked in this slice. The existing `HTTPServer.Start(ctx, handler) error` seam provides no externally owned child-cancel or active-start wait handle; implementing either lifecycle function would require persistent lifecycle state/policy or an extended HTTPServer seam. Per PM guardrail, no `StartController`, `ShutdownController`, mutex, readiness state, extra interface, or new file was added.
- Focused proof: `go test ./internal/controller/app -run '^TestBuildController$' -count=1` passed, including nil/typed-nil optional scheduler cases and all existing hard-dependency rejection cases.
- PM acceptance: initial product head `9d1bed4269273a473c994cc34094b1a3d31c15c1` received Spec 0 findings and one Standards finding for the stale `Dependencies` comment. The same Worker corrected only that comment; accepted code head `5c5345f402e96b20f8b6504888de7799c440bb06` is terminal Standards 0 / Spec 0. PM independently reran the focused test, gofmt, diff-check, and strict four-path allowlist successfully. Ready PR: [#620](https://github.com/wcyws/xui/pull/620).

## Stop conditions

Stop and return to PM00 if implementation would require a new API route/DTO, a PM09 or PM16 edit, a polling provider, a production fake/no-op, a new config switch, a generic lifecycle abstraction, or a change to caller-owned resource policy.
