# C01-F61 narrow correction — SQLite FK restrict classification

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

- PM: PM02
- Function ID: C01-F61 only
- Worker issue: [#145](https://github.com/wcyws/xui/issues/145)
- PM tracking: [#38](https://github.com/wcyws/xui/issues/38)
- Baseline: `origin/main@518af63e7e2a57bd58f4fdead4cbbe79f7856f4c` after Supervisor merged Reviewer PR #151
- Branch: `pm02/c01-f61-fk-conflict`
- Rebased task head: `origin/pm02/c01-f61-fk-conflict@436f7add2da3be3632bf45df1bc388e6ffd5c7f2`
- Formal Worker Session: `019fef0d-6d49-70b3-898f-1d1d58a01d74`, startup and active status accepted; creator-side request fixed `gpt-5.6-luna / max`, full access, isolated worktree

## Worker lifecycle recovery

The first Worker lifecycle is `RED/closed`. On 2026-08-11 the live formal Session list showed only the Supervisor and replacement PM02 Session; the old Worker Session was not visible or resumable. Its exact Session ID and terminal prompt-conflict payload could not be recovered, so this is an explicit evidence gap and must not be invented. The dirty worktree, branch, and uncommitted files are preservation evidence only and do not establish an Active Worker.

PM recovery keeps issue #145, branch `pm02/c01-f61-fk-conflict`, and one product PR. The two uncommitted paths were preserved without reading, testing, or committing their implementation as stash commit `eb3c557920e4f686e68550f7567b78eca865d0a2` (`pm02-c01-f61-worker-recovery-2026-08-11`); the old worktree lifecycle can now be retired. The replacement formal Worker Session was independently visible, resumable, `active`, `gpt-5.6-luna / max`, and full access during implementation; it completed and is now `idle`. Its exact startup and delivery evidence are recorded below.

## Accepted replacement startup and merged contract

The replacement Worker Session `019fef0d-6d49-70b3-898f-1d1d58a01d74` was accepted by PM02 as independently visible, resumable, and live `active`. The creator-side successful `create_thread` request is authoritative for `gpt-5.6-luna / max`; Worker runtime introspection exposed `model=null`, `reasoning_effort=null`, and `effort=null`, which is recorded as an evidence-surface gap rather than a conflicting model claim. It has `danger-full-access` with unrestricted filesystem access, runs as `uid=0(root)`, and uses `pwd=/root/.codex/worktrees/00bb/xui`, `uid=0(root)`, `HOME=/root`, and `CODEX_HOME=/root/.codex`.

The originally accepted startup was detached HEAD `4625f455ef4e4ea4c1c4a017285a970f97f31b11`, with `origin/main=5f3554ab4c6193e3ec7a30ab6820f34b66b31697`; detached status is expected for this product worktree. After Supervisor merged Reviewer PR #151 as main `518af63e7e2a57bd58f4fdead4cbbe79f7856f4c`, PM rebased and force-with-lease pushed the same task branch at `436f7add2da3be3632bf45df1bc388e6ffd5c7f2`. The Worker then realigned to detached `HEAD=436f7add2da3be3632bf45df1bc388e6ffd5c7f2`, with `origin/main=518af63e7e2a57bd58f4fdead4cbbe79f7856f4c` and `origin/pm02/c01-f61-fk-conflict=436f7add2da3be3632bf45df1bc388e6ffd5c7f2`; no branch was created.

Before implementation, the two dirty Go blobs were verified against preserved stash commit `eb3c557920e4f686e68550f7567b78eca865d0a2`; a named safety stash `stash@{0}=3786aac2a814e4b0765313b5bb504214aa9767f3` (`pm02-c01-f61-realign-safety-2026-08-11`) was created and applied without dropping either stash. Post-apply only `internal/controller/store/credentials/delete.go` and `delete_test.go` were dirty; both safety and recovery stashes remain preserved.

The merged authoritative contract is [`REVIEW_2026-08-11_PM02_C01_F61_SQLITE_RESTRICT.md`](../../../core/REVIEW_2026-08-11_PM02_C01_F61_SQLITE_RESTRICT.md): only `errors.As(cause, *sqlite.Error)`, `Code()==1811`, and exact `Error()=="constraint failed: FOREIGN KEY constraint failed (1811)"` map the existing Delete cause to repository `CodeConflict`; the original driver cause remains wrapped. The real production `2001/create_ssh_credentials` plus `2002/create_nodes` `nodes.credential_id ... REFERENCES ssh_credentials(id) ON DELETE RESTRICT` path now passes with one transaction runner, rollback/reference preservation, caller DB usability, and existing missing-ID not-found. Near-miss tests prove no match for real 787, base 19, 1811 with a wrong message, or the exact message from a non-sqlite error. Exploratory PRAGMA/deferred-FK changes remain reverted; no schema, migration, or synthetic FK path was added.

## Current formal lifecycle

After the PM's previous handoff, Supervisor observed PM Session `019fef0a-2296-7003-82d3-c2762625d89f` as `idle` and marked the chain `RED`. The same PM Session later resumed, Supervisor merged PR #151 as main `518af63e7e2a57bd58f4fdead4cbbe79f7856f4c`, and PM re-accepted this exact Worker Session as independently visible, resumable, and live `active`; implementation authorization is now under the merged 1811 contract.

Reviewer Session `019fef16-6d0f-7112-87f3-8c30dde041fe` supplied the merged contract through PR #151; this Worker did not create a second branch or Worker Session. Product PR [#152](https://github.com/wcyws/xui/pull/152) exact head `821c012e3e0e0aeb212bc9ba5649f610c4e3873f` was merged as `main@37bf804d4cfe468c81653469777be4d4d3732d5e`; issue #145 is CLOSED. The Worker completed and remains `idle`, so there is no Active Worker.

## Goal

Correct only the existing `CredentialRepo.Delete(ctx, credentialID)` classification. A real modernc SQLite `ON DELETE RESTRICT` failure maps to stable repository `CodeConflict` / in-use semantics only when `errors.As` reaches `*sqlite.Error`, `Code()==1811`, and `Error()=="constraint failed: FOREIGN KEY constraint failed (1811)"`; the original driver cause remains observable.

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
- `errors.As` reaches the original `*sqlite.Error`, `Code()==1811`, and the exact RESTRICT message;
- the classifier rejects real `787`, base `19`, `1811` with a wrong message, and the exact message from a wrong error type;
- one `WithTx`, rollback/no commit, credential and node remain, and caller-owned DB stays usable;
- existing missing credential remains not-found;
- current success, validation, dependency, transaction and diagnostics behavior remains intact.

Worker focused result: `go test ./internal/controller/store/credentials -run '^TestCredentialRepositoryDelete' -count=1` PASS (`0.035s`). PM fixed product-equivalent review head `76089388b494edda1261aee385809ab026780986` also passed the same command once (`0.035s`), with Standards `0` and Spec `0`; gofmt/diff/exact four-path/head/clean checks passed. Product implementation commit is `54082f6c4bbf2352ddc85f2733cc0293068e0151`; PR #152 exact head `821c012e3e0e0aeb212bc9ba5649f610c4e3873f` was merged as `main@37bf804d4cfe468c81653469777be4d4d3732d5e`, and Supervisor post-merge focused Delete PASS (`0.037s`) with `main==origin/main`. This closeout changes docs only and does not rerun product tests.

Also run `gofmt` on touched Go files, `git diff --check`, exact allowed-path audit, and local/remote/PR head equality checks. Do not run full repository, race, vet, security, catalog, source, coverage or repetition gates.

## Exclusions and handoff

No standalone `COUNT` precheck, fake reference lookup, C04-F03 implementation, `CREDENTIAL_IN_USE` service mapping, nodes schema/migration changes, other CRUD, HTTP/router/process, SSH, catalog, adjacent Function, `go.mod`, or `go.sum`.

Worker returns the exact commit, changed paths, focused command/result, driver cause evidence, remaining boundary, and PR metadata to PM. Worker does not merge or start another Function. PM owns fixed-head review, any same-branch remediation, tracking sync and Ready handoff.
