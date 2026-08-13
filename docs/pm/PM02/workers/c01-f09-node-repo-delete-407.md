# PM02 Worker — C01-F09 `NodeRepo.Delete(ctx,nodeID)`

## Task

- Function: C01-F09 `Repository.Delete(ctx context.Context, nodeID string) error`
- Worker Session: `019ffbcd-7e0f-70b1-a9fc-7c31fb5177a4`
- Model/reasoning: `gpt-5.6-luna / max`
- Function Issue: [#407](https://github.com/wcyws/xui/issues/407)
- PM tracking: [#38](https://github.com/wcyws/xui/issues/38)
- Branch: `pm02/c01-f09-node-repo-delete`

## Startup acceptance (historical)

PM02 accepted the same queued request as GREEN. At startup, the formal Worker Session was independently visible, resumable, and `active`; this is historical startup evidence only and does not describe the terminal lifecycle state.

- identity: `uid=1001(wcyws)`, `HOME=/home/wcyws`, `CODEX_HOME=/home/wcyws/.codex`
- access: full/danger-full-access, filesystem unrestricted, sandbox disabled, approval never
- cwd/worktree: `/home/wcyws/.codex/worktrees/ace2/xui`, isolated worktree, clean detached startup
- baseline: `HEAD == main == origin/main == 4c88ed9cc109a298f9dd5479b53cd622ec5490c6`
- accepted baseline commit: `4c88ed9cc109a298f9dd5479b53cd622ec5490c6`
- GitHub: `wcyws` active with repository access

## Terminal lifecycle

The same Worker Session `019ffbcd-7e0f-70b1-a9fc-7c31fb5177a4` completed normally. PM02 archived it; its exact terminal state is `notLoaded`, and there is currently no Active Worker. This terminal state supersedes the historical startup `active` statement without changing the implementation or review chronology.

## Frozen scope

Implement only the repository leaf in `internal/controller/store/nodes/**`:

- validate exact `nodeID`, nil/canceled context, and nil repository/DB/TxRunner dependencies;
- for valid input call the injected TxRunner exactly once and execute one parameterized `DELETE FROM nodes WHERE id = ?`;
- map `RowsAffected()==0` to the existing not-found code while wrapping `sql.ErrNoRows`;
- preserve begin/callback/exec/RowsAffected/commit causes and stable `NODE_REPO_DELETE` diagnostics containing only opaque `node_id` metadata;
- prove target-only deletion, survivor/credential preservation, caller-owned DB usability, close/reopen persistence, and rollback/original-row preservation.

Allowed documentation changes are this note and `docs/pm/PM02/README.md`. Do not implement C03-F03 or `DeleteReport`, Draft/Revision cascade/restrict/precheck/user choice, HTTP/router/process, C01-F08, schema/migration/entity changes, credential deletion, SSH/polling/snapshot/telemetry, cross-PM contracts, fake/no-op repositories, or adjacent Functions.

## Implementation and evidence

- `internal/controller/store/nodes/delete.go`: exact `Repository.Delete(ctx,nodeID) error`, one valid-input TxRunner call, one parameterized `DELETE FROM nodes WHERE id = ?`, not-found/cause mapping, stable `NODE_REPO_DELETE` diagnostics, and begin/callback/exec/RowsAffected/commit cause preservation.
- `internal/controller/store/nodes/delete_test.go`: real migrated DB target-only/credential/survivor close-reopen proof; invalid/canceled/dependency boundaries; missing-node not-found; transaction rollback/original-row preservation; exact SQL/argument/TxRunner/RowsAffected evidence.
- product commit: `9aba03b847e5accb66eebefad1c30f747cf88c58`
- focused command: `go test ./internal/controller/store/nodes -run '^TestRepositoryDelete' -count=1` — PASS
- touched Go `gofmt -l`: empty
- `git diff --check`: PASS
- no full suite, coverage, security, or unrelated broad gates were run.

## Handoff

The future caller chain is `C03-F03 DeleteNode(nodeID) -> C01-F09 NodeRepo.Delete(ctx,nodeID)`; this Worker supplies only the repository leaf. The repository does not choose Draft/Revision cascade/restrict/precheck policy and does not delete credentials.

- PR: [#413](https://github.com/wcyws/xui/pull/413), Ready/open/non-draft/unmerged, `MERGEABLE`/`CLEAN`
- initial fixed-head review: `a78abaa338b02161a46d49e9fb481f6a2b40acdc`
- final authoritative delivery head after this remediation sync: live PR metadata / `git rev-parse`
- exact changed paths: `docs/pm/PM02/README.md`, this Worker note, `internal/controller/store/nodes/delete.go`, and `internal/controller/store/nodes/delete_test.go`
- PR contains `Closes #407` and `Refs #38`; no merge, issue close, or next Function was started.
- self-review: implementation is limited to the existing Node repository seam, uses one injected TxRunner call and one parameterized delete for valid input, preserves concrete causes, keeps diagnostics opaque, and leaves DB/credential lifecycle and C03-F03 deletion policy to their owners.
