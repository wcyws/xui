# C01-F06 NodeRepo.Create

`storenodes.NewRepository(db,tx)` 接收 caller-owned DB 与 PM00 TxRunner；Create(ctx,nodes.Node) 返回持久 Node，字段 ID/Alias/Host/SSHPort/CredentialID/CreatedAt/UpdatedAt，timestamps 由 repository 单次 UTC 时间生成。

合法路径一次 WithTx：检查 PRAGMA foreign_keys=1→exact credential lookup→INSERT…ON CONFLICT(id) DO NOTHING。duplicate 不覆盖；失败返回 zero Node，保留 transaction/query/insert/commit cause 与 NODE_REPO_CREATE / storenodes.Repository.Create / phase diagnostics。

PM02 migration provider 为 2002/create_nodes，credential FK 使用 immediate ON UPDATE/DELETE RESTRICT 与索引；production composition 是 PM00 独立责任。

验证来源：product/evidence `92dd368`，测试 helper 修正 `3970e742af43bd110ef2cc7c6c2dee01bba14e78`；真实 SQLite、credentials/nodes definitions 与 PM00 Migrator/TxRunner 证明持久化、FK 前提、missing credential、duplicate、rollback/cause。`go test ./migrations/controller/nodes ./internal/controller/store/nodes -run '^(TestDefinitionsCreateNodesMigration|TestRepositoryCreate)' -count=1` 通过。migration/Create 初始 RED/GREEN 后补的 characterization 不算新的 RED chronology。

交付来源：[PR #138](https://github.com/wcyws/xui/pull/138)。
