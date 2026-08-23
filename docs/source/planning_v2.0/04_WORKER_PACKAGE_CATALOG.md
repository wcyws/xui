# 04 — Worker Package Catalog

Each package is issued by its PM after the lane contract gate.

Worker implementation rules:

1. implement only listed function IDs;
2. write only allowed paths;
3. assigned Worker functions have no catalog-level direct callees; all catalog-level connections are PM work;
4. no public interface/schema/API/error/event ownership change;
5. no integration into the PM target;
6. stop with `Waiting PM` when the contract is insufficient;
7. return an immutable candidate identity and fresh evidence.

PMs may change the package only by issuing a superseding directive.


# WP-PM00-001 — C00 Controller App Bootstrap — LoadControllerConfig … GetBuildInfo

- PM owner: `PM00`
- Module: `C00`
- Contract gate: `PM00-CONTRACTS-ACCEPTED`
- Quantified size: **10 function points**
- Allowed paths: `cmd/controller`, `internal/controller/app`
- Suggested primary file: `cmd/controller/load_controller_config_slice.go`
- Package dependencies: none after contract gate
- Integration target: `integration/pm00-platform` — Worker must not write it.

## Assigned function contracts

| Function | Logical name | Points | Exact direct calls | Debug event | Verification |
|---|---|---|---|---|---|
| C00-F01 | LoadControllerConfig(path, env) | 3 | none | 日志 APP_CONFIG_LOADED；缺少字段使用默认值 | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| C00-F04 | BuildController(deps) | 2 | none | APP_BUILD_COMPONENT；禁止隐藏全局单例 | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| C00-F06 | ShutdownController(ctx) | 3 | none | APP_SHUTDOWN | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| C00-F07 | GetBuildInfo() | 2 | none | 供 UI About/Debug 页使用 | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |

## Forbidden scope

- 不得修改跨模块接口、共享 DTO、数据库 schema、API 路由、错误码或函数调用图
- 不得增加任何直接函数调用；有连接需求立即停止并交 PM
- 不得改动其他 PM lane 拥有的路径
- 不得直接合并 PM integration target
- 发现契约不足时停止并提交 DeviationRequest

## Required handback

- candidate commit/range
- changed paths
- implemented function IDs
- fresh test commands and results
- deviations/unverified boundary
- clean/dirty workspace state

## Stop conditions

- Any required change outside allowed paths.
- Any missing or contradictory function contract.
- Any need to add/remove a direct call.
- Any need to change shared DTO/schema/API route/error code/event ID/database ownership.
- Baseline/worktree differs from the directive.
- A product behavior decision is required.


# WP-PM00-002 — C01 Controller Database & Repositories — Migrate … RestoreControllerDB

- PM owner: `PM00`
- Module: `C01`
- Contract gate: `PM00-CONTRACTS-ACCEPTED`
- Quantified size: **14 function points**
- Allowed paths: `internal/controller/store`, `migrations/controller`
- Suggested primary file: `internal/controller/store/migrate_slice.go`
- Package dependencies: none after contract gate
- Integration target: `integration/pm00-platform` — Worker must not write it.

## Assigned function contracts

| Function | Logical name | Points | Exact direct calls | Debug event | Verification |
|---|---|---|---|---|---|
| C01-F01 | Migrate(ctx) | 2 | none | 每条 migration 独立编号 | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| C01-F02 | WithTx(ctx, fn) | 2 | none | 日志 tx_id 与耗时 | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| C01-F03 | BackupControllerDB(dest) | 2 | none | DB_BACKUP_DONE | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| C01-F04 | RestoreControllerDB(src) | 8 | none | 失败不替换当前 DB | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |

## Forbidden scope

- 不得修改跨模块接口、共享 DTO、数据库 schema、API 路由、错误码或函数调用图
- 不得增加任何直接函数调用；有连接需求立即停止并交 PM
- 不得改动其他 PM lane 拥有的路径
- 不得直接合并 PM integration target
- 发现契约不足时停止并提交 DeviationRequest

## Required handback

- candidate commit/range
- changed paths
- implemented function IDs
- fresh test commands and results
- deviations/unverified boundary
- clean/dirty workspace state

## Stop conditions

- Any required change outside allowed paths.
- Any missing or contradictory function contract.
- Any need to add/remove a direct call.
- Any need to change shared DTO/schema/API route/error code/event ID/database ownership.
- Baseline/worktree differs from the directive.
- A product behavior decision is required.


# WP-PM00-003 — C01 Controller Database & Repositories — Health … NodeRepo.List

- PM owner: `PM00`
- Module: `C01`
- Contract gate: `PM00-CONTRACTS-ACCEPTED`
- Quantified size: **12 function points**
- Allowed paths: `internal/controller/store`, `migrations/controller`
- Suggested primary file: `internal/controller/store/health_slice.go`
- Package dependencies: `WP-PM00-002`
- Integration target: `integration/pm00-platform` — Worker must not write it.

## Assigned function contracts

| Function | Logical name | Points | Exact direct calls | Debug event | Verification |
|---|---|---|---|---|---|
| C01-F05 | Health(ctx) | 2 | none | 供 Dashboard | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| C01-F06 | NodeRepo.Create(ctx, node) | 2 | none | NODE_REPO_CREATE | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| C01-F07 | NodeRepo.Get(ctx, nodeID) | 2 | none | NODE_REPO_GET | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| C01-F08 | NodeRepo.Update(ctx, node) | 2 | none | NODE_REPO_UPDATE | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| C01-F09 | NodeRepo.Delete(ctx, nodeID) | 2 | none | NODE_REPO_DELETE | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| C01-F10 | NodeRepo.List(ctx, filter) | 2 | none | NODE_REPO_LIST | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |

## Forbidden scope

- 不得修改跨模块接口、共享 DTO、数据库 schema、API 路由、错误码或函数调用图
- 不得增加任何直接函数调用；有连接需求立即停止并交 PM
- 不得改动其他 PM lane 拥有的路径
- 不得直接合并 PM integration target
- 发现契约不足时停止并提交 DeviationRequest

## Required handback

- candidate commit/range
- changed paths
- implemented function IDs
- fresh test commands and results
- deviations/unverified boundary
- clean/dirty workspace state

## Stop conditions

- Any required change outside allowed paths.
- Any missing or contradictory function contract.
- Any need to add/remove a direct call.
- Any need to change shared DTO/schema/API route/error code/event ID/database ownership.
- Baseline/worktree differs from the directive.
- A product behavior decision is required.


# WP-PM00-004 — C01 Controller Database & Repositories — ClientRepo.Create … ClientRepo.UpsertBinding

- PM owner: `PM00`
- Module: `C01`
- Contract gate: `PM00-CONTRACTS-ACCEPTED`
- Quantified size: **12 function points**
- Allowed paths: `internal/controller/store`, `migrations/controller`
- Suggested primary file: `internal/controller/store/client_repo_create_slice.go`
- Package dependencies: `WP-PM00-003`
- Integration target: `integration/pm00-platform` — Worker must not write it.

## Assigned function contracts

| Function | Logical name | Points | Exact direct calls | Debug event | Verification |
|---|---|---|---|---|---|
| C01-F11 | ClientRepo.Create(ctx, client) | 2 | none | CLIENT_REPO_CREATE | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| C01-F12 | ClientRepo.Get(ctx, clientID) | 2 | none | CLIENT_REPO_GET | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| C01-F13 | ClientRepo.Update(ctx, client) | 2 | none | CLIENT_REPO_UPDATE | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| C01-F14 | ClientRepo.Delete(ctx, clientID) | 2 | none | CLIENT_REPO_DELETE | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| C01-F15 | ClientRepo.List(ctx, filter) | 2 | none | CLIENT_REPO_LIST | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| C01-F16 | ClientRepo.UpsertBinding(ctx, binding) | 2 | none | BINDING_REPO_UPSERT | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |

## Forbidden scope

- 不得修改跨模块接口、共享 DTO、数据库 schema、API 路由、错误码或函数调用图
- 不得增加任何直接函数调用；有连接需求立即停止并交 PM
- 不得改动其他 PM lane 拥有的路径
- 不得直接合并 PM integration target
- 发现契约不足时停止并提交 DeviationRequest

## Required handback

- candidate commit/range
- changed paths
- implemented function IDs
- fresh test commands and results
- deviations/unverified boundary
- clean/dirty workspace state

## Stop conditions

- Any required change outside allowed paths.
- Any missing or contradictory function contract.
- Any need to add/remove a direct call.
- Any need to change shared DTO/schema/API route/error code/event ID/database ownership.
- Baseline/worktree differs from the directive.
- A product behavior decision is required.


# WP-PM00-005 — C01 Controller Database & Repositories — ClientRepo.GetBinding … DraftRepo.Save

- PM owner: `PM00`
- Module: `C01`
- Contract gate: `PM00-CONTRACTS-ACCEPTED`
- Quantified size: **12 function points**
- Allowed paths: `internal/controller/store`, `migrations/controller`
- Suggested primary file: `internal/controller/store/client_repo_get_binding_slice.go`
- Package dependencies: `WP-PM00-004`
- Integration target: `integration/pm00-platform` — Worker must not write it.

## Assigned function contracts

| Function | Logical name | Points | Exact direct calls | Debug event | Verification |
|---|---|---|---|---|---|
| C01-F17 | ClientRepo.GetBinding(ctx, nodeID, clientID) | 2 | none | BINDING_REPO_GET | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| C01-F18 | ClientRepo.ListBindingsByNode(ctx, nodeID) | 2 | none | BINDING_REPO_LIST_NODE | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| C01-F19 | ClientRepo.ListBindingsByClient(ctx, clientID) | 2 | none | BINDING_REPO_LIST_CLIENT | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| C01-F20 | ClientRepo.DeleteBinding(ctx, nodeID, clientID) | 2 | none | BINDING_REPO_DELETE | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| C01-F21 | DraftRepo.GetOrCreate(ctx, nodeID) | 2 | none | DRAFT_REPO_GET_OR_CREATE | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| C01-F22 | DraftRepo.Save(ctx, draft) | 2 | none | DRAFT_REPO_SAVE | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |

## Forbidden scope

- 不得修改跨模块接口、共享 DTO、数据库 schema、API 路由、错误码或函数调用图
- 不得增加任何直接函数调用；有连接需求立即停止并交 PM
- 不得改动其他 PM lane 拥有的路径
- 不得直接合并 PM integration target
- 发现契约不足时停止并提交 DeviationRequest

## Required handback

- candidate commit/range
- changed paths
- implemented function IDs
- fresh test commands and results
- deviations/unverified boundary
- clean/dirty workspace state

## Stop conditions

- Any required change outside allowed paths.
- Any missing or contradictory function contract.
- Any need to add/remove a direct call.
- Any need to change shared DTO/schema/API route/error code/event ID/database ownership.
- Baseline/worktree differs from the directive.
- A product behavior decision is required.


# WP-PM00-006 — C01 Controller Database & Repositories — DraftRepo.CreateRevision … TaskRepo.Get

- PM owner: `PM00`
- Module: `C01`
- Contract gate: `PM00-CONTRACTS-ACCEPTED`
- Quantified size: **12 function points**
- Allowed paths: `internal/controller/store`, `migrations/controller`
- Suggested primary file: `internal/controller/store/draft_repo_create_revision_slice.go`
- Package dependencies: `WP-PM00-005`
- Integration target: `integration/pm00-platform` — Worker must not write it.

## Assigned function contracts

| Function | Logical name | Points | Exact direct calls | Debug event | Verification |
|---|---|---|---|---|---|
| C01-F23 | DraftRepo.CreateRevision(ctx, revision) | 2 | none | REVISION_REPO_CREATE | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| C01-F24 | DraftRepo.GetRevision(ctx, revisionID) | 2 | none | REVISION_REPO_GET | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| C01-F25 | DraftRepo.ListRevisions(ctx, nodeID) | 2 | none | REVISION_REPO_LIST | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| C01-F26 | DraftRepo.SetAppliedRevision(ctx, nodeID, revisionID) | 2 | none | REVISION_REPO_SET_APPLIED | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| C01-F27 | TaskRepo.Create(ctx, task) | 2 | none | TASK_REPO_CREATE | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| C01-F28 | TaskRepo.Get(ctx, taskID) | 2 | none | TASK_REPO_GET | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |

## Forbidden scope

- 不得修改跨模块接口、共享 DTO、数据库 schema、API 路由、错误码或函数调用图
- 不得增加任何直接函数调用；有连接需求立即停止并交 PM
- 不得改动其他 PM lane 拥有的路径
- 不得直接合并 PM integration target
- 发现契约不足时停止并提交 DeviationRequest

