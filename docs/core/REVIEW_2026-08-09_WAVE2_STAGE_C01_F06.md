# Wave 2 persistence contract review: C01-F06 NodeRepo.Create (2026-08-09)

## Deciding evidence

- Immutable product Node fields begin with `id`, `alias`, `host`, `ssh_port`, `credential_id`; C03-F01 logical input is alias/host/port/credential and creates only a central record, while C03-F09 creates a new record from source metadata and overrides.
- C01-F06 has exactly C03-F01/C03-F09 as callers and no Function callee. Repository-internal parameterized SQL and injected TxRunner therefore remain inside the existing call graph.
- C04-F03 may delete a credential only when no Node references it and must return `CREDENTIAL_IN_USE` otherwise. A non-null `RESTRICT` FK is the atomic database truth for that relationship; an application-only precheck would race and would not protect other writers.
- SQLite FK enforcement 必须对每个物理连接启用；`OpenControllerDB` 的 DSN 配置 `foreign_keys=ON`，与 per-connection `busy_timeout` 一起生效。一次 `PRAGMA foreign_keys=ON` 或 migration/test-only 配置不足以保证连接池。
- Merged credential persistence already establishes the local pattern: domain `Definitions()` provider, version `2001`, explicit app composition, caller-owned `*sql.DB`, injected PM00 TxRunner, caller-owned ID, repository-owned UTC timestamps, `ON CONFLICT(id) DO NOTHING`, stable conflict/not-found/transaction phases, and preserved causes.

## Frozen minimal Node persistence entity

The C01-F06 entity is exactly the persistence record needed by its two registered callers:

```go
type Node struct {
	ID           string
	Alias        string
	Host         string
	SSHPort      int
	CredentialID string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
```

1. `ID` is an opaque exact identifier supplied to C01-F06. C03-F01 owns new-ID generation because its logical request has no ID; C03-F09 owns the new clone-record ID. The repository neither generates nor normalizes IDs.
2. `Alias`, `Host`, and `CredentialID` are non-empty exact strings with no leading/trailing whitespace. `SSHPort` is an integer in `1..65535`.
3. Alias and host are not unique keys. Only `id` is the Node identity; duplicate ID is conflict even when other fields match.
4. C01-F06 owns `CreatedAt` and `UpdatedAt`: capture one `time.Now().UTC()` value before the transaction and persist/return it in both fields. Caller timestamps are ignored.
5. No OS, arch, enabled/polling, traffic/quota, connection/snapshot, Draft/Revision, applied revision, last-seen or deployment fields enter this first entity. Those require their owning future Function/state slice rather than speculative nullable columns.

## Frozen PM02 migration and production-enforcement prerequisite

PM02 provides one fresh migration list from `migrations/controller/nodes.Definitions()`:

- version `2002`;
- name `create_nodes`;
- no `schema_migrations`, DB open/close, global registry, package `init()`, `IF NOT EXISTS`, or second migration runner;
- credentials 与 nodes `Definitions()` 由 PM00 Migrator 消费；app composition root 显式追加各领域 provider，Migrator 统一排序并原子记录版本。

The schema is logically fixed as:

```sql
CREATE TABLE nodes (
    id            TEXT PRIMARY KEY,
    alias         TEXT NOT NULL,
    host          TEXT NOT NULL,
    ssh_port      INTEGER NOT NULL CHECK (ssh_port BETWEEN 1 AND 65535),
    credential_id TEXT NOT NULL,
    created_at    TEXT NOT NULL,
    updated_at    TEXT NOT NULL,
    FOREIGN KEY (credential_id)
        REFERENCES ssh_credentials(id)
        ON UPDATE RESTRICT
        ON DELETE RESTRICT
);
CREATE INDEX idx_nodes_credential_id ON nodes(credential_id);
```

The FK is immediate, not deferred, and has no cascade/set-null behavior. The child-key index is part of the same `2002/create_nodes` migration so future credential delete checks do not scan the full nodes table.

`OpenControllerDB` 必须保证每个 pooled connection 的 `PRAGMA foreign_keys` 为 `1`，并覆盖分别获取连接与重开 DB 的验证；不能用一次 `db.Exec(PRAGMA...)`、migration callback 或 test helper DSN 替代生产策略。

## Frozen C01-F06 Create behavior

1. `NewRepository(db,tx)` binds the caller-owned Controller `*sql.DB` and injected PM00-compatible `TxRunner`; production composition passes the same DB to both. The repository never opens, migrates, health-checks, swaps, or closes it.
2. Nil/canceled context, invalid entity, nil receiver/DB, or nil/typed-nil TxRunner fails before transaction entry. Use stable invalid/unavailable codes and return zero Node.
3. For valid input call `WithTx(ctx,callback)` exactly once. Inside that exact transaction/connection, first read `PRAGMA foreign_keys` and require value `1`; disabled/unreadable enforcement is an unavailable dependency failure and performs no lookup/insert.
4. Still inside the transaction, perform one parameterized credential existence lookup by exact `credential_id`. `sql.ErrNoRows` maps to stable `CodeNotFound`, phase `credential_lookup`, retains the cause, inserts nothing, and returns zero Node.
5. Then perform one parameterized `INSERT INTO nodes` using exact caller ID/fields and the single repository timestamp, with `ON CONFLICT(id) DO NOTHING`. `RowsAffected()==0` maps to stable `CodeConflict`, phase `insert`, and returns zero Node.
6. Any begin/pragma/query/insert/rows-affected/commit failure preserves its concrete cause through the existing DomainError chain and returns zero Node. Callback failure or canceled context rolls back; commit failure is distinguished from callback failure. No partial success is returned.
7. Success returns a fresh Node value identical to persisted fields and emits only safe metadata (`event`, `phase`, `node_id`, `credential_id`); do not log full entity, host, alias, or credential material.
8. Stable event is `NODE_REPO_CREATE`; operation is `storenodes.Repository.Create`; repository-specific infrastructure code is `nodes.repo_create_failed`. Invalid input uses common invalid, disabled/missing dependencies use common unavailable, missing credential uses common not-found, and duplicate Node ID uses common conflict.

## Boundary to future services and credential deletion

- C03-F01 may later validate its request, generate the opaque ID, construct the minimal Node, and call C01-F06 exactly once. It does not deploy, SSH, probe, create Draft/Revision, or manage snapshots.
- C03-F09 may later Get the source, apply only its owned metadata overrides, generate a distinct ID, and call C01-F06. Configuration copy remains PM15/PM17 work.
- Node table 由 `RunControllerMigrations` 显式消费 nodes `Definitions()`；没有 registry 或 `init()` shortcut。
- Enforced `ON DELETE RESTRICT` is the authoritative atomic protection for future C04-F03; C04-F03 must not use a race-prone standalone `COUNT` as the sole guard and no new call edge is added now.
- C01-F61 将具体 FK-restrict cause 分类为稳定 conflict/in-use repository 语义并保留 driver cause；C04-F03 映射为 `CREDENTIAL_IN_USE`。Missing credential 保持 not-found。

Fresh Reviewer results:

- `git diff --check`: PASS.
- active calls: 647 rows / 647 unique edges / zero missing endpoints; C01-F06 has no outgoing edge and exact incoming callers C03-F01/C03-F09; C04-F03 still calls only C01-F61.
- C00-F02/C01-F06 corrected row fields: PASS.
- immutable source audit: 22/22 PASS; source hash manifest: 23/23 OK; `docs/source/planning_v2.0/` diff against `origin/main`: empty.
- Product tests, full/race/vet/security/build and unrelated gates were not run, as required.
