# C01-F61 narrow correction — SQLite FK restrict classification

- PM: PM02
- Function ID: C01-F61 only
- Worker issue: [#145](https://github.com/wcyws/xui/issues/145)
- PM tracking: [#38](https://github.com/wcyws/xui/issues/38)
- Baseline: `origin/main@c97a0c0c9818cc3176b8cf29f6dd60adf0853cd4`
- Branch: `pm02/c01-f61-fk-conflict`
- Formal Worker Session: `019fef0d-6d49-70b3-898f-1d1d58a01d74`, startup accepted; creator-side request fixed `gpt-5.6-luna / max`, full access, isolated worktree

## Worker lifecycle recovery

The first Worker lifecycle is `RED/closed`. On 2026-08-11 the live formal Session list showed only the Supervisor and replacement PM02 Session; the old Worker Session was not visible or resumable. Its exact Session ID and terminal prompt-conflict payload could not be recovered, so this is an explicit evidence gap and must not be invented. The dirty worktree, branch, and uncommitted files are preservation evidence only and do not establish an Active Worker.

PM recovery keeps issue #145, branch `pm02/c01-f61-fk-conflict`, and one future PR. The two uncommitted paths were preserved without reading, testing, or committing their implementation as stash commit `eb3c557920e4f686e68550f7567b78eca865d0a2` (`pm02-c01-f61-worker-recovery-2026-08-11`); the old worktree lifecycle can now be retired. The replacement formal Worker Session is independently visible, resumable, `active`, `gpt-5.6-luna / max`, and full access; its exact startup and blocker evidence are recorded below.

## Accepted replacement startup and blocker

The replacement Worker Session `019fef0d-6d49-70b3-898f-1d1d58a01d74` was accepted by PM02 as independently visible, resumable, and live `active`. The creator-side successful `create_thread` request is authoritative for `gpt-5.6-luna / max`; Worker runtime introspection exposed `model=null`, `reasoning_effort=null`, and `effort=null`, which is recorded as an evidence-surface gap rather than a conflicting model claim. It has `danger-full-access` with unrestricted filesystem access, runs as `uid=0(root)`, and uses cwd/worktree `/root/.codex/worktrees/00bb/xui`.

The accepted startup was detached HEAD `4625f455ef4e4ea4c1c4a017285a970f97f31b11`, with `origin/main=5f3554ab4c6193e3ec7a30ab6820f34b66b31697`; detached status is expected for this product worktree. The task baseline recorded by issue #145 remains `origin/main@c97a0c0c9818cc3176b8cf29f6dd60adf0853cd4`. The same target branch is preserved through explicit `HEAD:pm02/c01-f61-fk-conflict` pushes; no second branch is created.

After restoring the preserved stash, the exact real `2001/create_ssh_credentials` plus `2002/create_nodes` path was run with the production `nodes.credential_id TEXT NOT NULL REFERENCES ssh_credentials(id) ON DELETE RESTRICT` schema. The exact focused command `go test ./internal/controller/store/credentials -run '^TestCredentialRepositoryDelete' -count=1` failed: the referenced-delete test observed the original modernc `*sqlite.Error` with `Code()==1811` and message `constraint failed: FOREIGN KEY constraint failed (1811)`, not the issue contract's `787`. The restored code currently classifies `787` only and does not classify `1811`.

All exploratory PRAGMA/deferred-FK and diagnostic-message changes were reverted. The restored implementation remains only as dirty, unstaged working-tree content in `delete.go` and `delete_test.go`; it has no implementation commit, push, or PR. The Worker is waiting for a Supervisor contract decision. Recovery options are either a formal contract correction to the observed production code path or fresh evidence that the production path emits `787`; no code broadening, schema change, synthetic error, or deferred test path is authorized meanwhile.

## Current formal lifecycle

After the PM's previous handoff, Supervisor observed PM Session `019fef0a-2296-7003-82d3-c2762625d89f` as `idle` and marked the chain `RED`. On 2026-08-11 the same PM Session resumed and the live formal list again reported it independently visible, resumable, and `active`. The same Worker Session `019fef0d-6d49-70b3-898f-1d1d58a01d74` currently reports `idle`, so it is not an Active Worker while the contract is blocked; its worktree, stash, and dirty files are preservation evidence only.

Reviewer Session `019fef16-6d0f-7112-87f3-8c30dde041fe` is currently `active` on `codex/reviewer-c01-f61-sqlite-restrict-contract@b1b525a82bfa0bbceb972a5d7d5225a5dbae7c99`, while fresh `origin/main` remains `5f3554ab4c6193e3ec7a30ab6820f34b66b31697`. PM must not resume implementation or inspect/modify the product diff before Supervisor supplies the merged exact contract. After merge, only PM may continue this same Worker Session and must re-verify that it is independently visible, resumable, and live `active` before authorizing work.

## Goal

Correct only the existing `CredentialRepo.Delete(ctx, credentialID)` classification. A real modernc SQLite `ON DELETE RESTRICT` failure with extended code `SQLITE_CONSTRAINT_FOREIGNKEY=787` must return stable repository `CodeConflict` / in-use semantics while preserving the original driver cause.

Missing credential remains `CodeNotFound`. Valid input still enters exactly one `TxRunner.WithTx`, executes one parameterized `DELETE` in one transaction, and rolls back on the FK conflict. The DB remains caller-owned; existing begin/callback/commit and nil/dependency semantics remain unchanged.

## Real chain and allowed paths

The proof uses the real version `2001/create_ssh_credentials` and `2002/create_nodes` migrations. `nodes.credential_id` is non-null and references `ssh_credentials(id)` with immediate `ON DELETE RESTRICT`. Insert one real credential and referencing node, invoke Delete, and observe the actual modernc driver error rather than a fake lookup or synthetic constraint error.

Allowed changes are only:

- `internal/controller/store/credentials/delete.go`
- `internal/controller/store/credentials/delete_test.go`
- this Worker note
- `docs/pm/PM02/README.md`

## Minimal proof

Run exactly:

```text
go test ./internal/controller/store/credentials -run '^TestCredentialRepositoryDelete' -count=1
```

The focused suite must prove:

- real referenced delete yields `CodeConflict`;
- `errors.As` reaches the original `*sqlite.Error` and `Code()==787`;
- one `WithTx`, rollback/no commit, credential and node remain, and caller-owned DB stays usable;
- existing missing credential remains not-found;
- current success, validation, dependency, transaction and diagnostics behavior remains intact.

Also run `gofmt` on touched Go files, `git diff --check`, exact allowed-path audit, and local/remote/PR head equality checks. Do not run full repository, race, vet, security, catalog, source, coverage or repetition gates.

## Exclusions and handoff

No standalone `COUNT` precheck, fake reference lookup, C04-F03 implementation, `CREDENTIAL_IN_USE` service mapping, nodes schema/migration changes, other CRUD, HTTP/router/process, SSH, catalog, adjacent Function, `go.mod`, or `go.sum`.

Worker returns the exact commit, changed paths, focused command/result, driver cause evidence, remaining boundary, and PR metadata to PM. Worker does not merge or start another Function. PM owns fixed-head review, any same-branch remediation, tracking sync and Ready handoff.
