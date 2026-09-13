# N03-F01 OpenStateDB

`OpenStateDB(path string) (*sql.DB,error)` 打开独立 Node SQLite，以 DSN/driver 策略保证每个物理连接启用 WAL 和精确 5000ms busy timeout，返回前建立真实连接并验证。失败关闭本次新 DB，返回 `node.db_open_failed` 并保留 phase/path/cause；成功事件 NODE_DB_OPEN。

本函数不运行 migration、不创建 schema_migrations 或业务表；caller 持有返回句柄生命周期。root-portable failure test 修正见 [测试说明](n03-f01-root-portable-test.md)。

验证来源：Worker code `6e9cb79bcfcddb132971002c404384e4fab8c98d`。测试证明首次打开、物理连接替换、close/reopen persistence、失败清理和零 schema 副作用；focused ×100、race、vet 和当次全量测试通过。

交付来源：[PR #56](https://github.com/wcyws/xui/pull/56)。
