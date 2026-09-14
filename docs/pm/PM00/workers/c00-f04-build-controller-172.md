# PM00 Worker: C00-F04 BuildController (#172)

## Contract

- Branch: `pm00/c00-f04-build-controller`
- Baseline: `b17163d134e0dabc77d721b9c86c35a76f329499`
- Parent tracking: [Issue #17](https://github.com/wcyws/xui/issues/17)
- Function issue: [Issue #172](https://github.com/wcyws/xui/issues/172)
- Original implementation paths: `internal/controller/app/controller.go`, `internal/controller/app/controller_test.go`, and this note only.

## Scope

`BuildController(Dependencies) -> (*Controller, error)` composes the real Client, Credential, Draft, Task and Node repositories/services over one caller-owned migrated DB and transactor. Draft GET/PATCH/compile and Task GET/list are registered through Services; see the [PM00 current interface index](../README.md).
`Controller` retains the resulting `httpapi.Services`, injected concrete SPA,
`HTTPServer`, and `NodePollingScheduler` seams. Composition starts nothing and
does not open, migrate, close, route, serve, poll, or create any process
framework. It constructs the owned SSH connection manager; StartController closes that pool after the server exits.

Dependency failures use the stable `APP_BUILD_COMPONENT` event and
`phase=dependencies` context while retaining the underlying cause.

## Original slice boundary

The original #173 change did not include `BuildRouter`, HTTP server or scheduler invocation, DB lifecycle,
command/config/static filesystem, SSH, Compiler, TaskRunner, registry,
plugin/lifecycle framework, fake/no-op production polling, C00-F05, C22-F01,
C00-F01, event wiring, adjacent CRUD, security/governance, or broad tests.

## Evidence

- RED: not run; the verified baseline did not contain the C00-F04 target files.
- GREEN: `go test ./internal/controller/app -run ^TestBuildController -count=1` -> `ok github.com/wcyws/xui/internal/controller/app 0.019s`.
- Required focused command: `go test ./internal/controller/app -run ^TestBuildController -count=1`.
- Formatting/checks: `gofmt` completed for both changed Go files; `git diff --check` PASS; exact allowed-path audit PASS for the three paths above.
- Implementation commit: `97b4d6e5d822525e81b3d73a51303538d13e2bbc`.
- PR: [#173](https://github.com/wcyws/xui/pull/173), titled `[PM00][C00-F04] build minimal real Controller composition`; original delivery for #172 and #17.
