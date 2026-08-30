# PM01 — Node Platform Foundation

- 范围：24 Functions / 68 Points；tracking [#21](https://github.com/wcyws/xui/issues/21)。
- 负责：`cmd/xnode`、`cmd/xnode-agent`、command contract、Node install/agent/IPC core、state core 与 core migrations。

## Current

- Active task/Worker：无。N03-F02 production v5 consumer assertion correction 已由 [#826](https://github.com/wcyws/xui/pull/826) 合入；证据见 [`workers/n03-f02-v5-consumer-assertions.md`](workers/n03-f02-v5-consumer-assertions.md)。
- production `MigrateStateDB` 组合 core v1、PM10 traffic v2/v3/v5 和 PM08 slots v4，再按 v1→v5 执行；PM10 拥有 current traffic migration version，PM01 只消费。
- 本 correction 只修正 PM01-owned production migration tests 对真实 v1→v5 的断言，不改变 production 行为、调用边或 Function accounting。
- active edges 仍为 `N00-F01 -> N03-F02`、`N01-F01 -> N03-F02`。跨 ownership 的 stale assertions 交回 owning PM，不在本领域顺手修改。
- 下一项必须依据 active catalog、代码和 fresh Issue/PR/branch/Zcode ownership 判断。

完成的 Session、usage-limit 恢复、SHA、测试和分支回收只查 Worker、Git 与 GitHub；旧 Worker 文件仅作证据，不是启动指令或第二套 current。