## Required handback

- candidate commit/range
- changed paths
- implemented function IDs
- fresh test commands and results
- deviations/unverified boundary
- clean/dirty workspace state

## Stop conditions

- Any required change outside allowed paths.
- Any missing or contradictory function contract.
- Any need to add/remove a direct call.
- Any need to change shared DTO/schema/API route/error code/event ID/database ownership.
- Baseline/worktree differs from the directive.
- A product behavior decision is required.


# WP-PM00-007 — C01 Controller Database & Repositories — TaskRepo.UpdateStatus … TaskRepo.List

- PM owner: `PM00`
- Module: `C01`
- Contract gate: `PM00-CONTRACTS-ACCEPTED`
- Quantified size: **12 function points**
- Allowed paths: `internal/controller/store`, `migrations/controller`
- Suggested primary file: `internal/controller/store/task_repo_update_status_slice.go`
- Package dependencies: `WP-PM00-006`
- Integration target: `integration/pm00-platform` — Worker must not write it.

## Assigned function contracts

| Function | Logical name | Points | Exact direct calls | Debug event | Verification |
|---|---|---|---|---|---|
| C01-F29 | TaskRepo.UpdateStatus(ctx, taskID, status, phase, progress) | 2 | none | TASK_REPO_STATUS | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| C01-F30 | TaskRepo.AppendLog(ctx, log) | 2 | none | TASK_REPO_LOG | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| C01-F31 | TaskRepo.ListLogs(ctx, taskID, after) | 2 | none | TASK_REPO_LIST_LOGS | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| C01-F32 | TaskRepo.CreateArtifact(ctx, artifact) | 2 | none | TASK_REPO_ARTIFACT | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| C01-F33 | TaskRepo.GetArtifact(ctx, artifactID) | 2 | none | TASK_REPO_GET_ARTIFACT | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| C01-F34 | TaskRepo.List(ctx, filter) | 2 | none | TASK_REPO_LIST | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |

## Forbidden scope

- 不得修改跨模块接口、共享 DTO、数据库 schema、API 路由、错误码或函数调用图
- 不得增加任何直接函数调用；有连接需求立即停止并交 PM
- 不得改动其他 PM lane 拥有的路径
- 不得直接合并 PM integration target
- 发现契约不足时停止并提交 DeviationRequest

## Required handback

- candidate commit/range
- changed paths
- implemented function IDs
- fresh test commands and results
- deviations/unverified boundary
- clean/dirty workspace state

## Stop conditions

- Any required change outside allowed paths.
- Any missing or contradictory function contract.
- Any need to add/remove a direct call.
- Any need to change shared DTO/schema/API route/error code/event ID/database ownership.
- Baseline/worktree differs from the directive.
- A product behavior decision is required.


# WP-PM00-008 — C01 Controller Database & Repositories — SnapshotRepo.UpsertLatest … TemplateRepo.Create

- PM owner: `PM00`
- Module: `C01`
- Contract gate: `PM00-CONTRACTS-ACCEPTED`
- Quantified size: **12 function points**
- Allowed paths: `internal/controller/store`, `migrations/controller`
- Suggested primary file: `internal/controller/store/snapshot_repo_upsert_latest_slice.go`
- Package dependencies: `WP-PM00-007`
- Integration target: `integration/pm00-platform` — Worker must not write it.

## Assigned function contracts

| Function | Logical name | Points | Exact direct calls | Debug event | Verification |
|---|---|---|---|---|---|
| C01-F35 | SnapshotRepo.UpsertLatest(ctx, snapshot) | 2 | none | SNAPSHOT_REPO_UPSERT | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| C01-F36 | SnapshotRepo.GetLatest(ctx, nodeID) | 2 | none | SNAPSHOT_REPO_GET | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| C01-F37 | SnapshotRepo.InsertTrafficSample(ctx, sample) | 2 | none | TRAFFIC_SAMPLE_INSERT | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| C01-F38 | SnapshotRepo.QueryTraffic(ctx, nodeID, range) | 2 | none | TRAFFIC_SAMPLE_QUERY | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| C01-F39 | SnapshotRepo.DeleteBefore(ctx, cutoff) | 2 | none | SNAPSHOT_REPO_CLEAN | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| C01-F40 | TemplateRepo.Create(ctx, template) | 2 | none | TEMPLATE_REPO_CREATE | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |

## Forbidden scope

- 不得修改跨模块接口、共享 DTO、数据库 schema、API 路由、错误码或函数调用图
- 不得增加任何直接函数调用；有连接需求立即停止并交 PM
- 不得改动其他 PM lane 拥有的路径
- 不得直接合并 PM integration target
- 发现契约不足时停止并提交 DeviationRequest

## Required handback

- candidate commit/range
- changed paths
- implemented function IDs
- fresh test commands and results
- deviations/unverified boundary
- clean/dirty workspace state

## Stop conditions

- Any required change outside allowed paths.
- Any missing or contradictory function contract.
- Any need to add/remove a direct call.
- Any need to change shared DTO/schema/API route/error code/event ID/database ownership.
- Baseline/worktree differs from the directive.
- A product behavior decision is required.


# WP-PM00-009 — C01 Controller Database & Repositories — TemplateRepo.Get … RelayRepo.Get

- PM owner: `PM00`
- Module: `C01`
- Contract gate: `PM00-CONTRACTS-ACCEPTED`
- Quantified size: **12 function points**
- Allowed paths: `internal/controller/store`, `migrations/controller`
- Suggested primary file: `internal/controller/store/template_repo_get_slice.go`
- Package dependencies: `WP-PM00-008`
- Integration target: `integration/pm00-platform` — Worker must not write it.

## Assigned function contracts

| Function | Logical name | Points | Exact direct calls | Debug event | Verification |
|---|---|---|---|---|---|
| C01-F41 | TemplateRepo.Get(ctx, templateID) | 2 | none | TEMPLATE_REPO_GET | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| C01-F42 | TemplateRepo.Update(ctx, template) | 2 | none | TEMPLATE_REPO_UPDATE | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| C01-F43 | TemplateRepo.List(ctx, filter) | 2 | none | TEMPLATE_REPO_LIST | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| C01-F44 | TemplateRepo.Delete(ctx, templateID) | 2 | none | TEMPLATE_REPO_DELETE | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| C01-F45 | RelayRepo.Create(ctx, relay) | 2 | none | RELAY_REPO_CREATE | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| C01-F46 | RelayRepo.Get(ctx, relayID) | 2 | none | RELAY_REPO_GET | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |

## Forbidden scope

- 不得修改跨模块接口、共享 DTO、数据库 schema、API 路由、错误码或函数调用图
- 不得增加任何直接函数调用；有连接需求立即停止并交 PM
- 不得改动其他 PM lane 拥有的路径
- 不得直接合并 PM integration target
- 发现契约不足时停止并提交 DeviationRequest

## Required handback

- candidate commit/range
- changed paths
- implemented function IDs
- fresh test commands and results
- deviations/unverified boundary
- clean/dirty workspace state

## Stop conditions

- Any required change outside allowed paths.
- Any missing or contradictory function contract.
- Any need to add/remove a direct call.
- Any need to change shared DTO/schema/API route/error code/event ID/database ownership.
- Baseline/worktree differs from the directive.
- A product behavior decision is required.


# WP-PM00-010 — C01 Controller Database & Repositories — RelayRepo.Update … CloudflareRepo.CreateHostname

- PM owner: `PM00`
- Module: `C01`
- Contract gate: `PM00-CONTRACTS-ACCEPTED`
- Quantified size: **12 function points**
- Allowed paths: `internal/controller/store`, `migrations/controller`
- Suggested primary file: `internal/controller/store/relay_repo_update_slice.go`
- Package dependencies: `WP-PM00-009`
- Integration target: `integration/pm00-platform` — Worker must not write it.

## Assigned function contracts

| Function | Logical name | Points | Exact direct calls | Debug event | Verification |
|---|---|---|---|---|---|
| C01-F47 | RelayRepo.Update(ctx, relay) | 2 | none | RELAY_REPO_UPDATE | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| C01-F48 | RelayRepo.List(ctx, filter) | 2 | none | RELAY_REPO_LIST | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| C01-F49 | RelayRepo.Delete(ctx, relayID) | 2 | none | RELAY_REPO_DELETE | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| C01-F50 | CloudflareRepo.CreateProvider(ctx, provider) | 2 | none | CF_REPO_PROVIDER_CREATE | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| C01-F51 | CloudflareRepo.ListProviders(ctx) | 2 | none | CF_REPO_PROVIDER_LIST | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| C01-F52 | CloudflareRepo.CreateHostname(ctx, hostname) | 2 | none | CF_REPO_HOSTNAME_CREATE | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |

## Forbidden scope

- 不得修改跨模块接口、共享 DTO、数据库 schema、API 路由、错误码或函数调用图
- 不得增加任何直接函数调用；有连接需求立即停止并交 PM
- 不得改动其他 PM lane 拥有的路径
- 不得直接合并 PM integration target
- 发现契约不足时停止并提交 DeviationRequest

## Required handback

- candidate commit/range
- changed paths
- implemented function IDs
- fresh test commands and results
- deviations/unverified boundary
- clean/dirty workspace state

## Stop conditions

- Any required change outside allowed paths.
- Any missing or contradictory function contract.
- Any need to add/remove a direct call.
- Any need to change shared DTO/schema/API route/error code/event ID/database ownership.
- Baseline/worktree differs from the directive.
- A product behavior decision is required.


# WP-PM00-011 — C01 Controller Database & Repositories — CloudflareRepo.UpdateHostname … CredentialRepo.Get

- PM owner: `PM00`
- Module: `C01`
- Contract gate: `PM00-CONTRACTS-ACCEPTED`
- Quantified size: **12 function points**
- Allowed paths: `internal/controller/store`, `migrations/controller`
- Suggested primary file: `internal/controller/store/cloudflare_repo_update_hostname_slice.go`
- Package dependencies: `WP-PM00-010`
- Integration target: `integration/pm00-platform` — Worker must not write it.

## Assigned function contracts

| Function | Logical name | Points | Exact direct calls | Debug event | Verification |
|---|---|---|---|---|---|
| C01-F53 | CloudflareRepo.UpdateHostname(ctx, hostname) | 2 | none | CF_REPO_HOSTNAME_UPDATE | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| C01-F54 | CloudflareRepo.ListHostnames(ctx, filter) | 2 | none | CF_REPO_HOSTNAME_LIST | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| C01-F55 | CertificateRepo.CreateProfile(ctx, profile) | 2 | none | CERT_REPO_PROFILE_CREATE | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| C01-F56 | CertificateRepo.ListProfiles(ctx, filter) | 2 | none | CERT_REPO_PROFILE_LIST | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| C01-F57 | CredentialRepo.Create(ctx, credential) | 2 | none | CREDENTIAL_REPO_CREATE | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| C01-F58 | CredentialRepo.Get(ctx, credentialID) | 2 | none | CREDENTIAL_REPO_GET | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |

## Forbidden scope

- 不得修改跨模块接口、共享 DTO、数据库 schema、API 路由、错误码或函数调用图
- 不得增加任何直接函数调用；有连接需求立即停止并交 PM
- 不得改动其他 PM lane 拥有的路径
- 不得直接合并 PM integration target
- 发现契约不足时停止并提交 DeviationRequest

## Required handback

- candidate commit/range
- changed paths
- implemented function IDs
- fresh test commands and results
- deviations/unverified boundary
- clean/dirty workspace state

## Stop conditions

- Any required change outside allowed paths.
- Any missing or contradictory function contract.
- Any need to add/remove a direct call.
- Any need to change shared DTO/schema/API route/error code/event ID/database ownership.
- Baseline/worktree differs from the directive.
- A product behavior decision is required.


# WP-PM00-012 — C01 Controller Database & Repositories — CredentialRepo.Update … CredentialRepo.Delete

- PM owner: `PM00`
- Module: `C01`
- Contract gate: `PM00-CONTRACTS-ACCEPTED`
- Quantified size: **6 function points**
- Allowed paths: `internal/controller/store`, `migrations/controller`
- Suggested primary file: `internal/controller/store/credential_repo_update_slice.go`
- Package dependencies: `WP-PM00-011`
- Integration target: `integration/pm00-platform` — Worker must not write it.

## Assigned function contracts

| Function | Logical name | Points | Exact direct calls | Debug event | Verification |
|---|---|---|---|---|---|
| C01-F59 | CredentialRepo.Update(ctx, credential) | 2 | none | CREDENTIAL_REPO_UPDATE | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| C01-F60 | CredentialRepo.List(ctx) | 2 | none | CREDENTIAL_REPO_LIST | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| C01-F61 | CredentialRepo.Delete(ctx, credentialID) | 2 | none | CREDENTIAL_REPO_DELETE | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |

