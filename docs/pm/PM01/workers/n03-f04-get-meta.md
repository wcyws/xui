# N03-F04 GetMeta

`NewMetaRepository(db *sql.DB)` 绑定 caller-owned DB；`(*MetaRepository).GetMeta(key string) (string,error)` 单次参数化 exact lookup，返回 value 原字节，不 trim 合法 key，不写数据/updated_at，不创建表或运行 migration。

missing key 可 errors.Is 到共享 ErrNotFound，SQL failure 保留 cause；diagnostic event NODE_META_GET、op core.MetaRepository.GetMeta，只带 key，不带 value。交付测试还覆盖 nil receiver/nil DB/empty或纯空白 key 的结构化失败。

验证来源：RED `23fa7e2`、GREEN `309e95d`，PM 集成 `3c9a57d`。OpenStateDB→MigrateStateDB→显式 SQL seed→GetMeta→close/reopen 证明精确读取和持久化；数据库 snapshot 证明只读。focused ×100、race、vet 和当次全量测试通过。

交付来源：[PR #60](https://github.com/wcyws/xui/pull/60)。
