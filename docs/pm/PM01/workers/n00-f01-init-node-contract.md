# Worker Task — N00-F01 InitNode(config) contract correction

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

## Scope and frozen authority

- Role: PM01 Worker
- Function: existing `N00-F01 InitNode(config)` correction; no new Function ID or points
- Worker issue: [#69](https://github.com/wcyws/xui/issues/69)
- PM tracking: [#21](https://github.com/wcyws/xui/issues/21)
- Baseline: `932119fafb76002daa2d2341c423bf46b3e085eb`
- Branch: `pm01/n00-f01-init-node-contract`
- Frozen contract: `docs/core/REVIEW_2026-08-09_WAVE2_STAGE_N00_F01.md`

This note is the durable Worker handoff. It records only the existing N00-F01
contract gap: authoritative Node ID persistence, the existing Node state DB
lifecycle, and the shared `bootstrap`/`init` CLI adapter.

## Expected contract

Keep `install.NewBootstrapper().InitNode(cfg)`, `result.Result[InitResult]`,
the existing config fields (`AgentBinary`, `ServiceUser`, `UDSSocket`,
`DryRun`), result fields, and human-readable `bootstrap` behavior. Add:

- exact required `NodeID` (reject blank or edge whitespace before detection or
  any write; preserve valid bytes exactly);
- optional `StateDBPath`, defaulting to the existing `Layout.Path("var")` plus
  `state.db`;
- optional `Root`, configuring the existing `Layout.Root` only.

The production order is `validate -> detect -> dirs -> OpenStateDB ->
MigrateStateDB -> NewMetaRepository -> GetMeta/SetMeta("node.id") -> close ->
agent -> units`. A same-ID replay succeeds; a different existing ID fails
without overwrite; every opened handle closes exactly once; close failure is a
state failure; later failures retain committed host state for retry.

The state core change is only the provider-owned exact `node.id` constant.
`N03-F05` remains a generic provider, not the production writer. `bootstrap` is
retained, `init` is added, and both use one parser/config/printer with optional
`--json`; JSON success writes only `InitResult` to stdout, while errors use
stderr and a non-zero process status.

## Allowed paths and exclusions

Allowed product paths are the existing `internal/node/install` bootstrap/types/
tests plus minimal same-package lifecycle/error support, `cmd/xnode` bootstrap/
version/CLI tests, `internal/node/state/core/meta.go` and its tests for the
constant only, this note, and the PM01 README status. The active catalog is
untouched unless its frozen four N00-F01 edges drift.

Do not implement N00-F02..F06, N03-F03, PM03, PM08 behavior, N01/N02/N07/N08,
domain schema/migration, Controller/Xray, dependency files, system users,
enable/start, layout or unit semantic changes, or any Reference checkout.

## Verification and handoff checklist

- RED tests are committed before the implementation.
- Focused tests cover validation/write ordering, state stop points, exact close
  ownership, fresh/reopened state, same/different IDs, fail-forward retry, and
  shared CLI JSON behavior.
- Real CLI builds `xnode`, uses a real executable agent source, temp `Root`,
  `--dry-run`, reopens and inspects `state.db`, reruns same ID, rejects a
  different ID without mutation, and validates the exact identity through the
  existing PM08 `BundleTargetValidator`.
- Fresh focused `-count=100`, focused race, CLI, source/manifest hash,
  `gofmt -l`, `git diff --check`, `go vet ./...`, full `go test -count=1 ./...`,
  and allowed/forbidden path audits are recorded here before handoff.
- Ready PR is non-Draft, links #69 and #21, does not merge, does not start a
  next Function, and states that only real production CLI evidence removes the
  N08-F02 blocker.

## Status and evidence

- Intake: complete; Linux/root/unrestricted, `git fetch --all --prune`, clean
  baseline `932119fafb76002daa2d2341c423bf46b3e085eb == origin/main`, and the
  unique branch were confirmed.
- RED: `52ee06a`; the new contract tests failed before implementation because
  the baseline lacked NodeID/Root/StateDBPath, state seams, and the provider
  constant.
- GREEN: `77bacca`; implementation, state lifecycle coverage, exact identity
  conflict handling, and shared CLI parser/printer.
- Real CLI coverage: `aac8ff2` adds a test that builds the real `xnode`, copies
  that built executable as the real executable agent source (the repository has
  no `cmd/xnode-agent`, which is outside this slice), runs temp-rooted
  `xnode init --json --dry-run`, reopens state.db, replays the same ID, rejects
  a different ID with empty stdout, and validates the identity through PM08's
  `BundleTargetValidator`.
- Review correction: PR #70 was reviewed at fixed review head
  `b52fb80af1dc85b996f73483a308b48f27c560e4`. The three review comments are
  fixed at code head `7c14d93310f1679c993c2176cea0834df83becd2`: the shared
  parser now receives `init`/`bootstrap` as its invocation label and has help
  plus parse-diagnostic regressions; focused acceptance tests now cover the
  nil-handle open stop point, close-error same-ID retry, and the exact full
  `detect -> dirs -> open -> migrate -> repo -> get/set -> close -> agent ->
  units` order; and the unused `wantAgent`/`wantUnits` table fields are gone.
  These are code/review heads, not a self-referential moving “current head”.
- Second review: fixed review head `c61d96fe85f680457484161e9088d07568bc9448`
  identified one Standards judgement call: `stateTestMeta.getCall` and its
  `GetMeta` append were never read because `events` already asserts exact key
  and order. They were removed at code head
  `750cf4d8c94bcb32dd589f6c14d7f7e3663b8a46`; no production behavior changed.
- Fresh verification after the second review correction:
  - focused install contract `go test -run '^TestBootstrapper_InitNode_' -count=100 ./internal/node/install`: PASS (14.123s);
  - focused CLI contract `go test -run '^(TestRun_|TestRealCLI_)' -count=100 ./cmd/xnode`: PASS (59.282s);
  - focused install/CLI race: PASS (`1.325s` / `1.654s`);
  - real CLI integration `TestRealCLI_InitJSONPersistsIdentityAndRejectsDifferentID`: PASS (0.594s);
  - `go vet ./...`: PASS;
  - `go test -count=1 ./...`: PASS (all packages);
  - `gofmt -l cmd/xnode internal/node/install internal/node/state/core`: empty;
  - `git diff --check`: PASS;
  - source audit: 22/22 PASS;
  - source manifest hashes: all listed files `OK`;
  - catalog count/points: baseline and HEAD both `541 / 1598`, with the active
    four N00-F01 → N03-F01/F02/F04/F05 edges unchanged;
  - allowed/forbidden path audit: PASS; no dependency, Reference, PM03, PM08,
    N00-F02..F06, N03-F03, or system-user/enable/start changes.
- Diff from the frozen baseline contains only the allowed PM01 paths; catalog
  count/points remain `541 / 1598`.
- Ready PR: [#70](https://github.com/wcyws/xui/pull/70), non-Draft/OPEN against
  `main`; first review head `b52fb80` → code head `7c14d93`, and second review
  head `c61d96f` → code head `750cf4d` remain the durable review anchors on
  this same branch/PR.
- Remaining gates: PM/Supervisor handoff only. Do not merge or start another
  Function. The real
  production CLI evidence is the condition that releases the N08-F02 `node.id`
  producer blocker; N03-F05 is not the production writer.
