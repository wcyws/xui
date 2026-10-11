# C01-F09 NodeRepo.Delete

`Repository.Delete(ctx,nodeID) error` 在有效输入下一次 TxRunner、一次参数化 DELETE FROM nodes WHERE id=?。RowsAffected()==0 映射既有 not-found，并 wrap sql.ErrNoRows；begin/callback/exec/RowsAffected/commit causes 和 NODE_REPO_DELETE safe node_id diagnostics 保留。

该 repository leaf 只删目标 Node，不删除 credentials，也不决定 Draft/Revision cascade/restrict 或 service 删除策略。

验证来源：实现 `9aba03b847e5accb66eebefad1c30f747cf88c58`，accepted head `1dd96c647577eb6e228d83bdc50b7f282fc3afd5`。真实 migrated DB 证明 target-only、survivor/credential preservation、close/reopen、rollback、caller DB reuse；focused `TestRepositoryDelete` 通过。

交付来源：[PR #413](https://github.com/wcyws/xui/pull/413)。

## #2009 同 Function 受限附属入口

原通用 `Repository.Delete`、原单SQL/错误合同、代码和以上有效证明保持。当前 [#2009唯一合同](unused-node-delete.md) 在同 C01-F09新增受限 `DeleteUnused`，由新C03-F03/C02-F12消费：一原同DB TxRunner事务内确认exact Node存在，检查Draft/Revision/Binding/trust/snapshot/A-policy/watermark/Task八表没有任何该node_id行，才删唯一Node并确定commit。empty/disabled/zero/历史终态也占用409 CodeConflict，缺失404，SQL/tx保原cause/common500；失败无partial，不调用原自开tx Delete或触发现schema trust/snapshot级联。无新Function/schema/自动解绑/删credential/附属行/远端卸载/SSH pool变动。

当前产品实现和PM独立亲验尚未交回；受限入口的真实八guard/正常SPA-HTTP-SQLite/AFTER DELETE abort及同key新Controller-browser证明由本题随交并由PM独立验收，不以PR413通用leaf证明替代。完整已使用Node级联仍是后继。

PM本人独立审本次fixed/provider和四source/外部预先input-oracle，以不同原literal/freshDB-key亲跑正常embedded SPA/HTTP/SQLite通过：真实误建/Cancel零DELETE/精确单删、emptyDraft-zeroA占用409、true AFTER DELETE非FK先写后ABORT零partial与原确认恢复、同DB-key新Controller-browser回读。40结果/19完整15非空表快照与全schema仅明确Node差量，12正常命令exit0；五Go包八guard/真实事务及七Web已核成功证据按未变产品复用。实际材料与限制取[PM独立验收](unused-node-delete.md#pm-独立验收与收口)，原通用Delete历史证明保持。
