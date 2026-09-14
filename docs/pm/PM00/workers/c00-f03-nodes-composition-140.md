# C00-F03 — compose Nodes migration provider (#140)

任务：既有 `C00-F03 RunControllerMigrations` 的最小 composition correction。

目标：在公开 seam `app.RunControllerMigrations` 中，显式导入 `migrations/controller/nodes`，并在 `credentials.Definitions()` 之后 append `nodes.Definitions()`；继续消费唯一 PM00 `storecore.Migrator`。

包含的 Function IDs：既有 C00-F03 correction；不新增 Function/points。

输入/输出与调用接口：保持 `RunControllerMigrations(ctx, db) (storecore.MigrationReport, error)` 不变。调用链仅为 app composition → credentials definitions → nodes definitions → sole PM00 Migrator → caller-owned DB。

主要代码路径：

- `internal/controller/app/migrations.go`
- `internal/controller/app/migrations_test.go`
- 本 Worker note

冻结依据：[Nodes 持久层合同](../../../core/REVIEW_2026-08-09_WAVE2_STAGE_C01_F06.md)。Nodes provider 已合入为 version `2002` / name `create_nodes`。

严格 TDD：只在公开 seam 增补一个真实 composition 断言。先提交 RED，证明当前 `RunControllerMigrations` 未创建 `nodes` 且未记录 `2002/create_nodes`；停止并把 RED commit 与唯一 focused test 输出交 PM00 观察。收到 PM00 指令后，GREEN 只允许新增 Nodes import 与 credentials 后的一条 append，再运行同一条 focused test。

允许路径：上述三个文件。PM README 由 PM00 自己维护，Worker 不改。

验证：每阶段只运行一条 focused test；最终只补 `gofmt`、`git diff --check`、allowed-path 检查。禁止 broad tests、安全、coverage、governance、race、vet、build 与重复宽审。

GitHub PM issue / Worker issue：PM00 tracking #17；Worker #140。唯一实现分支：`pm00/c00-f03-nodes-composition`。

不在本任务处理：registry、`init()`、配置/provider abstraction、migration core、DB lifecycle、Node repository、process entrypoint、C01-F61/C04-F03、其他 CRUD/service/HTTP/SSH 或任何相邻领域逻辑。

完成前复核：修改链、调用关系和 migration 数据流闭环；保持现有日志/error/resource lifecycle；无无意义代码且不破坏 credentials-first 主流程。
