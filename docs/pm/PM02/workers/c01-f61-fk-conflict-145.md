# C01-F61 SQLite RESTRICT 分类修正

仅当 errors.As 到 *sqlite.Error、Code()==1811 且 Error() 精确为 `constraint failed: FOREIGN KEY constraint failed (1811)` 时，把 Delete cause 映射为 repository CodeConflict；原 driver cause 仍可观察。合同来源：[SQLite RESTRICT 审查](../../../core/REVIEW_2026-08-11_PM02_C01_F61_SQLITE_RESTRICT.md)。

真实链使用 2001/create_ssh_credentials 与 2002/create_nodes、nodes.credential_id immediate ON DELETE RESTRICT。保持一次 TxRunner/一次 DELETE，失败 rollback，不做 COUNT precheck、fake reference lookup 或 schema 调整。

验证来源：实现 `54082f6c4bbf2352ddc85f2733cc0293068e0151`，accepted product-equivalent head `76089388b494edda1261aee385809ab026780986`。测试证明引用 credential 删除冲突且 node/credential 保留，caller DB 可用；真实787、base19、1811 wrong message、正确消息但错误类型都不命中。focused `TestCredentialRepositoryDelete` 通过。

交付来源：[PR #152](https://github.com/wcyws/xui/pull/152)。
