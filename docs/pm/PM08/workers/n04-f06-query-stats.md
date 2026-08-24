# N04-F06 — QueryStats(pattern, reset)

## Current task

- Function: `N04-F06`
- PM owner: PM08
- Function Issue: [#734](https://github.com/wcyws/xui/issues/734)
- PM tracking: [#41](https://github.com/wcyws/xui/issues/41)
- Unique product branch: `pm08/n04-f06-query-stats-734`
- Baseline: `origin/main@e669bb9b86590141dfee851af5af90658237579d` (includes PR #733)
- Product PR: not created until the Worker has a reviewable implementation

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

- Code: `internal/node/xray`
- Documents: this file and `docs/pm/PM08/README.md`
- GitHub: Function Issue #734 and the single product PR for this branch

Do not modify `go.mod`/`go.sum`, Agent config/wiring, PM10 paths, shared contracts, database schema, API routes, catalog, global current docs, or Zcode. If a real implementation cannot be completed without one of those changes, stop and report the exact missing contract/change to PM08.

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

- Worker Session/task: `01a03210-1dc0-7171-aba2-f0db5953cc65`; `active` and materialized at
  `/root/.codex/worktrees/3208/xui`.
- Model/reasoning: `gpt-5.6-luna` / `max`.
- Linux environment: user `root` (UID 0), `HOME=/root`, `CODEX_HOME=/root/.codex`; the user's
  `config.toml` and `auth.json` are present, with no credential values read or recorded.
- Access: root-level system capability, filesystem unrestricted/full access, approval `never`; Zcode is
  not enabled or read.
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
- Implementation: blocked before implementation by the dependency scope blocker; Product PR not created.
- Document conflict: none.
- Reference checkout: local ignored checkout at `reference_projects/Xray-core`, exact commit
  `5ca6f4b7d4dc20a881d4330e498892697627ec0c` (`v26.7.28`); it is not tracked or submitted.

## Implementation blocker

- Reference files read: `app/stats/command/command.proto`, `app/stats/command/command.pb.go`,
  `app/stats/command/command_grpc.pb.go`, `app/stats/command/command.go`,
  `main/commands/all/api/stats_query.go`, and `main/commands/all/api/shared.go`.
- Wire conclusion: Xray exposes `StatsService.QueryStats` at
  `/xray.app.stats.command.StatsService/QueryStats`; `QueryStatsRequest.Pattern` and `Reset_` are
  forwarded exactly, and the response contains repeated `Stat{Name, Value}` records.
- Dependency gap: the product `go.mod`/`go.sum` and existing code have no
  `google.golang.org/grpc`, `google.golang.org/protobuf`, or Xray module dependency. Reference
  `go.mod` requires gRPC `v1.82.1` and protobuf `v1.36.11`; the current module cache has no gRPC module.
- A real minimal generated client therefore requires an explicitly authorized `go.mod`/`go.sum` dependency
  path. Hand-writing HTTP/2, gRPC framing, and protobuf wire transport would be a new non-minimal transport
  and is rejected; fake/no-op production behavior is also rejected.
- Recovery condition: Supervisor/user must explicitly authorize the shared dependency path and dependency
  solution. Until then implementation and PR remain not started; Issue #734 and tracking #41 remain OPEN,
  and the branch/worktree remain a clean recovery state.
