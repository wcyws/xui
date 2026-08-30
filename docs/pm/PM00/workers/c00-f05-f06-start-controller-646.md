# PM00 Worker task — C00-F05/C00-F06 StartController lifecycle (#646)

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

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

## Startup gate evidence

- Current Worker Session `01a02c94-5c3d-7b81-8602-4b7407057155` is live/active under source PM00 task
  `01a02c7b-b13b-7903-abd4-5ea20be26196`; role is PM00 Worker, model `gpt-5.6-luna/max`, and GitHub auth is
  `wcyws`.
- Fresh Linux capability: `uid=1002(capi) gid=0(root) groups=0(root),10(uucp),27(sudo)`; `sudo -n true` exits
  `0`; `sudo -n id` returns `uid=0(root) gid=0(root) groups=0(root)`. This supersedes the Worker's earlier
  incorrect observation that `sudo -n` required a password.
- Fresh environment/worktree: `HOME=/home/capi`, `CODEX_HOME=/home/capi/.codex`, cwd and worktree
  `/home/capi/.codex/worktrees/5e24/xui`; the worktree is independent and clean.
- Fresh Git gate: branch `pm00/c00-f05-f06-start-controller-646` is attached and tracks the same-named origin
  branch; HEAD/brief head is `472ba1cf28de68c534afa1032c425c550260d1e7`, and `origin/main`/product baseline is
  `ba884d8c56d765a7177efa559c3d3b7c02fcc841`.
- The startup gate is GREEN. No prompt or canonical-document conflict was found; implementation remains limited to
  `internal/controller/app/**` and this task file.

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

## Implementation current

- Exact product diff is limited to [`internal/controller/app/start_controller.go`](../../../../internal/controller/app/start_controller.go),
  [`internal/controller/app/start_controller_test.go`](../../../../internal/controller/app/start_controller_test.go), and this
  task document. `StartController` derives one child context, builds the router once from `controller.Services`, invokes
  an existing non-nil/non-typed-nil scheduler once, and then invokes the existing `HTTPServer.Start` once with the same
  child context.
- Missing or synchronously failing polling is logged as `APP_COMPONENT_UNAVAILABLE` with
  `component=node_polling` and a cause; it never prevents the server call. A non-parent HTTP failure cancels the child
  context, logs `APP_START`, and returns a `DomainError` with `event=APP_START`, `component=http`, and the original cause
  reachable through `errors.Is`/`errors.As`. Parent cancellation is treated as normal shutdown: the concrete server's
  bounded exit is awaited by its existing `Start`, `APP_SHUTDOWN` is logged, and a server shutdown error is wrapped with
  its original cause when present.
- Call/data flow is `caller ctx → one child ctx/cancel → BuildRouter(Services) → optional
  ScheduleNodePolling(child ctx) → HTTPServer.Start(child ctx, handler) → bounded server exit`; Controller does not
  close DB, codec, SPA, reader, scheduler, certificate, server, or any other caller-owned resource.

## Verification and handoff

- `go test ./internal/controller/app -run '^TestStartController' -count=1` — PASS.
- `go test ./internal/controller/app -count=1` — PASS.
- `go test ./internal/controller/httpapi -run '^TestBuildRouter' -count=1` — PASS.
- `gofmt -l internal/controller/app/start_controller.go internal/controller/app/start_controller_test.go` — no output;
  `git diff --check` — PASS.
- Focused proof covers router/server once, nil and typed-nil polling, polling initialization failure without listener
  blockage, hard HTTP cause plus child cancellation, and parent cancellation reaching the server seam with
  `APP_SHUTDOWN`. No new technical debt was introduced; process/config/TLS/embed/coordinator integration remains the
  explicit downstream boundary.
- Worker implementation commit `ee4bc56eb7bcbc2a27cc179acd8c99534f829088` is pushed to the single branch
  `pm00/c00-f05-f06-start-controller-646`. Non-draft PR [#647](https://github.com/wcyws/xui/pull/647) is open,
  unmerged, based on `main@ba884d8c56d765a7177efa559c3d3b7c02fcc841`, and carries `Closes #646` plus `Refs #17`.
  The kickoff branch's pre-existing PM-owned README materialization remains unchanged by the Worker commit. Next
  handoff is PM00's exact-head acceptance and final PR lifecycle; this Worker does not merge it.

## Documentation and completion responsibility

Keep this file current with exact diff, call/data-flow evidence, commands/results, limitations, and the next startup
handoff. Consolidate obsolete interim statements rather than append-only logging. Only migrate history by
`docs/archive/README.md` relevance rules; if an index change would exceed the allowlist, give PM the exact edit.
Conflicts route Worker → PM00 → Supervisor; do not invent product behavior.

Commit and push this one branch, then open one non-draft PR linked to #646 and #17. Do not merge it. Report exact head,
changed paths, focused verification, remaining work, and technical debt to PM00.
