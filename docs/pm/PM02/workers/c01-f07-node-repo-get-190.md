# C01-F07 — NodeRepo.Get

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

- Function: `C01-F07 NodeRepo.Get(ctx, nodeID)`
- Worker issue: [#190](https://github.com/wcyws/xui/issues/190)
- PM tracking: [#38](https://github.com/wcyws/xui/issues/38)
- PM Session: `019ff092-3645-7e81-a850-a0f81ac24f4c`
- Worker Session: `019ff095-975d-7dd3-9f8c-2a3ca13ceb82`
- Branch: `pm02/c01-f07-node-repo-get`
- Baseline: `a74f5fe65c99681d6318874ab8177da46062ef3d`

## Goal and interface

Implement exactly `Repository.Get(ctx context.Context, nodeID string)
(nodes.Node, error)` in the existing PM02 Node repository. It consumes the
caller-owned, already-migrated Controller database and performs one exact-ID,
read-only query for the fixed seven columns `id`, `alias`, `host`, `ssh_port`,
`credential_id`, `created_at`, and `updated_at`.

The returned existing `nodes.Node` supplies the future C05-F02 Node endpoint
and `CredentialRef{ID: CredentialID}` leaf. This task does not implement or
claim C05-F02, SSH, pooling, host-key trust, service, HTTP, or telemetry.

## Error and behavior contract

- reject nil context and invalid empty/trimmed `nodeID` before querying;
- reject nil repository/database dependencies without opening or replacing a
  database;
- preserve cancellation, query/closed-database, scan, and timestamp causes in
  stable `NODE_REPO_GET` diagnostics;
- map `sql.ErrNoRows` to the existing not-found code with `phase=lookup` while
  preserving `sql.ErrNoRows` as a cause;
- return the zero Node on every failure and parse timestamps to UTC using the
  existing Node List convention;
- use no transaction/TxRunner, migration, database lifecycle, credential
  resolution, write, or side effect.

## Allowed paths

- `internal/controller/store/nodes/**`
- `docs/pm/PM02/README.md`
- this Worker note

No adjacent Node CRUD/entity/filter, migration, credential, SSH/pool/trust,
service/HTTP, telemetry, C05-F02, Reference, dependency, or broad gate change is
allowed unless a concrete focused blocker is first returned to PM02.

## Focused completion proof

- real migrated temporary SQLite: persist exact row, close/reopen, exact-ID
  seven-field read, and adjacent/missing ID behavior;
- invalid/dependency inputs and canceled/query/closed-DB failures preserve the
  required diagnostic code, phase, and cause with a zero result;
- malformed timestamp proof where the existing repository conventions make it
  feasible without expanding production scope;
- focused `go test` for only `TestRepositoryGet`, `gofmt`, and `git diff
  --check`; no broad matrix/full suite/race/vet/coverage/security;
- one intentional implementation commit, one pushed branch, and one Ready
  non-draft PR with `Closes #190` and `Refs #38`.

## Status

PM startup gate and live uniqueness passed. Formal Worker startup was accepted
GREEN in Session `019ff095-975d-7dd3-9f8c-2a3ca13ceb82` with
`gpt-5.6-luna / max`, `wcyws`, and the isolated clean worktree at the required
baseline. Implementation and focused proof pass. PM02 fixed-head review remediation
was completed in this same Worker Session: the product remediation head is
`4cd758008a7895539c53cfc66baef7d1b852a8c6`.

Worker Session `019ff095-975d-7dd3-9f8c-2a3ca13ceb82` was accepted and then
archived by PM02; it is absent from the Active list. The prior PM02 Session and
the lifecycle-recovery attempts are also archived, so no Active PM02/Worker
remains. PR #191 accepted head `bdbbbdc43ff9cc9967806262706bda6028eb81f7`
was merged by Supervisor as `1cc65e013ecc4d1de98a4582ffd9a4c346c13cee`;
Issue #190 is closed and the remote product branch is absent. The merged-main
focused test passed (`0.040s`).

Focused evidence so far:

- `gofmt -w internal/controller/store/nodes/get.go internal/controller/store/nodes/get_test.go`
- `go test ./internal/controller/store/nodes -run '^TestRepositoryGet$' -count=1` — PASS
- `git diff --check` — PASS
- Removed the speculative mode seam from the controlled Get test driver while
  retaining exact query/argument checks and the controlled query cause.
- Synchronized the existing README C01-F07 entry to the accepted Worker,
  branch, PR, remediation head, focused proof, and unchanged C05-F02 blockers.
- Remediation paths are limited to `internal/controller/store/nodes/get_test.go`,
  `docs/pm/PM02/README.md`, and this Worker note.
- PR #191 merged to `main`; Issue #190 closed and remote product branch absent.
- PM terminal product review ACCEPTED the fixed product-equivalent head
  `e425676528a4bd78300abfa6ab2a40d0b7eb0249`: Standards 0 findings, Spec 0
  findings; PM fresh `go test ./internal/controller/store/nodes -run
  '^TestRepositoryGet$' -count=1` PASS (`0.046s`), `gofmt -l` empty,
  base-to-head `git diff --check` PASS, exact allowed paths, and clean
  branch/remote/PR alignment.
- This terminal acceptance-document sync is docs-only; the authoritative final
  PR head after the sync is live PR metadata. The C05-F02 blockers remain
  unchanged.

The C05-F02 blockers remain intact after this leaf: concrete PM02-owned
host-key trust persistence plus PM03 health/keepalive/context ownership,
concurrent cancellation/coalescing, retry, and whole-pool lifecycle contracts
are still unresolved and must not be invented here.
