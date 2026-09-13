# C01-F57 CredentialRepo.Create

SSHCredential 包含 ID/Name/Kind/Username/EncryptedSecret/CreatedAt/UpdatedAt，Kind 仅 password/private_key。EncryptedSecret 始终 opaque，repository 不调用 codec 或持有 plaintext。

`NewRepository(db,tx)` 绑定 caller-owned DB 和同 DB TxRunner；Create 合法路径一次 WithTx、参数化 INSERT…ON CONFLICT(id) DO NOTHING，零 RowsAffected 为 conflict、旧行不变。ID/name/username 拒绝空白或首尾空白，不 trim；单次 UTC timestamp 同时持久化/返回，返回 bytes 独立。

migration provider Definitions() 返回 fresh slice，2001/create_ssh_credentials 与 PM00 metadata 同事务提交，不创建第二 runner/metadata。诊断 CREDENTIAL_REPO_CREATE / storecredentials.Repository.Create 仅 event/phase/credential_id/kind，保留 transaction/query/commit cause，不带 secret。

验证来源：RED `8e58354`、GREEN `4b8d302`、remediation `97f0f1b609f51f36affd6fc5404388821afc7ea6`。真实 OpenControllerDB→definitions/Migrator→SecretCodec.Encode→Create→close/reopen→SQL observation；migration atomicity、duplicate、bytes isolation 与 cancellation/cause tests 通过，focused/race/vet 和当次全量测试通过。

交付来源：[PR #76](https://github.com/wcyws/xui/pull/76)。
