任务：C01-F24 — `DraftRepo.GetRevision(ctx, revisionID)`（stacked on C01-F23）
Worker：Zcode subagent（GLM）／PM：Zcode（PM17）
代码分支：`zcode/pm17-c01-f24-draft-repo-get-revision`（基于 `zcode/pm17-c01-f23-draft-repo-create-revision`，stacked）。本任务文件在 `zcode/docs-mirror`。

## 目标

在 store/drafts 包追加 `GetRevision`（按 revision_id 纯读）。镜像 `C01-F07 NodeRepo.Get`（`internal/controller/store/nodes/get.go`）与已落地的 `C01-F12 ClientRepo.Get`。**纯追加：不改 GetOrCreate/Save/CreateRevision，只新增 GetRevision 方法与其测试。**

## Contract

- 输入 `revision_id` → 输出 `NodeRevision`；职责：读取 Revision。
- 错误/事件：`REVISION_REPO_GET` / `drafts.revision_repo_get_failed`；not-found → `CodeNotFound`。
- 验证：SQLite 临时库测试；not-found、重开库后读取一致、timestamp 解析。
- callee none；caller C10-F07/C10-F09/C19-F08（不实现）。

## 实现要点（PM freeze）

- `internal/controller/store/drafts/repository.go` 追加：
  - 常量 `EventRevisionRepoGet = "REVISION_REPO_GET"`、`CodeRevisionRepoGetFailed = "drafts.revision_repo_get_failed"`、`operationRevisionGet`、`selectRevisionGetSQL`（`SELECT revision_id, node_id, revision_number, payload, created_at FROM node_revisions WHERE revision_id = ?`）。
  - `func (r *Repository) GetRevision(ctx, revisionID string) (draft.Revision, error)`：对齐 nodes/get.go + client Get：
    - 校验：ctx==nil→invalid；ctx.Err()→failed；`!validDraftText(revisionID)`→invalid；r/db nil→unavailable
    - `r.db.QueryRowContext(ctx, selectRevisionGetSQL, revisionID).Scan(...)`；`sql.ErrNoRows`→notFound；其他 scan 错→failed(getQueryFailurePhase：contextCanceled/DeadlineExceeded→"context"，否则"query")
    - 解析 created_at（RFC3339Nano→UTC）；解析失败→failed("parse_created_at")
    - **不走 WithTx**（纯读）；诊断 op/event/phase/revision_id（opaque，不输出 payload）
- `repository_test.go` 追加 GetRevision 测试：CreateRevision 后 GetRevision 一致、重开库后一致、not-found、invalid revision_id、nil ctx、nil db。复用现有 helper。

## 边界

- 只追加 `store/drafts/repository.go`（GetRevision 段）+ `repository_test.go`。**不改** GetOrCreate/Save/CreateRevision/migration/types。
- 诊断 helper 用 `*RevisionGet*` 命名段避开 CreateRevision 的 `*RevisionCreate*` 与 GetOrCreate/Save。
- stacked：PR base 为 `zcode/pm17-c01-f23-draft-repo-create-revision`（合并顺序 #197→#201→#209→本 PR）。
- 不实现 ListRevisions/SetAppliedRevision；不注册 composition；不 commit/push 由 PM 处理。
