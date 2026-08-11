任务：C01-F22 — `DraftRepo.Save(ctx, draft)`（stacked on C01-F21）
Worker：Zcode subagent（GLM）／PM：Zcode（PM17）
代码分支：`zcode/pm17-c01-f22-draft-repo-save`（基于 `zcode/pm17-c01-f21-draft-repo-get-or-create`，stacked）。本任务文件在 `zcode/docs-mirror`。

## 目标

在 C01-F21 的 `store/drafts` 包追加 `Save`（保存可变 Draft：更新 payload + updated_at）。**不改 C01-F21 的 GetOrCreate，只新增 Save 方法与其测试。**

## Contract

- 输入/输出 `NodeDraft`；职责：保存可变 Draft。
- 错误/事件：`DRAFT_REPO_SAVE` / `drafts.repo_save_failed`；`node_id` 不存在 → `CodeNotFound`（UPDATE `RowsAffected==0`）。
- 验证：SQLite 临时库测试；not-found、重开库后持久化、事务。
- callee none；caller C10-F02/C10-F03/C10-F09（不实现）。

## Save 语义（PM freeze）

- `UPDATE node_drafts SET payload = ?, updated_at = ? WHERE node_id = ?`，单次 `WithTx`。
- 时间戳 `now := time.Now().UTC()` 一次性捕获，用于 `updated_at`（RFC3339Nano）。**不改 `created_at`**。
- `RowsAffected==0` → NotFound（node_id 不存在；draft 必须先经 GetOrCreate 存在才能 Save）。
- 返回 `Draft{NodeID: input.NodeID, Payload: input.Payload, CreatedAt: input.CreatedAt, UpdatedAt: now}`（CreatedAt 来自 caller 持有的、由 repository 之前生成的值，Save 不改它，DB 的 created_at 也不变，故一致）。
- 校验：ctx==nil/ctx.Err → invalid/context-failed；`!validDraftText(input.NodeID)` 或 `len(input.Payload)==0` → invalid/entity；r/db/tx nil-like → unavailable。
- 诊断：op/event/phase/node_id（opaque，不输出 payload 内容）；诊断 helper 用 `*SaveError` 后缀避开 GetOrCreate 的 `*GetOrCreateError`。

## 实现要点

- `internal/controller/store/drafts/repository.go` 追加：
  - 常量 `EventDraftRepoSave = "DRAFT_REPO_SAVE"`、`CodeDraftRepoSaveFailed = "drafts.repo_save_failed"`、`operationSave = "storedrafts.Repository.Save"`、`updateDraftSQL`。
  - `func (r *Repository) Save(ctx, input draft.Draft) (draft.Draft, error)`：校验 → WithTx 单次 → ExecContext UPDATE → RowsAffected==0→notFound → 返回。
- `repository_test.go` 追加 Save 测试：GetOrCreate 后 Save 改 payload → 重开库后 Get 读到新 payload 与新 updated_at、created_at 不变；Save 不存在 node_id → NotFound；空 payload → invalid；nil ctx/dep。复用现有 helper。

## 边界

- 只改 `store/drafts/repository.go`（追加）与 `repository_test.go`（追加）。**不改** C01-F21 的 GetOrCreate/migration/types。
- stacked：PR base 为 `zcode/pm17-c01-f21-draft-repo-get-or-create`。
- 不实现 CreateRevision/GetRevision/ListRevisions/SetAppliedRevision；不注册 composition；不 commit/push 由 PM 处理。
