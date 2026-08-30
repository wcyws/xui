# N04-F06 — QueryStats(pattern, reset)

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

## Current task

- Function: `N04-F06`
- PM owner: PM08
- Function Issue: [#734](https://github.com/wcyws/xui/issues/734)
- PM tracking: [#41](https://github.com/wcyws/xui/issues/41)
- Unique product branch: `pm08/n04-f06-query-stats-734`
- Baseline: `origin/main@e669bb9b86590141dfee851af5af90658237579d` (includes PR #733)
- Fresh main sync: `origin/main@bcc149b359032511a5341935194a81d07ef3b1fa` (PR #738) was merged into this
  branch with no rebase before this governance update.
- Product PR: [#739](https://github.com/wcyws/xui/pull/739), base `main`, accepted product head
  `6386ce2a7619efbff6fad37d87e583d50207a20c`; merged as
  `1083beb9786406b8e63a55d0717af282b7a62faf`

## Goal and contract

Implement the PM08-owned Xray stats provider used directly by PM10/N05-F01:

```text
QueryStats(pattern, reset) -> []RawStat
```

- Input: Xray stats name `pattern` and the Xray Stats API `reset` flag.
- Output: raw statistic name/value records; the minimum owned DTO is `RawStat{Name string, Value int64}`.
- Direct caller: PM10/N05-F01 `CollectTrafficOnce`.
- Runtime boundary: call the explicit loopback Xray gRPC API endpoint supplied to the PM08 service/client; do not read Agent config or add Agent wiring in this slice.
- Data flow: caller pattern/reset -> Xray Stats API query -> returned Xray stat name/value records -> `[]RawStat`.
- Error semantics: preserve the real query failure with `module=xray`, `function=QueryStats`, endpoint/phase context. A failed query returns an error and no success-shaped stats; it must not mutate or clear XUI local metering state. This package does not own local metering state.
- Reset semantics: forward `reset` exactly to Xray. Do not add XUI cycle-reset, raw-baseline, persistence, retry, fallback, or compensation behavior.

The active catalog is authoritative for the Function ID, owner, signature, caller, and error rule. The original source catalog only confirms the concrete Xray behavior: query its local gRPC Stats API. The registered Xray reference is `XTLS/Xray-core` at tag `v26.7.28`, commit `5ca6f4b7d4dc20a881d4330e498892697627ec0c`; inspect only the Stats API client/request/response files needed to confirm wire semantics.

## Allowed scope

- Temporary code: `internal/node/xray/**`
- Temporary shared dependency files: `go.mod`, `go.sum`
- Documents: this file and `docs/pm/PM08/README.md`
- GitHub: Function Issue #734 and the single product PR for this branch

Do not modify Agent config/wiring, PM10 paths, shared contracts, database schema, API routes, catalog, global
current docs, or Zcode. The temporary dependency exception is limited to direct pins of
`google.golang.org/grpc v1.82.1` and `google.golang.org/protobuf v1.36.11`, plus an exact sync of the registered
Xray Reference `command.proto`, `command.pb.go`, and `command_grpc.pb.go` into a PM08-private subpackage under
`internal/node/xray`. Do not import the Xray module, hand-write transport, add retry, or use fake/no-op behavior.

## Minimal definition of done

1. A minimal production service/client boundary exists in `internal/node/xray`; no no-op or fake production provider.
2. A focused service test proves exact pattern/reset forwarding and raw name/value mapping.
3. A focused failure test proves the real cause is preserved with QueryStats context and no stats are returned as success.
4. `go test -count=1 ./internal/node/xray`, `go test -race -count=1 ./internal/node/xray`, `go vet ./internal/node/xray`, gofmt, `git diff --check`, and the allowed-path check pass. Broader tests are only run when directly useful to this change.
5. Worker updates this current with exact head, changed paths, verification results, Reference files/commit used, and any unresolved boundary; PM08 performs fixed-head Standards/Spec review and lifecycle closeout.

## Not in this task

- PM10 stat-name parsing, delta computation, counter persistence, node-usage calculation, quota, or scheduler behavior.
- N05-F04/N03-F12 and N05-F01 orchestration/caller integration.
- Agent startup/config composition or sing-box/future Core adapters.
- Claiming a complete traffic collector or user-reachable traffic workflow.

## Role, environment, and conflict rules

Start only through `docs/README.md`: current user requirements -> dialogue index -> archive index -> Worker route in this file -> target code/Git/GitHub facts. Work only in the cwd/worktree actually assigned by the Codex task creation flow; never switch shared `/work/xui` to this branch. Shared `/work/xui` may be checked read-only for fresh `main` facts unless it is the assigned cwd.

The Worker must use its current Linux user's own `HOME`, Codex home, configuration, authentication, and token; verify root-level capability, full filesystem access, approval policy, model/reasoning, assigned cwd/worktree, branch, baseline, and GitHub state before implementation. Do not expose credential values.

Maintain this task current at startup, implementation-ready/PR-ready, and handback. Archive only content that becomes weakly related or superseded, and update an index only when a real migration occurs. Document conflicts instead of inventing behavior. Conflict chain: Worker -> PM08 -> Supervisor -> user for product decisions. The Worker does not manage PM tracking or merge/close/reclaim lifecycle.

## Startup status

- Worker Session/task: `01a03210-1dc0-7171-aba2-f0db5953cc65`; archived after merge. Its clean worktree
  `/root/.codex/worktrees/3208/xui` was reclaimed.
- Model/reasoning: `gpt-5.6-luna` / `max`.
- Linux environment: user `root` (UID 0), `HOME=/root`, `CODEX_HOME=/root/.codex`; the user's
  `config.toml` and `auth.json` are present, with no credential values read or recorded.
- Access: root-level system capability, filesystem unrestricted/full access, approval `never`; Worker does not read,
  manage, or wait for Zcode and reports candidates only to PM.
- Assigned cwd/worktree: `/root/.codex/worktrees/3208/xui`.
- Git: branch `pm08/n04-f06-query-stats-734`, upstream
  `origin/pm08/n04-f06-query-stats-734`, startup HEAD
  `3664b4420a6ca063c17ffea5c5d845f39a9a8e6e`; baseline
  `origin/main@e669bb9b86590141dfee851af5af90658237579d` is an ancestor.
- Startup gate: the first fresh check was RED because this assigned worktree was detached while the
  existing unique local/remote branch was unoccupied; work stopped before implementation. PM08 confirmed
  no other worktree occupied the branch and attached this same worktree to it without creating a second
  Worker, branch, Issue, or PR. The recheck passed with active Session, clean branch/upstream, baseline
  ancestry, Issue #734 and tracking #41 OPEN, and no task product PR.
- Accepted implementation: commits `00d4db1` (product implementation), `8ad7019` (current evidence),
  `a5e1f20` (PR/current link), `8ea4f2d` (both reset forwarding proof), and `6386ce2` (accepted current evidence)
  implement the real QueryStats gRPC client/service boundary and focused proof; product PR #739 is merged.
- Document conflict: none.
- Reference checkout: local ignored checkout at `reference_projects/Xray-core`, exact commit
  `5ca6f4b7d4dc20a881d4330e498892697627ec0c` (`v26.7.28`); it is not tracked or submitted.

## Dependency decision

- Reference files read: `app/stats/command/command.proto`, `app/stats/command/command.pb.go`,
  `app/stats/command/command_grpc.pb.go`, `app/stats/command/command.go`,
  `main/commands/all/api/stats_query.go`, and `main/commands/all/api/shared.go`.
- Wire conclusion: Xray exposes `StatsService.QueryStats` at
  `/xray.app.stats.command.StatsService/QueryStats`; `QueryStatsRequest.Pattern` and `Reset_` are
  forwarded exactly, and the response contains repeated `Stat{Name, Value}` records.
- Reviewer/Supervisor resolved the dependency decision without a new user product choice: PM08 has temporary
  shared-path ownership for this Function, while long-term catalog ownership remains PM00.
- The fixed solution is to direct pin gRPC `v1.82.1` and protobuf `v1.36.11` in `go.mod`/`go.sum`, and copy
  the exact registered Reference proto/generated client files into a PM08-private subpackage under
  `internal/node/xray`. Do not import the Xray module, hand-write HTTP/2/gRPC/protobuf transport, add retry,
  or use fake/no-op behavior.
- The governance-only blocker is resolved. Issue #734 is CLOSED and tracking #41 remains OPEN; product PR #739 is
  merged into `main`.

## Implementation evidence (accepted)

- Fixed point: governance head `f90f5b88127b8e47d58ef0a4e55601f3f4fc779d`; accepted product head:
  `6386ce2a7619efbff6fad37d87e583d50207a20c`; implementation commit `00d4db1` (`feat(pm08): query Xray stats
  over gRPC`), current evidence commit `8ad7019`, PR/current link `a5e1f20`, reset-proof commit `8ea4f2d`, and
  accepted current evidence `6386ce2`.
- Product paths changed: `go.mod`, `go.sum`, `internal/node/xray/stats.go`,
  `internal/node/xray/stats_test.go`, and the private wire package files
  `internal/node/xray/stats/command/command.proto`, `command.pb.go`, and `command_grpc.pb.go`.
- Data flow: `NewStatsProvider(endpoint)` uses the caller-supplied endpoint and a real blocking loopback gRPC
  connection, invokes the Reference-generated `StatsService.QueryStats` client with exact `pattern/reset`, then
  maps repeated Xray `Stat{Name, Value}` records to `[]RawStat`. No Agent or PM10 wiring, local metering mutation,
  retry, fallback, or compensation was added.
- Query failures return nil stats and preserve the gRPC cause through an error containing
  `module=xray`, `function=QueryStats`, the quoted endpoint, and `phase=dial|query`.
- Reference: exact commit `5ca6f4b7d4dc20a881d4330e498892697627ec0c` (`v26.7.28`); the three copied files are
  byte-identical (`sha256`: proto `aadeb6b30e2bd13782896fa7addba101f522ea99438f9511aa4d8f1d62dcf58a`,
  protobuf Go `267c720f6f0a7a2c11481c86acf54805180f584e00db0ab2c0ed8fba20acc514`, gRPC Go
  `e32774d184b712365d149f5bd2a5c739bef27e543ae84b86066993da9dfc2c0e`). The official wire/client code was
  adopted; the Xray module and unrelated server/CLI/collector code were rejected.
- Dependencies: direct pins are only `google.golang.org/grpc v1.82.1` and
  `google.golang.org/protobuf v1.36.11`; `go mod tidy` added their required transitive module sums and did not
  add an Xray module.
- Verification passed: focused package test, `go test -count=100 ./internal/node/xray`, race, package and nested
  package vet, nested package test, `go vet ./...`, `go mod verify`, gofmt, `git diff --check`, Reference byte
  comparison, and exact allowed-path review; the real success proof asserts both `reset=true` and `reset=false`.
- PM08 fixed-head acceptance is GREEN: independent Standards review `0 hard / 0 smell`; independent Spec review
  `PASS / 0 blockers`. PM validation accepted product head `6386ce2a7619efbff6fad37d87e583d50207a20c` and found no
  implementation or scope blocker.
- Full-suite boundary: `go test ./...` has only the pre-existing N02-F01 root permission-probe failure; PM reproduced
  the same failure unchanged on clean `origin/main@bcc149b359032511a5341935194a81d07ef3b1fa`. This is not an
  N04-F06 regression.
- Product PR #739 is the only product PR and was merged as
  `1083beb9786406b8e63a55d0717af282b7a62faf`; Function Issue #734 closed and tracking #41 remains OPEN.
- Remaining boundary: PM10/N05-F01 still owns stat-name parsing, delta/counter/collector orchestration and caller
  wiring; this leaf only provides raw Xray stats.

## Lifecycle closeout

- Final PR head after acceptance current sync: `3aff2ffa3c226296740060371dbf38d4ddb1139b`.
- Product merge: PR #739 -> `main` at `1083beb9786406b8e63a55d0717af282b7a62faf`.
- Function Issue #734: CLOSED; PM08 tracking #41: OPEN.
- Worker Session/task `01a03210-1dc0-7171-aba2-f0db5953cc65`: archived.
- Worker worktree `/root/.codex/worktrees/3208/xui`: clean before removal and reclaimed.
- Product branch `pm08/n04-f06-query-stats-734`: remote and local refs deleted after merge ancestry verification.
- Downstream handoff: PM10/N05-F01 may consume `NewStatsProvider(endpoint)` and
  `QueryStats(ctx, pattern, reset)` for raw Xray name/value records. N05-F01 still separately waits for
  N05-F04 -> N03-F12; no complete traffic collector is claimed.
- No next Function was started.
