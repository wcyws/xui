# C01-F05 — Controller DB Health(ctx)

- 任务：C01-F05 `Health(ctx)`
- 目标：为后续 C00-F02 提供唯一的 Controller SQLite 健康检查 seam。
- 包含的 Function IDs：仅 C01-F05。
- 输入/输出与调用接口：`NewHealthChecker(db *sql.DB) *HealthChecker`；`Health(ctx context.Context) (DBHealth, error)`；成功返回 WAL 与正数 busy timeout 的准确状态。
- 主要代码路径：`internal/controller/store/core/**`。
- 需要保持的错误行为：稳定码 `controller.db_unhealthy`，`phase=ping|journal_mode|busy_timeout|read_write`，保留 cause 与 context cancellation/deadline。
- Reference 文件：无；本切片不读外部 Reference。
- 完成后如何证明行为：临时文件 SQLite happy path、无 schema/业务数据残留、未配置 WAL/零 timeout/只读/已关闭 DB 失败、取消 context 不执行探针、重开可检查，以及 gofmt、diff check、focused、race、vet、全量测试。
- GitHub PM issue / Worker issue：[#17](https://github.com/wcyws/xui/issues/17) / [#48](https://github.com/wcyws/xui/issues/48)。
- 允许的临时变通和后续技术债：无。C00-F02 后续负责打开 DB、配置 WAL/busy timeout、调用 Health，并在失败时关闭 DB；不得复制 Health SQL。C00-F03 仅消费 C01-F01；C01-F02 必须在业务 Repository 前单独完成。
- 不在本任务处理：C01-F02、C00-F02、C00-F03、DB lifecycle、领域 schema/migration/repository、重试、监控、Dashboard adapter、依赖变更。

## Worker 状态

- 状态：Active
- 分支：`codex/pm00-c01-f05-health`
- Worker commit：待完成
- PR：待创建

