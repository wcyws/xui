任务：C01-F21 — `DraftRepo.GetOrCreate(ctx, nodeID)`
Worker：Zcode subagent（GLM）
PM：Zcode（PM17，第二条并行链，与 PM04 路径隔离）
分支：`zcode/pm17-c01-f21-draft-repo-get-or-create`（代码）；本任务文件在 `zcode/docs-mirror`。

## 目标

实现 PM17 Draft/Revision 持久化的第一个切片：`DraftRepo.GetOrCreate`。PM17 README 明确“Draft/Revision Repository 和基础 patch/replace 可以先实现……不需要把整个 Workspace 视为被 Compiler 阻塞”，故本切片门禁仅依赖 PM00 store core（已就绪），不依赖 PM06 compiler。模式参照已合入的 `C01-F06 NodeRepo.Create`（事务内多步 SQL）与 `C01-F57 CredentialRepo.Create`。**低推理 repository 模式。**

## 包含的 Function IDs

- `C01-F21` DraftRepo.GetOrCreate(ctx, nodeID) — repository / 2 点

## Contract（来自 03_FUNCTION_CONTRACT_CATALOG.md 与 catalog）

- Logical input：`node_id`；Logical output：`NodeDraft`
- Responsibility：读取或创建 Draft。
- Direct callee：none；Direct caller：`C10-F01` GetOrCreateDraft / `C10-F02` PatchDraft（本切片不实现）。
- Error/debug：事件 `DRAFT_REPO_GET_OR_CREATE`；code `drafts.repo_get_or_create_failed`。
- Required verification：SQLite 临时库测试；事务、唯一约束、not-found、重开库后持久化。
- Forbidden：不改跨模块接口/共享 DTO/他人 schema/API 路由/错误码/调用图；遇此停止上报。

## 字段契约（PM freeze；PM17 owned path 内的新 schema）

实体 `internal/controller/drafts` Draft（package `drafts`）：

```go
type Draft struct {
    NodeID    string    // 每个 Node 一个 Draft，node_id 即主键
    Payload   []byte    // opaque JSON 草稿内容；GetOrCreate 新建时为 []byte("{}")
    CreatedAt time.Time // repository 拥有，caller 不可信
    UpdatedAt time.Time // repository 拥有，caller 不可信
}
```

表 `node_drafts`（`migrations/controller/drafts`）：

```sql
CREATE TABLE node_drafts (
    node_id    TEXT PRIMARY KEY,
    payload    BLOB NOT NULL CHECK (length(payload) > 0),
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
)
```

## GetOrCreate 语义（PM freeze）

单次 `WithTx` callback 内：
1. `SELECT node_id, payload, created_at, updated_at FROM node_drafts WHERE node_id = ?`
2. 若 `sql.ErrNoRows` 之外错误 → failed/query。
3. 若找到 → 解析时间戳（RFC3339Nano → UTC）填入返回 Draft，**不新建**，callback 成功返回。
4. 若 not found → `INSERT node_drafts (node_id, payload, created_at, updated_at) VALUES (?,?,?,?)`，payload 用 `[]byte("{}")`，时间戳用 callback 前一次性捕获的 `now`（UTC, RFC3339Nano）；`RowsAffected==0` 归 conflict（并发同 node_id 插入）；成功则返回新建 Draft。
- 不校验 node_id 是否存在于 `nodes` 表（外键/存在性校验留给 schema 或 service C10-F01，本切片 callee 为 none）。
- 诊断只带 opaque `node_id`，不复制 payload 内容到日志。

## 主要代码路径（新增，PM17 owned）

- `internal/controller/drafts/doc.go` + `types.go` — Draft 实体（包注释：PM17 draft/revision 边界）
- `internal/controller/store/drafts/repository.go` — Repository / NewRepository / GetOrCreate
- `internal/controller/store/drafts/repository_test.go` — 真实 SQLite 临时库测试
- `migrations/controller/drafts/migrations.go` — Definitions()，version `3002`（避开 clients 3001），name `create_node_drafts`
- `migrations/controller/drafts/migrations_test.go` — 最小 migration 证明

## 必须参照的模板

- `internal/controller/store/nodes/repository.go`（事务内多步 SQL 的较新模板：QueryRow + Exec）
- `internal/controller/store/credentials/repository.go`（实体/诊断/migration 风格基线）
- `internal/controller/nodes/types.go`（domain entity 极简范式）
- `migrations/controller/credentials/migrations.go`（Definitions 范式）
- `internal/controller/store/credentials/repository_test.go`（真实 SQLite 临时库测试范式）

## 需要保持的错误/日志行为

- `WithTx` 恰好一次；校验顺序同 credentials/nodes：ctx(nil/Err) → entity(validate node_id 非空且无前后空白) → dependencies(r/db/tx nil-like)。
- diagnostic 走 `internal/contracts/errors`：`CodeInvalid`/`CodeUnavailable`/`CodeConflict`/`drafts.repo_get_or_create_failed`，带 op/event/phase/node_id。
- 时间戳一次性 UTC、RFC3339Nano；读取时解析回 UTC。
- 包注释：store 包“PM17 draft/revision 持久化 seam”，不要抄 credentials/nodes 文案。
- `Payload` 为 opaque 字节，不要在日志/错误里输出其内容。

## 完成后如何证明行为（最小测试集，真实 SQLite 临时库）

- GetOrCreate 新 node_id → 返回 Payload=`{}`、时间戳为新生成 UTC；重开库后该行存在且字段一致。
- GetOrCreate 同 node_id 二次 → 返回**首次**的 Draft（同时间戳），不新建、不改时间戳。
- not-found → 落库新行；事务失败（begin/callback/commit）不落库。
- 无效 node_id（空/前后空白）→ invalid 且 WithTx 未调用；nil ctx → invalid；nil/typed-nil dep → unavailable。
- 不做 Save/CreateRevision/GetRevision/ListRevisions/REST（后续切片）。

## 修改链路、调用关系与数据流闭环

Caller(C10-F01/F02,未实现) → DraftRepo.GetOrCreate → WithTx(单次：SELECT 命中返回 / 未命中 INSERT 默认) → 返回 NodeDraft。本切片无 callee，不接 service/router。

## GitHub

- PM tracking：PM17 暂无 tracking issue（Zcode 首次开 PM17，本切片开 worker issue + 视需要开 PM17 tracking）
- Worker issue：`[PM17][C01-F21] Implement DraftRepo.GetOrCreate`
- PR：`zcode/pm17-c01-f21-draft-repo-get-or-create` → main（**只提交，不合并**，等 Codex）

## 允许的临时变通和后续技术债

- `payload` 初始 `[]byte("{}")` 是中性最小默认，业务默认 Draft 由 service C10-F01 生成/覆盖；本切片不引入业务字段。
- migration version `3002` 待 PM00 composition 确认；编号冲突则停止上报。

## 不在本任务处理

- C01-F22 Save / F23 CreateRevision / F24 GetRevision / F25 ListRevisions / F26 SetAppliedRevision
- `node_revisions` 表（C01-F23 起）
- C10 service、C02 REST adapter、校验/编译预览（依赖 PM05/PM06）
- node_id 外键校验、router/BuildController composition 注册（PM00 owned）
