# C00-F02 correction — per-connection SQLite foreign keys

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step, Zcode and workaround instructions below are inactive. Confirm any retained implementation contract against the PM README, active catalog and current code.

- 任务：对既有 `OpenControllerDB(ctx, cfg)` 做最小 production connection-policy correction。
- Function ID：C00-F02（既有 Function 的纠偏，不新增 Function/points）。
- GitHub：PM tracking [#17](https://github.com/wcyws/xui/issues/17)，correction issue [#130](https://github.com/wcyws/xui/issues/130)。
- 分支：`codex/pm00-c00-f02-foreign-keys`；Worker 启动基线 `origin/main@4f4b3fe0f01c9851ef0cd7ddef7984cfdd4390a7`，PM 集成后 Ready 基线更新为 `origin/main@6e4253f8f6f61d7155c39f24be2a7916d20391da`。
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
- PM 启动时在 `origin/main@4f4b3fe0f01c9851ef0cd7ddef7984cfdd4390a7` 上核验上述显式分支与 framework rules；Worker 完成后又核验 main 的 PR #132/#133 前进，并将集成分支 rebase 到 `origin/main@6e4253f8f6f61d7155c39f24be2a7916d20391da`。
- Worker 完成后停止，不建相邻任务；PM 对固定 head 做 Standards/Spec review、必要返修路由和最小 fresh 验证，再维护 README/Issue/PR；PM 不 merge。

## Worker 状态

- 状态：完成并由 PM 集成、复审；Ready PR [#134](https://github.com/wcyws/xui/pull/134) 已创建，不 merge、不启动相邻任务。
- Worker task/thread：`019fee8a-4894-7ca3-b77a-c606d51f5822`；PM source task/thread：`019fee87-2fbb-7f22-8f85-7ac00e2693e5`；模型：`gpt-5.6-luna / max`。
- 启动核验：Linux user `root`，`HOME=/root`，`CODEX_HOME=/root/.codex`；完全访问、approval `never`；真实 cwd/worktree `/root/.codex/worktrees/d703/xui`；声明分支 `codex/pm00-c00-f02-foreign-keys`，实际 checkout 为 detached HEAD（`git status --short --branch` 为 `## HEAD (no branch)`）；HEAD `e04bf6c0d215b409bd8fa595a2054cdb51545d85`；remote `https://github.com/wcyws/xui.git`；merge-base `origin/main`=`4f4b3fe0f01c9851ef0cd7ddef7984cfdd4390a7`。
- red 提交：`583bc8a157ce9d4fd26018ed988b178e150deb58`（`test(app): cover per-connection foreign keys`），仅新增 `internal/controller/app/database_test.go` focused test。命令 `gofmt -w internal/controller/app/database_test.go && go test ./internal/controller/app -run '^TestOpenControllerDB_EnablesForeignKeysPerConnectionAndAfterReopen$' -count=1`；结果按预期失败：首个 production `*sql.Conn` 的 `PRAGMA foreign_keys` 为 `0`，期望 `1`。
- green 提交：`1b753856a99f65d6e12a41fa02c2c6c809c9dc8e`（`fix(app): enable sqlite foreign keys per connection`）；`sqliteDSN` 保留精确正数 `busy_timeout` `_pragma`，追加 production `_pragma=foreign_keys=ON`，由 modernc driver 在每次 physical connection open 时应用。未使用一次性 `db.Exec`、migration callback 或 test-only policy。
- 变更链路/调用关系/数据流：`OpenControllerDB` 校验 ctx/path/timeout → `sql.Open("sqlite", sqliteDSN(...))` → modernc 对每个 pooled physical connection 应用 `busy_timeout` 与 `foreign_keys=ON` → 既有单连接 `PRAGMA journal_mode = WAL` 配置并关闭该连接 → 唯一 `core.NewHealthChecker(db).Health(ctx)` 通过保留 WAL、busy timeout、read/write/rollback probe → 返回 caller-owned `*sql.DB`；focused test 直接同时持有两个 `*sql.Conn` 查询 `PRAGMA foreign_keys=1`，关闭后经同一 `OpenControllerDB` reopen 并重复验证。
- green 验证：`go test ./internal/controller/app -run '^TestOpenControllerDB_EnablesForeignKeysPerConnectionAndAfterReopen$' -count=1` → `ok`；`go test ./internal/controller/app -run '^TestOpenControllerDB_' -count=1` → `ok`（WAL、replacement busy timeout、Health、failure cleanup/phase/cause、APP_DB_OPEN、reopen focused regression）；`git diff --check` → 通过；允许路径仅本任务 `database.go`、`database_test.go`、本 Worker note；最终 docs-only handoff commit 后以 `git rev-parse HEAD` 作为固定 head。
- 保持语义与排除范围：保留 WAL、每连接精确正数 busy_timeout、唯一 Health 调用、失败关闭新 DB、caller-owned 成功 DB、`APP_DB_OPEN`/`DB_OPEN_FAILED` phase/context/cause；未修改 PM00 README、C01-F06、Node/migration/repository、C00-F03、Health 新语义、generic DSN redesign、依赖、安全、coverage、governance 或其他 Function。
- Issue handoff：[#130 comment](https://github.com/wcyws/xui/issues/130#issuecomment-5248211994)，regex correction comment [#130 follow-up](https://github.com/wcyws/xui/issues/130#issuecomment-5248213568)。
- PR：Ready [#134](https://github.com/wcyws/xui/pull/134)；由 PM 创建并维护，PM/Worker 均不 merge。
