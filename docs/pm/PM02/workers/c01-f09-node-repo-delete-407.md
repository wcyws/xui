# C01-F09 NodeRepo.Delete

`Repository.Delete(ctx,nodeID) error` 在有效输入下一次 TxRunner、一次参数化 DELETE FROM nodes WHERE id=?。RowsAffected()==0 映射既有 not-found，并 wrap sql.ErrNoRows；begin/callback/exec/RowsAffected/commit causes 和 NODE_REPO_DELETE safe node_id diagnostics 保留。

该 repository leaf 只删目标 Node，不删除 credentials，也不决定 Draft/Revision cascade/restrict 或 service 删除策略。

验证来源：实现 `9aba03b847e5accb66eebefad1c30f747cf88c58`，accepted head `1dd96c647577eb6e228d83bdc50b7f282fc3afd5`。真实 migrated DB 证明 target-only、survivor/credential preservation、close/reopen、rollback、caller DB reuse；focused `TestRepositoryDelete` 通过。

交付来源：[PR #413](https://github.com/wcyws/xui/pull/413)。
