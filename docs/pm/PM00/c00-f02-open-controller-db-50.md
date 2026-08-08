# C00-F02 — OpenControllerDB

- 任务：由 PM00 直接实现 `OpenControllerDB(ctx, cfg)`，不创建正式 Worker或实现 Subagent。
- Function ID：C00-F02（3 points）。
- GitHub：PM tracking [#17](https://github.com/wcyws/xui/issues/17)，任务 issue [#50](https://github.com/wcyws/xui/issues/50)。
- 输入/输出：有效进程 `context.Context`、最小 PM-owned `ControllerConfig`；成功返回 `*sql.DB`。
- 调用边：只调用已合入的 `core.NewHealthChecker(db).Health(ctx)`。
- 主要路径：`internal/controller/app/**`；本文件只记录 PM 任务、验证与交接。
- 错误/调试契约：`APP_DB_OPEN` / `DB_OPEN_FAILED`，保留失败 phase、配置 context 和底层 cause。
- 完成证明：临时文件成功打开，由 Health 精确观察 WAL/正数 busy timeout；配置、路径、只读、Health 失败均释放新 DB；取消 context 不遗留资源；重开持久化；最小调用方集成；fixed-diff Standards/Spec 双轴评审；fresh focused ×100、race、vet、full。
- 不在本任务：migration、C00-F03、C01-F02、领域 repository/schema、Node、HTTP/UI、`go.mod`/`go.sum`。

## Active

- 分支：`codex/pm00-c00-f02-open-controller-db`
- 基线：`69594d01d47a711efa55eb49fd04275704d9a221`
- 状态：TDD 实现中。
