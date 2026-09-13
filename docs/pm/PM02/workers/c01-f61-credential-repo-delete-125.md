# C01-F61 CredentialRepo.Delete

Delete(ctx,credentialID) 复用 caller-owned DB 和 injected TxRunner，合法路径一次 WithTx、一次参数化 DELETE FROM ssh_credentials WHERE id=?。零 RowsAffected 为 not-found，不创建其他行；begin/Exec/RowsAffected/commit causes 保留，失败依赖 runner rollback 保持原行。

diagnostics CREDENTIAL_REPO_DELETE 只含 event/phase/credential_id。后续真实 FK restrict 的 conflict 分类见 [C01-F61 修正](c01-f61-fk-conflict-145.md)，service CREDENTIAL_IN_USE 映射由 C04-F03 负责。

验证来源：实现 `25ac46e01086cb56a566662fafde539aef54960e`，accepted product-equivalent head `b71fa035bdac19559b886889725e4397a27ad4d0`。真实 Create→Delete→close/reopen→Get、target-only、rollback、exact SQL/call count/cause 和 caller DB reuse；focused `TestCredentialRepositoryDelete` 通过。

交付来源：[PR #126](https://github.com/wcyws/xui/pull/126)。
