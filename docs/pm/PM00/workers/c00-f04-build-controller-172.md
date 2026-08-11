# PM00 Worker: C00-F04 BuildController (#172)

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
- GREEN: `go test ./internal/controller/app -run ^TestBuildController -count=1` -> `ok github.com/wcyws/xui/internal/controller/app 0.016s`.
- Required focused command: `go test ./internal/controller/app -run ^TestBuildController -count=1`.
- Formatting/checks: `gofmt` completed for both changed Go files; `git diff --check` PASS; exact allowed-path audit PASS for the three paths above.
- Commit/PR: pending; one PR will link Issues #172 and #17 and hand off to PM09 C22-F01.
