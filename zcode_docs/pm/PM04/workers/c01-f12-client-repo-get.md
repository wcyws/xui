任务：C01-F12 — `ClientRepo.Get(ctx, clientID)`（stacked on C01-F11）
Worker：Zcode subagent（GLM）／PM：Zcode（PM04）
代码分支：`zcode/pm04-c01-f12-client-repo-get`（基于 `zcode/pm04-c01-f11-client-repo-create`，stacked）。本任务文件在 `zcode/docs-mirror`。

## 目标

在 C01-F11 已落地的 `store/clients` 包上追加只读 `Get`。纯读 by clientID，直接套用已合入 main 的 `C01-F07 NodeRepo.Get`（`internal/controller/store/nodes/get.go`）。**不改 C01-F11 的 Create，只新增 Get 方法与其测试。**

## Contract

- 输入 `client_id` → 输出 `GlobalClient`；职责：读取客户端。
- 错误/事件：`CLIENT_REPO_GET` / `clients.repo_get_failed`；not-found → `CodeNotFound`。
- 验证：SQLite 临时库测试；not-found、重开库后读取一致、timestamp 解析。
- callee none；caller C09-F02/C09-F11（不实现）。

## 实现要点

- `internal/controller/store/clients/repository.go` 追加：
  - 常量 `EventClientRepoGet = "CLIENT_REPO_GET"`、`CodeClientRepoGetFailed = "clients.repo_get_failed"`、`operationGet`、`selectClientGetSQL`（`SELECT id,vless_id,name,created_at,updated_at FROM global_clients WHERE id=?`）。
  - `func (r *Repository) Get(ctx, clientID string) (client.Client, error)`：校验 ctx/validate(clientID 非空无前后空白)/r.db nil；单次 `r.db.QueryRowContext` 不走 WithTx；`sql.ErrNoRows`→notFound；解析 RFC3339Nano→UTC；诊断 op/event/phase/client_id（opaque）。
- `repository_test.go` 追加 Get 测试：Create 后 Get 一致、重开后 Get、not-found、invalid clientID、nil ctx、nil db。复用现有 `openClientDB`/`assertCode`/`assertPhase` helper。

## 边界

- 只改 `store/clients/repository.go`（追加）与 `repository_test.go`（追加）。**不改** C01-F11 的 Create/migration/types、不改任何其他文件。
- stacked：PR base 为 `zcode/pm04-c01-f11-client-repo-create`。
- 不实现 List/Update/Delete；不注册 composition；不 commit/push 由 PM 处理。
