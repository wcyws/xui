# PM00 Worker task — C00-F05 secret and TLS startup preflight (#648)

## Required behavior and data flow

Add minimal PM00 app helpers consumed by `cmd/xpanel-controller`:

1. Select `ControllerConfig.SecretKeyValue` when non-empty; it is the sole source, must have no surrounding
   whitespace, use RFC4648 standard padded Base64, decode once to exactly 32 bytes, then call the real
   `credentials.NewSecretCodec`. Any invalid env-selected value fails without file fallback.
2. Otherwise read `ControllerConfig.SecretKeyFile`. Permit exactly one terminal LF or CRLF only; reject all other
   surrounding/embedded whitespace, decode once to exactly 32 bytes, then call the real codec constructor.
3. Missing/unreadable/malformed/wrong-size/rejected key input returns structured `APP_CONFIG_FAILED` with a precise
   phase and safe original cause reachable through `errors.Is`/`errors.As`. Never log or include encoded/decoded key
   material in an error or context.
4. If HTTPS is disabled, TLS preflight returns no certificate and performs no file read. If enabled, load the explicit
   PEM certificate/private-key paths as one matching `tls.Certificate` before DB/listener work. Missing, unreadable,
   malformed, or mismatched input fails closed as structured `APP_CONFIG_FAILED`, preserving the safe original cause.
   No generated certificate, HTTP fallback, ACME lookup, or reload.

Use the simplest honest function names/signatures that fit the existing app package; do not introduce a generalized
provider/preflight framework or configuration abstraction.

## Minimum proof

- key table: environment precedence without fallback; file fallback; exact 32-byte Base64 success; one invalid/missing
  selected-source case each; returned error/log output contains no supplied key value;
- TLS: one real test certificate/key pair success, one invalid or mismatched pair failure, and disabled HTTPS causes no
  file read;
- focused app tests, touched-Go `gofmt`, and `git diff --check` only.

## Explicitly out of scope

No `PlainCodec`, key/certificate generation, retry/watcher/reload, TLS listener, HTTP+HTTPS coordinator, embedded SPA,
PM16 build change, signal handling, DB open/migration, `cmd/xpanel-controller`, polling provider, fake/no-op/mock,
readiness/state/plugin framework, or sing-box.

## Worker implementation current — 2026-08-23

### Exact implementation diff

- `internal/controller/app/config.go`: retained `LoadControllerConfig` behavior and factored structured
  `APP_CONFIG_FAILED` construction into `configFailureFor(op, phase, cause)` so startup-input helpers identify their
  operation while preserving the safe wrapped cause and existing loader phases.
- `internal/controller/app/startup_preflight.go`: added `LoadControllerSecretCodec` and
  `LoadControllerTLSCertificate`. The secret helper selects non-empty `SecretKeyValue` exclusively, rejects any
  whitespace, uses one strict standard padded Base64 decode, requires exactly 32 decoded bytes, and calls the real
  `credentials.NewSecretCodec`; the file path is read only when the value is empty, with one optional terminal LF or
  CRLF accepted. The TLS helper returns `(nil, nil)` before touching paths when HTTPS is disabled and otherwise uses
  one `tls.LoadX509KeyPair` call for the explicit matching PEM pair.
- `internal/controller/app/startup_preflight_test.go`: focused proof for env precedence/no fallback, file fallback with
  no line ending/LF/CRLF, malformed/whitespace/missing/wrong-size selected key inputs, safe logs/errors and
  `errors.As` causes, real TLS pair success, invalid/missing TLS pair failure, and disabled HTTPS no-read behavior.

### Call and data flow

The process consumer calls `LoadControllerConfig`, then calls `LoadControllerSecretCodec` and
`LoadControllerTLSCertificate` while no DB/listener side effect exists. On success it passes the real codec and the
optional preloaded certificate into the subsequent Controller composition; on failure the structured
`APP_CONFIG_FAILED` result stops startup. The `cmd/xpanel-controller/main.go` caller is now implemented; this preflight helper does not own DB/migration, listener, coordinator or StartController behavior.

### Verification and limits

- `gofmt` completed for all touched Go files.
- `go test ./internal/controller/app -run 'TestLoadControllerSecretCodec|TestLoadControllerTLSCertificate' -count=1`
  passed.
- `go test ./internal/controller/app -count=1` passed.
- `git diff --check` passed for tracked changes; final PR verification also includes the added files and strict path
  allowlist.
- Two-axis review at implementation head `46229c1`: Spec findings `0`; Standards hard findings `0`. The review noted
  only low-priority judgement calls for the compatibility delegate around `configFailure` and repeated test-only TLS
  fixture setup; neither changes the required behavior or scope.
- No key/certificate generation, PlainCodec, fallback/retry/reload/provider framework, TLS listener/coordinator,
  process entrypoint, DB startup, or unrelated path changes are part of this slice.

### Consumer contract

The process composition consumes the two helpers immediately after config load and before
`OpenControllerDB`; the codec/certificate remain caller-owned resources. A nil TLS certificate
means HTTPS is disabled. The full startup chain is defined by [the runnable contract](controller-runnable-config-startup-contract-640.md).
