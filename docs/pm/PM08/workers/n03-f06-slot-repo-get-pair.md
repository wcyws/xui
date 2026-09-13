# 已发布 v4 Slot schema 与读取一致性证据

旧 N03-F06 的 SlotRepo/GetPair API 由 [#1182 单运行状态迁移](running-state-1182.md)替代；本页仅保留已发布 schema 身份及仍可复查的一致性修复证据，不是执行入口。

## 不可改写的历史 migration

`migrations/node/slots.Definitions()` returns a fresh explicit version 4 `create_core_slots` definition compatible with the
existing Node core migration type. The migration transaction creates one `core_slots` table with exact TEXT NOT NULL columns
`slot/core/version/binary_path/config_path/revision_id/state`, checks A/B, xray, and the five states, a slot primary key, and a
partial unique index for `state = 'active'`; it seeds A and B as xray/empty with other text fields empty. No time column, NULL,
second table, mutable registry, `init()` registration, repository schema creation, or extra Function.


## 来源与验证

- Issue #791 / PR #792，merge `7c2c12e2aeda1652e1a206be45c5967003f4d5cb`。已合并关闭；旧任务与工作区/分支已回收。
- 初始实现 `fe1fd9d70d51a7d3d4dcf924505f2bf573661cad`；修复 `82e0e8bbcb832d9b7570769988f199f72b9e8727` 将独立 active 查询合并为同一次 A/B 查询的派生结果，避免两次读取混合不同快照。accepted head `fac62c975f0e223abf6999f83568f97121508579`。
- 当时通过真实 SQLite schema/index/seed、单 active、事务回滚、重开、缺行与错误 cause 验证；WAL 并发屏障测试证明修复后的 A/B/active 来自同一快照。focused test/race/vet、gofmt 与 diff-check 通过。
- 历史 full suite 仅出现 root 环境 common permission probe 返回 nil 的失败，该观察不是当前测试结论。完整旧证据可按上述 commit/PR 追溯。
- #1182 保留 v4 名称/版本/SQL，再追加事务移除旧表；新读写合同只认唯一任务与 active catalog，不恢复旧两槽 API、旧测试矩阵或 Role 指令。
