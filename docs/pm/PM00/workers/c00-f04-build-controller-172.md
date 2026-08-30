# PM00 Worker: C00-F04 BuildController (#172)

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

## Contract

- Branch: `pm00/c00-f04-build-controller`
- Baseline: `b17163d134e0dabc77d721b9c86c35a76f329499`
- Worker Session: `019feff6-9897-7b30-8603-991b5df4b39f`
- Parent tracking: [Issue #17](https://github.com/wcyws/xui/issues/17)
- Function issue: [Issue #172](https://github.com/wcyws/xui/issues/172)
- Allowed paths: `internal/controller/app/controller.go`, `internal/controller/app/controller_test.go`, and this note only.

## Scope

`BuildController(Dependencies) -> (*Controller, error)` composes one
`storecore.Transactor`, one credential repository, and the five existing real
credential services on one caller-owned, already-open/migrated `*sql.DB`.
`Controller` retains the resulting `httpapi.Services`, injected concrete SPA,
`HTTPServer`, and `NodePollingScheduler` seams. Composition starts nothing and
does not open, migrate, close, route, serve, poll, or create any process
framework.

Dependency failures use the stable `APP_BUILD_COMPONENT` event and
`phase=dependencies` context while retaining the underlying cause.

## Exclusions

No `BuildRouter`, HTTP server or scheduler invocation; no DB lifecycle,
command/config/static filesystem, SSH, Compiler, TaskRunner, registry,
plugin/lifecycle framework, fake/no-op production polling, C00-F05, C22-F01,
C00-F01, event wiring, adjacent CRUD, security/governance, or broad tests.

## Evidence

- RED: not run; the verified baseline did not contain the C00-F04 target files.
- GREEN: `go test ./internal/controller/app -run ^TestBuildController -count=1` -> `ok github.com/wcyws/xui/internal/controller/app 0.019s`.
- Required focused command: `go test ./internal/controller/app -run ^TestBuildController -count=1`.
- Formatting/checks: `gofmt` completed for both changed Go files; `git diff --check` PASS; exact allowed-path audit PASS for the three paths above.
- Implementation commit: `97b4d6e5d822525e81b3d73a51303538d13e2bbc`.
- PR: [#173](https://github.com/wcyws/xui/pull/173), titled `[PM00][C00-F04] build minimal real Controller composition`; branch is pushed and the PR references #172 and #17 without closing either.

## Review and handoff

- Read-only Standards review: 0 hard findings. The only noted judgement calls were
  package-local `isNilLike` duplication and a test-only fixture clump; both remain
  within the exact minimal scope.
- Read-only Spec review: 0 missing, scope-creep, or wrong-behavior findings.
- Handoff: PM00 may accept C00-F04; the next real provider belongs to PM09 C22-F01.
  C00-F05 remains out of this PR and blocked until both slices are available.
- No merge or issue closure was performed by this Worker.

## Post-merge closeout

- Supervisor merged [PR #173](https://github.com/wcyws/xui/pull/173) as exact merge commit `3c082ee6f30def67a11634566a33f0375f5a8a24`; [Issue #172](https://github.com/wcyws/xui/issues/172) is `CLOSED/completed`.
- At closeout intake, `/work/xui main == origin/main == 3c082ee6f30def67a11634566a33f0375f5a8a24`.
- Supervisor fresh merged-main proof: `go test ./internal/controller/app -run '^TestBuildController$' -count=1` PASS (`ok github.com/wcyws/xui/internal/controller/app 0.014s`). This docs-only closeout does not rerun product tests.
- Formal Worker Session `019feff6-9897-7b30-8603-991b5df4b39f` remains archived and is absent from the live task list; no Worker is Active.
- Downstream remains PM09 real C22-F01 only. C00-F05 stays blocked until that provider is available; no no-op production polling, new Function, product change, or merge is part of this closeout.
