# PM00 Worker task — C00-F05 secret and TLS startup preflight (#648)

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

## Identity and objective

- PM tracking: [#17](https://github.com/wcyws/xui/issues/17)
- Worker Issue: [#648](https://github.com/wcyws/xui/issues/648)
- Function scope: `C00-F05` startup preflight slice
- Branch: `pm00/c00-f05-startup-preflight-648`
- Baseline: `48135402e2c6f58da9b42eb360888b97bf3681ea`
- Goal: resolve immutable SecretCodec and TLS inputs before any mutable DB/listener startup side effect.

## Required startup and context

Follow `docs/README.md` unique startup chain: `USER_REQUIREMENTS` → `USER_DIALOGUE` index → archive index → this
Worker task; then read owned current `docs/pm/PM00/README.md`. Expand only the merged runnable contract
`controller-runnable-config-startup-contract-640.md`, active catalog C00-F01/C00-F05/C00-F06, publication evidence
#640/#641/#642/#643, and current `internal/controller/app/config.go`, `database.go`,
`internal/controller/credentials/codec.go` plus focused tests/callers.

Fresh-check your own task/session, Role, current Linux user and root-level capability, `HOME`, `CODEX_HOME`, cwd/
worktree, branch, baseline, GitHub and actual code. Report a short startup gate to PM before implementation. Expected
brief head is the task commit above product baseline `48135402e2c6f58da9b42eb360888b97bf3681ea`; expected branch is
`pm00/c00-f05-startup-preflight-648`. Correct the normal clean detached worktree by attaching that existing branch;
do not create a replacement. Stop only for a real conflict/system failure and report it Worker → PM00 → Supervisor.

## Required behavior and data flow

Add minimal PM00 app helpers consumed later by `cmd/xpanel-controller`:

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

## Allowed paths

- `internal/controller/app/**`
- this task file

PM00 owns `docs/pm/PM00/README.md`, Issue #17, PR merge/lifecycle, and later composition. `cmd/**`, `web/**`, build
scripts, catalog/core/user/routes/archive docs, other PM paths, DB/migration/listener/StartController behavior are read-only.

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

## Documentation and completion responsibility

Maintain this task current with exact diff, call/data flow, verification, limitations, and next handoff; consolidate
obsolete interim statements. Apply archive relevance rules, and give PM exact cross-path index edits rather than
modifying outside the allowlist. Commit/push this one branch, open one non-draft PR that Closes #648 and Refs #17, do
not merge, and report exact head/paths/evidence/technical debt to PM00.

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

The later process consumer calls `LoadControllerConfig`, then calls `LoadControllerSecretCodec` and
`LoadControllerTLSCertificate` while no DB/listener side effect exists. On success it passes the real codec and the
optional preloaded certificate into the subsequent Controller composition; on failure the structured
`APP_CONFIG_FAILED` result stops startup. The current slice does not add that `cmd` caller, DB/migration work, listener,
TLS coordinator, or `StartController` behavior.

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

### Next handoff to PM00

PM00 can consume the two helpers in the future process composition immediately after config load and before
`OpenControllerDB`; retain the returned codec/certificate as caller-owned resources, and treat a nil TLS certificate as
the disabled-HTTPS result. PM00 owns README/#17/merge/lifecycle and any later `cmd` wiring. No cross-path catalog edit is
requested from this Worker; #642/#643 already aligned C00-F05/C00-F06.