## Forbidden scope

- 不得修改跨模块接口、共享 DTO、数据库 schema、API 路由、错误码或函数调用图
- 不得增加任何直接函数调用；有连接需求立即停止并交 PM
- 不得改动其他 PM lane 拥有的路径
- 不得直接合并 PM integration target
- 发现契约不足时停止并提交 DeviationRequest

## Required handback

- candidate commit/range
- changed paths
- implemented function IDs
- fresh test commands and results
- deviations/unverified boundary
- clean/dirty workspace state

## Stop conditions

- Any required change outside allowed paths.
- Any missing or contradictory function contract.
- Any need to add/remove a direct call.
- Any need to change shared DTO/schema/API route/error code/event ID/database ownership.
- Baseline/worktree differs from the directive.
- A product behavior decision is required.


# WP-PM01-001 — C04 SSH Credentials — MaskCredential … SecretCodec.Decode

- PM owner: `PM01`
- Module: `C04`
- Contract gate: `PM01-CONTRACTS-ACCEPTED`
- Quantified size: **9 function points**
- Allowed paths: `internal/controller/credentials`
- Suggested primary file: `internal/controller/credentials/mask_credential_slice.go`
- Package dependencies: none after contract gate
- Integration target: `integration/pm01-node-access` — Worker must not write it.

## Assigned function contracts

| Function | Logical name | Points | Exact direct calls | Debug event | Verification |
|---|---|---|---|---|---|
| C04-F05 | MaskCredential(entity) | 3 | none | 只显示类型、名称、更新时间 | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| C04-F06 | SecretCodec.Encode(plain) | 3 | none | SECRET_ENCODE | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| C04-F07 | SecretCodec.Decode(stored) | 3 | none | SECRET_DECODE | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |

## Forbidden scope

- 不得修改跨模块接口、共享 DTO、数据库 schema、API 路由、错误码或函数调用图
- 不得增加任何直接函数调用；有连接需求立即停止并交 PM
- 不得改动其他 PM lane 拥有的路径
- 不得直接合并 PM integration target
- 发现契约不足时停止并提交 DeviationRequest

## Required handback

- candidate commit/range
- changed paths
- implemented function IDs
- fresh test commands and results
- deviations/unverified boundary
- clean/dirty workspace state

## Stop conditions

- Any required change outside allowed paths.
- Any missing or contradictory function contract.
- Any need to add/remove a direct call.
- Any need to change shared DTO/schema/API route/error code/event ID/database ownership.
- Baseline/worktree differs from the directive.
- A product behavior decision is required.


# WP-PM01-002 — C05 SSH/SFTP Transport — Dial … CloseConnection

- PM owner: `PM01`
- Module: `C05`
- Contract gate: `PM01-CONTRACTS-ACCEPTED`
- Quantified size: **6 function points**
- Allowed paths: `internal/controller/sshtransport`
- Suggested primary file: `internal/controller/sshtransport/dial_slice.go`
- Package dependencies: none after contract gate
- Integration target: `integration/pm01-node-access` — Worker must not write it.

## Assigned function contracts

| Function | Logical name | Points | Exact direct calls | Debug event | Verification |
|---|---|---|---|---|---|
| C05-F01 | Dial(ctx, endpoint, auth) | 3 | none | 分阶段错误 SSH_DNS/SSH_CONNECT/SSH_AUTH | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| C05-F03 | CloseConnection(nodeID) | 3 | none | 凭据/IP 变化时调用 | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |

## Forbidden scope

- 不得修改跨模块接口、共享 DTO、数据库 schema、API 路由、错误码或函数调用图
- 不得增加任何直接函数调用；有连接需求立即停止并交 PM
- 不得改动其他 PM lane 拥有的路径
- 不得直接合并 PM integration target
- 发现契约不足时停止并提交 DeviationRequest

## Required handback

- candidate commit/range
- changed paths
- implemented function IDs
- fresh test commands and results
- deviations/unverified boundary
- clean/dirty workspace state

## Stop conditions

- Any required change outside allowed paths.
- Any missing or contradictory function contract.
- Any need to add/remove a direct call.
- Any need to change shared DTO/schema/API route/error code/event ID/database ownership.
- Baseline/worktree differs from the directive.
- A product behavior decision is required.


# WP-PM00-013 — C06 Task Engine — RegisterHandler … CancelTask

- PM owner: `PM00`
- Module: `C06`
- Contract gate: `PM00-CONTRACTS-ACCEPTED`
- Quantified size: **6 function points**
- Allowed paths: `internal/controller/tasks`
- Suggested primary file: `internal/controller/tasks/register_handler_slice.go`
- Package dependencies: none after contract gate
- Integration target: `integration/pm00-platform` — Worker must not write it.

## Assigned function contracts

| Function | Logical name | Points | Exact direct calls | Debug event | Verification |
|---|---|---|---|---|---|
| C06-F02 | RegisterHandler(kind, handler) | 3 | none | 重复 kind 启动失败 | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| C06-F07 | CancelTask(taskID) | 3 | none | DD 启动后不保证可取消 | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |

## Forbidden scope

- 不得修改跨模块接口、共享 DTO、数据库 schema、API 路由、错误码或函数调用图
- 不得增加任何直接函数调用；有连接需求立即停止并交 PM
- 不得改动其他 PM lane 拥有的路径
- 不得直接合并 PM integration target
- 发现契约不足时停止并提交 DeviationRequest

## Required handback

- candidate commit/range
- changed paths
- implemented function IDs
- fresh test commands and results
- deviations/unverified boundary
- clean/dirty workspace state

## Stop conditions

- Any required change outside allowed paths.
- Any missing or contradictory function contract.
- Any need to add/remove a direct call.
- Any need to change shared DTO/schema/API route/error code/event ID/database ownership.
- Baseline/worktree differs from the directive.
- A product behavior decision is required.


# WP-PM01-003 — C07 Node Bootstrap — BuildBootstrapPlan

- PM owner: `PM01`
- Module: `C07`
- Contract gate: `PM01-CONTRACTS-ACCEPTED`
- Quantified size: **2 function points**
- Allowed paths: `internal/controller/bootstrap`
- Suggested primary file: `internal/controller/bootstrap/build_bootstrap_plan_slice.go`
- Package dependencies: none after contract gate
- Integration target: `integration/pm01-node-access` — Worker must not write it.

## Assigned function contracts

| Function | Logical name | Points | Exact direct calls | Debug event | Verification |
|---|---|---|---|---|---|
| C07-F01 | BuildBootstrapPlan(nodeID, options) | 2 | none | 计划可在 UI 预览 | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |

## Forbidden scope

- 不得修改跨模块接口、共享 DTO、数据库 schema、API 路由、错误码或函数调用图
- 不得增加任何直接函数调用；有连接需求立即停止并交 PM
- 不得改动其他 PM lane 拥有的路径
- 不得直接合并 PM integration target
- 发现契约不足时停止并提交 DeviationRequest

## Required handback

- candidate commit/range
- changed paths
- implemented function IDs
- fresh test commands and results
- deviations/unverified boundary
- clean/dirty workspace state

## Stop conditions

- Any required change outside allowed paths.
- Any missing or contradictory function contract.
- Any need to add/remove a direct call.
- Any need to change shared DTO/schema/API route/error code/event ID/database ownership.
- Baseline/worktree differs from the directive.
- A product behavior decision is required.


# WP-PM02-001 — C09 Global Client & Node Binding — ResetClientTraffic

- PM owner: `PM02`
- Module: `C09`
- Contract gate: `PM02-CONTRACTS-ACCEPTED`
- Quantified size: **3 function points**
- Allowed paths: `internal/controller/clients`
- Suggested primary file: `internal/controller/clients/reset_client_traffic_slice.go`
- Package dependencies: none after contract gate
- Integration target: `integration/pm02-xray-config` — Worker must not write it.

## Assigned function contracts

| Function | Logical name | Points | Exact direct calls | Debug event | Verification |
|---|---|---|---|---|---|
| C09-F09 | ResetClientTraffic(nodeID, clientID) | 3 | none | 不影响其他节点 | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |

## Forbidden scope

- 不得修改跨模块接口、共享 DTO、数据库 schema、API 路由、错误码或函数调用图
- 不得增加任何直接函数调用；有连接需求立即停止并交 PM
- 不得改动其他 PM lane 拥有的路径
- 不得直接合并 PM integration target
- 发现契约不足时停止并提交 DeviationRequest

## Required handback

- candidate commit/range
- changed paths
- implemented function IDs
- fresh test commands and results
- deviations/unverified boundary
- clean/dirty workspace state

## Stop conditions

- Any required change outside allowed paths.
- Any missing or contradictory function contract.
- Any need to add/remove a direct call.
- Any need to change shared DTO/schema/API route/error code/event ID/database ownership.
- Baseline/worktree differs from the directive.
- A product behavior decision is required.


# WP-PM02-002 — C11 Xray Neutral Model / IR — NormalizeDraft … MergeRawPatch

- PM owner: `PM02`
- Module: `C11`
- Contract gate: `PM02-CONTRACTS-ACCEPTED`
- Quantified size: **14 function points**
- Allowed paths: `internal/xraymodel/ir`
- Suggested primary file: `internal/xraymodel/ir/normalize_draft_slice.go`
- Package dependencies: none after contract gate
- Integration target: `integration/pm02-xray-config` — Worker must not write it.

## Assigned function contracts

| Function | Logical name | Points | Exact direct calls | Debug event | Verification |
|---|---|---|---|---|---|
| C11-F01 | NormalizeDraft(draft) | 2 | none | 输出 warnings | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| C11-F02 | ResolveReferences(draft, clients, profiles) | 3 | none | 缺失引用返回 VALIDATION_REF_MISSING | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| C11-F03 | ValidateGraph(ir) | 2 | none | 错误带 object_id/path | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| C11-F05 | ComputeIRFingerprint(ir) | 2 | none | 相同语义应稳定 | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| C11-F06 | UpgradeIRSchema(old) | 3 | none | 每次升级有 golden test | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| C11-F07 | MergeRawPatch(rendered, patch) | 2 | none | patch 冲突返回 path | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |

## Forbidden scope

- 不得修改跨模块接口、共享 DTO、数据库 schema、API 路由、错误码或函数调用图
- 不得增加任何直接函数调用；有连接需求立即停止并交 PM
- 不得改动其他 PM lane 拥有的路径
- 不得直接合并 PM integration target
- 发现契约不足时停止并提交 DeviationRequest

## Required handback

- candidate commit/range
- changed paths
- implemented function IDs
- fresh test commands and results
- deviations/unverified boundary
- clean/dirty workspace state

## Stop conditions

- Any required change outside allowed paths.
- Any missing or contradictory function contract.
- Any need to add/remove a direct call.
- Any need to change shared DTO/schema/API route/error code/event ID/database ownership.
- Baseline/worktree differs from the directive.
- A product behavior decision is required.


# WP-PM02-003 — C12 Inbound Configuration — CreateInbound … DuplicateInbound

- PM owner: `PM02`
- Module: `C12`
- Contract gate: `PM02-CONTRACTS-ACCEPTED`
- Quantified size: **12 function points**
- Allowed paths: `internal/xraymodel/inbound`
- Suggested primary file: `internal/xraymodel/inbound/create_inbound_slice.go`
- Package dependencies: none after contract gate
- Integration target: `integration/pm02-xray-config` — Worker must not write it.

## Assigned function contracts

| Function | Logical name | Points | Exact direct calls | Debug event | Verification |
|---|---|---|---|---|---|
| C12-F01 | CreateInbound(nodeID, input) | 3 | none | 自动生成稳定 tag | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| C12-F02 | UpdateInbound(nodeID, inboundID, patch) | 3 | none | 保留 object_id，允许 tag 修改 | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| C12-F03 | DeleteInbound(nodeID, inboundID) | 3 | none | 管理型 landing inbound 需从 Relay 删除 | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| C12-F04 | DuplicateInbound(nodeID, inboundID) | 3 | none | 客户端身份引用保持 | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |

## Forbidden scope

- 不得修改跨模块接口、共享 DTO、数据库 schema、API 路由、错误码或函数调用图
- 不得增加任何直接函数调用；有连接需求立即停止并交 PM
- 不得改动其他 PM lane 拥有的路径
- 不得直接合并 PM integration target
- 发现契约不足时停止并提交 DeviationRequest

## Required handback

