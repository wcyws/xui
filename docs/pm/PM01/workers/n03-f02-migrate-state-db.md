# N03-F02 MigrateStateDB

`MigrateStateDB(db *sql.DB) (MigrationReport,error)` 返回本次 Applied 的 version/name 与 CurrentVersion；重复执行 Applied 为空。Node core 独占 state.db migration metadata，与 Controller runner 独立。

最初 v1 `create_node_meta` 建立 schema_migrations(version PK,name,applied_at) 与 node_meta(key PK,value,updated_at)，不写默认数据。当前 production runner 显式组合 core v1、traffic v2/v3/v5 与 slots v4/v6，排序后应用 v1-v6。v6 将唯一旧 active 元数据迁为 runtime_state=unknown 的 running_config 来源并删除旧 core_slots；无 active 时不伪造运行行，node meta、traffic/policy 与历史 migration 身份保留。

definitions 在写前校验，按 version 排序；schema 与版本记录在同一事务提交，失败 rollback 可重试；相同 version/name 跳过，version 相同/name 不同返回 conflict。领域提供显式 definitions，不建立第二 runner/metadata、global registry 或 init 注册；nil/closed DB failure 保留 cause。

验证来源：GREEN `61dab29`（集成 `940222a`）。真实 DB 测试证明 v1 两表、首次/重跑 report、关闭重开、冲突、schema+metadata 同时回滚及 cause；focused ×100、race、vet 和当次全量测试通过。

交付来源：[PR #58](https://github.com/wcyws/xui/pull/58)。
