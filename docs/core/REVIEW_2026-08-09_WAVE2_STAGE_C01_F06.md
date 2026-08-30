# Wave 2 persistence contract review: C01-F06 NodeRepo.Create (2026-08-09)

> **Historical Review evidence; not current.** Task-era status, blocker, ownership, next-step and dispatch instructions below are inactive. Confirm retained contract evidence against current canonical, active catalog and code.

## Reviewer output

- 检查范围：`origin/main@2910408fa00077bda74632257cf105433f271c7c`、Reviewer route、XUI delivery skill、用户规则、PM02 README、tracking [#38](https://github.com/wcyws/xui/issues/38)、Reviewer issue [#128](https://github.com/wcyws/xui/issues/128)、C00-F02/C01-F06/C03-F01/C03-F09/C04-F03/C01-F61 active rows/edges、immutable source Node/credential contracts、merged Controller DB/migration/TxRunner/credential migration/repository code。
- 结论：首个 Node persistence slice 必须同时冻结最小 Node entity、PM02 Node migration provider、真实 credential FK 和 caller-owned DB/TxRunner Create。`nodes.credential_id` 现在就应是 non-null immediate `RESTRICT` FK；但当前 production `OpenControllerDB` 只配置 WAL/`busy_timeout`，没有在 pooled connections 启用 SQLite FK，因此 C01-F06 在 PM00 prerequisite 合入前保持 blocked。
- PM/Wave 建议：Supervisor 先让 PM00 对既有 C00-F02 做一个最小 correction，使每个 `database/sql` pooled connection 都以 `foreign_keys=ON` 打开并有直接证据；随后才创建新的 PM02/Worker 链实现 C01-F06。不得把 migration-only/test-only DSN 当作 production enforcement。
- 接口或路径决定：PM00 owns `internal/controller/app` connection policy and app migration composition；PM02 owns `internal/controller/nodes`、`internal/controller/store/nodes`、`migrations/controller/nodes`。C01-F06 不打开、迁移、组合或关闭 DB。
- Reference 动作：未使用外部 Reference project。XUI source/product contracts 与 merged repository 足以决定 Node/credential ownership；SQLite per-connection enforcement 依据 [SQLite official foreign-key documentation](https://www.sqlite.org/foreignkeys.html#fk_enable)。
- 真实阻塞：C00-F02 尚未启用/验证 per-connection FK；C01-F61 尚未把 enforced `ON DELETE RESTRICT` constraint 稳定分类给未来 C04-F03。两者未完成前不得声称 C04-F03 `CREDENTIAL_IN_USE` 可实现。
- 下一步：Supervisor 合并本 sole Ready docs/catalog PR；先交付 PM00 C00-F02 correction，再启动唯一 C01-F06 PM02/Worker。Reviewer 不创建 PM/Worker、不合并本 PR。

## Deciding evidence

- Immutable product Node fields begin with `id`, `alias`, `host`, `ssh_port`, `credential_id`; C03-F01 logical input is alias/host/port/credential and creates only a central record, while C03-F09 creates a new record from source metadata and overrides.
- C01-F06 has exactly C03-F01/C03-F09 as callers and no Function callee. Repository-internal parameterized SQL and injected TxRunner therefore remain inside the existing call graph.
- C04-F03 may delete a credential only when no Node references it and must return `CREDENTIAL_IN_USE` otherwise. A non-null `RESTRICT` FK is the atomic database truth for that relationship; an application-only precheck would race and would not protect other writers.
- SQLite parses FK declarations but disables enforcement by default for each connection. XUI's `OpenControllerDB` DSN currently adds only `_pragma=busy_timeout=...`, and its explicit connection setup only enables WAL. Executing `PRAGMA foreign_keys=ON` once after `sql.Open`, inside a migration transaction, or only in migration tests does not configure every pooled production connection.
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
- C01-F06 focused evidence explicitly passes credentials plus nodes `Definitions()` to the PM00 Migrator; it does not modify app composition. After the provider exists, PM00 C00-F03 separately appends nodes `Definitions()` after credentials, while the Migrator still sorts and atomically records versions.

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

PM00 C00-F02 must first amend the production `OpenControllerDB` connection policy so the modernc SQLite DSN enables `foreign_keys=ON` for every pooled connection, alongside the existing per-connection `busy_timeout`; it must directly prove `PRAGMA foreign_keys` is `1` on separately acquired connections and after reopen. A one-off `db.Exec(PRAGMA...)`, migration callback pragma, or test helper DSN is explicitly insufficient. C01-F06 remains blocked until that correction is merged.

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
- C01-F06 delivery does not by itself make the Node table production-composed. After PM02 delivers the provider, PM00 C00-F03 must explicitly append it in `RunControllerMigrations`; no registry/`init()` shortcut is allowed.
- Enforced `ON DELETE RESTRICT` is the authoritative atomic protection for future C04-F03; C04-F03 must not use a race-prone standalone `COUNT` as the sole guard and no new call edge is added now.
- Current C01-F61 wraps delete constraint failures as generic repository failure. Before C04-F03 starts, a narrow C01-F61 correction must classify the concrete FK-restrict cause as stable conflict/in-use repository semantics while preserving the driver cause; C04-F03 then maps that stable classification to `CREDENTIAL_IN_USE`. Missing credential remains not-found. This Reviewer does not implement or claim that boundary complete.

## Explicit exclusions and minimal verification

No product/test code; no Node Get/Update/Delete/List, C03 service implementation, HTTP/router/process, SSH, snapshots, Draft/Revision, C04-F03, C01-F61 product change, unrelated migration, Reference checkout, PM/Worker or next Function. Active call edges remain unchanged.

This Reviewer delivery changes only the new review document, `docs/core/STATUS.md`, `docs/pm/PM02/README.md`, and the two directly corrected C00-F02/C01-F06 rows in `docs/catalog/active_function_ownership.csv`. Checks are limited to diff/path integrity, exact affected rows/edges, active ownership/call integrity, and immutable source audit/hash/diff. Product/full/race/vet/security/build/unrelated gates are not run.

Fresh Reviewer results:

- `git diff --check`: PASS; exact changed-path set is the four allowed paths above.
- active ownership: 541 rows / 541 unique IDs / 1598 points / zero missing PM.
- active calls: 647 rows / 647 unique edges / zero missing endpoints; C01-F06 has no outgoing edge and exact incoming callers C03-F01/C03-F09; C04-F03 still calls only C01-F61.
- C00-F02/C01-F06 corrected row fields: PASS.
- immutable source audit: 22/22 PASS; source hash manifest: 23/23 OK; `docs/source/planning_v2.0/` diff against `origin/main`: empty.
- Product tests, full/race/vet/security/build and unrelated gates were not run, as required.

## Ready handoff

- Reviewer issue: [#128](https://github.com/wcyws/xui/issues/128).
- Sole Ready PR: [#129](https://github.com/wcyws/xui/pull/129), branch `codex/reviewer-c01-f06-node-create-contract`.
- Reviewer returns the terminal exact head after PR/handoff sync and waits for Supervisor merge.
