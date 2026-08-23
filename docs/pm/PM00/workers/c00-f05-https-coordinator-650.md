# PM00 Worker task — C00-F05 HTTPS server and transport coordinator (#650)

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
