# PM00 Worker — concrete net/http lifecycle server (#631)

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

## Task identity

- PM tracking: [#17](https://github.com/wcyws/xui/issues/17)
- Worker Issue: [#631](https://github.com/wcyws/xui/issues/631)
- Baseline: `3cdac276e46286b8f0991523369433d59cab60e7`
- Branch: `codex/pm00-concrete-http-server-631`
- Function scope: C00-F05/C00-F06 concrete HTTP lifecycle prerequisite only; neither catalog Function is claimed complete.

## Goal and frozen conclusion

Implement the smallest real `net/http` server satisfying the existing
`HTTPServer.Start(context.Context, http.Handler) error` seam. `Start` itself
must own listen, Serve, context-driven bounded graceful shutdown, forced close
only when graceful shutdown reaches its bound, and the final Serve wait. This
removes the old need for an external cancel/wait handle without expanding the
interface or adding Controller lifecycle state.

A separate stateful `StartController`/`ShutdownController` is not part of this
slice. A future process will own the signal context; canceling that context will
drive the blocking concrete `Start` call to completion.

## Exact signatures and behavior

```go
type NetHTTPServer struct { /* private fields only */ }

func NewNetHTTPServer(address string) *NetHTTPServer
func (*NetHTTPServer) Start(context.Context, http.Handler) error
```

- Keep the existing `HTTPServer` interface unchanged and add compile-time
  satisfaction.
- Open one real TCP listener for the exact caller-provided address and serve the
  exact handler.
- Preserve listener/startup errors as reachable original causes.
- On `ctx.Done()`, use the unexported fixed `5 * time.Second` grace bound with
  `http.Server.Shutdown`, wait for `Serve`, and treat `http.ErrServerClosed` as
  normal.
- If graceful shutdown reaches the bound, close this concrete server only to
  unblock active handlers, wait for `Serve`, and return the shutdown cause.
- Do not close DB, codec, SPA, SummaryReader, polling provider, or any other
  caller-owned dependency.
- No retry, daemon manager, mutex, multi-start state machine, readiness
  framework, exported config item, or interface expansion.

## Exact allowed paths

- `internal/controller/app/http_server.go` (new)
- `internal/controller/app/http_server_test.go` (new)
- this Worker note
- `docs/pm/PM00/README.md` is PM-owned and may only be synchronized for the
  Worker handoff; Worker should otherwise leave it unchanged.

## Minimum proof

One focused real-listener smoke through the existing `BuildRouter` must prove:

1. the TCP listener becomes reachable;
2. `/` serves the injected SPA handler;
3. `GET /api/v1/dashboard/summary` returns the existing `503 UNAVAILABLE`
   envelope with nil `SummaryReader` and no polling provider;
4. canceling the context makes `Start` return and the listener stop accepting.

Add only small focused cases for occupied-address startup error preservation and
bounded graceful-shutdown error/exit. Run:

```text
go test ./internal/controller/app -run '^TestNetHTTPServer' -count=1
gofmt -l <touched Go files>
git diff --check
exact allowed-path audit
```

## Real cmd boundary

Do not add `cmd/xpanel-controller`. Current main has no product listen
address/port decision, no `LoadControllerConfig` or SecretCodec key source, and
no concrete SPA provider: `web/dist` is gitignored and absent. DB open,
migrations, SecretCodec construction, router wiring, and truthful Dashboard 503
already exist, but the missing inputs prevent an honest user-reachable process.

## Out of scope / stop conditions

Stop and return to PM00 if implementation requires a config/default port,
`StartController`/stateful `ShutdownController`, interface expansion, mutex or
state machine, polling/telemetry/SummaryReader provider, fake/no-op dependency,
Web/embed/filesystem work, another route/DTO, N02, PM06, N08-F03, or any
protected global path.

## Completion handoff

- Implemented `NetHTTPServer` with the unchanged `HTTPServer` interface, one
  real caller-address TCP listener, blocking `Serve`, context-driven fixed
  `5 * time.Second` graceful shutdown, forced close on timeout, and preserved
  startup/shutdown causes.
- Added the minimum real-listener `BuildRouter` smoke for injected SPA output,
  nil `SummaryReader` `503 UNAVAILABLE`, cancellation exit, and listener stop;
  occupied-address and bounded-shutdown cases are covered separately.
- Focused validation passed: `go test ./internal/controller/app -run
  '^TestNetHTTPServer' -count=1`, touched-file `gofmt -l`, `git diff --check`,
  and the exact three-path allowlist audit.
- No controller command, config/default port, SPA provider, polling/provider,
  mutex, state machine, retry, fake/no-op dependency, or other path was added.