- candidate commit/range
- changed paths
- implemented function IDs
- fresh test commands and results
- deviations/unverified boundary
- clean/dirty workspace state

## Stop conditions

- Any required change outside allowed paths.
- Any missing or contradictory function contract.
- Any need to add/remove a direct call.
- Any need to change shared DTO/schema/API route/error code/event ID/database ownership.
- Baseline/worktree differs from the directive.
- A product behavior decision is required.


# WP-PM02-004 — C12 Inbound Configuration — BindInboundClients … ValidateInboundCombination

- PM owner: `PM02`
- Module: `C12`
- Contract gate: `PM02-CONTRACTS-ACCEPTED`
- Quantified size: **11 function points**
- Allowed paths: `internal/xraymodel/inbound`
- Suggested primary file: `internal/xraymodel/inbound/bind_inbound_clients_slice.go`
- Package dependencies: `WP-PM02-003`
- Integration target: `integration/pm02-xray-config` — Worker must not write it.

## Assigned function contracts

| Function | Logical name | Points | Exact direct calls | Debug event | Verification |
|---|---|---|---|---|---|
| C12-F05 | BindInboundClients(inboundID, clientIDs) | 3 | none | 客户端必须已绑定节点或自动创建默认 Binding | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| C12-F06 | SetInboundOutbound(inboundID, outboundID) | 3 | none | 编译器生成最小路由规则 | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| C12-F07 | SetInboundQuota(inboundID, policy) | 3 | none | Push 后 Agent 执行 | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| C12-F08 | ValidateInboundCombination(inbound) | 2 | none | 不允许静默替换用户选择 | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |

## Forbidden scope

- 不得修改跨模块接口、共享 DTO、数据库 schema、API 路由、错误码或函数调用图
- 不得增加任何直接函数调用；有连接需求立即停止并交 PM
- 不得改动其他 PM lane 拥有的路径
- 不得直接合并 PM integration target
- 发现契约不足时停止并提交 DeviationRequest

## Required handback

- candidate commit/range
- changed paths
- implemented function IDs
- fresh test commands and results
- deviations/unverified boundary
- clean/dirty workspace state

## Stop conditions

- Any required change outside allowed paths.
- Any missing or contradictory function contract.
- Any need to add/remove a direct call.
- Any need to change shared DTO/schema/API route/error code/event ID/database ownership.
- Baseline/worktree differs from the directive.
- A product behavior decision is required.


# WP-PM02-005 — C13 Outbound Configuration — CreateOutbound … ValidateOutboundCombination

- PM owner: `PM02`
- Module: `C13`
- Contract gate: `PM02-CONTRACTS-ACCEPTED`
- Quantified size: **14 function points**
- Allowed paths: `internal/xraymodel/outbound`
- Suggested primary file: `internal/xraymodel/outbound/create_outbound_slice.go`
- Package dependencies: none after contract gate
- Integration target: `integration/pm02-xray-config` — Worker must not write it.

## Assigned function contracts

| Function | Logical name | Points | Exact direct calls | Debug event | Verification |
|---|---|---|---|---|---|
| C13-F01 | CreateOutbound(nodeID, input) | 3 | none | 默认 Freedom 存在且不可重复 tag | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| C13-F02 | UpdateOutbound(nodeID, outboundID, patch) | 3 | none | 更新引用检查 | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| C13-F03 | DeleteOutbound(nodeID, outboundID) | 3 | none | 被引用返回 OUTBOUND_IN_USE | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| C13-F04 | DuplicateOutbound(nodeID, outboundID) | 3 | none | 管理型 Relay 出站转为普通副本或禁止 | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| C13-F12 | ValidateOutboundCombination(outbound) | 2 | none | 错误路径返回 UI | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |

## Forbidden scope

- 不得修改跨模块接口、共享 DTO、数据库 schema、API 路由、错误码或函数调用图
- 不得增加任何直接函数调用；有连接需求立即停止并交 PM
- 不得改动其他 PM lane 拥有的路径
- 不得直接合并 PM integration target
- 发现契约不足时停止并提交 DeviationRequest

## Required handback

- candidate commit/range
- changed paths
- implemented function IDs
- fresh test commands and results
- deviations/unverified boundary
- clean/dirty workspace state

## Stop conditions

- Any required change outside allowed paths.
- Any missing or contradictory function contract.
- Any need to add/remove a direct call.
- Any need to change shared DTO/schema/API route/error code/event ID/database ownership.
- Baseline/worktree differs from the directive.
- A product behavior decision is required.


# WP-PM02-006 — C14 Transport Configuration — CreateTransport … TransportCapabilities

- PM owner: `PM02`
- Module: `C14`
- Contract gate: `PM02-CONTRACTS-ACCEPTED`
- Quantified size: **11 function points**
- Allowed paths: `internal/xraymodel/transport`
- Suggested primary file: `internal/xraymodel/transport/create_transport_slice.go`
- Package dependencies: none after contract gate
- Integration target: `integration/pm02-xray-config` — Worker must not write it.

## Assigned function contracts

| Function | Logical name | Points | Exact direct calls | Debug event | Verification |
|---|---|---|---|---|---|
| C14-F01 | CreateTransport(kind) | 3 | none | 默认值参考目标 Xray/3x-ui | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| C14-F02 | UpdateTransport(config, patch) | 3 | none | 类型切换时保留独立草稿缓存可由 UI 实现 | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| C14-F03 | ValidateTransport(kind, config) | 2 | none | 如 XMUX maxConcurrency/maxConnections 互斥 | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| C14-F09 | TransportCapabilities(kind, xrayVersion) | 3 | none | 版本变化集中处理 | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |

## Forbidden scope

- 不得修改跨模块接口、共享 DTO、数据库 schema、API 路由、错误码或函数调用图
- 不得增加任何直接函数调用；有连接需求立即停止并交 PM
- 不得改动其他 PM lane 拥有的路径
- 不得直接合并 PM integration target
- 发现契约不足时停止并提交 DeviationRequest

## Required handback

- candidate commit/range
- changed paths
- implemented function IDs
- fresh test commands and results
- deviations/unverified boundary
- clean/dirty workspace state

## Stop conditions

- Any required change outside allowed paths.
- Any missing or contradictory function contract.
- Any need to add/remove a direct call.
- Any need to change shared DTO/schema/API route/error code/event ID/database ownership.
- Baseline/worktree differs from the directive.
- A product behavior decision is required.


# WP-PM02-007 — C15 Security Configuration — CreateSecurity … BindCertificate

- PM owner: `PM02`
- Module: `C15`
- Contract gate: `PM02-CONTRACTS-ACCEPTED`
- Quantified size: **14 function points**
- Allowed paths: `internal/xraymodel/security`
- Suggested primary file: `internal/xraymodel/security/create_security_slice.go`
- Package dependencies: none after contract gate
- Integration target: `integration/pm02-xray-config` — Worker must not write it.

## Assigned function contracts

| Function | Logical name | Points | Exact direct calls | Debug event | Verification |
|---|---|---|---|---|---|
| C15-F01 | CreateSecurity(kind) | 3 | none | None 不产生 settings | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| C15-F02 | ValidateSecurity(config, protocol, transport, side) | 2 | none | 不自动降级为 none | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| C15-F05 | GenerateRealityKeyPair(nodeID) | 3 | none | 结果写 Draft，不写普通日志私钥 | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| C15-F06 | GenerateRealityShortID() | 3 | none | UI 可重新生成 | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| C15-F07 | BindCertificate(securityID, certProfileID) | 3 | none | REALITY 不需要证书 | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |

## Forbidden scope

- 不得修改跨模块接口、共享 DTO、数据库 schema、API 路由、错误码或函数调用图
- 不得增加任何直接函数调用；有连接需求立即停止并交 PM
- 不得改动其他 PM lane 拥有的路径
- 不得直接合并 PM integration target
- 发现契约不足时停止并提交 DeviationRequest

## Required handback

- candidate commit/range
- changed paths
- implemented function IDs
- fresh test commands and results
- deviations/unverified boundary
- clean/dirty workspace state

## Stop conditions

- Any required change outside allowed paths.
- Any missing or contradictory function contract.
- Any need to add/remove a direct call.
- Any need to change shared DTO/schema/API route/error code/event ID/database ownership.
- Baseline/worktree differs from the directive.
- A product behavior decision is required.


# WP-PM02-008 — C15 Security Configuration — RenderVLESSEncryption

- PM owner: `PM02`
- Module: `C15`
- Contract gate: `PM02-CONTRACTS-ACCEPTED`
- Quantified size: **2 function points**
- Allowed paths: `internal/xraymodel/security`
- Suggested primary file: `internal/xraymodel/security/render_vlessencryption_slice.go`
- Package dependencies: `WP-PM02-007`
- Integration target: `integration/pm02-xray-config` — Worker must not write it.

## Assigned function contracts

| Function | Logical name | Points | Exact direct calls | Debug event | Verification |
|---|---|---|---|---|---|
| C15-F08 | RenderVLESSEncryption(protocolConfig, side) | 2 | none | 不得写到 stream security | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |

## Forbidden scope

- 不得修改跨模块接口、共享 DTO、数据库 schema、API 路由、错误码或函数调用图
- 不得增加任何直接函数调用；有连接需求立即停止并交 PM
- 不得改动其他 PM lane 拥有的路径
- 不得直接合并 PM integration target
- 发现契约不足时停止并提交 DeviationRequest

## Required handback

- candidate commit/range
- changed paths
- implemented function IDs
- fresh test commands and results
- deviations/unverified boundary
- clean/dirty workspace state

## Stop conditions

- Any required change outside allowed paths.
- Any missing or contradictory function contract.
- Any need to add/remove a direct call.
- Any need to change shared DTO/schema/API route/error code/event ID/database ownership.
- Baseline/worktree differs from the directive.
- A product behavior decision is required.


# WP-PM02-009 — C16 Advanced Stream: Sockopt / Happy Eyeballs / FinalMask / Mux — NormalizeSockopt … RenderMux

- PM owner: `PM02`
- Module: `C16`
- Contract gate: `PM02-CONTRACTS-ACCEPTED`
- Quantified size: **12 function points**
- Allowed paths: `internal/xraymodel/advanced`
- Suggested primary file: `internal/xraymodel/advanced/normalize_sockopt_slice.go`
- Package dependencies: none after contract gate
- Integration target: `integration/pm02-xray-config` — Worker must not write it.

## Assigned function contracts

| Function | Logical name | Points | Exact direct calls | Debug event | Verification |
|---|---|---|---|---|---|
| C16-F01 | NormalizeSockopt(config) | 2 | none | 不把文档示例值强制写入所有配置 | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| C16-F02 | ValidateSockopt(config) | 2 | none | Happy Eyeballs + AsIs 返回错误/提示 | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| C16-F04 | NormalizeHappyEyeballs(config) | 2 | none | 明确 prioritizeIPv6 | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| C16-F05 | ValidateFinalMask(config, transport) | 2 | none | 非 QUIC transport 也可按 Xray 能力允许部分 mask | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| C16-F07 | ValidateXMUX(config) | 2 | none | 范围字符串原样保留 | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| C16-F09 | RenderMux(config) | 2 | none | XUDP 策略按版本能力 | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |

## Forbidden scope

- 不得修改跨模块接口、共享 DTO、数据库 schema、API 路由、错误码或函数调用图
- 不得增加任何直接函数调用；有连接需求立即停止并交 PM
- 不得改动其他 PM lane 拥有的路径
- 不得直接合并 PM integration target
- 发现契约不足时停止并提交 DeviationRequest

## Required handback

- candidate commit/range
- changed paths
- implemented function IDs
- fresh test commands and results
- deviations/unverified boundary
- clean/dirty workspace state

## Stop conditions

- Any required change outside allowed paths.
- Any missing or contradictory function contract.
- Any need to add/remove a direct call.
- Any need to change shared DTO/schema/API route/error code/event ID/database ownership.
- Baseline/worktree differs from the directive.
- A product behavior decision is required.


# WP-PM02-010 — C16 Advanced Stream: Sockopt / Happy Eyeballs / FinalMask / Mux — CapabilityForAdvancedField

- PM owner: `PM02`
- Module: `C16`
- Contract gate: `PM02-CONTRACTS-ACCEPTED`
- Quantified size: **3 function points**
- Allowed paths: `internal/xraymodel/advanced`
- Suggested primary file: `internal/xraymodel/advanced/capability_for_advanced_field_slice.go`
- Package dependencies: `WP-PM02-009`
- Integration target: `integration/pm02-xray-config` — Worker must not write it.

## Assigned function contracts

