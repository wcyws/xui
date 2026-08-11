# C00-F02 correction — per-connection SQLite foreign keys

- 任务：对既有 `OpenControllerDB(ctx, cfg)` 做最小 production connection-policy correction。
- Function ID：C00-F02（既有 Function 的纠偏，不新增 Function/points）。
- GitHub：PM tracking [#17](https://github.com/wcyws/xui/issues/17)，correction issue [#130](https://github.com/wcyws/xui/issues/130)。
- 分支：`codex/pm00-c00-f02-foreign-keys`，基线 `origin/main@4f4b3fe0f01c9851ef0cd7ddef7984cfdd4390a7`（包含 framework PR #131）。
- 输入/输出与调用接口：保持现有 `OpenControllerDB(context.Context, ControllerConfig) (*sql.DB, error)`；成功 DB 仍由 caller 关闭。
- 主要代码路径：`internal/controller/app/database.go` 与最小直接测试；Worker 只维护本任务文件，不改 PM00 README 或其他 Role 文档。
- 必须保持：WAL、每个 physical connection 的精确正数 `busy_timeout`、唯一 `core.NewHealthChecker(db).Health(ctx)`、失败时关闭新 DB、`APP_DB_OPEN` / `DB_OPEN_FAILED` 的 phase/context/cause 语义。
- 最小实现：production modernc SQLite DSN 对每个 pooled physical connection 同时启用 `foreign_keys=ON`；不得用一次性 `db.Exec(PRAGMA foreign_keys=ON)`、migration callback、migration-only/test-only DSN 或 test helper 冒充 production policy。
- test-first 证明：先提交/保留可观察的 focused failing test，再实现；分别 acquire 至少两个同时持有的 `*sql.Conn`，每个直接查询 `PRAGMA foreign_keys` 均为 `1`；关闭 DB 后通过同一 production `OpenControllerDB` reopen，再查询仍为 `1`。
- 最小回归：只运行直接覆盖上述行为及既有 WAL、busy timeout、Health/failure cleanup/error 语义的 focused tests；不扩张覆盖率或 broad governance。
- 下游 blocker：本 correction 合并前 C01-F06 必须保持 blocked；本任务不得实现、修改或启动 C01-F06。
- 不在本任务：Node entity/migration/repository、C00-F03 migration composition、C01-F61/C04-F03、Health 新语义、generic DSN redesign、依赖更新、安全专项、coverage、其他 Function。

## Session 与交接

- PM task：`019fee87-2fbb-7f22-8f85-7ac00e2693e5`（gpt-5.6-sol / medium），worktree `/root/.codex/worktrees/06ff/xui`；Linux root、`HOME=/root`、`CODEX_HOME=/root/.codex`、完全访问已核验，未混用其他用户 Codex 凭据。
- PM 已在最新 `origin/main@4f4b3fe0f01c9851ef0cd7ddef7984cfdd4390a7` 上核验上述显式分支与 framework rules。正式 Worker 从该 branch 创建独立 Codex worktree task，启动后在此记录真实 task/thread、worktree、commit、测试与 handoff。
- Worker 完成后停止，不建相邻任务；PM 对固定 head 做 Standards/Spec review、必要返修路由和最小 fresh 验证，再维护 README/Issue/PR；PM 不 merge。

## Worker 状态

- 状态：等待正式 Worker task 创建。
- Worker task/thread：待填。
- Worker worktree：待填。
- 提交与验证：待填。
- PR：待填。
