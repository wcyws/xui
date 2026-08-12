任务：C01-F26 — `DraftRepo.SetAppliedRevision(ctx, nodeID, revisionID)`（stacked on C01-F25，PM17 repository 收尾）
Worker：Zcode subagent（GLM）／PM：Zcode（PM17）
代码分支：`zcode/pm17-c01-f26-draft-repo-set-applied-revision`（基于 `zcode/pm17-c01-f25-draft-repo-list-revisions`，stacked）。本任务文件在 `zcode/docs-mirror`。

## 目标

在 store/drafts 包追加 `SetAppliedRevision`（更新 node 的 applied revision 指针），并给 node_drafts 加 `last_applied_revision_id` 列。catalog 裁决 C01-F26 paths 全在 PM17 drafts（owned），物理实现落在 `node_drafts`（per-node PK），不越界。**这是 PM17 repository 层最后一片。**

## Contract

- 输入 `node_id/revision_id` → 输出 `error`；职责：更新中心观察到的应用版本。
- 错误/事件：`REVISION_REPO_SET_APPLIED` / `drafts.revision_set_applied_failed`；node_id 无 draft→`CodeNotFound`（UPDATE RowsAffected==0）。
- 验证：SQLite 临时库测试；not-found、重开库后持久化、事务。
- callee none；caller C19-F06（不实现）。**不校验 revisionID 是否属于该 node**（callee none，留给 service C10）。

## 字段/schema 变更（PM freeze；PM17 owned node_drafts）

- migration `3004` name `add_node_drafts_last_applied_revision`：`ALTER TABLE node_drafts ADD COLUMN last_applied_revision_id TEXT`（可空，初始 NULL）。
- `Draft` 实体追加 `LastAppliedRevisionID string`（空字符串=未设置；读 DB NULL→空串）。
- `GetOrCreate` 的 SELECT 增加 `last_applied_revision_id` 列：命中时用 `sql.NullString` 读取（Valid=false → 空串），填入返回 Draft；未命中新建行时 `last_applied_revision_id` 保持 NULL（INSERT 不带该列），返回 Draft.LastAppliedRevisionID=""。
- `Save` 不改 `last_applied_revision_id`（Save 只改 payload+updated_at；applied 只由 SetAppliedRevision 管）——Save 的 UPDATE SQL 与现有相同，无需改。

## SetAppliedRevision 语义（PM freeze）

- `UPDATE node_drafts SET last_applied_revision_id = ? WHERE node_id = ?`，单次 `WithTx`，参数 `revisionID, nodeID`。
- `RowsAffected==0` → errSetAppliedNotFound（CodeNotFound，node_id 无 draft）。
- 成功返回 nil。不校验 revisionID 存在性/归属（callee none）。
- 校验：ctx==nil/Err、`!validDraftText(nodeID)` 或 `!validDraftText(revisionID)`→invalid、r/db/tx nil-like→unavailable。
- 诊断 op/event/phase/node_id（opaque，也带 revision_id 作为 opaque context）；helper 用 `*SetApplied*` 命名段避开既有。

## 主要代码路径（追加 + GetOrCreate SELECT 改动 + migration）

- `migrations/controller/drafts/migrations.go`：`Definitions()` 追加 3004 entry（`ALTER TABLE` Up）；不改 3002/3003。
- `migrations/controller/drafts/migrations_test.go`：随 3004 更新数量断言（entries 3、tables 至少含 node_drafts/node_revisions，schema_migrations 3 行含 3004）。
- `internal/controller/drafts/types.go`：Draft 追加 `LastAppliedRevisionID string`。
- `internal/controller/store/drafts/repository.go`：
  - 改 `selectDraftSQL` 加 `last_applied_revision_id` 列；GetOrCreate 命中分支用 `sql.NullString` 扫描并填入 Draft（注释说明 NULL→空串）。
  - 追加 SetAppliedRevision（常量 `EventRevisionRepoSetApplied = "REVISION_REPO_SET_APPLIED"`、`CodeRevisionRepoSetAppliedFailed = "drafts.revision_set_applied_failed"`、`operationSetApplied`、`updateDraftAppliedSQL`、方法 + 诊断 helper）。
- `internal/controller/store/drafts/repository_test.go`：
  - 现有 GetOrCreate 测试若断言完整 Draft 结构，按新字段更新（新字段初始空串）。
  - 追加 SetAppliedRevision 测试：GetOrCreate→SetAppliedRevision→ reopen → GetOrCreate 命中读回 LastAppliedRevisionID 一致；不存在 node_id→NotFound；invalid；nil ctx/dep；事务失败不改既有 applied。
  - 验证 GetOrCreate 新建行的 LastAppliedRevisionID 为空串。

## 必须参照模板

- `internal/controller/store/clients/repository.go` 的 Update（SELECT created_at + UPDATE + RowsAffected==0→NotFound 模式）与 C01-F22 Save（UPDATE 单步）。
- `internal/controller/store/drafts/repository.go` 现有 GetOrCreate（要改其 SELECT）。

## 边界

- 改动文件：`migrations/controller/drafts/{migrations,migrations_test}.go`、`drafts/types.go`、`store/drafts/repository.go`、`store/drafts/repository_test.go`。**不改** Save/CreateRevision/GetRevision/ListRevisions 的核心逻辑（Save 的 UPDATE SQL 不动；只 GetOrCreate 的 SELECT 加列）。
- stacked：PR base 为 `zcode/pm17-c01-f25-draft-repo-list-revisions`（合并顺序 #197→#201→#209→#211→#213→本 PR）。
- 不校验 revisionID 归属（技术债，留 service）；不注册 composition；不 commit/push 由 PM 处理。

## 完成意义

本切片后 PM17 repository 层（GetOrCreate/Save/CreateRevision/GetRevision/ListRevisions/SetAppliedRevision）全部交付（6 片 stacked chain），等 Codex 按链序审核合并。
