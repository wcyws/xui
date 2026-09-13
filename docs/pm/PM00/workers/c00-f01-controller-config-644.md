# PM00 Worker task — C00-F01 Controller configuration (#644)

## Input, output, and behavior

Implement `LoadControllerConfig(path string, env map[string]string) (ControllerConfig, error)` in PM00's app package.
The input precedence and wire are exactly the merged #640 contract:

1. built-in defaults;
2. optional JSON when `path` is non-empty;
3. each present environment variable, including present-empty values.

Support exactly the frozen database, HTTP, HTTPS, certificate/private-key path, and SecretCodec key-source fields and
environment names. Validate: positive busy timeout, ports `1..65535`, at least one transport enabled, a non-empty
host/IP bind address without a port for every enabled transport, and both certificate/private-key paths when HTTPS is
enabled. A non-empty unreadable/malformed JSON path or a present empty/invalid environment value returns a failure; it
must not silently fall back. Disabled transport address/certificate inputs have no side effect.

Return config failures as PM00 structured error `APP_CONFIG_FAILED` with `phase` and original cause reachable through
`errors.Is`/`errors.As`. A successful load emits `APP_CONFIG_LOADED` once with config path, enabled transports, resolved
listen addresses, and DB path. Never log or include a secret value or private-key content. Extend the existing
`ControllerConfig` minimally so `OpenControllerDB` keeps consuming the same database fields without adapter duplication.

## Minimum proof

Add focused table tests for: defaults plus required HTTP bind; JSON overridden by environment; environment-only load;
both transports disabled; and one malformed present value. Cover the existing DB config consumer sufficiently to prove
the expanded struct does not break it. Run only the focused app tests needed for this change, plus `gofmt` and
`git diff --check`; no coverage project, full defensive matrix, or unrelated suite.

## Explicitly out of scope

- reading/decoding secret key bytes or calling `credentials.NewSecretCodec`;
- loading a TLS key pair;
- embedded SPA provider or PM16 build-script changes;
- listener coordination, `StartController`, signal handling, DB open/migrations, or `cmd/xpanel-controller`;
- polling/telemetry implementation, fake/no-op/mock providers, retry/state/readiness/plugin frameworks, sing-box.

## Delivery handoff — 2026-08-23

- Implementation evidence: commit `1c15712a0c9486bc496d24b54cf7c61ff259d8b8`, [PR #645](https://github.com/wcyws/xui/pull/645), [Issue #644](https://github.com/wcyws/xui/issues/644).
- Final changed paths are `internal/controller/app/config.go`, `internal/controller/app/config_test.go`,
  `internal/controller/app/database.go`, and this Worker task note. No other path is part of the implementation PR.
- PM-facing handoff: call `LoadControllerConfig(path, env)` before mutable startup; consume its database fields
  directly with `OpenControllerDB`; consume its raw SecretCodec source and HTTPS file paths in the startup
  composition, which is responsible for secret decoding, TLS loading, embedded SPA, listener/process lifecycle, and
  caller-owned DB startup/cleanup.
- Review outcome: Standards found no hard violation; the only smell note was a non-blocking possible duplicated
  helper/HTTP-HTTPS branch shape. Spec review found no remaining issue after strict JSON-object handling was fixed;
  no scope creep was identified.
