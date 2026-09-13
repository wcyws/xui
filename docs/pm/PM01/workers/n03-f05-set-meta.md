# N03-F05 SetMeta

`(*MetaRepository).SetMeta(key,value string) error` 复用 caller-owned DB，以单条 SQLite INSERT…ON CONFLICT(key) DO UPDATE 写入，更新 value/updated_at；合法 key/value 原字节保存，空 value 合法，空或纯空白 key 失败。没有 DB open/migrate/close 或 retry。

诊断 NODE_META_SET / core.MetaRepository.SetMeta；输入错误 node.meta_invalid，无 DB node.meta_unavailable，SQL failure node.meta_set_failed，cause 保留、日志不带 value。生产 node.id 写入由 [N00-F01](n00-f01-init-node-contract.md) 负责。

验证来源：GREEN `9304d48`，原子性补测 `ca6ab85`。Open/Migrate→SetMeta→GetMeta→close/reopen 证明 insert/update、exact bytes、empty value、同值重放和持久化；rejected insert/update 不留下部分状态。focused ×100、race、vet 和当次全量测试通过。

交付来源：[PR #67](https://github.com/wcyws/xui/pull/67)。
