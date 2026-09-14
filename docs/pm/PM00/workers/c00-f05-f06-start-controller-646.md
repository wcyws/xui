# PM00 Worker task — C00-F05/C00-F06 StartController lifecycle (#646)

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

The Controller does not close DB, codec, SPA, reader, scheduler, certificate, or any other caller-owned resource. StartController closes the SSH connection manager constructed and owned by BuildController after the server exits.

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
