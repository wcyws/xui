任务：C01-F23 — `DraftRepo.CreateRevision(ctx, revision)`（stacked on C01-F22，PM17 revision 链起步）
Worker：Zcode subagent（GLM）／PM：Zcode（PM17）
代码分支：`zcode/pm17-c01-f23-draft-repo-create-revision`（基于 `zcode/pm17-c01-f22-draft-repo-save`，stacked）。本任务文件在 `zcode/docs-mirror`。

## 目标

在 store/drafts 包追加 `CreateRevision`（插入不可变 Revision）。镜像 C01-F11 ClientRepo.Create / C01-F57 CredentialRepo.Create（INSERT + ON CONFLICT + UNIQUE 冲突归类）。**纯追加：不改 GetOrCreate/Save，追加 NodeRevision 实体、node_revisions migration、CreateRevision 方法。**

## Contract

- 输入/输出 `NodeRevision`；职责：插入不可变 Revision。
- 错误/事件：`REVISION_REPO_CREATE` / `drafts.revision_repo_create_failed`；revision_id 重复→Conflict；UNIQUE(node_id, revision_number) 冲突→failed/insert（对齐 client vless 归类）。
- 验证：SQLite 临时库测试；事务、唯一约束、not-found（本切片无 not-found，但测 conflict）、重开库后持久化。
- callee none；caller C10-F08（不实现）。

## 字段契约（PM freeze；PM17 owned path 内新 schema）

实体 `internal/controller/drafts` 追加：

```go
// Revision 是 PM17 某 Node Draft 的不可变历史快照。repository 拥有 CreatedAt；
// caller 提供 revision_id、node_id、revision_number 与 opaque payload。
type Revision struct {
    RevisionID     string
    NodeID         string
    RevisionNumber int
    Payload        []byte
    CreatedAt      time.Time
}
```

表 `node_revisions`（`migrations/controller/drafts` 追加 version `3003` name `create_node_revisions`）：

```sql
CREATE TABLE node_revisions (
    revision_id     TEXT PRIMARY KEY,
    node_id         TEXT NOT NULL,
    revision_number INTEGER NOT NULL,
    payload         BLOB NOT NULL CHECK (length(payload) > 0),
    created_at      TEXT NOT NULL,
    UNIQUE (node_id, revision_number)
)
```

## CreateRevision 语义（PM freeze）

- `INSERT INTO node_revisions (revision_id, node_id, revision_number, payload, created_at) VALUES (?,?,?,?,?) ON CONFLICT(revision_id) DO NOTHING`，单次 `WithTx`。
- `now := time.Now().UTC()` 一次性捕获，用于 `created_at`（不可变 revision，无 updated_at）。
- payload 克隆（`append([]byte(nil), ...)`）。
- `RowsAffected==0` → errRevisionConflict（revision_id 重复）。
- UNIQUE(node_id, revision_number) 冲突（SQLite 错误）→ failed/insert（对齐 client vless，不新增 conflict code）。
- 校验：ctx==nil/Err；validate（revision_id 非空无前后空白、node_id 非空无前后空白、revision_number>0、payload 非空）；r/db/tx nil-like。
- 返回 `Revision{RevisionID, NodeID, RevisionNumber, Payload: <克隆>, CreatedAt: now}`。
- 诊断 op/event/phase/revision_id（opaque，不输出 payload）；helper 用 `*RevisionCreateError` 或独立命名段避开 GetOrCreate/Save。

## 主要代码路径（追加，PM17 owned）

- `internal/controller/drafts/types.go` 追加 `Revision`
- `internal/controller/store/drafts/repository.go` 追加 CreateRevision（常量 `EventRevisionRepoCreate = "REVISION_REPO_CREATE"`、`CodeRevisionRepoCreateFailed = "drafts.revision_repo_create_failed"`、`operationRevisionCreate`、`insertRevisionSQL`、方法 + 诊断 helper）
- `internal/controller/store/drafts/repository_test.go` 追加 CreateRevision 测试
- `migrations/controller/drafts/migrations.go` 在 `Definitions()` 追加 version 3003 entry（不改 3002 node_drafts entry）

## 必须参照模板

- `internal/controller/store/clients/repository.go` 的 Create（vless UNIQUE 冲突归类）
- `internal/controller/store/credentials/repository.go` 的 Create（INSERT + ON CONFLICT + RowsAffected 基线）
- `migrations/controller/clients/migrations.go`（Definitions 多 entry 范式——但 drafts 已有 3002，本切片追加 3003）

## 测试要求（最小集，真实 SQLite 临时库）

- CreateRevision 一条 → 重开库后读回字段与 created_at 一致
- 同 revision_id 二次 → Conflict（RowsAffected==0）
- 不同 revision_id、同 (node_id, revision_number) → 稳定 failed/insert（UNIQUE 冲突）
- invalid（空 revision_id/node_id、revision_number<=0、空 payload）→ invalid
- nil ctx/dep；事务失败不落库
- migration 3003 建表证明（migrations_test 或 repository_test 的 openDB 已含 3002+3003）

## 边界

- 只追加 types.go（Revision）+ repository.go（CreateRevision 段）+ repository_test.go + migrations.go（追加 3003 entry，不改 3002）。**不改** GetOrCreate/Save。
- stacked：PR base 为 `zcode/pm17-c01-f22-draft-repo-save`（合并顺序 #197→#201→本 PR）。
- 不实现 GetRevision/ListRevisions/SetAppliedRevision；不注册 composition；不 commit/push 由 PM 处理。
