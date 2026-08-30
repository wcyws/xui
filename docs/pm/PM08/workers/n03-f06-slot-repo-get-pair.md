# PM08 Worker current: N03-F06 `SlotRepo.GetPair()`

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

## Task identity

- Role: unique formal PM08 Worker; model `gpt-5.6-luna`, reasoning `max`; Function N03-F06 only.
- PM tracking: [#41](https://github.com/wcyws/xui/issues/41); Function Issue:
  [#791](https://github.com/wcyws/xui/issues/791).
- Branch: `pm08/n03-f06-slot-repo-get-pair-791`.
- Baseline: `d872e7ad541909ceb13b81acebf72b6364f12cc9` (`origin/main`, Reviewer PR #790 merged).
- Worker Session: `01a03e17-d6ac-7be3-a6f1-29af2a296844` (`gpt-5.6-luna` / reasoning `max`).
- Worker cwd/worktree: `/root/.codex/worktrees/c125/xui`; detached `HEAD` retained throughout.
- Setup head: `17555122423d67b7069a1de2d8793dced83022cf`; initial product commit:
  `fe1fd9d70d51a7d3d4dcf924505f2bf573661cad`; fixed-head repair commit:
  `82e0e8bbcb832d9b7570769988f199f72b9e8727`.
- The explicit push target is `HEAD:pm08/n03-f06-slot-repo-get-pair-791`; remote branch and Draft PR #792
  include the repair commit.

## Goal and data flow

Implement the first real PM08 Slot persistence vertical slice:

```go
type Slot string
type SlotState string
type CoreSlot struct {
	Slot       Slot
	Core       string
	Version    string
	BinaryPath string
	ConfigPath string
	RevisionID string
	State      SlotState
}
type SlotPair struct {
	A, B   CoreSlot
	Active *CoreSlot
}

func NewSlotRepo(db *sql.DB) *SlotRepo
func (r *SlotRepo) GetPair() (SlotPair, error)
```

The exact public field types/names and constants must follow the active N03-F06 catalog row: Slot is only A/B; State is only
empty/staged/active/standby/failed; Core is xray. GetPair binds a caller-owned, already-open and already-migrated DB and only
reads exact A/B rows plus the optional unique active row. It never opens, migrates, closes, seeds, repairs, retries, falls back,
or rewrites state.

## Schema provider in the same Function slice

`migrations/node/slots.Definitions()` returns a fresh explicit version 4 `create_core_slots` definition compatible with the
existing Node core migration type. The migration transaction creates one `core_slots` table with exact TEXT NOT NULL columns
`slot/core/version/binary_path/config_path/revision_id/state`, checks A/B, xray, and the five states, a slot primary key, and a
partial unique index for `state = 'active'`; it seeds A and B as xray/empty with other text fields empty. No time column, NULL,
second table, mutable registry, `init()` registration, repository schema creation, or extra Function.

## Canonical read/error behavior

- Fresh migrated DB returns fixed A/B and `Active == nil`; exactly A or B active returns a pointer equal to that returned row.
- Missing both, A, or B is not-found with stable missing context and preserves `sql.ErrNoRows`; empty table is missing A,B.
- Unmigrated DB, NULL/scan/rows failure, invalid stored Slot/Core/State, nil receiver/DB, or closed DB returns stable
  `node.slot_repo_pair_failed` with event `NODE_SLOT_REPO_PAIR`, op `slots.SlotRepo.GetPair`, phase and reachable cause.
- Two active rows returns conflict/invariant. Success is read-only and stable across reopen.

## Allowed paths and exclusions

- Product/tests: `internal/node/state/slots/**`, `migrations/node/slots/**`.
- Documents: this file and `docs/pm/PM08/README.md` only.
- Forbidden: `internal/node/state/core/**`, N07-F01, N03-F07/F08/F09, other migrations/functions, Xray/systemd, global
  route/catalog/status, `go.mod/go.sum`, Zcode, or implicit production composition.
- PM01-owned N03-F02 production composition must explicitly consume slot Definitions before N07-F01; record it as a downstream
  blocker only, do not implement it here.
- Reference: none. XUI A/B schema is frozen by active catalog; external Xray/install source is not needed.

## TDD and proof

Use the public `Definitions`, `NewSlotRepo`, and `GetPair` seams for minimal RED -> GREEN slices. Do not test private helpers,
implementation call counts, coverage targets, or unrelated matrices. Required proof:

- real migration table/index/seed, failure rollback and idempotent rerun;
- fresh/A-active/B-active/no-active, missing A/B/both, unmigrated, NULL/scan, invalid stored values, dual active,
  nil receiver/DB, closed DB and reopen persistence;
- stable event/op/code/phase/cause;
- an N07-F01-shaped test adapter only forwards the exact pair/error; it must not implement N07-F01;
- focused test repeated, focused race, related package vet, gofmt and `git diff --check`; verify the active edge and
  543 Functions / 1602 points / 649 edges remain unchanged.

Record first RED, final GREEN, changed paths, commit/PR and any blocker here. Ready handoff is not completion: PM08 owns
fixed-head Standards/Spec review, corrections, merge, Issue/PR closeout, current/archive updates and cleanup.

## Current execution/evidence (2026-08-26)

- Environment observation: PM's fresh environment reported an executable `/usr/local/go/bin/go` and the path in
  `PATH`; the Worker shell initially listed `/usr/local/go/bin` but `go` lookup returned 127 because the executable was
  absent there. After the root-owned toolchain was made available, all valid TDD commands use the absolute
  `/usr/local/go/bin/go` (`go1.25.0`). The 127 is environment evidence, not the TDD RED; `go.mod` and `go.sum` were not
  changed.
- First valid RED, after toolchain execution:
  `/usr/local/go/bin/go test ./migrations/node/slots ./internal/node/state/slots` failed because both new packages had
  no non-test Go files.
- GREEN:
  `/usr/local/go/bin/go test -count=1 ./migrations/node/slots ./internal/node/state/slots` passed. The implementation
  supplies only the four allowlisted product/test paths:
  `migrations/node/slots/migrations.go`, `migrations/node/slots/migrations_test.go`,
  `internal/node/state/slots/repository.go`, and `internal/node/state/slots/repository_test.go`.
- Real SQLite proof covers version 4 `create_core_slots`, exact seven-column table checks, A/B empty seed, single-active
  partial unique index, transaction rollback, recorded rerun skip, persistence across reopen, and the public
  `NewSlotRepo`/`GetPair` seam with the catalog's missing/scan/stored-value/invariant/error behavior. Focused race,
  related-package vet, gofmt, and `git diff --check` all pass.
- PM fixed-head Spec finding was repaired at `82e0e8bbcb832d9b7570769988f199f72b9e8727`: `GetPair` no longer issues
  a second active-state query or uses `readActiveRows`; it derives `activeCount` and `Active` from the first A/B rows
  (`0=nil`, `1=A/B`, `2=conflict`). A public `NewSlotRepo`/`GetPair` test uses a SQLite WAL snapshot barrier and a
  concurrent A/B transition to prove the returned pair remains internally consistent.
- `/usr/local/go/bin/go test ./...` passes every package except the existing root-only
  `internal/node/ipc/common` `permission_probe`, where `ListenUnixSocket(permission probe) error = nil`; that path is
  outside this Function and outside the allowlist, so it is recorded as an environment/baseline observation and is not
  a Worker blocker.
- Repair commit `82e0e8bbcb832d9b7570769988f199f72b9e8727` is pushed to the unique branch. Issue [#791](https://github.com/wcyws/xui/issues/791)
  remains OPEN; PR [#792](https://github.com/wcyws/xui/pull/792) is OPEN/Ready with accepted product head
  `fac62c975f0e223abf6999f83568f97121508579`. The active
  catalog edge/count evidence remains `N07-F01 -> N03-F06`, 543 Functions / 1602 points / 649 edges; catalog files were
  not modified.
- Remaining downstream blocker is PM01-owned N03-F02 production composition before N07-F01. No archive/index migration
  is proposed because no related current/archive content needed movement. PM08 still owns fixed-head review, Ready
  acceptance, ordinary merge and closeout; this Worker will not perform those actions.

## PM fixed-head acceptance

- PM reviewed exact product/Worker head `fac62c975f0e223abf6999f83568f97121508579` against baseline
  `d872e7ad541909ceb13b81acebf72b6364f12cc9`; all six changed paths are in the N03-F06 allowlist.
- Standards: 0 hard findings. One low-risk test-only judgement call is retained: the public-seam concurrent snapshot proof
  registers a uniquely named SQLite scalar barrier and is longer than ordinary repository tests, but it directly reproduces
  the fixed consistency risk without exposing a production hook or asserting a private helper/call count.
- Spec: PASS after one required finding. The original two-query implementation could mix A/B and active snapshots; repair
  `82e0e8bbcb832d9b7570769988f199f72b9e8727` derives `Active` from the single A/B result, and the public SQLite WAL test
  proves a concurrent transition cannot produce an internally inconsistent pair.
- PM verification at the accepted head: focused packages `-count=100`, snapshot test `-count=20`, focused race,
  related-package and global vet, gofmt and diff-check pass. Full `go test -count=1 ./...` retains only the known root-only
  `internal/node/ipc/common` permission-probe baseline failure.
- PR #792 is Ready, mergeable and CLEAN. PM08 retains merge, Issue close, merged-main verification, Worker/session/worktree/
  branch cleanup and PM current/archive closeout; this acceptance does not complete the lifecycle by itself.

## Role, environment and documentation responsibility

Start from `docs/README.md` and its unique chain, then this file and the active N03-F06 row. Use only the Codex-created task's
assigned cwd/worktree, current root user's HOME/Codex HOME/config/auth/token, full access and approval-never; never use another
Linux user or `/work/xui` for writes. Keep task current/evidence independently recoverable, remove stale current during Ready
handoff, and propose any relevant archive/index move to PM08. Report contract, ownership, schema or path conflicts immediately
Worker -> PM08 -> Supervisor; do not invent behavior.

## Lifecycle closeout

- PR #792 merged as `7c2c12e2aeda1652e1a206be45c5967003f4d5cb`; Function Issue #791 is CLOSED and PM08
  tracking #41 remains OPEN. Accepted product/Worker head is `fac62c975f0e223abf6999f83568f97121508579`; final PR
  head after PM acceptance docs is `5b5c5f0f500fa6bc54cc12e60497ddfac039fa9e`.
- Merged-main focused packages `-count=100`, concurrent snapshot `-count=20`, race, related/global vet, gofmt and diff-check
  pass. Full suite retains only the same root-only `internal/node/ipc/common` permission-probe baseline failure.
- Worker Session `01a03e17-d6ac-7be3-a6f1-29af2a296844` is archived. Clean assigned worktree
  `/root/.codex/worktrees/c125/xui` and local/remote `pm08/n03-f06-slot-repo-get-pair-791` branches are reclaimed.
- No workaround, functional technical debt, adjacent Function or Zcode work remains. PM01-owned N03-F02 production
  composition remains the explicit downstream gate before N07-F01; it is not part of N03-F06 completion.
