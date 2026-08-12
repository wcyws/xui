任务：C01-F45 — `RelayRepo.Create(ctx, link)`（PM11 repository 起步，从 main 切独立 PM）
Worker：Zcode subagent（GLM）／PM：Zcode（PM11）
代码分支：`zcode/pm11-c01-f45-relay-repo-create`（从 `main` 切，PM11 路径独立）。本任务文件在 `zcode/docs-mirror`。

## 目标

PM11 未开垦区首个切片：RelayLink repository `Create`。模式对齐 `C01-F40 TemplateRepo.Create` / `C01-F57 CredentialRepo.Create`。Relay 配置（source_inbound_ids/managed_landing_inbound_id/managed_source_outbound_id）作 **opaque payload** 持久化，repository 不解析。纯代码低推理。

## Contract

- Logical input/output：`RelayLink` → `RelayLink`；Responsibility：Insert relay link。
- Direct callee：none；Direct caller：service（不实现）。
- Error/debug：事件 `RELAY_REPO_CREATE`；code `relay.repo_create_failed`。
- Required verification：SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。

## 字段契约（PM freeze；PM11 owned 新 schema）

实体 `internal/controller/relay`（package `relay`）：

```go
type RelayLink struct {
    ID            string
    SourceNodeID  string
    LandingNodeID string
    Payload       []byte    // opaque JSON：source_inbound_ids/managed_landing_inbound_id/managed_source_outbound_id
    CreatedAt     time.Time
    UpdatedAt     time.Time
}
```

表 `relay_links`（`migrations/controller/relay`，version `3007`，name `create_relay_links`）：

```sql
CREATE TABLE relay_links (
    id              TEXT PRIMARY KEY,
    source_node_id  TEXT NOT NULL,
    landing_node_id TEXT NOT NULL,
    payload         BLOB NOT NULL CHECK (length(payload) > 0),
    created_at      TEXT NOT NULL,
    updated_at      TEXT NOT NULL
)
```

（spec 关键索引 `(source_node_id, landing_node_id, id)`：id PK 已保证唯一；该索引为查询优化，本最小切片不加额外 UNIQUE 约束。）

## Create 语义（PM freeze，参照 TemplateRepo.Create）

- `INSERT INTO relay_links (id, source_node_id, landing_node_id, payload, created_at, updated_at) VALUES (?,?,?,?,?,?) ON CONFLICT(id) DO NOTHING`，单次 `WithTx`。
- `now := time.Now().UTC()`；payload 克隆；RowsAffected==0→conflict（id 重复）。
- 校验：ctx==nil/Err、validate（id/source_node_id/landing_node_id 非空无前后空白、payload 非空）、r/db/tx nil-like→unavailable。
- 返回 `RelayLink{ID, SourceNodeID, LandingNodeID, Payload: <克隆>, CreatedAt: now, UpdatedAt: now}`。
- 诊断 op/event/phase/relay_id（opaque，不输出 payload）。

## 主要代码路径（新建，PM11 owned）

- `internal/controller/relay/doc.go` + `types.go` — RelayLink 实体（包注释：PM11 encrypted relay boundary）
- `internal/controller/store/relay/repository.go` — Repository/NewRepository/Create
- `internal/controller/store/relay/repository_test.go` — 真实 SQLite 临时库测试
- `migrations/controller/relay/migrations.go` — Definitions()，version 3007
- `migrations/controller/relay/migrations_test.go` — 最小 migration 证明

## 必须参照模板（main 上已合入）

- `internal/controller/store/credentials/repository.go`（Create 主模板）
- `internal/controller/store/templates/repository.go`（C01-F40，opaque payload 同模式，已交付 PR #227）
- `migrations/controller/credentials/migrations.go`（Definitions 范式）
- `internal/controller/store/credentials/repository_test.go`（测试范式）

## 测试要求（最小集，真实 SQLite 临时库）

- Create 一条 → 重开库后读回字段/payload/时间戳一致
- 同 id 二次 → Conflict
- invalid（空 id/source/landing、空 payload）→ invalid
- nil ctx → invalid；nil/typed-nil tx → unavailable
- 事务失败（begin/callback/commit）不落库

## 边界

- 只新建 PM11 owned paths（relay domain/store/migration）。**不改任何现有文件**，不注册 PM00 composition。
- Payload opaque，不解析 relay 配置（留 service）。
- PR base 为 `main`（PM11 独立 PM）。**只提交不合并**，等 Codex。
- 不实现 Get/Update/List/Delete（后续切片）；不 commit/push 由 PM 处理。