| Function | Logical name | Points | Exact direct calls | Debug event | Verification |
|---|---|---|---|---|---|
| C16-F10 | CapabilityForAdvancedField(field, version) | 3 | none | Debug 页可查看能力矩阵 | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |

## Forbidden scope

- 不得修改跨模块接口、共享 DTO、数据库 schema、API 路由、错误码或函数调用图
- 不得增加任何直接函数调用；有连接需求立即停止并交 PM
- 不得改动其他 PM lane 拥有的路径
- 不得直接合并 PM integration target
- 发现契约不足时停止并提交 DeviationRequest

## Required handback

- candidate commit/range
- changed paths
- implemented function IDs
- fresh test commands and results
- deviations/unverified boundary
- clean/dirty workspace state

## Stop conditions

- Any required change outside allowed paths.
- Any missing or contradictory function contract.
- Any need to add/remove a direct call.
- Any need to change shared DTO/schema/API route/error code/event ID/database ownership.
- Baseline/worktree differs from the directive.
- A product behavior decision is required.


# WP-PM02-011 — C17 Xray Compiler — CompileMinimalRouting … CompileLocalAPI

- PM owner: `PM02`
- Module: `C17`
- Contract gate: `PM02-CONTRACTS-ACCEPTED`
- Quantified size: **12 function points**
- Allowed paths: `internal/xraymodel/compiler`
- Suggested primary file: `internal/xraymodel/compiler/compile_minimal_routing_slice.go`
- Package dependencies: none after contract gate
- Integration target: `integration/pm02-xray-config` — Worker must not write it.

## Assigned function contracts

| Function | Logical name | Points | Exact direct calls | Debug event | Verification |
|---|---|---|---|---|---|
| C17-F04 | CompileMinimalRouting(ir) | 4 | none | 不提供用户通用路由 | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| C17-F05 | CompilePolicyStats(ir) | 4 | none | Agent 所需统计必须完整 | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| C17-F06 | CompileLocalAPI(ir) | 4 | none | 端口由 Node 配置固定 | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |

## Forbidden scope

- 不得修改跨模块接口、共享 DTO、数据库 schema、API 路由、错误码或函数调用图
- 不得增加任何直接函数调用；有连接需求立即停止并交 PM
- 不得改动其他 PM lane 拥有的路径
- 不得直接合并 PM integration target
- 发现契约不足时停止并提交 DeviationRequest

## Required handback

- candidate commit/range
- changed paths
- implemented function IDs
- fresh test commands and results
- deviations/unverified boundary
- clean/dirty workspace state

## Stop conditions

- Any required change outside allowed paths.
- Any missing or contradictory function contract.
- Any need to add/remove a direct call.
- Any need to change shared DTO/schema/API route/error code/event ID/database ownership.
- Baseline/worktree differs from the directive.
- A product behavior decision is required.


# WP-PM02-012 — C17 Xray Compiler — ApplyRawPatch … BuildCompileTrace

- PM owner: `PM02`
- Module: `C17`
- Contract gate: `PM02-CONTRACTS-ACCEPTED`
- Quantified size: **9 function points**
- Allowed paths: `internal/xraymodel/compiler`
- Suggested primary file: `internal/xraymodel/compiler/apply_raw_patch_slice.go`
- Package dependencies: `WP-PM02-011`
- Integration target: `integration/pm02-xray-config` — Worker must not write it.

## Assigned function contracts

| Function | Logical name | Points | Exact direct calls | Debug event | Verification |
|---|---|---|---|---|---|
| C17-F07 | ApplyRawPatch(config, patch) | 3 | none | patch 后重新结构验证 | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| C17-F08 | RenderCanonicalJSON(config) | 2 | none | 便于 Diff | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| C17-F10 | BuildCompileTrace(ir, config) | 4 | none | 用于 Debug 和错误定位 | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |

## Forbidden scope

- 不得修改跨模块接口、共享 DTO、数据库 schema、API 路由、错误码或函数调用图
- 不得增加任何直接函数调用；有连接需求立即停止并交 PM
- 不得改动其他 PM lane 拥有的路径
- 不得直接合并 PM integration target
- 发现契约不足时停止并提交 DeviationRequest

## Required handback

- candidate commit/range
- changed paths
- implemented function IDs
- fresh test commands and results
- deviations/unverified boundary
- clean/dirty workspace state

## Stop conditions

- Any required change outside allowed paths.
- Any missing or contradictory function contract.
- Any need to add/remove a direct call.
- Any need to change shared DTO/schema/API route/error code/event ID/database ownership.
- Baseline/worktree differs from the directive.
- A product behavior decision is required.


# WP-PM03-001 — C18 Core Version & Slot Planning — ListConfiguredXrayVersions … CreateSlotPlan

- PM owner: `PM03`
- Module: `C18`
- Contract gate: `PM03-CONTRACTS-ACCEPTED`
- Quantified size: **9 function points**
- Allowed paths: `internal/controller/coreversions`
- Suggested primary file: `internal/controller/coreversions/list_configured_xray_versions_slice.go`
- Package dependencies: none after contract gate
- Integration target: `integration/pm03-deployment` — Worker must not write it.

## Assigned function contracts

| Function | Logical name | Points | Exact direct calls | Debug event | Verification |
|---|---|---|---|---|---|
| C18-F01 | ListConfiguredXrayVersions() | 3 | none | 允许手工输入版本 | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| C18-F02 | FetchOfficialVersionList() | 3 | none | 失败不影响已有版本 | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| C18-F03 | CreateSlotPlan(nodeID, slot, version) | 3 | none | 只允许 xray | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |

## Forbidden scope

- 不得修改跨模块接口、共享 DTO、数据库 schema、API 路由、错误码或函数调用图
- 不得增加任何直接函数调用；有连接需求立即停止并交 PM
- 不得改动其他 PM lane 拥有的路径
- 不得直接合并 PM integration target
- 发现契约不足时停止并提交 DeviationRequest

## Required handback

- candidate commit/range
- changed paths
- implemented function IDs
- fresh test commands and results
- deviations/unverified boundary
- clean/dirty workspace state

## Stop conditions

- Any required change outside allowed paths.
- Any missing or contradictory function contract.
- Any need to add/remove a direct call.
- Any need to change shared DTO/schema/API route/error code/event ID/database ownership.
- Baseline/worktree differs from the directive.
- A product behavior decision is required.


# WP-PM03-002 — C19 Deployment / Push — GetDeploymentDiff

- PM owner: `PM03`
- Module: `C19`
- Contract gate: `PM03-CONTRACTS-ACCEPTED`
- Quantified size: **3 function points**
- Allowed paths: `internal/controller/deployment`
- Suggested primary file: `internal/controller/deployment/get_deployment_diff_slice.go`
- Package dependencies: none after contract gate
- Integration target: `integration/pm03-deployment` — Worker must not write it.

## Assigned function contracts

| Function | Logical name | Points | Exact direct calls | Debug event | Verification |
|---|---|---|---|---|---|
| C19-F07 | GetDeploymentDiff(nodeID, revisionID) | 3 | none | UI 可下载 | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |

## Forbidden scope

- 不得修改跨模块接口、共享 DTO、数据库 schema、API 路由、错误码或函数调用图
- 不得增加任何直接函数调用；有连接需求立即停止并交 PM
- 不得改动其他 PM lane 拥有的路径
- 不得直接合并 PM integration target
- 发现契约不足时停止并提交 DeviationRequest

## Required handback

- candidate commit/range
- changed paths
- implemented function IDs
- fresh test commands and results
- deviations/unverified boundary
- clean/dirty workspace state

## Stop conditions

- Any required change outside allowed paths.
- Any missing or contradictory function contract.
- Any need to add/remove a direct call.
- Any need to change shared DTO/schema/API route/error code/event ID/database ownership.
- Baseline/worktree differs from the directive.
- A product behavior decision is required.


# WP-PM05-001 — C20 Encrypted Relay / Landing — BuildRelayPreset … PreviewRelayDeployOrder

- PM owner: `PM05`
- Module: `C20`
- Contract gate: `PM05-CONTRACTS-ACCEPTED`
- Quantified size: **6 function points**
- Allowed paths: `internal/controller/relay`
- Suggested primary file: `internal/controller/relay/build_relay_preset_slice.go`
- Package dependencies: none after contract gate
- Integration target: `integration/pm05-network-services` — Worker must not write it.

## Assigned function contracts

| Function | Logical name | Points | Exact direct calls | Debug event | Verification |
|---|---|---|---|---|---|
| C20-F02 | BuildRelayPreset(mode) | 2 | none | 默认 VLESS RAW REALITY | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| C20-F09 | ValidateRelayEncryption(link) | 2 | none | None security 仅在启用 VLESS Encryption 且模式允许时通过 | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| C20-F10 | PreviewRelayDeployOrder(link) | 2 | none | UI 按顺序 Push | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |

## Forbidden scope

- 不得修改跨模块接口、共享 DTO、数据库 schema、API 路由、错误码或函数调用图
- 不得增加任何直接函数调用；有连接需求立即停止并交 PM
- 不得改动其他 PM lane 拥有的路径
- 不得直接合并 PM integration target
- 发现契约不足时停止并提交 DeviationRequest

## Required handback

- candidate commit/range
- changed paths
- implemented function IDs
- fresh test commands and results
- deviations/unverified boundary
- clean/dirty workspace state

## Stop conditions

- Any required change outside allowed paths.
- Any missing or contradictory function contract.
- Any need to add/remove a direct call.
- Any need to change shared DTO/schema/API route/error code/event ID/database ownership.
- Baseline/worktree differs from the directive.
- A product behavior decision is required.


# WP-PM04-001 — C22 Telemetry & Probe — ParseNodeSnapshot … ComputeConnectionState

- PM owner: `PM04`
- Module: `C22`
- Contract gate: `PM04-CONTRACTS-ACCEPTED`
- Quantified size: **4 function points**
- Allowed paths: `internal/controller/telemetry`
- Suggested primary file: `internal/controller/telemetry/parse_node_snapshot_slice.go`
- Package dependencies: none after contract gate
- Integration target: `integration/pm04-traffic` — Worker must not write it.

## Assigned function contracts

| Function | Logical name | Points | Exact direct calls | Debug event | Verification |
|---|---|---|---|---|---|
| C22-F03 | ParseNodeSnapshot(raw) | 2 | none | 原始 JSON 可供 Debug 下载 | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| C22-F05 | ComputeConnectionState(previous, current) | 2 | none | 不主动修复节点 | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |

## Forbidden scope

- 不得修改跨模块接口、共享 DTO、数据库 schema、API 路由、错误码或函数调用图
- 不得增加任何直接函数调用；有连接需求立即停止并交 PM
- 不得改动其他 PM lane 拥有的路径
- 不得直接合并 PM integration target
- 发现契约不足时停止并提交 DeviationRequest

## Required handback

- candidate commit/range
- changed paths
- implemented function IDs
- fresh test commands and results
- deviations/unverified boundary
- clean/dirty workspace state

## Stop conditions

- Any required change outside allowed paths.
- Any missing or contradictory function contract.
- Any need to add/remove a direct call.
- Any need to change shared DTO/schema/API route/error code/event ID/database ownership.
- Baseline/worktree differs from the directive.
- A product behavior decision is required.


# WP-PM06-001 — C26 DD / Reinstall — MarkDDRebooting

- PM owner: `PM06`
- Module: `C26`
- Contract gate: `PM06-CONTRACTS-ACCEPTED`
- Quantified size: **8 function points**
- Allowed paths: `internal/controller/dd`
- Suggested primary file: `internal/controller/dd/mark_ddrebooting_slice.go`
- Package dependencies: none after contract gate
- Integration target: `integration/pm06-system-ops` — Worker must not write it.

## Assigned function contracts

| Function | Logical name | Points | Exact direct calls | Debug event | Verification |
|---|---|---|---|---|---|
| C26-F04 | MarkDDRebooting(taskID) | 8 | none | SSH 中断不记任务失败 | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |

## Forbidden scope

- 不得修改跨模块接口、共享 DTO、数据库 schema、API 路由、错误码或函数调用图
- 不得增加任何直接函数调用；有连接需求立即停止并交 PM
- 不得改动其他 PM lane 拥有的路径
- 不得直接合并 PM integration target
- 发现契约不足时停止并提交 DeviationRequest

## Required handback

- candidate commit/range
- changed paths
- implemented function IDs
- fresh test commands and results
- deviations/unverified boundary
- clean/dirty workspace state

## Stop conditions

- Any required change outside allowed paths.
- Any missing or contradictory function contract.
- Any need to add/remove a direct call.
- Any need to change shared DTO/schema/API route/error code/event ID/database ownership.
- Baseline/worktree differs from the directive.
- A product behavior decision is required.


