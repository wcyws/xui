# C01-F08 — NodeRepo.Update(ctx,node)

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

## Formal assignment

- PM: PM02
- Function: C01-F08 `NodeRepo.Update(ctx,node)`
- Function Issue: [#617](https://github.com/wcyws/xui/issues/617)
- PM tracking: [#38](https://github.com/wcyws/xui/issues/38)
- Formal Worker task/session: `01a01d81-c973-7110-a28d-eeaeb9561da0`
- Canonical base at freeze: `a91f0e67ebe4f6ca15db67bcb779b4abf309345b`
- Direct caller: future C03-F02 only

## Frozen contract

Implement `Repository.Update(ctx context.Context, input nodes.Node) (nodes.Node, error)` on the existing
`internal/controller/store/nodes` repository seam. The caller owns an already-migrated DB and injects the existing
TxRunner. Valid input uses exactly one transaction. Inside it, read and preserve the stored `created_at`, update only
`alias`, `host`, `ssh_port`, `credential_id`, and `updated_at`, and return the persisted Node. Ignore caller timestamps;
generate one repository-owned UTC UpdatedAt used verbatim for persistence and return.

Missing Node is stable repository not-found with its concrete cause observable. Begin/callback/query/parse/exec/
RowsAffected/commit causes remain observable and failures roll back the original row. Updating to a nonexistent
credential must exercise the real nodes foreign key, return a repository failure with the driver cause, and preserve
the original Node and credential target state. Successful data survives close/reopen.

## Allowed paths

- `internal/controller/store/nodes/update.go`
- focused update test file(s) under `internal/controller/store/nodes/`
- `docs/pm/PM02/README.md`
- this Worker note

The inherited dirty `docs/core/STATUS.md`, `docs/user/SUPERVISOR_REMINDER.md`, and
`docs/user/USER_DIALOGUE.md` are Supervisor-owned canonical handoff. Preserve them byte-for-byte and never stage,
commit, push, rewrite, or include them in the product PR.

## Minimum verification

Run only the focused Node update test command needed to prove: valid field update with stored CreatedAt and
repository UpdatedAt; missing; transaction rollback/cause; real foreign-key failure with original Node/credential
state preserved; close/reopen persistence. Then run touched-Go `gofmt`, `git diff --check`, and exact allowlist audit.
Do not run full suite, race, vet, coverage, security, catalog, repetition, or unrelated matrices.

## Out of scope

Do not implement C03-F02 patch semantics, connection-field change detection/invalidation, C05-F03 calls,
HTTP/router/process, schema/migration/entity/shared types, policy, user-visible completion, adjacent Functions,
fake/no-op providers, or Reference research. Stop and report if the frozen contract cannot be implemented without
one of those changes.

## Terminal handoff

Formal Worker task/session: `01a01d81-c973-7110-a28d-eeaeb9561da0`.

### Startup acceptance

- `git fetch --prune origin` passed.
- `HEAD == main == origin/main == a91f0e67ebe4f6ca15db67bcb779b4abf309345b`; startup was detached before branch creation.
- `USER=root`, `HOME=/root`, `CODEX_HOME=/root/.codex`, cwd/worktree `/root/.codex/worktrees/e600/xui`.
- Runtime permission context was danger-full-access / unrestricted, sandbox disabled, approval never; GitHub auth passed as `wcyws` with `repo` scope.
- Issue #617 and tracking #38 were OPEN; local/remote `pm02/c01-f08-node-repo-update` and exact-head PR were absent.
- PM README and this note were materialized from PM source with byte identity before startup GREEN; the Worker ID was then recorded in both.
- Pre-existing dirty handoff hashes were preserved: `docs/core/STATUS.md` `4c39d0ef9eb53dabdda71064a28d9958a994548c20663a7b1ad72a106719a739`, `docs/user/SUPERVISOR_REMINDER.md` `44ffea707c58dfb3d892bfde1420774657a66366ea06e6cde57bc8d51b39da2a`, and `docs/user/USER_DIALOGUE.md` `9ffd9392732d3245974dedfc7fe48c86f38ec77d84ce6958713f6cca36838b71`. Additional pre-existing dirty docs `docs/core/ZCODE_COLLABORATION.md` (`7eced9cdaf8d7b36ac27285ba99728ca310a54f4d88959da5646a1a1b7202a92`) and `docs/routes/SUPERVISOR.md` (`36a77b6c009f0557d072b87d9b8a31e659fda1b10b972328b34654ea69b16bc`) were also preserved and excluded.

### TDD chronology

1. RED: after adding the focused success seam, `go test ./internal/controller/store/nodes -run '^TestRepositoryUpdate$' -count=1` failed to compile because `Repository.Update` was undefined.
2. GREEN: implemented the one-transaction query/parse/update/RowsAffected path with stored `CreatedAt`, repository UTC `UpdatedAt`, and returned persisted Node; the same focused command passed.
3. Added missing, begin/callback/query/parse/commit rollback-cause, real foreign-key failure, query-driver, and RowsAffected-driver subtests; the focused command passed.
4. RED: added zero-rows coverage and observed `nodes.repo_update_failed` where the existing credential Update convention requires stable not-found.
5. GREEN: mapped `sql.ErrNoRows` from query or zero RowsAffected to repository not-found while preserving the concrete cause; the focused command passed again.

### Focused verification

- PASS: `go test ./internal/controller/store/nodes -run '^TestRepositoryUpdate$' -count=1`.
- PASS: `gofmt -l internal/controller/store/nodes/update.go internal/controller/store/nodes/update_test.go` produced no paths.
- PASS: `git diff --check`.
- No full suite, race, vet, coverage, security, catalog, repetition, or unrelated matrix was run.

### Changed-path audit

Allowed product paths are only `internal/controller/store/nodes/update.go` and
`internal/controller/store/nodes/update_test.go`. Allowed PM paths are only this note and
`docs/pm/PM02/README.md`; inherited dirty docs remained unstaged and outside the PR.

### Delivery metadata

- Branch: `pm02/c01-f08-node-repo-update`.
- Initial product commit/head: `5099bcdbdd7ab92af8afaee4ff22e24e5850c4d6`.
- PR: [#618](https://github.com/wcyws/xui/pull/618), OPEN, Ready/non-draft, with `Closes #617` and `Refs #38`; the PR was created once after read-only empty-PR verification.
- The final branch head may advance by this note-only handoff commit; no product path changes after the initial product head.
- No merge, issue close, or next Function was started.

### PM fixed-head review and docs remediation

- PM reviewed exact pre-remediation head `d9495db5fbb260fcf44f3980f3418294b242be9b`: product Standards `0` / Spec `0`; fresh PM focused `TestRepositoryUpdate` PASS (`0.036s`), touched Go `gofmt` empty, `git diff --check` PASS, and initial exact four-path allowlist PASS.
- The sole actionable P2 finding was stale truth in the current C01-F08 README recovery bullet: it still described Worker/branch/PR creation as pending or absent after Worker `01a01d81-c973-7110-a28d-eeaeb9561da0`, branch `pm02/c01-f08-node-repo-update`, product commit `5099bcdbdd7ab92af8afaee4ff22e24e5850c4d6`, and PR #618 already existed.
- This same-PR remediation changes only the current README status and this note; the old startup RED/blocked entry remains as history. No product/tests/global docs were touched, and no product test was rerun.
- The remediation must leave the PR Ready/non-draft and OPEN/unmerged, preserve `Closes #617` / `Refs #38`, and audit exactly these two paths: `docs/pm/PM02/README.md` and this Worker note.

### Remaining boundary

This delivery contains only `NodeRepo.Update(ctx,node)` on the existing internal repository seam. It does not add
schema/migration/entity/shared contracts, C03-F02 patch or change detection/invalidation, C05-F03, HTTP/router/process,
user-visible completion, adjacent Functions, fake/no-op providers, or Reference material.
