任务：C01-F25 — `DraftRepo.ListRevisions(ctx, nodeID)`（stacked on C01-F24）
Worker：Zcode subagent（GLM）／PM：Zcode（PM17）
代码分支：`zcode/pm17-c01-f25-draft-repo-list-revisions`（基于 `zcode/pm17-c01-f24-draft-repo-get-revision`，stacked）。本任务文件在 `zcode/docs-mirror`。

## 目标

在 store/drafts 包追加 `ListRevisions`（列某 node 的全部 revision）。镜像 `C01-F10 NodeRepo.List` 与 `C01-F15 ClientRepo.List`，加 `WHERE node_id = ?` 与 `ORDER BY revision_number ASC`。**纯追加：不改 GetOrCreate/Save/CreateRevision/GetRevision。**

## Contract

- 输入 `node_id` → 输出 `[]NodeRevision`；职责：列出节点 Revision。
- 错误/事件：`REVISION_REPO_LIST` / `drafts.revision_repo_list_failed`。
- 验证：SQLite 临时库测试；空集合、确定性排序（revision_number 升序）、重开库后一致。
- callee none；caller C10-F11（不实现）。

## 实现要点（PM freeze）

- `internal/controller/store/drafts/repository.go` 追加：
  - 常量 `EventRevisionRepoList = "REVISION_REPO_LIST"`、`CodeRevisionRepoListFailed = "drafts.revision_repo_list_failed"`、`operationRevisionList`、`selectRevisionListSQL`（`SELECT revision_id, node_id, revision_number, payload, created_at FROM node_revisions WHERE node_id = ? ORDER BY revision_number ASC`）。
  - `func (r *Repository) ListRevisions(ctx, nodeID string) ([]draft.Revision, error)`：对齐 client List（C01-F15）+ nodes list：
    - 校验：ctx==nil→invalid；ctx.Err()→failed；`!validDraftText(nodeID)`→invalid；r/db nil→unavailable
    - `r.db.QueryContext(ctx, selectRevisionListSQL, nodeID)`；rows err→failed(listQueryFailurePhase)
    - `items := make([]draft.Revision, 0)`（**非 nil 空切片**）；逐行 Scan + 解析 created_at（RFC3339Nano→UTC）
    - **不走 WithTx**（纯读）；返回 items
  - 诊断 helper 用 `*RevisionList*` 命名段避开 CreateRevision/GetRevision/GetOrCreate/Save。
- `repository_test.go` 追加 ListRevisions 测试：无 revision→`[]Revision{}` 非 nil len 0；CreateRevision 多条（不同 revision_number，可能跨 node_id）→ ListRevisions(nodeID) 只返回该 node 的、按 revision_number 升序；重开库后一致；nil ctx→invalid；nil db→unavailable。复用现有 helper。

## 边界

- 只追加 `store/drafts/repository.go`（ListRevisions 段）+ `repository_test.go`。**不改** GetOrCreate/Save/CreateRevision/GetRevision/migration/types。
- stacked：PR base 为 `zcode/pm17-c01-f24-draft-repo-get-revision`（合并顺序 #197→#201→#209→#211→本 PR）。
- 不实现 SetAppliedRevision；不注册 composition；不 commit/push 由 PM 处理。