# WP-PM07-001 — C28 Dashboard & Statistics — GetExpiringItems

- PM owner: `PM07`
- Module: `C28`
- Contract gate: `PM07-CONTRACTS-ACCEPTED`
- Quantified size: **3 function points**
- Allowed paths: `internal/controller/dashboard`
- Suggested primary file: `internal/controller/dashboard/get_expiring_items_slice.go`
- Package dependencies: none after contract gate
- Integration target: `integration/pm07-ux` — Worker must not write it.

## Assigned function contracts

| Function | Logical name | Points | Exact direct calls | Debug event | Verification |
|---|---|---|---|---|---|
| C28-F05 | GetExpiringItems(days) | 3 | none | 节点本地执行状态为准 | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |

## Forbidden scope

- 不得修改跨模块接口、共享 DTO、数据库 schema、API 路由、错误码或函数调用图
- 不得增加任何直接函数调用；有连接需求立即停止并交 PM
- 不得改动其他 PM lane 拥有的路径
- 不得直接合并 PM integration target
- 发现契约不足时停止并提交 DeviationRequest

## Required handback

- candidate commit/range
- changed paths
- implemented function IDs
- fresh test commands and results
- deviations/unverified boundary
- clean/dirty workspace state

## Stop conditions

- Any required change outside allowed paths.
- Any missing or contradictory function contract.
- Any need to add/remove a direct call.
- Any need to change shared DTO/schema/API route/error code/event ID/database ownership.
- Baseline/worktree differs from the directive.
- A product behavior decision is required.


# WP-PM01-004 — N00 Node Layout & Installer — InitNode … CreateNodeDirectories

- PM owner: `PM01`
- Module: `N00`
- Contract gate: `PM01-CONTRACTS-ACCEPTED`
- Quantified size: **12 function points**
- Allowed paths: `cmd/xnode`, `internal/node/install`
- Suggested primary file: `cmd/xnode/init_node_slice.go`
- Package dependencies: none after contract gate
- Integration target: `integration/pm01-node-access` — Worker must not write it.

## Assigned function contracts

| Function | Logical name | Points | Exact direct calls | Debug event | Verification |
|---|---|---|---|---|---|
| N00-F01 | InitNode(config) | 3 | none | 幂等 | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| N00-F02 | InstallAgent(binary) | 3 | none | 显示版本 | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| N00-F03 | InstallSystemdUnits(templates) | 3 | none | daemon-reload | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| N00-F04 | CreateNodeDirectories() | 3 | none | 权限失败明确路径 | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |

## Forbidden scope

- 不得修改跨模块接口、共享 DTO、数据库 schema、API 路由、错误码或函数调用图
- 不得增加任何直接函数调用；有连接需求立即停止并交 PM
- 不得改动其他 PM lane 拥有的路径
- 不得直接合并 PM integration target
- 发现契约不足时停止并提交 DeviationRequest

## Required handback

- candidate commit/range
- changed paths
- implemented function IDs
- fresh test commands and results
- deviations/unverified boundary
- clean/dirty workspace state

## Stop conditions

- Any required change outside allowed paths.
- Any missing or contradictory function contract.
- Any need to add/remove a direct call.
- Any need to change shared DTO/schema/API route/error code/event ID/database ownership.
- Baseline/worktree differs from the directive.
- A product behavior decision is required.


# WP-PM01-005 — N00 Node Layout & Installer — DetectNodeEnvironment … UpgradeNodePackage

- PM owner: `PM01`
- Module: `N00`
- Contract gate: `PM01-CONTRACTS-ACCEPTED`
- Quantified size: **6 function points**
- Allowed paths: `cmd/xnode`, `internal/node/install`
- Suggested primary file: `cmd/xnode/detect_node_environment_slice.go`
- Package dependencies: `WP-PM01-004`
- Integration target: `integration/pm01-node-access` — Worker must not write it.

## Assigned function contracts

| Function | Logical name | Points | Exact direct calls | Debug event | Verification |
|---|---|---|---|---|---|
| N00-F05 | DetectNodeEnvironment() | 3 | none | 供 bootstrap | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| N00-F06 | UpgradeNodePackage(binary) | 3 | none | 版本可回显 | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |

## Forbidden scope

- 不得修改跨模块接口、共享 DTO、数据库 schema、API 路由、错误码或函数调用图
- 不得增加任何直接函数调用；有连接需求立即停止并交 PM
- 不得改动其他 PM lane 拥有的路径
- 不得直接合并 PM integration target
- 发现契约不足时停止并提交 DeviationRequest

## Required handback

- candidate commit/range
- changed paths
- implemented function IDs
- fresh test commands and results
- deviations/unverified boundary
- clean/dirty workspace state

## Stop conditions

- Any required change outside allowed paths.
- Any missing or contradictory function contract.
- Any need to add/remove a direct call.
- Any need to change shared DTO/schema/API route/error code/event ID/database ownership.
- Baseline/worktree differs from the directive.
- A product behavior decision is required.


# WP-PM01-006 — N01 xnode-agent Lifecycle — LoadAgentConfig … ReloadAgentConfig

- PM owner: `PM01`
- Module: `N01`
- Contract gate: `PM01-CONTRACTS-ACCEPTED`
- Quantified size: **6 function points**
- Allowed paths: `cmd/xnode-agent`, `internal/contracts/command`, `internal/node/agent`, `internal/node/ipc/common`
- Suggested primary file: `cmd/xnode-agent/load_agent_config_slice.go`
- Package dependencies: none after contract gate
- Integration target: `integration/pm01-node-access` — Worker must not write it.

## Assigned function contracts

| Function | Logical name | Points | Exact direct calls | Debug event | Verification |
|---|---|---|---|---|---|
| N01-F02 | LoadAgentConfig() | 3 | none | required `/etc/xui/agent/config.json`; strict JSON; traffic default `5s`; required Xray loopback API; `node.agent_config_load_failed` | 单元测试 + 调用方集成测试；覆盖 defaults、必填/unknown/invalid/missing/unreadable 与稳定错误。 |
| N01-F05 | ReloadAgentConfig() | 3 | none | 无需重启 Xray | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |

## Forbidden scope

- 除 PM 指令明确列出的 core-neutral AgentHealth 合同纠正外，不得修改跨模块接口、共享 DTO、数据库 schema、API 路由、错误码或函数调用图
- 不得增加任何直接函数调用；有连接需求立即停止并交 PM
- 不得改动其他 PM lane 拥有的路径
- 不得直接合并 PM integration target
- 发现契约不足时停止并提交 DeviationRequest

## Required handback

- candidate commit/range
- changed paths
- implemented function IDs
- fresh test commands and results
- deviations/unverified boundary
- clean/dirty workspace state

## Stop conditions

- Any required change outside allowed paths.
- Any missing or contradictory function contract.
- Any need to add/remove a direct call.
- Any need to change shared DTO/schema/API route/error code/event ID/database ownership.
- Baseline/worktree differs from the directive.
- A product behavior decision is required.


# WP-PM00-014 — N02 Unix Socket Command Router — ListenUnixSocket … RecoverCommandPanic

- PM owner: `PM00`
- Module: `N02`
- Contract gate: `PM00-CONTRACTS-ACCEPTED`
- Quantified size: **14 function points**
- Allowed paths: `internal/node/ipc`, `internal/contracts/command`
- Suggested primary file: `internal/node/ipc/listen_unix_socket_slice.go`
- Package dependencies: none after contract gate
- Integration target: `integration/pm00-platform` — Worker must not write it.

## Assigned function contracts

| Function | Logical name | Points | Exact direct calls | Debug event | Verification |
|---|---|---|---|---|---|
| N02-F01 | ListenUnixSocket(path) | 3 | none | 启动时清理旧 socket | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| N02-F02 | RegisterCommand(name, handler) | 3 | none | 重复命令失败启动 | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| N02-F04 | ValidateCommandVersion(req) | 2 | none | 不兼容返回 COMMAND_VERSION_UNSUPPORTED | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| N02-F05 | StreamCommandLogs(req, writer) | 3 | none | xnode CLI 转发到 SSH stdout | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| N02-F06 | RecoverCommandPanic(handler) | 3 | none | 记录 stack 供 debug | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |

## Forbidden scope

- 不得修改跨模块接口、共享 DTO、数据库 schema、API 路由、错误码或函数调用图
- 不得增加任何直接函数调用；有连接需求立即停止并交 PM
- 不得改动其他 PM lane 拥有的路径
- 不得直接合并 PM integration target
- 发现契约不足时停止并提交 DeviationRequest

## Required handback

- candidate commit/range
- changed paths
- implemented function IDs
- fresh test commands and results
- deviations/unverified boundary
- clean/dirty workspace state

## Stop conditions

- Any required change outside allowed paths.
- Any missing or contradictory function contract.
- Any need to add/remove a direct call.
- Any need to change shared DTO/schema/API route/error code/event ID/database ownership.
- Baseline/worktree differs from the directive.
- A product behavior decision is required.


# WP-PM00-015 — N03 Node SQLite State — OpenStateDB … SlotRepo.GetPair

- PM owner: `PM00`
- Module: `N03`
- Contract gate: `PM00-CONTRACTS-ACCEPTED`
- Quantified size: **12 function points**
- Allowed paths: `internal/node/state`, `migrations/node`
- Suggested primary file: `internal/node/state/open_state_db_slice.go`
- Package dependencies: none after contract gate
- Integration target: `integration/pm00-platform` — Worker must not write it.

## Assigned function contracts

| Function | Logical name | Points | Exact direct calls | Debug event | Verification |
|---|---|---|---|---|---|
| N03-F01 | OpenStateDB(path) | 2 | none | NODE_DB_OPEN | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| N03-F02 | MigrateStateDB(db) | 2 | none | 版本独立于 Controller DB | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| N03-F03 | WithStateTx(fn) | 2 | none | 短事务 | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| N03-F04 | GetMeta(key) | 2 | none | NODE_META_GET | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| N03-F05 | SetMeta(key, value) | 2 | none | NODE_META_SET | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| N03-F06 | SlotRepo.GetPair() | 2 | none | NODE_SLOT_REPO_PAIR | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |

## Forbidden scope

- 不得修改跨模块接口、共享 DTO、数据库 schema、API 路由、错误码或函数调用图
- 不得增加任何直接函数调用；有连接需求立即停止并交 PM
- 不得改动其他 PM lane 拥有的路径
- 不得直接合并 PM integration target
- 发现契约不足时停止并提交 DeviationRequest

## Required handback

- candidate commit/range
- changed paths
- implemented function IDs
- fresh test commands and results
- deviations/unverified boundary
- clean/dirty workspace state

## Stop conditions

- Any required change outside allowed paths.
- Any missing or contradictory function contract.
- Any need to add/remove a direct call.
- Any need to change shared DTO/schema/API route/error code/event ID/database ownership.
- Baseline/worktree differs from the directive.
- A product behavior decision is required.


# WP-PM00-016 — N03 Node SQLite State — SlotRepo.Get … CounterRepo.Upsert

- PM owner: `PM00`
- Module: `N03`
- Contract gate: `PM00-CONTRACTS-ACCEPTED`
- Quantified size: **10 function points**
- Allowed paths: `internal/node/state`, `migrations/node`
- Suggested primary file: `internal/node/state/slot_repo_get_slice.go`
- Package dependencies: `WP-PM00-015`
- Integration target: `integration/pm00-platform` — Worker must not write it.

## Assigned function contracts

| Function | Logical name | Points | Exact direct calls | Debug event | Verification |
|---|---|---|---|---|---|
| N03-F07 | SlotRepo.Get(slot) | 2 | none | NODE_SLOT_REPO_GET | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| N03-F08 | SlotRepo.Upsert(slotState) | 2 | none | NODE_SLOT_REPO_UPSERT | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| N03-F09 | SlotRepo.SetActive(target, previous) | 2 | none | NODE_SLOT_REPO_ACTIVE | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| N03-F10 | CounterRepo.Get(scope) | 2 | none | COUNTER_REPO_GET | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| N03-F11 | CounterRepo.Upsert(counter) | 2 | none | COUNTER_REPO_UPSERT | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |

## Forbidden scope

- 不得修改跨模块接口、共享 DTO、数据库 schema、API 路由、错误码或函数调用图
- 不得增加任何直接函数调用；有连接需求立即停止并交 PM
- 不得改动其他 PM lane 拥有的路径
- 不得直接合并 PM integration target
- 发现契约不足时停止并提交 DeviationRequest

## Required handback

- candidate commit/range
- changed paths
- implemented function IDs
- fresh test commands and results
- deviations/unverified boundary
- clean/dirty workspace state

