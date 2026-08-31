# PM01 — Node Platform Foundation

- 范围：24 Functions / 68 Points；tracking [#21](https://github.com/wcyws/xui/issues/21)。
- 负责：`cmd/xnode`、`cmd/xnode-agent`、command contract、Node install/agent/IPC core、state core 与 core migrations。

## Current

- Active task/Worker：无。Bounded N01-F01 prerequisite `ServeCommands(ctx, listener, registry)` 已由 [#1036](https://github.com/wcyws/xui/pull/1036) 交付；证据见 [`workers/n01-f01-serve-agent-ipc.md`](workers/n01-f01-serve-agent-ipc.md)。
- `ServeCommands` 通过真实 filesystem Unix socket 持续 accept，并把每个连接独立交给公开 `(*CommandRegistry).HandleCommand`；取消时关闭并等待本 leaf 拥有的 listener/socket 清理，非取消 Accept failure 保留 cause，单连接 malformed/write/handler failure 不影响后续连接。PM 在 Worker fixed head `f9f68bf61cd02677dfd3daf64d71df8dee8a3646` 通过 focused、race、重复 race、HandleCommand、allowed-path 与 diff 检查；Listener focused 仅复现既有 root-only `permission_probe` 基线。本 leaf 不是新 Function ID，不实现或关闭 N01-F01，无 approved debt/blocker。
- Bounded `BuildVersionedXnodeArtifacts(version, outDir)` production build seam 已由 [#1028](https://github.com/wcyws/xui/pull/1028) 交付；证据见 [`workers/node-artifact-build.md`](workers/node-artifact-build.md)。
- `tools/release/xnode/build-artifacts.sh` 现一次生成 versioned Linux `amd64`/`arm64` static xnode 产物与只含两个产物的 `SHA256SUMS`，并清理目标目录旧产物；PM fixed-head `45afc56ff4cfdf1d0f79f4897e1e354a6ebc87a7` 验收通过 focused test、双架构 metadata/版本、manifest、失败零产物、stale cleanup 与 allowed-path audit。本能力无 catalog Function ID；不代表 Release、`xnode-agent` 或 C07-F03 已实现，无 approved debt/blocker。
- 上一任务 N00-F03 config-only Agent systemd unit 已由 [#1012](https://github.com/wcyws/xui/pull/1012) 合入，Worker Issue [#1011](https://github.com/wcyws/xui/issues/1011) 已关闭；证据见 [`workers/n00-f03-agent-config-only-unit.md`](workers/n00-f03-agent-config-only-unit.md)。
- 已交付的 `RenderAgentUnit` 只生成无参数 Agent `ExecStart=<binary>`，保留 user/binary/description；不可分离的 N00-F01 `xnode init --uds-socket` 死输入已按用户授权删除。旧调用在安装副作用前以 unknown flag 失败，socket 只从固定 `/etc/xui/agent/config.json` 配置，无兼容 fallback、静默 ignore 或 no-op。
- PM fixed-head 验收在 `07741f726c16bf11c724c7750ef358b08433d4b5` 通过，squash merge `6ce2866169b034d6505bc071c9df043e0deb2a1f`；`go test -count=1 ./internal/node/install`、`go test -count=1 ./cmd/xnode` 均 fresh 通过。Worker Session 已归档，干净 worktree、本地分支和远端分支均已回收；无 approved debt 或 blocker。
- production `MigrateStateDB` 组合 core v1、PM10 traffic v2/v3/v5 和 PM08 slots v4，再按 v1→v5 执行；PM10 拥有 current traffic migration version，PM01 只消费。
- 本 correction 只修正 PM01-owned production migration tests 对真实 v1→v5 的断言，不改变 production 行为、调用边或 Function accounting。
- active edges 仍为 `N00-F01 -> N03-F02`、`N01-F01 -> N03-F02`。跨 ownership 的 stale assertions 交回 owning PM，不在本领域顺手修改。
- 下一项必须依据 active catalog、代码和 fresh Issue/PR/branch/Zcode ownership 判断。

完成的 Session、usage-limit 恢复、SHA、测试和分支回收只查 Worker、Git 与 GitHub；旧 Worker 文件仅作证据，不是启动指令或第二套 current。
