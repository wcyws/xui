# C01-F61 narrow correction — SQLite FK restrict classification

- PM: PM02
- Function ID: C01-F61 only
- Worker issue: [#145](https://github.com/wcyws/xui/issues/145)
- PM tracking: [#38](https://github.com/wcyws/xui/issues/38)
- Baseline: `origin/main@c97a0c0c9818cc3176b8cf29f6dd60adf0853cd4`
- Branch: `pm02/c01-f61-fk-conflict`
- Formal Worker Session: replacement pending startup acceptance; fixed `gpt-5.6-luna / max`, full access, isolated worktree

## Worker lifecycle recovery

The first Worker lifecycle is `RED/closed`. On 2026-08-11 the live formal Session list showed only the Supervisor and replacement PM02 Session; the old Worker Session was not visible or resumable. Its exact Session ID and terminal prompt-conflict payload could not be recovered, so this is an explicit evidence gap and must not be invented. The dirty worktree, branch, and uncommitted files are preservation evidence only and do not establish an Active Worker.

PM recovery keeps issue #145, branch `pm02/c01-f61-fk-conflict`, and one future PR. The two uncommitted paths were preserved without reading, testing, or committing their implementation as stash commit `eb3c557920e4f686e68550f7567b78eca865d0a2` (`pm02-c01-f61-worker-recovery-2026-08-11`); the old worktree lifecycle can now be retired. Only one fresh formal Worker Session that is independently visible, resumable, `active`, `gpt-5.6-luna / max`, and full access may resume that stash. Its exact Session ID, cwd/worktree, access, and baseline must be recorded here and in tracking #38/#145 after startup acceptance.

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
