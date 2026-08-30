# PM00 Worker task — C00-F05/F06 embedded SPA and runnable command (#652)

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

## Identity

- PM tracking: [#17](https://github.com/wcyws/xui/issues/17)
- Worker Issue: [#652](https://github.com/wcyws/xui/issues/652)
- Function scope: remaining minimal `C00-F05` / `C00-F06` startup composition
- Branch: `pm00/c00-f05-f06-embedded-command-652`
- Baseline: `b85b3fc0faf44cf255931e16763d7000bd473890`

## Startup chain and evidence

Follow `docs/README.md` → `docs/user/USER_REQUIREMENTS.md` → original-dialogue index
`docs/user/USER_DIALOGUE.md` → history index `docs/archive/README.md` → `docs/routes/PM_INDEX.md` → this task →
`docs/pm/PM00/README.md`. Expand #640/#641, #642/#643, active C00-F01/F05/F06 rows, and only the concrete app/cmd
objects needed here. Fresh-check Task/Session and Worker-only Role, `capi` user/root capability (`sudo -n true` and
`sudo -n id`), preserved `HOME=/home/capi` and `CODEX_HOME=/home/capi/.codex`, independent worktree, existing branch/
brief head, baseline, GitHub auth and actual code. Report the gate before writing. Attach the existing branch if the
worktree starts detached; do not create a replacement. Conflicts route Worker → PM00 → Supervisor.

## Goal and exact chain

Implement the real fail-closed compile-time embedded SPA provider and final PM00-owned process composition:

1. `cmd/xpanel-controller` creates a `signal.NotifyContext` for `SIGINT`/`SIGTERM`, then loads config.
2. Before mutable side effects, load the real SecretCodec, optional TLS certificate, and embedded SPA handler. Missing
   staged `index.html` is a structured startup/config failure; never provide fake, no-op, mock, or runtime `web/dist` fallback.
3. Open the configured DB, retain caller ownership, and close it after startup returns; run Controller migrations first.
4. Construct exactly the configured real HTTP/HTTPS transport(s) and the fixed coordinator; call `BuildController` once
   with the migrated DB, real codec, real SPA, optional dashboard reader `nil`, and optional polling scheduler `nil`.
5. Call `StartController` once. Signal cancellation is normal shutdown; hard startup/listener failures exit non-zero with
   the existing structured cause. Do not add retry, reload, readiness, daemonization, state machine, registry, plugin, or
   sing-box behavior.

The provider embeds only `internal/controller/app/spa/dist/**`. Keep that generated content ignored and uncommitted, but
make a fresh checkout compile honestly and fail closed when `index.html` was not staged. The handler serves exact embedded
assets and falls back to embedded `index.html` for non-API browser routes; `/api/v1/` remains exclusively owned by the
existing `BuildRouter`. PM16 owns the production build command under `web/**`; its exact handoff is on PM16 #5 and PM00 #17.
Do not modify `web/**`.

## Allowed paths

- `cmd/xpanel-controller/**`
- `internal/controller/app/**`
- this task file

PM00 alone owns `docs/pm/PM00/README.md`, Issue/PR acceptance, merge and cleanup. Do not edit `web/**`, build scripts,
catalog/core/user/routes/archive, other PM docs, unrelated controller packages, migrations, or source planning files.

## Minimum proof

- embedded provider: exact asset, browser-route fallback, method/content behavior consistent with existing router, and
  missing-index fail-closed proof; no API fallback claim;
- composition: preflight before DB, open → migrate → build once → start once, HTTP-only/HTTPS-only/both, caller DB close,
  listener hard error, and cancellation/signal path;
- manually run the existing PM16 web producer and copy its real output only into ignored staging for one real binary build/
  smoke; remove it from the submitted diff and do not claim the absent PM16 production script is complete;
- focused tests, managed Go packages, relevant race test, touched-Go gofmt, `git diff --check`, and strict allowlist.

## Current implementation and evidence

- 2026-08-23 Worker implementation is delivered on the attached existing branch at PR head `108e512fa4b35deb4e9aad58affbb5a7dc1b7ca2`;
  non-draft PR [#654](https://github.com/wcyws/xui/pull/654) targets `main` and remains unmerged. The fresh checkout
  compiles with only tracked staging markers; `LoadEmbeddedSPA` returns structured `APP_CONFIG_FAILED` at
  `phase=spa_embed` when `index.html` is absent, before `OpenControllerDB`.
- Exact implementation diff: `internal/controller/app/spa/handler.go` owns `embed.FS` over only `spa/dist/**`, exact
  asset serving, non-API browser fallback and API 404 separation; `internal/controller/app/startup_preflight.go` wraps
  that provider as the pre-DB structured preflight; `cmd/xpanel-controller/main.go` owns signal/config/key/TLS/embed →
  DB/migrations → fixed real HTTP/HTTPS coordinator → `BuildController` once → `StartController` once → deferred
  caller DB close; `internal/controller/app/spa/handler_test.go` proves the provider behavior and
  `cmd/xpanel-controller/main_test.go` proves command argument handling plus pre-DB fail-closed ordering;
  `spa/dist/.gitignore` and `.gitkeep` keep generated staging ignored while preserving honest fresh-checkout compilation.
- Call/data flow: `signal.NotifyContext(SIGINT,SIGTERM)` → `LoadControllerConfig` → `LoadControllerSecretCodec` →
  `LoadControllerTLSCertificate` → `LoadEmbeddedSPA` → `OpenControllerDB` → `RunControllerMigrations` → configured
  `NewNetHTTPServer`/`NewNetHTTPSServer` and `NewHTTPServerCoordinator` → `BuildController` with nil optional dashboard/
  polling → `StartController`; signal cancellation reaches the existing bounded server lifecycle and the command's
  deferred DB close runs after `StartController` returns.
- Verification is complete: fresh no-index binary build fails closed with exit 1, `APP_CONFIG_FAILED phase=spa_embed`,
  and no DB file; focused SPA/app/cmd tests pass; real PM16 `npm --prefix web ci` and `npm --prefix web run build`
  output was copied only to ignored staging and a real command binary built; HTTP-only smoke served the real SPA and
  returned API unknown `404` before clean SIGTERM exit; HTTPS-only and HTTP+HTTPS smokes served successfully and exited
  cleanly on SIGTERM; occupied-listener smoke returned non-zero `APP_START` with the original bind cause. The frozen
  #640 dashboard acceptance was also run against that real staged binary, without product-code or harness changes:

  ```sh
  npm --prefix web ci && npm --prefix web run build
  cp -a web/dist/. internal/controller/app/spa/dist/
  go build -o /tmp/xui-c00-f06-dashboard.jLS3ZK/xpanel-controller ./cmd/xpanel-controller
  XUI_CONTROLLER_DB_PATH=/tmp/xui-c00-f06-dashboard.jLS3ZK/controller.db \
  XUI_CONTROLLER_HTTP_ENABLED=true XUI_CONTROLLER_HTTP_BIND_ADDRESS=127.0.0.1 \
  XUI_CONTROLLER_HTTP_PORT=18084 XUI_CONTROLLER_HTTPS_ENABLED=false \
  XUI_CONTROLLER_SECRET_KEY=AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8= \
  /tmp/xui-c00-f06-dashboard.jLS3ZK/xpanel-controller \
  >/tmp/xui-c00-f06-dashboard.jLS3ZK/command.log 2>&1 &
  controller_pid=$!
  curl --fail http://127.0.0.1:18084/ -o /dev/null
  curl --output /tmp/xui-c00-f06-dashboard.jLS3ZK/dashboard.json \
    --write-out '%{http_code}' http://127.0.0.1:18084/api/v1/dashboard/summary
  jq -r '.error.code // empty' /tmp/xui-c00-f06-dashboard.jLS3ZK/dashboard.json
  kill -TERM "$controller_pid"; wait "$controller_pid"
  ```

  The command returned `503`; the response was `{"ok":false,"request_id":"70225568ff7bbf5a4075fc191edbd07f","error":{"code":"UNAVAILABLE","message":"dashboard summary HTTP handler is unavailable"}}`;
  `jq -r '.error.code // empty' /tmp/xui-c00-f06-dashboard.jLS3ZK/dashboard.json` returned `UNAVAILABLE`, the root probe returned `200`, and SIGTERM
  returned exit `0`. Generated assets were removed afterward, leaving only tracked `.gitignore`/`.gitkeep` staging
  markers.
- Boundary remains strict: no `web/**`, build script, catalog/core/user/routes/archive, other PM docs, polling provider,
  fake/no-op/mock production dependency, retry/reload/readiness/daemon/state-machine/plugin/sing-box work. PM16's
  production clean/copy/index preflight/build script remains the outstanding #5 handoff and is not claimed here.
- Dual-axis fixed-head review used brief head `eba66941b2a862391985862ae932b6deae8ca392`: Standards found no hard
  violation; Spec found no runtime mismatch after the extra event was removed and command preflight proof was added.
  The full HTTP/HTTPS/signal/listener command proof is retained as reproducible real-binary smoke evidence rather than
  a committed integration harness; adding a staging-test harness remains unnecessary technical debt unless PM00 requires
  automated command-level coverage beyond this contract's minimum smoke.

## Documentation and delivery

Maintain this task as current with exact diff, call/data flow, verification, limits and PM16 handoff. Consolidate stale
interim text and apply archive relevance rules. Commit/push one branch, open one non-draft PR that `Closes #652` and
`Refs #17`, do not merge, and report exact head, paths, evidence and remaining debt.
