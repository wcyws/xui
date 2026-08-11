任务：C01-F13 — `ClientRepo.Update(ctx, client)`（stacked on C01-F12）
Worker：Zcode subagent（GLM）／PM：Zcode（PM04）
代码分支：`zcode/pm04-c01-f13-client-repo-update`（基于 `zcode/pm04-c01-f12-client-repo-get`，stacked）。本任务文件在 `zcode/docs-mirror`。

## 目标

在 store/clients 包追加 `Update`（更新客户端身份：vless_id + name）。镜像 `C01-F59 CredentialRepo.Update`（事务内 SELECT created_at + UPDATE）。**纯追加，不改 Create/Get。**

## Contract

- 输入/输出 `GlobalClient`；职责：更新客户端身份。
- 错误/事件：`CLIENT_REPO_UPDATE` / `clients.repo_update_failed`；id 不存在→`CodeNotFound`；vless_id UNIQUE 冲突→归类 failed（参照 Create 的 vless 冲突处理，不新增 code）。
- 验证：SQLite 临时库测试；not-found、唯一约束、重开库后持久化、事务。
- callee none；caller C09-F02（不实现）。

## Update 语义（PM freeze）

- 事务内（单次 WithTx）：先 `SELECT created_at FROM global_clients WHERE id = ?` → `sql.ErrNoRows`→NotFound（id 不存在）；再 `UPDATE global_clients SET vless_id = ?, name = ?, updated_at = ? WHERE id = ?`。
- mutable 字段：`vless_id`、`name`（"更新身份"）；`updated_at = now`（一次性 UTC, RFC3339Nano）；**不改 created_at**（返回时用 SELECT 取到的原值）。
- UPDATE `RowsAffected==0` 理论不会发生（SELECT 已确认存在，单事务）；若发生归 failed。
- vless_id UNIQUE 冲突（UPDATE 改成已占用的 vless_id 触发 SQLite 错误）→ 归 `CodeClientRepoUpdateFailed` / phase `"update"`（与 Create 的 vless 冲突归类一致，不新增 conflict code）。
- 校验：ctx==nil/Err、validateClient（id/vless_id/name 非空无前后空白）、r/db/tx nil-like。
- 返回 `Client{ID: input.ID, VLESSID: input.VLESSID, Name: input.Name, CreatedAt: <SELECT 的原值>, UpdatedAt: now}`。
- 诊断 op/event/phase/client_id（opaque）；helper 用 `*UpdateError` 后缀避开 Create/Get。

## 实现要点

- `internal/controller/store/clients/repository.go` 追加：
  - 常量 `EventClientRepoUpdate`/`CodeClientRepoUpdateFailed`/`operationUpdate`；`selectClientCreatedAtSQL`、`updateClientSQL`。
  - `func (r *Repository) Update(ctx, input client.Client) (client.Client, error)`：参照 credentials/update.go 的“SELECT created_at + UPDATE + RowsAffected + 冲突归类”结构。
- `repository_test.go` 追加 Update 测试：Create 后 Update 改 vless/name→重开库 Get 读回新值、created_at 不变；Update 不存在 id→NotFound；Update 改成已占用 vless→稳定归类；invalid；nil ctx/dep；事务失败。复用现有 helper。

## 边界

- 只追加 `store/clients/repository.go` + `repository_test.go`。**不改** Create/Get/migration/types。
- stacked：PR base 为 `zcode/pm04-c01-f12-client-repo-get`（合并顺序 #195→#199→本 PR）。
- 不实现 Delete/List；不注册 composition；不 commit/push 由 PM 处理。
