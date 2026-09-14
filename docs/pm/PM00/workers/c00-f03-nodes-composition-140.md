# C00-F03 — compose Nodes migration provider (#140)

任务：既有 `C00-F03 RunControllerMigrations` 的最小 composition correction。

目标：在公开 seam `app.RunControllerMigrations` 中，显式导入 `migrations/controller/nodes`，并在 `credentials.Definitions()` 之后 append `nodes.Definitions()`；继续消费唯一 PM00 `storecore.Migrator`。

包含的 Function IDs：既有 C00-F03 correction；不新增 Function/points。

输入/输出与调用接口：保持 `RunControllerMigrations(ctx, db) (storecore.MigrationReport, error)` 不变。此补强在 app composition 的 credentials definitions 后组合 nodes definitions，再交 sole PM00 Migrator → caller-owned DB；完整生产集合还包含后续已交付的领域 definitions。

主要代码路径：

- `internal/controller/app/migrations.go`
- `internal/controller/app/migrations_test.go`
- 本 Worker note

冻结依据：[Nodes 持久层合同](../../../core/REVIEW_2026-08-09_WAVE2_STAGE_C01_F06.md)。Nodes provider 已合入为 version `2002` / name `create_nodes`。

GitHub PM issue / Worker issue：PM00 tracking #17；Worker #140。唯一实现分支：`pm00/c00-f03-nodes-composition`。

不在本任务处理：registry、`init()`、配置/provider abstraction、migration core、DB lifecycle、Node repository、process entrypoint、C01-F61/C04-F03、其他 CRUD/service/HTTP/SSH 或任何相邻领域逻辑。

验证依据：`internal/controller/app/migrations.go` 已在 credentials 后追加 `nodes.Definitions()`；真实 composition 测试覆盖 nodes 表、2002/create_nodes 与幂等重开。Issue #140 已关闭，PR [#141](https://github.com/wcyws/xui/pull/141) 已合并。当前完整 migration 列表由同目录 `c00-f03-run-controller-migrations-78.md` 说明。
