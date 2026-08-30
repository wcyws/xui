# PM00 Worker task — C00-F05 HTTPS server and transport coordinator (#650)

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

## Identity

- PM tracking: [#17](https://github.com/wcyws/xui/issues/17)
- Worker Issue: [#650](https://github.com/wcyws/xui/issues/650)
- Function scope: `C00-F05` listener composition slice
- Branch: `pm00/c00-f05-https-coordinator-650`
- Baseline: `a7fd4e4c44e8bd7f96d14929ae03f4b016e01fb2`

## Startup chain and evidence

Follow `docs/README.md` → current requirements → dialogue index → archive index → this Worker task → PM00 README.
Expand only #640/#641 runnable contract, #642/#643 catalog alignment, active C00-F05/F06 rows, current
`internal/controller/app/http_server.go`, `start_controller.go`, startup preflight and focused tests. Fresh-check task/
Role, capi user/root capability (`sudo -n true` and `sudo -n id`), HOME/CODEX_HOME, independent worktree, existing
branch/brief head, baseline, GitHub and actual code; report startup gate to PM before writing. Attach the existing branch
if the Codex worktree starts detached; do not create a replacement. Conflicts route Worker → PM00 → Supervisor.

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

## Allowed paths

- `internal/controller/app/**`
- this task file

PM00 owns README, tracking, PR merge and later cmd integration. Do not change cmd, config/key/TLS-file preflight behavior,
embed/build, web/catalog/core/user/routes/archive, DB/migrations, polling provider, or other PM paths.

## Minimum proof

- real TLS smoke with the existing test certificate: HTTPS serves and cancellation closes the listener;
- coordinator starts HTTP only, HTTPS only, and both exactly once with the same handler/context;
- one transport hard failure cancels and waits for the sibling and preserves component/cause into `StartController`;
- parent cancellation waits for both; reuse current HTTP lifecycle tests where sufficient;
- focused app tests, touched-Go gofmt, and `git diff --check` only.

## Documentation and delivery

Maintain this task current with exact diff, call/data flow, verification, limits, and next handoff; consolidate stale
interim text, apply archive relevance rules, and only propose exact cross-path index edits. Commit/push one branch, open
one non-draft PR that Closes #650 and Refs #17, do not merge, and report exact head/paths/evidence/technical debt.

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

Existing preflight provides the caller-owned loaded `*tls.Certificate`; the future process caller dereferences it when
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

### Limits and next handoff

This is intentionally a fixed two-transport composition: no slice/registry/plugin abstraction, lifecycle state machine,
mutex, retry, reload, readiness, signal handling, or separate shutdown API was added. The coordinator waits on each
enabled server's existing bounded lifecycle; it does not impose a second lifecycle policy. PM00 next verifies the exact
allowlist/diff and PR metadata, then owns ordinary acceptance, merge, Issue #650 closure, and branch/worktree cleanup;
this Worker does not merge the PR.

### Delivery record

- Implementation commit: `aed2cc9194d013b2fd31c79478420784670855ee`; branch pushed to origin.
- Non-draft PR: [#651](https://github.com/wcyws/xui/pull/651), base `main`, head branch
  `pm00/c00-f05-https-coordinator-650`; fresh state is OPEN, `draft=false`, mergeable `clean`, and not merged.
- The PR body contains `Closes #650` and `Refs #17`. Issue #650 remains open pending PM00 acceptance and ordinary
  merge; no GitHub check runs are configured at this handoff.
