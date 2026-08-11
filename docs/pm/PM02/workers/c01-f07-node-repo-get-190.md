# C01-F07 — NodeRepo.Get

- Function: `C01-F07 NodeRepo.Get(ctx, nodeID)`
- Worker issue: [#190](https://github.com/wcyws/xui/issues/190)
- PM tracking: [#38](https://github.com/wcyws/xui/issues/38)
- PM Session: `019ff092-3645-7e81-a850-a0f81ac24f4c`
- Worker Session: pending startup acceptance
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

PM startup gate and live uniqueness passed. The Function Issue and sole product
branch exist. Formal Worker creation and independent startup acceptance are
next; implementation has not started.

The C05-F02 blockers remain intact after this leaf: concrete PM02-owned
host-key trust persistence plus PM03 health/keepalive/context ownership,
concurrent cancellation/coalescing, retry, and whole-pool lifecycle contracts
are still unresolved and must not be invented here.
