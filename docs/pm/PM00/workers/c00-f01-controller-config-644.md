# PM00 Worker task — C00-F01 Controller configuration (#644)

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

## Identity and objective

- PM tracking: [#17](https://github.com/wcyws/xui/issues/17)
- Worker Issue: [#644](https://github.com/wcyws/xui/issues/644)
- Function ID: `C00-F01`
- Branch: `pm00/c00-f01-controller-config-644`
- Baseline: `e81d60d99aadb260254ba6c7ea049d198ead6a66`
- Goal: implement the frozen `LoadControllerConfig(path, env)` configuration boundary that precedes all mutable Controller startup work.

## Required startup and context

Follow the unique startup chain: `docs/README.md` → `docs/user/USER_REQUIREMENTS.md` →
`docs/user/USER_DIALOGUE.md` index → `docs/archive/README.md` index → this Worker task. Read
`docs/pm/PM00/README.md` as owned PM current and expand only these task-relevant objects:

- merged contract `docs/pm/PM00/workers/controller-runnable-config-startup-contract-640.md`;
- active catalog rows `C00-F01`, `C00-F05`, `C00-F06` in `docs/catalog/active_function_ownership.csv`;
- Issue #640 / PR #641 and Issue #642 / PR #643 only as contract publication evidence;
- current `internal/controller/app/database.go` and its tests/callers.

Then fresh-check your own Session/Role, Linux user/root-level capability, `HOME`, `CODEX_HOME`, cwd/worktree,
baseline, branch, GitHub authentication, and actual code. Report startup facts to PM before implementation. If the
branch cannot be checked out, the Session is not live active, or the prompt conflicts with current canonical documents,
stop and report the exact conflict; do not create a replacement branch or widen scope.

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

## Allowed paths

- `internal/controller/app/**`
- this task file

PM00 owns `docs/pm/PM00/README.md`, Issue #17, final PR lifecycle, and any cross-ownership handoff. Do not modify
`web/**`, build scripts, global/core/user/route/archive/catalog docs, other PM paths, or unrelated packages.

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

## Documentation and completion responsibility

Keep this file current with exact diff, call/data-flow evidence, commands/results, limitations, and handoff to the next
startup slice. Consolidate obsolete interim statements instead of append-only logging. Only move history when relevance
rules in `docs/archive/README.md` require it; if an index change would leave the allowlist, give PM the exact requested
edit. Conflicts route Worker → PM00 → Supervisor; do not invent product behavior.

Commit and push one implementation branch, then open one non-draft PR linked to #644 and #17. Do not merge it. Report
the exact head SHA, changed paths, verification, remaining work, and any technical debt to PM00.

## Current implementation state — 2026-08-23

- Startup gate passed before implementation: active Worker Session `01a02c7e-c087-7c70-bcb2-6d4e48d86ddc`,
  independent worktree `/home/capi/.codex/worktrees/8eef/xui`, target branch
  `pm00/c00-f01-controller-config-644`, and clean brief head
  `aec1a21a6522ca90b7c95116fe475d4592f2ec8d`. Its merge-base with product baseline is
  `e81d60d99aadb260254ba6c7ea049d198ead6a66`. The current Linux user is `capi` (uid 1002, root group and sudo
  capability), with `HOME=/home/capi` and `CODEX_HOME=/home/capi/.codex`; GitHub authentication is available as
  `wcyws`. Startup facts were reported to PM00 before code changes.
- Implemented exact diff paths are `internal/controller/app/config.go`,
  `internal/controller/app/config_test.go`, and the minimal `ControllerConfig` extension in
  `internal/controller/app/database.go`. The task note is the only documentation path changed by this Worker.
- Data flow is `LoadControllerConfig(path, env)` → built-in defaults → optional strict JSON object → present
  environment overrides → validation → returned `ControllerConfig`; `DatabasePath` and `DatabaseBusyTimeout` flow
  directly from that struct into the existing `OpenControllerDB` and unchanged SQLite DSN/health path. No adapter or
  database lifecycle change was introduced.
- Implemented fields and behavior cover database path/timeout, independent HTTP/HTTPS enable/bind/port settings,
  HTTPS certificate/private-key paths, and SecretCodec key-file/raw environment source fields. Validation covers
  positive DB timeout compatible with the existing DB consumer, ports `1..65535`, at least one enabled transport,
  enabled-transport host/IP bind addresses without ports, enabled HTTPS certificate/private-key presence, and empty
  SecretCodec source selection. Disabled transport address/certificate values are not validated or read.
- `APP_CONFIG_LOADED` is emitted once after success with config path, enabled transports, resolved enabled listen
  addresses, and DB path. `APP_CONFIG_FAILED` is logged and returned as structured code `APP_CONFIG_FAILED` with
  `phase`; the wrapped file/parser/environment cause remains reachable through `errors.Is`/`errors.As`. Secret
  values and private-key contents are not logged or read.
- Focused verification currently passes: `go test ./internal/controller/app -run '^TestLoadControllerConfig_' -count=1`
  and `go test ./internal/controller/app -count=1`. The table covers defaults plus required HTTP bind, JSON→env
  precedence, environment-only load, disabled transports, and malformed present environment input; it also proves a
  loaded config is consumed by the existing DB opener and that the success log does not contain a raw secret.
- Remaining boundary is intentional: this slice does not decode/read secret bytes, call `credentials.NewSecretCodec`,
  load TLS pairs, provide embedded SPA/build behavior, implement listeners/coordinator/`StartController`/signal/DB
  startup, or modify `cmd/xpanel-controller`. PM00 must perform final acceptance and the next startup slice must
  consume this config while owning those separate contract areas.

## Delivery handoff — 2026-08-23

- Implementation commit `1c15712a0c9486bc496d24b54cf7c61ff259d8b8` is pushed to
  `origin/pm00/c00-f01-controller-config-644`. Non-draft PR [#645](https://github.com/wcyws/xui/pull/645) is open
  against `main`, is not merged, closes [#644](https://github.com/wcyws/xui/issues/644), and references [#17](https://github.com/wcyws/xui/issues/17).
- Final changed paths are `internal/controller/app/config.go`, `internal/controller/app/config_test.go`,
  `internal/controller/app/database.go`, and this Worker task note. No other path is part of the implementation PR.
- PM-facing handoff: call `LoadControllerConfig(path, env)` before mutable startup; consume its database fields
  directly with `OpenControllerDB`; consume its raw SecretCodec source and HTTPS file paths in the later startup
  slice, which remains responsible for secret decoding, TLS loading, embedded SPA, listener/process lifecycle, and
  caller-owned DB startup/cleanup.
- Review outcome: Standards found no hard violation; the only smell note was a non-blocking possible duplicated
  helper/HTTP-HTTPS branch shape. Spec review found no remaining issue after strict JSON-object handling was fixed;
  no scope creep was identified.
