# PM00 Worker task — C00-F05/C00-F06 StartController lifecycle (#646)

## Identity and objective

- PM tracking: [#17](https://github.com/wcyws/xui/issues/17)
- Worker Issue: [#646](https://github.com/wcyws/xui/issues/646)
- Function IDs: `C00-F05` + `C00-F06`, combined only because blocking start and context-driven shutdown are one inseparable lifecycle.
- Branch: `pm00/c00-f05-f06-start-controller-646`
- Baseline: `ba884d8c56d765a7177efa559c3d3b7c02fcc841`
- Goal: implement the smallest blocking `StartController(ctx, controller)` over the existing real composition seams.

## Required startup and context

Follow the unique startup chain: `docs/README.md` → `docs/user/USER_REQUIREMENTS.md` →
`docs/user/USER_DIALOGUE.md` index → `docs/archive/README.md` index → this Worker task. Read
`docs/pm/PM00/README.md` as owned PM current and expand only these task-relevant objects:

- merged contract `docs/pm/PM00/workers/controller-runnable-config-startup-contract-640.md`;
- merged predecessor contract `docs/pm/PM00/workers/controller-startup-lifecycle-contract-619.md`;
- active catalog rows `C00-F05` and `C00-F06`;
- Issue #640 / PR #641 and Issue #642 / PR #643 as current publication evidence;
- `internal/controller/app/controller.go`, `http_server.go`, their focused tests, and `internal/controller/httpapi/router.go`.

Then fresh-check your own Session/Role, Linux user/root-level capability, `HOME`, `CODEX_HOME`, cwd/worktree,
baseline, branch, GitHub authentication, and actual code. Report startup facts to PM before implementation. If the
branch cannot be checked out, the Session is not live active, or canonical documents conflict, stop and report the
exact conflict; do not create another branch or widen scope.

## Required behavior and data flow

Implement `StartController(ctx context.Context, controller *Controller) error` as the blocking lifecycle boundary:

1. derive one child context/cancel scope from the caller-owned context;
2. call `httpapi.BuildRouter(controller.Services)` exactly once;
3. when `NodePollingScheduler` is non-nil/non-typed-nil, call `ScheduleNodePolling(childCtx)` exactly once;
4. scheduler absence or synchronous initialization error is optional/unavailable: an error logs
   `APP_COMPONENT_UNAVAILABLE` with component `node_polling` and cause, but listener startup continues;
5. call `controller.HTTPServer.Start(childCtx, handler)` exactly once and block until it exits;
6. a listener/start/runtime error cancels the shared child context and returns `APP_START` with component `http`, with
   the original cause reachable through `errors.Is`/`errors.As`;
7. caller context cancellation is normal shutdown and logs `APP_SHUTDOWN`; rely on the existing concrete server's
   bounded shutdown/wait, and return its shutdown error if any.

The Controller does not close DB, codec, SPA, reader, scheduler, certificate, or any other caller-owned resource.

## Allowed paths

- `internal/controller/app/**`
- this task file

PM00 owns `docs/pm/PM00/README.md`, Issue #17, final PR lifecycle, and later integration. Do not modify
`cmd/xpanel-controller`, config behavior, `web/**`, build scripts, catalog/core/user/route/archive docs, other PM paths,
or DB/migration behavior.

## Minimum proof

Focused lifecycle tests prove: router/server invocation once; nil and typed-nil polling still start the server; polling
initialization error is logged and does not block; server hard failure preserves cause and cancels the scheduler child
context; caller cancellation reaches the server seam and emits `APP_SHUTDOWN`. Reuse simple recording test doubles only
inside tests. Run focused app tests, touched-Go `gofmt`, and `git diff --check`; do not expand to unrelated suites.

## Explicitly out of scope

- concrete TLS server or HTTP+HTTPS coordinator;
- config/key/TLS/embed preflight, PM16 build changes, signals, DB open/migrations, or `cmd/xpanel-controller`;
- polling/telemetry provider implementation or fabricated availability;
- separate `ShutdownController`, mutex/state machine, retries, readiness/plugin/process frameworks, sing-box.

## Documentation and completion responsibility

Keep this file current with exact diff, call/data-flow evidence, commands/results, limitations, and the next startup
handoff. Consolidate obsolete interim statements rather than append-only logging. Only migrate history by
`docs/archive/README.md` relevance rules; if an index change would exceed the allowlist, give PM the exact edit.
Conflicts route Worker → PM00 → Supervisor; do not invent product behavior.

Commit and push this one branch, then open one non-draft PR linked to #646 and #17. Do not merge it. Report exact head,
changed paths, focused verification, remaining work, and technical debt to PM00.
