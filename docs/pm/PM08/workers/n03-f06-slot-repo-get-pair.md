# PM08 Worker current: N03-F06 `SlotRepo.GetPair()`

## Task identity

- Role: unique formal PM08 Worker; model `gpt-5.6-luna`, reasoning `max`; Function N03-F06 only.
- PM tracking: [#41](https://github.com/wcyws/xui/issues/41); Function Issue:
  [#791](https://github.com/wcyws/xui/issues/791).
- Branch: `pm08/n03-f06-slot-repo-get-pair-791`.
- Baseline: `d872e7ad541909ceb13b81acebf72b6364f12cc9` (`origin/main`, Reviewer PR #790 merged).
- Worker Session/cwd: pending Codex system creation and PM startup verification; record exact values before implementation.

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

## Role, environment and documentation responsibility

Start from `docs/README.md` and its unique chain, then this file and the active N03-F06 row. Use only the Codex-created task's
assigned cwd/worktree, current root user's HOME/Codex HOME/config/auth/token, full access and approval-never; never use another
Linux user or `/work/xui` for writes. Keep task current/evidence independently recoverable, remove stale current during Ready
handoff, and propose any relevant archive/index move to PM08. Report contract, ownership, schema or path conflicts immediately
Worker -> PM08 -> Supervisor; do not invent behavior.
