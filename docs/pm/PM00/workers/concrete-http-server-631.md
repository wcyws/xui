# PM00 Worker — concrete net/http lifecycle server (#631)

## Goal and frozen conclusion

Implement the smallest real `net/http` server satisfying the existing
`HTTPServer.Start(context.Context, http.Handler) error` seam. `Start` itself
must own listen, Serve, context-driven bounded graceful shutdown, forced close
only when graceful shutdown reaches its bound, and the final Serve wait. This
removes the old need for an external cancel/wait handle without expanding the
interface or adding Controller lifecycle state.

A separate stateful `StartController`/`ShutdownController` is not part of this
slice. The process owns the signal context; canceling that context will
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