## Stop conditions

- Any required change outside allowed paths.
- Any missing or contradictory function contract.
- Any need to add/remove a direct call.
- Any need to change shared DTO/schema/API route/error code/event ID/database ownership.
- Baseline/worktree differs from the directive.
- A product behavior decision is required.


# WP-PM00-017 — N03 Node SQLite State — CounterRepo.AddDelta … EnforcementRepo.Get

- PM owner: `PM00`
- Module: `N03`
- Contract gate: `PM00-CONTRACTS-ACCEPTED`
- Quantified size: **14 function points**
- Allowed paths: `internal/node/state`, `migrations/node`
- Suggested primary file: `internal/node/state/counter_repo_add_delta_slice.go`
- Package dependencies: `WP-PM00-016`
- Integration target: `integration/pm00-platform` — Worker must not write it.

## Assigned function contracts

| Function | Logical name | Points | Exact direct calls | Debug event | Verification |
|---|---|---|---|---|---|
| N03-F12 | CounterRepo.AddDelta(scope, delta) | 8 | none | COUNTER_REPO_DELTA | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| N03-F13 | CounterRepo.List(filter) | 2 | none | COUNTER_REPO_LIST | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| N03-F14 | CounterRepo.ResetCycle(scope, epoch) | 2 | none | COUNTER_REPO_RESET | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| N03-F15 | EnforcementRepo.Get(scope) | 2 | none | ENFORCEMENT_REPO_GET | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |

## Forbidden scope

- 不得修改跨模块接口、共享 DTO、数据库 schema、API 路由、错误码或函数调用图
- 不得增加任何直接函数调用；有连接需求立即停止并交 PM
- 不得改动其他 PM lane 拥有的路径
- 不得直接合并 PM integration target
- 发现契约不足时停止并提交 DeviationRequest

## Required handback

- candidate commit/range
- changed paths
- implemented function IDs
- fresh test commands and results
- deviations/unverified boundary
- clean/dirty workspace state

## Stop conditions

- Any required change outside allowed paths.
- Any missing or contradictory function contract.
- Any need to add/remove a direct call.
- Any need to change shared DTO/schema/API route/error code/event ID/database ownership.
- Baseline/worktree differs from the directive.
- A product behavior decision is required.


# WP-PM00-018 — N03 Node SQLite State — EnforcementRepo.Upsert … ExportState

- PM owner: `PM00`
- Module: `N03`
- Contract gate: `PM00-CONTRACTS-ACCEPTED`
- Quantified size: **12 function points**
- Allowed paths: `internal/node/state`, `migrations/node`
- Suggested primary file: `internal/node/state/enforcement_repo_upsert_slice.go`
- Package dependencies: `WP-PM00-017`
- Integration target: `integration/pm00-platform` — Worker must not write it.

## Assigned function contracts

| Function | Logical name | Points | Exact direct calls | Debug event | Verification |
|---|---|---|---|---|---|
| N03-F16 | EnforcementRepo.Upsert(state) | 2 | none | ENFORCEMENT_REPO_UPSERT | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| N03-F17 | EnforcementRepo.List() | 2 | none | ENFORCEMENT_REPO_LIST | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| N03-F18 | EventRepo.Append(event) | 2 | none | NODE_EVENT_REPO_APPEND | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| N03-F19 | EventRepo.List(after, limit) | 2 | none | NODE_EVENT_REPO_LIST | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| N03-F20 | EventRepo.Ack(sequence) | 2 | none | NODE_EVENT_REPO_ACK | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |
| N03-F21 | ExportState() | 2 | none | 关闭或一致性备份 | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |

## Forbidden scope

- 不得修改跨模块接口、共享 DTO、数据库 schema、API 路由、错误码或函数调用图
- 不得增加任何直接函数调用；有连接需求立即停止并交 PM
- 不得改动其他 PM lane 拥有的路径
- 不得直接合并 PM integration target
- 发现契约不足时停止并提交 DeviationRequest

## Required handback

- candidate commit/range
- changed paths
- implemented function IDs
- fresh test commands and results
- deviations/unverified boundary
- clean/dirty workspace state

## Stop conditions

- Any required change outside allowed paths.
- Any missing or contradictory function contract.
- Any need to add/remove a direct call.
- Any need to change shared DTO/schema/API route/error code/event ID/database ownership.
- Baseline/worktree differs from the directive.
- A product behavior decision is required.


# WP-PM00-019 — N03 Node SQLite State — ImportState

- PM owner: `PM00`
- Module: `N03`
- Contract gate: `PM00-CONTRACTS-ACCEPTED`
- Quantified size: **2 function points**
- Allowed paths: `internal/node/state`, `migrations/node`
- Suggested primary file: `internal/node/state/import_state_slice.go`
- Package dependencies: `WP-PM00-018`
- Integration target: `integration/pm00-platform` — Worker must not write it.

## Assigned function contracts

| Function | Logical name | Points | Exact direct calls | Debug event | Verification |
|---|---|---|---|---|---|
| N03-F22 | ImportState(package) | 2 | none | 完成后 Agent reload | SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。 |

## Forbidden scope

- 不得修改跨模块接口、共享 DTO、数据库 schema、API 路由、错误码或函数调用图
- 不得增加任何直接函数调用；有连接需求立即停止并交 PM
- 不得改动其他 PM lane 拥有的路径
- 不得直接合并 PM integration target
- 发现契约不足时停止并提交 DeviationRequest

## Required handback

- candidate commit/range
- changed paths
- implemented function IDs
- fresh test commands and results
- deviations/unverified boundary
- clean/dirty workspace state

## Stop conditions

- Any required change outside allowed paths.
- Any missing or contradictory function contract.
- Any need to add/remove a direct call.
- Any need to change shared DTO/schema/API route/error code/event ID/database ownership.
- Baseline/worktree differs from the directive.
- A product behavior decision is required.


# WP-PM03-003 — N04 Xray Process & Local API — TestConfig … QueryStats

- PM owner: `PM03`
- Module: `N04`
- Contract gate: `PM03-CONTRACTS-ACCEPTED`
- Quantified size: **12 function points**
- Allowed paths: `internal/node/xray`
- Suggested primary file: `internal/node/xray/test_config_slice.go`
- Package dependencies: none after contract gate
- Integration target: `integration/pm03-deployment` — Worker must not write it.

## Assigned function contracts

| Function | Logical name | Points | Exact direct calls | Debug event | Verification |
|---|---|---|---|---|---|
| N04-F01 | TestConfig(binary, configPath) | 3 | none | 保存 stdout/stderr | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| N04-F03 | StopActive() | 3 | none | 不修改 Slot metadata | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| N04-F05 | GetRuntimeStatus() | 3 | none | snapshot 使用 | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| N04-F06 | QueryStats(pattern, reset) | 3 | none | 失败不清空本地计量 | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |

## Forbidden scope

- 不得修改跨模块接口、共享 DTO、数据库 schema、API 路由、错误码或函数调用图
- 不得增加任何直接函数调用；有连接需求立即停止并交 PM
- 不得改动其他 PM lane 拥有的路径
- 不得直接合并 PM integration target
- 发现契约不足时停止并提交 DeviationRequest

## Required handback

- candidate commit/range
- changed paths
- implemented function IDs
- fresh test commands and results
- deviations/unverified boundary
- clean/dirty workspace state

## Stop conditions

- Any required change outside allowed paths.
- Any missing or contradictory function contract.
- Any need to add/remove a direct call.
- Any need to change shared DTO/schema/API route/error code/event ID/database ownership.
- Baseline/worktree differs from the directive.
- A product behavior decision is required.


# WP-PM03-004 — N04 Xray Process & Local API — AddVLESSUser … GetXrayBootID

- PM owner: `PM03`
- Module: `N04`
- Contract gate: `PM03-CONTRACTS-ACCEPTED`
- Quantified size: **14 function points**
- Allowed paths: `internal/node/xray`
- Suggested primary file: `internal/node/xray/add_vlessuser_slice.go`
- Package dependencies: `WP-PM03-003`
- Integration target: `integration/pm03-deployment` — Worker must not write it.

## Assigned function contracts

| Function | Logical name | Points | Exact direct calls | Debug event | Verification |
|---|---|---|---|---|---|
| N04-F07 | AddVLESSUser(inboundTag, user) | 8 | none | 失败可 fallback restart | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| N04-F08 | RemoveVLESSUser(inboundTag, email) | 3 | none | Agent 额度执行 | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| N04-F10 | GetXrayBootID() | 3 | none | 防止重启 delta 错算 | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |

## Forbidden scope

- 不得修改跨模块接口、共享 DTO、数据库 schema、API 路由、错误码或函数调用图
- 不得增加任何直接函数调用；有连接需求立即停止并交 PM
- 不得改动其他 PM lane 拥有的路径
- 不得直接合并 PM integration target
- 发现契约不足时停止并提交 DeviationRequest

## Required handback

- candidate commit/range
- changed paths
- implemented function IDs
- fresh test commands and results
- deviations/unverified boundary
- clean/dirty workspace state

## Stop conditions

- Any required change outside allowed paths.
- Any missing or contradictory function contract.
- Any need to add/remove a direct call.
- Any need to change shared DTO/schema/API route/error code/event ID/database ownership.
- Baseline/worktree differs from the directive.
- A product behavior decision is required.


# WP-PM03-005 — N04 Xray Process & Local API — ReadRecentLogs

- PM owner: `PM03`
- Module: `N04`
- Contract gate: `PM03-CONTRACTS-ACCEPTED`
- Quantified size: **3 function points**
- Allowed paths: `internal/node/xray`
- Suggested primary file: `internal/node/xray/read_recent_logs_slice.go`
- Package dependencies: `WP-PM03-004`
- Integration target: `integration/pm03-deployment` — Worker must not write it.

## Assigned function contracts

| Function | Logical name | Points | Exact direct calls | Debug event | Verification |
|---|---|---|---|---|---|
| N04-F11 | ReadRecentLogs(lines) | 3 | none | UI 节点日志 | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |

## Forbidden scope

- 不得修改跨模块接口、共享 DTO、数据库 schema、API 路由、错误码或函数调用图
- 不得增加任何直接函数调用；有连接需求立即停止并交 PM
- 不得改动其他 PM lane 拥有的路径
- 不得直接合并 PM integration target
- 发现契约不足时停止并提交 DeviationRequest

## Required handback

- candidate commit/range
- changed paths
- implemented function IDs
- fresh test commands and results
- deviations/unverified boundary
- clean/dirty workspace state

## Stop conditions

- Any required change outside allowed paths.
- Any missing or contradictory function contract.
- Any need to add/remove a direct call.
- Any need to change shared DTO/schema/API route/error code/event ID/database ownership.
- Baseline/worktree differs from the directive.
- A product behavior decision is required.


# WP-PM04-002 — N05 Traffic Collector — ParseXrayStatName … ComputeNodeUsage

- PM owner: `PM04`
- Module: `N05`
- Contract gate: `PM04-CONTRACTS-ACCEPTED`
- Quantified size: **6 function points**
- Allowed paths: `internal/node/traffic`
- Suggested primary file: `internal/node/traffic/parse_xray_stat_name_slice.go`
- Package dependencies: none after contract gate
- Integration target: `integration/pm04-traffic` — Worker must not write it.

## Assigned function contracts

| Function | Logical name | Points | Exact direct calls | Debug event | Verification |
|---|---|---|---|---|---|
| N05-F02 | ParseXrayStatName(name) | 2 | none | 未知项忽略并 debug | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| N05-F03 | ComputeDelta(lastRaw, currentRaw, bootChanged) | 2 | none | bootChanged 时 current 作为新周期 delta 或按策略处理 | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |
| N05-F05 | ComputeNodeUsage(mode, deltas) | 2 | none | 模式来自本地 policy | 表驱动单元测试；正常、边界、无效组合；必要时 golden/round-trip。 |

## Forbidden scope

- 不得修改跨模块接口、共享 DTO、数据库 schema、API 路由、错误码或函数调用图
- 不得增加任何直接函数调用；有连接需求立即停止并交 PM
- 不得改动其他 PM lane 拥有的路径
- 不得直接合并 PM integration target
- 发现契约不足时停止并提交 DeviationRequest

## Required handback

- candidate commit/range
- changed paths
- implemented function IDs
- fresh test commands and results
- deviations/unverified boundary
- clean/dirty workspace state

## Stop conditions

- Any required change outside allowed paths.
- Any missing or contradictory function contract.
- Any need to add/remove a direct call.
- Any need to change shared DTO/schema/API route/error code/event ID/database ownership.
- Baseline/worktree differs from the directive.
- A product behavior decision is required.


