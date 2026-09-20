# C22-F03 Versioned NodeObservation parser

[PM README](../README.md) · [Function #1390](https://github.com/wcyws/xui/issues/1390) · [tracking #805](https://github.com/wcyws/xui/issues/805) · [coordination #1387](https://github.com/wcyws/xui/issues/1387).

## Frozen scope

PM09 / C22-F03 (2 points); necessary N02-F08 producer version addition only, no repeated completion points. Tracking #805, coordination #1387. Adopted [Review](https://github.com/wcyws/xui/issues/1387#issuecomment-5751060864).

Parse one complete actual CommandResponse NDJSON raw into a small typed NodeObservation; add actual data.schema_version="snapshot.xui/v1" in F08. Validate response type/explicit ok/request_id, actual data version and five required sections/fields. Preserve original raw/request association, int64 duration_ns, nullable error (including empty string), original metrics/stateslots/traffic/cert DTOs and internal Unavailable. ok=false preserves existing CommandError code/message/context and fails. No inferred ready/applied/node_id/observed_at/confirmed-zero, no reconstructed Go cause or request-version fallback.

Product allowlist: internal/node/ipc/telemetry/snapshot_handler.go and snapshot_handler_test.go (version addition/proof only); new internal/controller/telemetry/parse_node_snapshot.go and parse_node_snapshot_test.go. Worker additionally edits only docs/pm/PM09/workers/c22-f03-parse-node-snapshot.md. PM owns README, F08 current-wire task, F07 line9 owner correction, and only N02-F08/C22-F03 implementation/version fields plus C22-F04 observation/readiness clarification in FUNCTION_CONTRACTS.md/active_function_ownership.csv, snapshot row/adjacent wire version explanation in API_COMMANDS.md. IDs/owners/points/calls unchanged.

Minimum proof: real same SQLite migration/Meta node.id, running repository/CounterRepo, local PEM production installer/reader, five-source F07→versioned F08→registry response→parser. Empty/populated/real source failures retain independent successes, old/unbound cumulative rows/times, PEM/LastResult.Time and large integers/raw. Compact invalid version/envelope/missing-section negatives. Only two directly affected packages, no upstream/full-repository matrix or lint. PM independently accepts fixed head.

Reference pins: 3x-ui 2730e4d071ae7d05225d44930463fccfa89b630e controller/server.go and service/server.go; CNI v1.3.0 a28faab92684aed3af64d5085733c34550ce9877 pkg/types/100/types.go, pkg/types/create/create.go, pkg/version/conf.go. Adopt thin typed observation and actual result version; reject cache/background/default version/converter registry/map-float64 roundtrip. No dependency/manifest additions.

PM session 01a0bfa4-3987-7552-af4e-bf296656aa75, assigned ef3f, actual gpt-6-astra/medium, danger-full-access/never, capi own environment/gh/sudo. Fresh base bf1ca3e0a2f2476730d646ee1934722df8429b4e. One branch codex/pm09-c22-f03-parse-node-snapshot and one PR; one formal Worker to be created after frozen task commit. No business deletion or authorized incomplete debt. No production Agent/SSH/polling/store/B-accounting/CA/systemd deployment claim. PM01 #1388/#1389 stays independently owned.

Zcode: none (this response schema/provider and mainline consumer are ineligible; #287 no accepted new manifest, #288 no independent stable Dashboard/Nodes/Task corpus demand, #289 no PM16 brief, #292 no formatter/version trigger).

## Worker route and ownership

Start only from actual assigned cwd/docs/README.md → USER_REQUIREMENTS → USER_DIALOGUE index → archive index → this task as Worker route/current → fresh Role/Git/GitHub/catalog/necessary real code. Read DELIVERY/GITHUB completely. Read the full Review linked above, #1383 final comment 5750940270, and F08/F07 tasks for current wire and fixed history; do not inherit stopped prior Roles. PM09 is permanent domain owner; old sessions are historical integrators.

Default actual gpt-5.6-luna/max, full access (danger-full-access/never). Use current Linux user's own HOME/CODEX_HOME/config/gh/token and sudo. Only use App assigned cwd; do not edit /work/xui or create replacement worktrees. On clean assigned checkout fetch the PM branch and switch detached to its frozen setup commit. PM owns sole branch/PR; Worker commits only four product files above plus this task, returns commit, no branch/PR or catalog/README edits. PM integrates committed results. No concurrent shared-file edits.

Read actual Reference source (cached pin files at /tmp/xui-pm09-c22-f03-reference or exact remote URLs), and record adopted/rejected behavior. Read current command/common, metrics snapshot service/collectors, original types and real F08 integration fixture. The parser has raw only: request_id is association data, not a claim it matched the originating request. Only contract-required fields are checked; valid null/empty source values and error:null versus error:"" must survive. Reference/default/registry/cache behavior is not authorized. Linux target may directly import source types, with no DTO copying, model moves or cross-platform work.

Tests use real producers through registry.HandleCommand. Existing snapshot_handler_test.go real fixture is a guide; minimal test-local assembly in new parser test is allowed. No fake/noop provider may replace the real chain. F08 tests change only to prove version field; controlled parser cases can prove exact large int64, error/null and necessary failures. Run /usr/local/go/bin/go test -mod=readonly -count=1 -timeout=60s -v ./internal/controller/telemetry ./internal/node/ipc/telemetry with -run limited to ParseNodeSnapshot/SnapshotHandler test names when appropriate. Do not test other packages or PM01 CLI suite.

Maintain this task current, exact interface, implementation, pinned Reference decisions and verification. Remove stale current instructions at closeout; retain useful frozen contract and fixed evidence. PM handles README/index, F08 wire history, F07 owner correction, catalog, tracking and lifecycle. Cross-owner docs or product/ownership conflicts report exact path/fact/impact to PM; ordinary Go decisions independently follow real Reference. Business deletion requires escalation before action. Worker does not read/manage/wait for Zcode.

Preserve c002/lock, six refs/pm17-preserve, old PM17 branches, /tmp/xui-pm17-f21-preservation/old-stack.bundle. No broad prune or old-stack merge/rebase/delete. Return final fixed commit and actual environment, paths, test results, limits. PM reviews/repairs, independently accepts, merges, verifies natural completed/error=null, archives/readbacks and reclaims only exact clean Worker resources; no next Function.

## Worker current (2026-09-21)

The assigned Worker session was `01a0bfa6-7aca-7e91-94b4-61074a91e5c2`, using the actual `gpt-5.6-luna/effort=max` model with `danger-full-access/never` in `/home/capi/.codex/worktrees/12f3/xui`. The Linux user was `capi` (`uid=1002`), with `HOME=/home/capi`, `CODEX_HOME=/home/capi/.codex`; `gh` was authenticated as `wcyws` with repo scope and `sudo -n id -u` returned `0`. No other worktree or `/work/xui` was edited.

Fresh setup was detached at `1b3a7e750e4dc45e2b789ebf790676d6f2c2e7b3` after fetching the PM branch. The implementation remains within the four product paths: F08 emits `data.schema_version="snapshot.xui/v1"`; the Linux parser accepts only that data version, validates the response envelope and five sections, decodes original typed source values, preserves raw/request association, exact `int64` duration, `error:null` versus empty text, and failed `CommandError` code/message/context. It rejects missing/unknown versions, missing required fields, `duration_ns:null`, and `value:null` for system/xray/traffic; only running_config/certificates retain their typed nullable values. It does not infer request matching, readiness, identity, timestamps, zero confirmation, or a Go cause.

The parser test exercises the real five-source F07 collectors through the production F08 handler and command registry, using migrated SQLite/Meta `node.id`, running repository, CounterRepo, local PEM installer/reader, empty/populated values, old/unbound traffic timestamps, large integer values, PEM removal, SQLite source failure, raw/request preservation, and the compact contract negatives. The existing F08 test was changed only to assert the new schema field. Verification passed:

```text
/usr/local/go/bin/go test -mod=readonly -count=1 -timeout=60s -v ./internal/controller/telemetry ./internal/node/ipc/telemetry
PASS: both packages and all tests
```

`git diff --check` also passed. No full-repository test, lint, upstream matrix, deployment, Agent/systemd/SSH/polling/store integration, or other-owner change was claimed. The Worker has made no branch, PR, merge, catalog, README, F07, or F08 task-document change; this detached commit is ready for PM09 review/cherry-pick.
