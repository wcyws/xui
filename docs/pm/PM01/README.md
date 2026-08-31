# PM01 — Node Platform Foundation

- 范围：24 Functions / 68 Points；tracking [#21](https://github.com/wcyws/xui/issues/21)。
- 负责：`cmd/xnode`、`cmd/xnode-agent`、command contract、Node install/agent/IPC core、state core 与 core migrations。

## Current

- Active task/Worker：[N00-F03 config-only Agent systemd unit](workers/n00-f03-agent-config-only-unit.md)，Worker Issue [#1011](https://github.com/wcyws/xui/issues/1011)，branch `pm01/n00-f03-agent-config-only-unit`，PR [#1012](https://github.com/wcyws/xui/pull/1012)；Worker Session `01a05549-9492-7c12-8284-deef3b1dee4b` 已通过 Active gate，head `dd91c5ec13a28bef1c880e2fb8d5bbe2c605a58b`。
- 本任务纠正 `RenderAgentUnit`：Agent unit 的 `ExecStart` 只包含 binary；同时删除不可分离的 N00-F01 `xnode init --uds-socket` 死输入。用户已批准该删除：旧入口原本把自定义 socket 注入 service，删除用于落实 Agent 只读固定 `/etc/xui/agent/config.json`、无 CLI fallback 的 current 合同；旧调用须在安装副作用前 unknown flag 失败，socket 必须改写进固定 Agent JSON，不保留兼容 fallback、静默 ignore 或 no-op。
- Ready 验证：`go test -count=1 ./internal/node/install`、`go test -count=1 ./cmd/xnode` 均通过；测试覆盖 exact no-argument `ExecStart`、custom binary/user/description、0644 写入参数、首次/幂等 unit 写入与 daemon-reload 次数、write/reload cause，以及 unit 禁止项和旧 flag 的 pre-side-effect unknown-flag 行为。实现仅改动 Worker task 列出的 7 个允许 Go 文件；无 approved debt。
- production `MigrateStateDB` 组合 core v1、PM10 traffic v2/v3/v5 和 PM08 slots v4，再按 v1→v5 执行；PM10 拥有 current traffic migration version，PM01 只消费。
- 本 correction 只修正 PM01-owned production migration tests 对真实 v1→v5 的断言，不改变 production 行为、调用边或 Function accounting。
- active edges 仍为 `N00-F01 -> N03-F02`、`N01-F01 -> N03-F02`。跨 ownership 的 stale assertions 交回 owning PM，不在本领域顺手修改。
- 下一项必须依据 active catalog、代码和 fresh Issue/PR/branch/Zcode ownership 判断。

完成的 Session、usage-limit 恢复、SHA、测试和分支回收只查 Worker、Git 与 GitHub；旧 Worker 文件仅作证据，不是启动指令或第二套 current。
