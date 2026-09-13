# C01-F58 CredentialRepo.Get

`Repository.Get(ctx,credentialID) (SSHCredential,error)` 使用 caller-owned r.db 一次固定七列 exact 查询，不读取 r.tx，允许无 TxRunner。无 transaction、写入、DB lifecycle 或 codec 调用；合法 ID 不 trim。

timestamps 以 RFC3339Nano parse 到 UTC，ciphertext bytes 独立；所有失败 zero entity。invalid/unavailable/not-found/query/parse 通过 DomainError 和 cause 表达，diagnostics 仅 event/phase/credential_id。

验证来源：GREEN `0438e5b`，evidence repair `3966ca9` 和 nil-receiver case `5ff5f68`。真实 Create→close/reopen→Get、完整 sqlite_master/rows snapshot、returned bytes mutation 后再重开、controlled view NULL scan failure 证明只读和 cause；focused/race/vet 与当次全量测试通过。任务 note 当时在 RED/GREEN 后创建，pre-start input 是冻结 review 与 Issue #81，不能改写为先有 task note。

交付来源：[PR #82](https://github.com/wcyws/xui/pull/82)。
