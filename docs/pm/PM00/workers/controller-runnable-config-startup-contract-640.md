# PM00 contract — runnable Controller configuration/startup (#640)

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

The current Docker consumer [#2032](controller-docker-deployment.md) delivers the runnable `linux/amd64` image `xui-controller:2033-b43c6f15` through the unchanged producer and startup contract. PM independently verified the actual image with normal LAN UI/API, external-Node SSH/System/fixed apt, whole-directory SQLite and the same key across container replacement, exact original Task/log readback without replay, key/TLS preflight rejection, wrong-key decode failure and original-key recovery, and normal SIGTERM exit0. External DB/key/TLS, image/source/archive/binary identities and build/save/load/run/replace/direct-Linux commands are in the [deployment guide](../CONTROLLER_DEPLOYMENT.md). LAN was tested; normal port-publish/public-client/production-certificate trust was not. No startup field, precedence, key generation or Task semantics changed.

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

`web/build-production.sh` implements the PM16 clean/copy/index-check/build producer. PM00 owns the Go embed/provider and final executable composition.

## Exact startup and shutdown chain

1. `cmd/xpanel-controller` creates a `signal.NotifyContext` for `SIGINT`/`SIGTERM` and calls `LoadControllerConfig`.
2. Before mutable side effects, resolve/validate the SecretCodec key, load the HTTPS key pair when enabled, and construct
   the embedded SPA provider. Any hard input failure exits non-zero.
3. Call `OpenControllerDB(ctx, cfg)` and `RunControllerMigrations(ctx, db)` through the original composition. The command owns the current DB pointer and closes it on exit. The registered migration identities remain authoritative; Controller package preflight supports the current exact schema/identities, without rewriting historical migrations.
4. For each service generation, construct real HTTP/HTTPS server(s), the same-DB `RecoveryService` and `BuildController` with real codec, embedded SPA and persisted summary reader. Bind the original `NewProductionNodePollingScheduler(controller, db)` from that generation's Node repository/shared SSH/DB. Construction only injects dependencies.
5. `StartController` classifies old unfinished Tasks without replay, builds the router once per generation, and starts the existing Dispatcher/B/proxy/polling and blocking server. Optional polling absence/synchronous failure remains nonblocking and diagnostic; nil startup return is not completion.
6. A fresh explicit Controller import is revalidated before its original queued Task/202. Only after that HTTP response settles does `runController` receive the in-memory request and cancel/join the old generation. It waits for HTTP/SSE handlers, Dispatcher terminal writes, actual C22 `Wait()`, B loop, proxy/probe children and SSH close before the caller closes DB; original close/start causes remain errors.
7. Recovery preserves a consistent original snapshot and carries only the current same-ID/created_at restore receipt into staging. The root directly calls `storecore.RestoreControllerDB(livePath,candidatePath,retainedDir)` to retain old main/WAL/SHM and install; root separately opens/migrates and rebuilds every dependency. On install/reopen failure it retains failed files and makes one original-snapshot recovery/open attempt, or reports unavailable with retained cause. No persistent payload authorizes another restore.
8. Before normal admission, `Controller.ReconcileControllerRecovery` reads real Node snapshots into the original pure contribution repository for the whole round, then calls the original cycle check and eligibility synchronizer. Offline/partial is separate from installed DB. Start then runs the new generation; actual listener/start failure corrects the same Task to failed/unknown and retains a local unavailable result/cause. Target config/TLS/key remain external; the backup's center policy/cycle authority follows the decided R1-A contract.
9. Normal parent signal cancellation still stops transports and all owned holders, then command closes DB and exits. The existing five-second concrete server grace does not mean an outstanding DB user may be bypassed. No separate stateful ShutdownController, replacement queue, automatic retry, process manager or general readiness framework is introduced. Full recovery behavior and acceptance belong to [the PM14 capability](../../PM14/workers/controller-recovery.md).

## Error and log contract

- Successful config load logs `APP_CONFIG_LOADED` once with config path, enabled transports, resolved listen addresses, and
  DB path; it never logs secret values or private-key contents.
- Config file/env/validation, secret source/decode/length, TLS pair, or embedded-SPA input failures return
  `APP_CONFIG_FAILED` with `phase` and original cause reachable through `errors.Is`/`errors.As`. Secret values are never
  included in messages or context.
- Existing DB events/errors remain canonical: `APP_DB_OPEN`, `DB_OPEN_FAILED`, `APP_DB_MIGRATION_START`, and
  `APP_DB_MIGRATION_DONE`.
- Optional polling initialization failure logs `APP_COMPONENT_UNAVAILABLE` with component `node_polling` and its cause;
  Dashboard availability is independently determined by the injected persisted Snapshot reader; missing/untrusted snapshots return `503 UNAVAILABLE`, and trusted snapshots may return ready/not_ready even when polling is absent.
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
- The original command-level smoke with temporary DB and high ports proved config -> key -> DB/migrations -> codec ->
  BuildController -> BuildRouter -> real listener -> cancellation/bounded exit. Its then-nil optional polling and absent
  trusted Snapshot yielded `503 UNAVAILABLE`; trusted Snapshot behavior is covered by the #1156 composition evidence.
- [#1456 production composition](c00-f04-production-node-polling.md) now proves formal `runController` uses the same
  migrated DB/Node/SSH resources for real Agent/CLI polling and F11 booking, including the default 30-second repeat,
  independent Dashboard readiness, HTTP/SPA, synchronous List failure, and cancellation before owned SSH close.

No full matrix, coverage target, security suite, retry test, sing-box test, or low-probability fallback is part of this
contract.
