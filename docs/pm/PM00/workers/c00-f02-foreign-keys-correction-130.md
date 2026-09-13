# C00-F02 correction — per-connection SQLite foreign keys

- 任务：对既有 `OpenControllerDB(ctx, cfg)` 做最小 production connection-policy correction。
- Function ID：C00-F02（既有 Function 的纠偏，不新增 Function/points）。
- GitHub：PM tracking [#17](https://github.com/wcyws/xui/issues/17)，correction issue [#130](https://github.com/wcyws/xui/issues/130)。
- 输入/输出与调用接口：保持现有 `OpenControllerDB(context.Context, ControllerConfig) (*sql.DB, error)`；成功 DB 仍由 caller 关闭。
- 主要代码路径：`internal/controller/app/database.go` 与最小直接测试；Worker 只维护本任务文件，不改 PM00 README 或其他 Role 文档。
- 必须保持：WAL、每个 physical connection 的精确正数 `busy_timeout`、唯一 `core.NewHealthChecker(db).Health(ctx)`、失败时关闭新 DB、`APP_DB_OPEN` / `DB_OPEN_FAILED` 的 phase/context/cause 语义。
- 最小实现：production modernc SQLite DSN 对每个 pooled physical connection 同时启用 `foreign_keys=ON`；不得用一次性 `db.Exec(PRAGMA foreign_keys=ON)`、migration callback、migration-only/test-only DSN 或 test helper 冒充 production policy。
- 最小证明：分别 acquire 至少两个同时持有的 `*sql.Conn`，每个直接查询 `PRAGMA foreign_keys` 均为 `1`；关闭 DB 后通过同一 production `OpenControllerDB` reopen，再查询仍为 `1`。
- 最小回归：只运行直接覆盖上述行为及既有 WAL、busy timeout、Health/failure cleanup/error 语义的 focused tests；不扩张覆盖率或 broad governance。
- 不在本任务：Node entity/migration/repository、C00-F03 migration composition、C01-F61/C04-F03、Health 新语义、generic DSN redesign、依赖更新、安全专项、coverage、其他 Function。
