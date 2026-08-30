# PM00 contract — runnable Controller configuration/startup (#640)

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

## Identity and evidence baseline

- PM tracking: [#17](https://github.com/wcyws/xui/issues/17)
- Contract Issue: [#640](https://github.com/wcyws/xui/issues/640)
- Contract PR: [#641](https://github.com/wcyws/xui/pull/641)
- Branch: `codex/pm00-runnable-controller-contract-640`
- Baseline: `2a7b0e7017f44f6a2063eacfa7e550d18d4cee93`
- Function scope: C00-F01 plus the minimum C00-F05/C00-F06 process composition needed for a runnable Controller.
- This task freezes the contract only. It creates no Worker and changes no product code.

Fresh `main` already contains real DB open/migrations, `SecretCodec`, `BuildController`, `BuildRouter`, the Dashboard
read-side `503 UNAVAILABLE` path, a production REST-default SPA, and the concrete bounded `NetHTTPServer`. It has no
`cmd/xpanel-controller`, config loader, HTTPS server, embedded-SPA provider, or final startup composition.

## Already-decided product behavior

- HTTP and HTTPS are independently enabled; either or both may run, but at least one must be enabled. Defaults are HTTP
  enabled on port `80` and HTTPS disabled on port `443`.
- Polling/telemetry is optional for HTTP/API/SPA startup. Missing or failed polling remains honestly
  unavailable/not-ready and never becomes fake/no-op/mock data.
- The `SecretCodec` key survives container rebuilds through a persistent file and/or environment input. Missing or invalid
  input fails closed; production never substitutes `PlainCodec` or generates a replacement key.
- The production SPA is compiled into the Controller executable and is not read from `web/dist` at runtime.
- Controller HTTPS uses explicit certificate/private-key input. It does not generate a self-signed certificate and does
  not consume PM12's Node certificate autonomy implicitly.
- P0 runtime is Xray only. This startup slice adds no sing-box implementation, core selector, plugin registry, or generic
  extension framework; future sing-box work may use only the separately owned minimal Core Adapter seam when a real
  consumer requires it.

## Frozen configuration wire

`LoadControllerConfig(path string, env map[string]string) (ControllerConfig, error)` loads optional JSON plus an explicit
environment map. An empty `path` means no config file; a non-empty unreadable or malformed path is an error. Precedence is
fixed as built-in defaults, then JSON fields, then present environment variables. A present but empty/invalid environment
value is an error, not a request to fall back.

JSON fields and environment names are:

| Meaning | JSON field | Environment variable | Default |
|---|---|---|---|
| SQLite path | `database.path` | `XUI_CONTROLLER_DB_PATH` | `/var/lib/xui/controller.db` |
| SQLite busy timeout | `database.busy_timeout` | `XUI_CONTROLLER_DB_BUSY_TIMEOUT` | `5s` |
| HTTP enabled | `http.enabled` | `XUI_CONTROLLER_HTTP_ENABLED` | `true` |
| HTTP bind address | `http.bind_address` | `XUI_CONTROLLER_HTTP_BIND_ADDRESS` | none; required when HTTP is enabled |
| HTTP port | `http.port` | `XUI_CONTROLLER_HTTP_PORT` | `80` |
| HTTPS enabled | `https.enabled` | `XUI_CONTROLLER_HTTPS_ENABLED` | `false` |
| HTTPS bind address | `https.bind_address` | `XUI_CONTROLLER_HTTPS_BIND_ADDRESS` | none; required when HTTPS is enabled |
| HTTPS port | `https.port` | `XUI_CONTROLLER_HTTPS_PORT` | `443` |
| HTTPS certificate file | `https.certificate_file` | `XUI_CONTROLLER_HTTPS_CERTIFICATE_FILE` | none |
| HTTPS private-key file | `https.private_key_file` | `XUI_CONTROLLER_HTTPS_PRIVATE_KEY_FILE` | none |
| Secret key file | `secret_codec.key_file` | `XUI_CONTROLLER_SECRET_KEY_FILE` | `/run/secrets/xui-controller-secret-key` |
| Secret key value | not stored in JSON | `XUI_CONTROLLER_SECRET_KEY` | none |

Durations use Go duration text such as `5s`; ports are integers `1..65535`; bind addresses are required host/IP values
without a port and are joined with the selected port by the process. Requiring the deployment to state each enabled bind
address avoids silently choosing loopback-only versus all-interface exposure. At least one transport must be enabled. Disabled transport
certificate/address inputs have no side effect. These are the only new startup fields; no polling interval, core selector,
reload policy, retry, daemon, or generalized provider configuration is introduced.

The executable accepts only `-config <path>` for selecting the optional JSON file. Container deployments may therefore use
JSON, environment only, or JSON with environment overrides without a second CLI configuration surface.

## SecretCodec input contract

1. If `XUI_CONTROLLER_SECRET_KEY` is present, it is the sole selected source. An invalid value fails; do not fall back to a
   file.
2. Otherwise use the path selected by `XUI_CONTROLLER_SECRET_KEY_FILE`, then `secret_codec.key_file`, then its default.
3. Both sources contain RFC 4648 standard padded Base64. The environment value permits no surrounding whitespace. The file
   permits one terminal LF or CRLF only; no other whitespace is ignored.
4. Decode once and require exactly 32 bytes before calling `credentials.NewSecretCodec`. Missing, unreadable, malformed,
   wrongly sized, or rejected input is a hard startup failure. Never log the encoded or decoded key.

This makes the same external key usable across rebuilt containers while retaining the existing AES-256-GCM codec contract.

## HTTPS and listener contract

- When HTTPS is enabled, certificate and private-key file paths are both required after environment precedence. They are
  PEM files loaded as one matching key pair before DB open or listener start. Missing, unreadable, malformed, or mismatched
  files fail closed. There is no generated certificate, HTTP fallback, ACME lookup, or runtime reload in this slice.
- HTTP uses the existing `NetHTTPServer`. HTTPS gets the equivalent concrete TLS server with the same blocking
  `Start(ctx, handler) error` and fixed five-second bounded graceful-shutdown behavior.
- The configured enabled transports are presented to `BuildController` as one fixed Controller server coordinator that
  implements the existing `HTTPServer` interface. With both enabled it starts both against the same handler/context; a hard
  failure from either cancels the sibling, waits for it, and returns the original cause with the failing component
  identified. This is a two-transport composition, not a plugin or generic lifecycle framework.

## PM16 build to PM00 embedded-SPA seam

- PM16's producer output remains `web/dist/**` from `npm --prefix web ci` and `npm --prefix web run build`.
- The production build cleans and copies that output into a generated, ignored PM00 staging directory under
  `internal/controller/app/spa/dist/**`, then builds `cmd/xpanel-controller`. PM00's provider embeds only that staging tree
  with `embed.FS` and returns the concrete SPA `http.Handler` consumed by `BuildController`.
- The production build fails before the Go binary is emitted unless staged `index.html` exists. The handler serves exact
  embedded assets and falls back to embedded `index.html` for non-API browser routes; `/api/v1/` remains owned by
  `BuildRouter` and never falls through to SPA content.
- The executable performs no runtime read of `web/dist` or the staging directory. Tests may inject a tiny fixture handler,
  but no fixture, mock client, empty filesystem, or unavailable provider is production-readiness evidence.

The later implementation may need a narrowly coordinated PM16 build-script change, but PM00 remains the sole owner of the
Go embed/provider and final executable composition.

## Exact startup and shutdown chain

1. `cmd/xpanel-controller` creates a `signal.NotifyContext` for `SIGINT`/`SIGTERM` and calls `LoadControllerConfig`.
2. Before mutable side effects, resolve/validate the SecretCodec key, load the HTTPS key pair when enabled, and construct
   the embedded SPA provider. Any hard input failure exits non-zero.
3. Call `OpenControllerDB(ctx, cfg)`, retain caller ownership, and `defer db.Close()`.
4. Call `RunControllerMigrations(ctx, db)` and stop on failure.
5. Construct the selected real HTTP/HTTPS server(s), then call `BuildController` once with the migrated DB, real
   `SecretCodec`, concrete embedded SPA handler, real server coordinator, optional real `DashboardSummaryReader`, and
   optional real `NodePollingScheduler`.
6. `StartController(ctx, controller)` calls `BuildRouter(controller.Services)` exactly once. If a polling scheduler exists,
   call it once with the same child context. Its absence or synchronous initialization error is logged as
   unavailable/not-ready and does not block listeners. Then call the blocking `HTTPServer.Start` once.
7. A listener/start/runtime failure is hard: cancel the shared child context, stop sibling transports/polling, wait for
   their bounded exit, and return the original cause. Parent signal cancellation is normal shutdown.
8. Context cancellation drives each concrete server's existing five-second graceful bound and final Serve wait. After
   `StartController` returns, the command closes its caller-owned DB and exits; Controller does not close DB, codec, SPA,
   reader, scheduler, certificate, or other caller-owned resources.

No separate stateful `ShutdownController`, mutex, retry loop, process manager, or readiness framework is required. The
blocking `StartController` plus caller-owned signal cancellation is the minimal C00-F05/C00-F06 behavior.

## Error and log contract

- Successful config load logs `APP_CONFIG_LOADED` once with config path, enabled transports, resolved listen addresses, and
  DB path; it never logs secret values or private-key contents.
- Config file/env/validation, secret source/decode/length, TLS pair, or embedded-SPA input failures return
  `APP_CONFIG_FAILED` with `phase` and original cause reachable through `errors.Is`/`errors.As`. Secret values are never
  included in messages or context.
- Existing DB events/errors remain canonical: `APP_DB_OPEN`, `DB_OPEN_FAILED`, `APP_DB_MIGRATION_START`, and
  `APP_DB_MIGRATION_DONE`.
- Optional polling initialization failure logs `APP_COMPONENT_UNAVAILABLE` with component `node_polling` and its cause;
  the Dashboard/read side remains the existing `503 UNAVAILABLE` path.
- Listener hard failures return `APP_START` with component `http` or `https` and preserve the cause. Normal signal
  cancellation logs `APP_SHUTDOWN`; a bounded-shutdown failure returns/logs `APP_SHUTDOWN` with its cause and exits
  non-zero after owned cleanup.

## Minimum implementation proof

- Focused config table: defaults, JSON then environment override, environment-only startup, both transports disabled, and
  one malformed present value.
- Focused key table: environment precedence, file fallback, exact 32-byte Base64 success, and one invalid/missing case per
  source; assert no secret appears in errors/logs.
- One HTTPS smoke with a real test certificate proves TLS serving and one invalid-pair failure. Existing HTTP listener tests
  remain sufficient for plain HTTP.
- One embedded-SPA build/provider smoke proves an asset and browser-route fallback from the executable filesystem and API
  separation. The production build command must prove fresh PM16 output is staged before `go build`.
- One command-level smoke with temporary DB and high ports proves config -> key -> DB/migrations -> codec ->
  BuildController -> BuildRouter -> real listener -> cancellation/bounded exit. Use nil optional polling and assert the
  Dashboard route is honestly `503 UNAVAILABLE`.

No full matrix, coverage target, security suite, retry test, sing-box test, or low-probability fallback is part of this
contract.

## Current catalog discrepancy and handoff

`docs/catalog/active_function_ownership.csv` still describes C00-F05 as “任一组件失败终止启动” and C00-F06 as a
separate `ShutdownController(ctx)` that closes DB. Current product rulings and merged #620/#632 instead make polling
optional, keep DB caller-owned, and put bounded shutdown behind context cancellation in the blocking server lifecycle.
PM00 cannot edit the catalog in this task. The catalog owner should update only those C00-F05/C00-F06 input/output,
error/test and direct-edge cells to match this contract; Function IDs, points, and PM00 ownership do not change.

No unresolved user product decision remains: each enabled bind address is deployment-explicit, HTTPS uses explicit PEM
file input, and all other choices above are narrow implementation wire decisions. A minimal implementation Worker becomes
eligible only after this contract PR reaches `main` and Supervisor separately authorizes creation.
