# C00-F02 — OpenControllerDB

> **Closed task evidence; not current.** Task-era startup, Role/Session, status, next-step and merge instructions below are inactive. Confirm retained implementation contracts against PM00 current, active catalog and code; PR #51 is historical evidence.

- 任务：由 PM00 直接实现 `OpenControllerDB(ctx, cfg)`，不创建正式 Worker或实现 Subagent。
- Function ID：C00-F02（3 points）。
- GitHub：PM tracking [#17](https://github.com/wcyws/xui/issues/17)，任务 issue [#50](https://github.com/wcyws/xui/issues/50)，Ready PR [#51](https://github.com/wcyws/xui/pull/51)。
- 输入/输出：有效进程 `context.Context`、最小 PM-owned `ControllerConfig`；成功返回 `*sql.DB`。
- 调用边：只调用已合入的 `core.NewHealthChecker(db).Health(ctx)`。
- 主要路径：`internal/controller/app/**`；本文件只记录 PM 任务、验证与交接。
- 错误/调试契约：`APP_DB_OPEN` / `DB_OPEN_FAILED`，保留失败 phase、配置 context 和底层 cause。
- 完成证明：临时文件成功打开，由 Health 精确观察 WAL/正数 busy timeout；配置、路径、只读、Health 失败均释放新 DB；取消 context 不遗留资源；重开持久化；最小调用方集成；fixed-diff Standards/Spec 双轴评审；fresh focused ×100、race、vet、full。
- 不在本任务：migration、C00-F03、C01-F02、领域 repository/schema、Node、HTTP/UI、`go.mod`/`go.sum`。

## Ready PR evidence

- 分支：`codex/pm00-c00-f02-open-controller-db`
- 基线：`69594d01d47a711efa55eb49fd04275704d9a221`
- 实现提交：`193fffb`；首轮 Spec finding 修正：`08704bc`。
- 状态：PM 实现和复评完成；non-Draft Ready PR [#51](https://github.com/wcyws/xui/pull/51) 已创建，PM 不自行合并。
- 行为：每个 modernc SQLite 物理连接通过 DSN `_pragma` 获得正数 busy timeout；WAL 配置后调用唯一 `NewHealthChecker(db).Health(ctx)`。任一 config、connect、WAL 或 Health 失败均关闭新 DB。
- 错误：外层稳定 `DB_OPEN_FAILED`，携带 `event=APP_DB_OPEN`、phase、path 与底层 cause；运行中 context 取消/超时与 SQLite cause 同时保留。
- 测试：临时文件成功、replacement connection timeout、无效 config、path、只读 config、只读 Health、pre-open/post-open cancellation、失败 FD 清理、重开持久化、无 migration、外部 caller 集成。
- 评审：首轮 Standards 0 findings；Spec 2 findings，均由 `08704bc` 修正；最终 Standards/Spec 各 0 findings。
- Fresh gate：`gofmt`、固定 diff check、focused ×100、focused race、`go vet ./...`、`go test -count=1 ./...`、允许路径与 `go.mod`/`go.sum` 零差异审计全部通过。
- 交接：调用 `app.OpenControllerDB(ctx, app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: timeout})`；调用方在进程关闭阶段负责关闭成功返回的 `*sql.DB`。
- 技术债：无。C00-F03 与 C01-F02 仍为独立后续任务。
