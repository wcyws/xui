# C01-F59 CredentialRepo.Update

Update(ctx,SSHCredential) 复用 caller-owned DB、existing entity/schema 与 TxRunner。事务前校验并取单次 UTC UpdatedAt；事务内读取 stored created_at，更新 name/kind/username/opaque encrypted_secret/updated_at，ID 不变，caller timestamps 忽略。返回完整持久 entity 和独立 bytes。

合法路径一次 WithTx，missing ID 为 CREDENTIAL_REPO_UPDATE 下 not-found；begin/callback/commit causes 保留并回滚原 row。safe diagnostics 仅 event/phase/credential_id/kind，无 secret 或用户内容，不拥有 DB lifecycle。

验证来源：实现 `8036906`，accepted fixed head `adde64008c0db6b3a746ce17637aaa7d897bb6af`。真实 Create→Update→close/reopen→Get、timestamp/bytes isolation、missing、transaction causes、原 row preservation 由 focused `TestCredentialRepositoryUpdate` 验证通过。

交付来源：[PR #113](https://github.com/wcyws/xui/pull/113)。
