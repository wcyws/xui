# PM00 Worker task — C00-F05/F06 embedded SPA and runnable command (#652)

## Goal and exact chain

Implement the real fail-closed compile-time embedded SPA provider and final PM00-owned process composition:

1. `cmd/xpanel-controller` creates a `signal.NotifyContext` for `SIGINT`/`SIGTERM`, then loads config.
2. Before mutable side effects, load the real SecretCodec, optional TLS certificate, and embedded SPA handler. Missing
   staged `index.html` is a structured startup/config failure; never provide fake, no-op, mock, or runtime `web/dist` fallback.
3. Open the configured DB, retain caller ownership, and close it after startup returns; run Controller migrations first.
4. Construct exactly the configured real HTTP/HTTPS transport(s) and the fixed coordinator; call `BuildController` once
   with the migrated DB, real codec, real SPA, the persisted Node/Snapshot dashboard reader, and optional polling scheduler `nil`.
5. Call `StartController` once. Signal cancellation is normal shutdown; hard startup/listener failures exit non-zero with
   the existing structured cause. Do not add retry, reload, readiness, daemonization, state machine, registry, plugin, or
   sing-box behavior.

## Minimum proof

- embedded provider: exact asset, browser-route fallback, method/content behavior consistent with existing router, and
  missing-index fail-closed proof; no API fallback claim;
- composition: preflight before DB, open → migrate → build once → start once, HTTP-only/HTTPS-only/both, caller DB close,
  listener hard error, and cancellation/signal path;
- manually run the existing PM16 web producer and copy its real output only into ignored staging for one real binary build/
  smoke; remove it from the submitted diff and use the delivered `web/build-production.sh` for production staging/build;
- focused tests, managed Go packages, relevant race test, touched-Go gofmt, `git diff --check`, and strict allowlist.

## Original implementation smoke evidence

The fixed smoke below predates #1156 persisted-reader injection: its 503 proves the then-absent optional reader boundary, not that the current command lacks the reader. No new smoke was run for this document repair.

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
  fake/no-op/mock production dependency, retry/reload/readiness/daemon/state-machine/plugin/sing-box work. PM16's `web/build-production.sh` now performs clean/copy/index preflight and builds the executable.
- Dual-axis fixed-head review used brief head `eba66941b2a862391985862ae932b6deae8ca392`: Standards found no hard
  violation; Spec found no runtime mismatch after the extra event was removed and command preflight proof was added.
  The full HTTP/HTTPS/signal/listener command proof is retained as reproducible real-binary smoke evidence rather than
  a committed integration harness. The current command also has persisted-reader composition tests.
