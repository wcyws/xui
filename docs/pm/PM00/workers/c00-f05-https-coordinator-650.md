# PM00 Worker task — C00-F05 HTTPS server and transport coordinator (#650)

## Goal and behavior

Implement the real HTTPS equivalent of `NetHTTPServer` plus exactly one fixed HTTP/HTTPS coordinator behind the existing
`HTTPServer` interface:

- HTTPS receives an already-loaded `tls.Certificate`, listens on the exact address, serves TLS, and uses the existing
  fixed five-second graceful shutdown and Serve wait semantics.
- The coordinator accepts optional HTTP and HTTPS servers, requires at least one, and starts every enabled transport
  exactly once with the same handler and a shared child context.
- A hard error from either transport cancels its sibling, waits for the sibling's bounded exit, and preserves the
  original cause plus exact `http`/`https` component for `StartController`'s `APP_START` context.
- Parent cancellation cancels and waits for every enabled transport. Do not close DB/codec/SPA/reader/certificate or
  other caller-owned resources.

This is a fixed two-transport composition, not a generalized collection, registry, plugin, lifecycle framework, mutex,
state machine, retry, reload, or readiness system. Prefer the smallest reuse/refactor of the current concrete HTTP
lifecycle rather than copying its shutdown algorithm.

## Minimum proof

- real TLS smoke with the existing test certificate: HTTPS serves and cancellation closes the listener;
- coordinator starts HTTP only, HTTPS only, and both exactly once with the same handler/context;
- one transport hard failure cancels and waits for the sibling and preserves component/cause into `StartController`;
- parent cancellation waits for both; reuse current HTTP lifecycle tests where sufficient;
- focused app tests, touched-Go gofmt, and `git diff --check` only.

## Worker current — 2026-08-23 implementation

### Exact diff

- `internal/controller/app/http_server.go`: reused the existing concrete net/http lifecycle through one private helper;
  added `NetHTTPSServer`/`NewNetHTTPSServer(address, tls.Certificate)` with exact-address TLS listener setup, and the
  fixed `HTTPServerCoordinator`/`NewHTTPServerCoordinator(http, https)` with one or two optional slots.
- `internal/controller/app/start_controller.go`: extracts the coordinator's `http`/`https` component for `APP_START`
  while retaining the existing `APP_SHUTDOWN` behavior and default `http` component for direct servers.
- `internal/controller/app/http_server_test.go`: real TLS serving/cancellation smoke; HTTP-only, HTTPS-only and both
  coordinator startup-once/shared handler/context proof; at-least-one validation; parent cancellation wait proof.
- `internal/controller/app/start_controller_test.go`: HTTPS hard-failure proof that preserves the original cause,
  cancels/waits the HTTP sibling, and reaches `APP_START component=https`.
- No changes were made to config, key/TLS file preflight, cmd, web/embed/build, DB/migrations, polling provider,
  catalog, or other PM paths.

### Call and data flow

Existing preflight provides the caller-owned loaded `*tls.Certificate`; the process caller dereferences it when
constructing `NewNetHTTPSServer`. `BuildController` receives one coordinator implementing `HTTPServer`. `StartController`
builds the router once, runs optional polling on its existing child context, and calls the coordinator once. The
coordinator derives one shared transport child context and starts each enabled concrete server exactly once with the
same handler and that context. Each server opens its own exact TCP address, serves HTTP or TLS, and on cancellation
uses the fixed five-second graceful shutdown, force-closes only its own listener/server on timeout, then waits for
`Serve` to exit. A hard transport error is wrapped with its `http` or `https` component, cancels the shared transport
context, waits for the sibling, and returns through `StartController` with the original cause reachable by unwrapping.
Parent cancellation follows the same cancel-and-wait path and does not close caller-owned DB, codec, SPA, reader,
scheduler, certificate, or other resources.

### Verification

- `go test ./internal/controller/app -count=1` — PASS.
- `go test -race ./internal/controller/app -run '^(TestNetHTTP|TestHTTPServerCoordinator|TestStartController)' -count=1` — PASS.
- Touched Go files are gofmt-clean; `git diff --check` — PASS.
- The existing five-second graceful-timeout regression remains covered by `TestNetHTTPServerGracefulShutdownTimeoutReturnsCause`.

### Implementation boundary

This is intentionally a fixed two-transport composition: no slice/registry/plugin abstraction, lifecycle state machine,
mutex, retry, reload, readiness, signal handling, or separate shutdown API was added. The coordinator waits on each
enabled server's existing bounded lifecycle; it does not impose a second lifecycle policy.
### Delivery record

- Implementation evidence: commit `aed2cc9194d013b2fd31c79478420784670855ee`, [PR #651](https://github.com/wcyws/xui/pull/651), [Issue #650](https://github.com/wcyws/xui/issues/650).
