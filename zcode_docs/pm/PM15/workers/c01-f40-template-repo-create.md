任务：C01-F40 — `TemplateRepo.Create(ctx, template)`（PM15 repository 起步，从 main 切独立 PM）
Worker：Zcode subagent（GLM）／PM：Zcode（PM15）
代码分支：`zcode/pm15-c01-f40-template-repo-create`（从 `main` 切，PM15 路径独立于 clients/drafts）。本任务文件在 `zcode/docs-mirror`。

## 目标

PM15 未开垦区首个切片：Template repository `Create`。模式对齐已交付的 `C01-F11 ClientRepo.Create` 与 `C01-F57 CredentialRepo.Create`。Template 配置块（client_set/inbound/outbound/transport/security/full_node/relay_preset）作 **opaque payload** 持久化（参照 DraftRepo.Payload），repository 不解析。**纯代码低推理。**

## Contract（来自 03_FUNCTION_CONTRACT_CATALOG.md 与 catalog）

- Logical input/output：`Template` → `Template`；Responsibility：Insert template。
- Direct callee：none；Direct caller：`C08-F01` CreateTemplate（不实现）。
- Error/debug：事件 `TEMPLATE_REPO_CREATE`；code `templates.repo_create_failed`。
- Required verification：SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。
- Forbidden：不改跨模块接口/共享 DTO/他人 schema/API 路由/错误码/调用图；遇此停止上报。

## 字段契约（PM freeze；PM15 owned 新 schema）

实体 `internal/controller/templates`（package `templates`）：

```go
type Template struct {
    ID        string
    Name      string
    Payload   []byte    // opaque JSON：client_set/inbound/outbound/transport/security/full_node/relay_preset
    CreatedAt time.Time // repository 拥有，caller 不可信
    UpdatedAt time.Time // repository 拥有，caller 不可信
}
```

表 `templates`（`migrations/controller/templates`，version `3006`，name `create_templates`；避开 credentials2001/nodes2002/clients3001/drafts3002-3004）：

```sql
CREATE TABLE templates (
    id         TEXT PRIMARY KEY,
    name       TEXT NOT NULL,
    payload    BLOB NOT NULL CHECK (length(payload) > 0),
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
)
```

## Create 语义（PM freeze，参照 ClientRepo.Create）

- `INSERT INTO templates (id, name, payload, created_at, updated_at) VALUES (?,?,?,?,?) ON CONFLICT(id) DO NOTHING`，单次 `WithTx`。
- `now := time.Now().UTC()` 一次性捕获，用于 created_at/updated_at；caller 时间戳不可信。
- payload 克隆（`append([]byte(nil), ...)`）。
- `RowsAffected==0` → errTemplateConflict（CodeConflict，id 重复）。
- 校验：ctx==nil/Err、validate（id/name 非空无前后空白、payload 非空）、r/db/tx nil-like→unavailable。
- 返回 `Template{ID, Name, Payload: <克隆>, CreatedAt: now, UpdatedAt: now}`。
- 诊断 op/event/phase/template_id（opaque，不输出 payload）。

## 主要代码路径（新建，PM15 owned）

- `internal/controller/templates/doc.go` + `types.go` — Template 实体（包注释：PM15 template/export 边界）
- `internal/controller/store/templates/repository.go` — Repository/NewRepository/Create
- `internal/controller/store/templates/repository_test.go` — 真实 SQLite 临时库测试
- `migrations/controller/templates/migrations.go` — Definitions()，version 3006
- `migrations/controller/templates/migrations_test.go` — 最小 migration 证明

## 必须参照模板（main 上已合入）

- `internal/controller/store/credentials/repository.go`（C01-F57 Create 主模板）
- `internal/controller/store/nodes/repository.go`（C01-F06 较新变体）
- `internal/controller/nodes/types.go`（domain entity 范式）
- `migrations/controller/credentials/migrations.go`（Definitions 范式）
- `internal/controller/store/credentials/repository_test.go`（真实 SQLite 临时库测试范式）

## 测试要求（最小集，真实 SQLite 临时库）

- Create 一条 → 重开库后读回字段/payload/时间戳一致
- 同 id 二次 → Conflict（RowsAffected==0）
- invalid（空 id/name、前后空白、空 payload）→ invalid
- nil ctx → invalid；nil/typed-nil tx → unavailable
- 事务失败（begin/callback/commit）不落库

## 边界

- 只新建 PM15 owned paths（templates domain/store/migration）。**不改任何现有文件**，不注册 PM00 composition。
- Template payload 为 opaque，不解析配置块（结构化字段留 service/template-engine 后续）。
- PR base 为 `main`（PM15 独立 PM，从 main 切）。**只提交不合并**，等 Codex。
- 不实现 Get/List/Delete（后续切片）；不 commit/push 由 PM 处理。