# WP-PM04-003 — N06 Quota & Expiry Enforcer — EvaluateNodePolicy … DisableInbound

- PM owner: `PM04`
- Module: `N06`
- Contract gate: `PM04-CONTRACTS-ACCEPTED`
- Quantified size: **12 function points**
- Allowed paths: `internal/node/quota`
- Suggested primary file: `internal/node/quota/evaluate_node_policy_slice.go`
- Package dependencies: none after contract gate
- Integration target: `integration/pm04-traffic` — Worker must not write it.

## Assigned function contracts

| Function | Logical name | Points | Exact direct calls | Debug event | Verification |
|---|---|---|---|---|---|
| N06-F02 | EvaluateNodePolicy(policy, usage) | 3 | none | reason=node_quota/manual | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| N06-F03 | EvaluateInboundPolicy(policy, usage, parent) | 3 | none | 独立额度 | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| N06-F04 | EvaluateClientPolicy(binding, usage, parents, now) | 3 | none | 每节点独立 | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| N06-F09 | DisableInbound(inboundID) | 3 | none | 按支持能力选择 | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |

## Forbidden scope

- 不得修改跨模块接口、共享 DTO、数据库 schema、API 路由、错误码或函数调用图
- 不得增加任何直接函数调用；有连接需求立即停止并交 PM
- 不得改动其他 PM lane 拥有的路径
- 不得直接合并 PM integration target
- 发现契约不足时停止并提交 DeviationRequest

## Required handback

- candidate commit/range
- changed paths
- implemented function IDs
- fresh test commands and results
- deviations/unverified boundary
- clean/dirty workspace state

## Stop conditions

- Any required change outside allowed paths.
- Any missing or contradictory function contract.
- Any need to add/remove a direct call.
- Any need to change shared DTO/schema/API route/error code/event ID/database ownership.
- Baseline/worktree differs from the directive.
- A product behavior decision is required.


# WP-PM04-004 — N06 Quota & Expiry Enforcer — DisableNodeTraffic

- PM owner: `PM04`
- Module: `N06`
- Contract gate: `PM04-CONTRACTS-ACCEPTED`
- Quantified size: **3 function points**
- Allowed paths: `internal/node/quota`
- Suggested primary file: `internal/node/quota/disable_node_traffic_slice.go`
- Package dependencies: `WP-PM04-003`
- Integration target: `integration/pm04-traffic` — Worker must not write it.

## Assigned function contracts

| Function | Logical name | Points | Exact direct calls | Debug event | Verification |
|---|---|---|---|---|---|
| N06-F10 | DisableNodeTraffic() | 3 | none | 所有用户不可用 | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |

## Forbidden scope

- 不得修改跨模块接口、共享 DTO、数据库 schema、API 路由、错误码或函数调用图
- 不得增加任何直接函数调用；有连接需求立即停止并交 PM
- 不得改动其他 PM lane 拥有的路径
- 不得直接合并 PM integration target
- 发现契约不足时停止并提交 DeviationRequest

## Required handback

- candidate commit/range
- changed paths
- implemented function IDs
- fresh test commands and results
- deviations/unverified boundary
- clean/dirty workspace state

## Stop conditions

- Any required change outside allowed paths.
- Any missing or contradictory function contract.
- Any need to add/remove a direct call.
- Any need to change shared DTO/schema/API route/error code/event ID/database ownership.
- Baseline/worktree differs from the directive.
- A product behavior decision is required.


# WP-PM03-006 — N07 Core Slot Manager — MarkStandby

- PM owner: `PM03`
- Module: `N07`
- Contract gate: `PM03-CONTRACTS-ACCEPTED`
- Quantified size: **3 function points**
- Allowed paths: `internal/node/slots`
- Suggested primary file: `internal/node/slots/mark_standby_slice.go`
- Package dependencies: none after contract gate
- Integration target: `integration/pm03-deployment` — Worker must not write it.

## Assigned function contracts

| Function | Logical name | Points | Exact direct calls | Debug event | Verification |
|---|---|---|---|---|---|
| N07-F05 | MarkStandby(slot) | 3 | none | 不启动 | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |

## Forbidden scope

- 不得修改跨模块接口、共享 DTO、数据库 schema、API 路由、错误码或函数调用图
- 不得增加任何直接函数调用；有连接需求立即停止并交 PM
- 不得改动其他 PM lane 拥有的路径
- 不得直接合并 PM integration target
- 发现契约不足时停止并提交 DeviationRequest

## Required handback

- candidate commit/range
- changed paths
- implemented function IDs
- fresh test commands and results
- deviations/unverified boundary
- clean/dirty workspace state

## Stop conditions

- Any required change outside allowed paths.
- Any missing or contradictory function contract.
- Any need to add/remove a direct call.
- Any need to change shared DTO/schema/API route/error code/event ID/database ownership.
- Baseline/worktree differs from the directive.
- A product behavior decision is required.


# WP-PM03-007 — N08 Deployment Apply — InspectBundle … RecordDeployment

- PM owner: `PM03`
- Module: `N08`
- Contract gate: `PM03-CONTRACTS-ACCEPTED`
- Quantified size: **14 function points**
- Allowed paths: `internal/node/deploy`
- Suggested primary file: `internal/node/deploy/inspect_bundle_slice.go`
- Package dependencies: none after contract gate
- Integration target: `integration/pm03-deployment` — Worker must not write it.

## Assigned function contracts

| Function | Logical name | Points | Exact direct calls | Debug event | Verification |
|---|---|---|---|---|---|
| N08-F01 | InspectBundle(path) | 3 | none | 不做密码学验证 | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| N08-F03 | ExtractBundle(path, staging) | 3 | none | 失败清理 staging | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| N08-F07 | RecordDeployment(result) | 8 | none | snapshot 可回传 | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |

## Forbidden scope

- 不得修改跨模块接口、共享 DTO、数据库 schema、API 路由、错误码或函数调用图
- 不得增加任何直接函数调用；有连接需求立即停止并交 PM
- 不得改动其他 PM lane 拥有的路径
- 不得直接合并 PM integration target
- 发现契约不足时停止并提交 DeviationRequest

## Required handback

- candidate commit/range
- changed paths
- implemented function IDs
- fresh test commands and results
- deviations/unverified boundary
- clean/dirty workspace state

## Stop conditions

- Any required change outside allowed paths.
- Any missing or contradictory function contract.
- Any need to add/remove a direct call.
- Any need to change shared DTO/schema/API route/error code/event ID/database ownership.
- Baseline/worktree differs from the directive.
- A product behavior decision is required.


# WP-PM03-008 — N08 Deployment Apply — CleanupInbox

- PM owner: `PM03`
- Module: `N08`
- Contract gate: `PM03-CONTRACTS-ACCEPTED`
- Quantified size: **3 function points**
- Allowed paths: `internal/node/deploy`
- Suggested primary file: `internal/node/deploy/cleanup_inbox_slice.go`
- Package dependencies: `WP-PM03-007`
- Integration target: `integration/pm03-deployment` — Worker must not write it.

## Assigned function contracts

| Function | Logical name | Points | Exact direct calls | Debug event | Verification |
|---|---|---|---|---|---|
| N08-F08 | CleanupInbox() | 3 | none | 保留最近 N 个 | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |

## Forbidden scope

- 不得修改跨模块接口、共享 DTO、数据库 schema、API 路由、错误码或函数调用图
- 不得增加任何直接函数调用；有连接需求立即停止并交 PM
- 不得改动其他 PM lane 拥有的路径
- 不得直接合并 PM integration target
- 发现契约不足时停止并提交 DeviationRequest

## Required handback

- candidate commit/range
- changed paths
- implemented function IDs
- fresh test commands and results
- deviations/unverified boundary
- clean/dirty workspace state

## Stop conditions

- Any required change outside allowed paths.
- Any missing or contradictory function contract.
- Any need to add/remove a direct call.
- Any need to change shared DTO/schema/API route/error code/event ID/database ownership.
- Baseline/worktree differs from the directive.
- A product behavior decision is required.


# WP-PM05-002 — N09 Certificate Autonomy — InstallACMEClient … ApplyCertificatePolicy

- PM owner: `PM05`
- Module: `N09`
- Contract gate: `PM05-CONTRACTS-ACCEPTED`
- Quantified size: **6 function points**
- Allowed paths: `internal/node/cert`
- Suggested primary file: `internal/node/cert/install_acmeclient_slice.go`
- Package dependencies: none after contract gate
- Integration target: `integration/pm05-network-services` — Worker must not write it.

## Assigned function contracts

| Function | Logical name | Points | Exact direct calls | Debug event | Verification |
|---|---|---|---|---|---|
| N09-F01 | InstallACMEClient() | 3 | none | 按需运行 | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |
| N09-F02 | ApplyCertificatePolicy(policy) | 3 | none | NAS 离线可运行 | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |

## Forbidden scope

- 不得修改跨模块接口、共享 DTO、数据库 schema、API 路由、错误码或函数调用图
- 不得增加任何直接函数调用；有连接需求立即停止并交 PM
- 不得改动其他 PM lane 拥有的路径
- 不得直接合并 PM integration target
- 发现契约不足时停止并提交 DeviationRequest

## Required handback

- candidate commit/range
- changed paths
- implemented function IDs
- fresh test commands and results
- deviations/unverified boundary
- clean/dirty workspace state

## Stop conditions

- Any required change outside allowed paths.
- Any missing or contradictory function contract.
- Any need to add/remove a direct call.
- Any need to change shared DTO/schema/API route/error code/event ID/database ownership.
- Baseline/worktree differs from the directive.
- A product behavior decision is required.


# WP-PM04-005 — N10 System Metrics & Snapshot — CollectSystemMetrics

- PM owner: `PM04`
- Module: `N10`
- Contract gate: `PM04-CONTRACTS-ACCEPTED`
- Quantified size: **3 function points**
- Allowed paths: `internal/node/metrics`
- Suggested primary file: `internal/node/metrics/collect_system_metrics_slice.go`
- Package dependencies: none after contract gate
- Integration target: `integration/pm04-traffic` — Worker must not write it.

## Assigned function contracts

| Function | Logical name | Points | Exact direct calls | Debug event | Verification |
|---|---|---|---|---|---|
| N10-F01 | CollectSystemMetrics() | 3 | none | 命令/文件读取失败字段标记 unavailable | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |

## Forbidden scope

- 不得修改跨模块接口、共享 DTO、数据库 schema、API 路由、错误码或函数调用图
- 不得增加任何直接函数调用；有连接需求立即停止并交 PM
- 不得改动其他 PM lane 拥有的路径
- 不得直接合并 PM integration target
- 发现契约不足时停止并提交 DeviationRequest

## Required handback

- candidate commit/range
- changed paths
- implemented function IDs
- fresh test commands and results
- deviations/unverified boundary
- clean/dirty workspace state

## Stop conditions

- Any required change outside allowed paths.
- Any missing or contradictory function contract.
- Any need to add/remove a direct call.
- Any need to change shared DTO/schema/API route/error code/event ID/database ownership.
- Baseline/worktree differs from the directive.
- A product behavior decision is required.


# WP-PM06-002 — N11 Node System Operations — ListKernels

- PM owner: `PM06`
- Module: `N11`
- Contract gate: `PM06-CONTRACTS-ACCEPTED`
- Quantified size: **3 function points**
- Allowed paths: `internal/node/systemops`
- Suggested primary file: `internal/node/systemops/list_kernels_slice.go`
- Package dependencies: none after contract gate
- Integration target: `integration/pm06-system-ops` — Worker must not write it.

## Assigned function contracts

| Function | Logical name | Points | Exact direct calls | Debug event | Verification |
|---|---|---|---|---|---|
| N11-F03 | ListKernels() | 3 | none | Debian adapter | 单元测试 + 至少一个调用方集成测试；验证副作用和错误码。 |

## Forbidden scope

- 不得修改跨模块接口、共享 DTO、数据库 schema、API 路由、错误码或函数调用图
- 不得增加任何直接函数调用；有连接需求立即停止并交 PM
- 不得改动其他 PM lane 拥有的路径
- 不得直接合并 PM integration target
- 发现契约不足时停止并提交 DeviationRequest

## Required handback

- candidate commit/range
- changed paths
- implemented function IDs
- fresh test commands and results
- deviations/unverified boundary
- clean/dirty workspace state

## Stop conditions

- Any required change outside allowed paths.
- Any missing or contradictory function contract.
- Any need to add/remove a direct call.
- Any need to change shared DTO/schema/API route/error code/event ID/database ownership.
- Baseline/worktree differs from the directive.
- A product behavior decision is required.
