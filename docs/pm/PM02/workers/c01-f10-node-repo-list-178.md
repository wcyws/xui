# C01-F10 — NodeRepo.List

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

- Function: `C01-F10 NodeRepo.List(ctx, filter)`
- Worker issue: [#178](https://github.com/wcyws/xui/issues/178)
- PM tracking: [#38](https://github.com/wcyws/xui/issues/38)
- PM/controller Session: `019ff01f-cb85-7142-b700-b3a15cd772bc`
- Worker Session: `019ff023-dff4-7e03-8784-0fecdfaaf93e`
- Branch: `pm02/c01-f10-node-repo-list`
- Baseline: `775de645181ee46dce5a5371c4668fba1ff3b1ff`

## Startup gate truth

- Formal Worker task `019ff023-dff4-7e03-8784-0fecdfaaf93e` was independently
  listed, readable/resumable, and live `active` at startup; PM controller is
  `019ff01f-cb85-7142-b700-b3a15cd772bc`.
- Accepted runtime: `gpt-5.6-luna/max` on
  `remote-ssh-codex-managed:wcyws`, cwd/worktree
  `/home/wcyws/.codex/worktrees/d4cc/xui`.
- Runtime identity: `uid=1001(wcyws) gid=0(root)`;
  `HOME=/home/wcyws`; `CODEX_HOME=/home/wcyws/.codex`.
- Access/approval: `danger-full-access/unrestricted`, permission profile
  `disabled`, approval `never`.
- Startup worktree truth: clean detached
  `HEAD==origin/main==775de645181ee46dce5a5371c4668fba1ff3b1ff`; the required
  branch was created only after this gate passed.

## Frozen scope

Implement only the scheduler-required unfiltered/all-node repository path. The
filter representation must express only that path. `List` reads the caller-owned,
already-migrated Controller `*sql.DB` directly, returns every persisted Node once
in deterministic order, and returns a non-nil empty slice for an empty table.

The read path has no transaction, migration, database lifecycle, credential
lookup, telemetry, polling, or writes. Cancellation, closed-DB/query/scan/rows
iteration/timestamp failures use stable `NODE_REPO_LIST` diagnostics, preserve
the original cause, and return nil without partial rows.

## Allowed paths

- `internal/controller/nodes/**`
- `internal/controller/store/nodes/**`
- `docs/pm/PM02/README.md`
- this Worker note

No migration edit, broader NodeFilter vocabulary, NodeSnapshot, scheduler,
transport, HTTP, adjacent CRUD, or unrelated test/gate work is in scope.

## Completion evidence

- real migrated temporary SQLite with multiple Nodes created through the
  existing repository, close/reopen, and exact deterministic full-list result;
- non-nil empty result for an empty migrated database;
- cancellation, closed DB, controlled query/rows failures, scan failure, and
  timestamp failure preserve diagnostic/cause and return nil/no partial rows;
- a read-only proof covers the exact query/columns/order and demonstrates no
  transaction or database lifecycle through the public repository seam;
- fresh focused test output, `gofmt`, `git diff --check`, exact allowed-path
  audit, and final path/data-flow review;
- one intentional commit, one pushed branch, and one Ready non-draft PR titled
  `[PM02][C01-F10] implement unfiltered NodeRepo.List` with `Closes #178` and
  `Refs #38`; before merge, the PR remained OPEN/Ready/non-draft/unmerged for
  the Supervisor final gate.

## Status

Post-merge closeout is complete. Supervisor merged PR #179 final head
`41525becf7a840bde9d5c32e9be0598290615edd` as exact merge commit
`1ed1cb8d81fee7e0c7086650214498411d265900`; Worker issue #178 is
CLOSED/completed and PM tracking #38 remains open. Supervisor verified exact
merged `main==origin/main` and freshly ran
`go test ./internal/controller/store/nodes -run '^TestRepositoryList' -count=1`
with PASS (`ok ... 0.050s`). Formal Worker Session
`019ff023-dff4-7e03-8784-0fecdfaaf93e` is archived and absent from the live
task list. This docs-only closeout creates no Worker, changes or reruns no
product test, and starts no next Function.

C01-F10 closes only the scheduler-required unfiltered/all-node repository
node-source leaf. C22-F01/F02, PM03 transport, the concrete NodeSnapshot
contract, the real node producer, parser, snapshot repository/store, and their
remaining review-DAG dependencies are still blocked; this merge does not claim
telemetry/polling completion or C00-F05 readiness.

## Focused verification before handoff

- `go test -v ./internal/controller/store/nodes -run '^TestRepositoryList' -count=1` — PASS; all real SQLite, empty, cancellation, closed-DB, scan, timestamp, controlled query/rows, read-only, and UTC tests passed.
- `go test -race ./internal/controller/store/nodes -run '^TestRepositoryList' -count=1` — PASS.
- `go test ./internal/controller/store/nodes -run '^TestRepository(List|Create)' -count=1` — PASS.
- `go vet ./internal/controller/nodes ./internal/controller/store/nodes` — PASS.
- `gofmt -l` on all touched Go files — empty; `git diff --cached --check` — PASS.
- Staged paths are exactly the two PM02-owned Go directories plus this PM02
  README and Worker note; no migration path is staged.

The broad `go test ./... -count=1` command completed incidentally before PM02
bounded acceptance was restated; it is not required or used as acceptance
evidence for this slice.

## PR handoff

- Product implementation commit: `5703043ea6e60de31301055650ad593328a0cd68`.
- Ready non-draft PR: [#179](https://github.com/wcyws/xui/pull/179), titled
  `[PM02][C01-F10] implement unfiltered NodeRepo.List`, base `main`, branch
  `pm02/c01-f10-node-repo-list`, with `Closes #178` and `Refs #38`.
- PM terminal acceptance is recorded at fixed product-equivalent head
  `3087e0af156cce4e79ec79697a8dd8a63ac7b37a` with Standards `0` / Spec `0` /
  Fowler smells `0`; this same-PR acceptance-document sync is the final Worker
  handoff change, and the authoritative final head is the live PR metadata and
  `git rev-parse HEAD` after this sync.
- Supervisor merged PR #179 final head
  `41525becf7a840bde9d5c32e9be0598290615edd` as exact merge commit
  `1ed1cb8d81fee7e0c7086650214498411d265900`; Worker issue #178 is
  CLOSED/completed and tracking #38 remains open.
- The Worker Session is archived/absent. This post-merge closeout changes only
  this Worker note and the PM02 README, starts no next Function, and leaves the
  remaining C22/transport/NodeSnapshot DAG blockers explicit for Supervisor.
