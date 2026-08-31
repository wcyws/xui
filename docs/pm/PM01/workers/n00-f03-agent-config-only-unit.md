# N00-F03 — config-only xnode-agent systemd unit

- 任务：纠正 `InstallSystemdUnits` / `RenderAgentUnit` 的 Agent 配置合同。
- 包含的 Function IDs：N00-F03；删除 N00-F01 `xnode init --uds-socket` 死输入是不可分离接口纠正，不另计 Function。
- 用户价值：生成的 `xnode-agent.service` 不再通过 CLI 配置 socket，解除 C07-F05/full Bootstrap 的 current provider 漂移。
- GitHub：PM tracking #21；Worker Issue [#1011](https://github.com/wcyws/xui/issues/1011)；branch `pm01/n00-f03-agent-config-only-unit`；PR [#1012](https://github.com/wcyws/xui/pull/1012)。
- 基线：`89e0531ed6770b6f95604894156a1a4040b848f6` (`origin/main`)。
- 冲突键：`PM01:N00-F01/N00-F03:xnode-init-cli:agent-systemd-unit`。

## 合同与调用链

根链：persisted Node/Auth/HostKey → C05-F02 → C05-F05 → C07-F06 → `xnode init --json` → N00-F01 `Bootstrapper.Init` → N00-F03 `RenderAgentUnit`/`UnitInstaller` → `xnode-agent.service` → `xnode-agent` → N01-F02 `LoadAgentConfig(/etc/xui/agent/config.json)`。

1. `RenderAgentUnit` 输入只保留 `User`、`AgentBinary`、`Description`；输出恰为无参数 `ExecStart=<binary>`。
2. 不增加 `--config`、`Environment=`、替代文件或 fallback。
3. 删除 `InitNodeConfig.UDSSocket` 与 `xnode init --uds-socket`。旧参数须在解析阶段以 unknown flag 失败，且早于任何文件写入、runner 或 systemctl 调用。
4. `UnitInstaller.Install` 行为不变：unit 以 0644 写入；非 dry-run 恰好一次 `systemctl daemon-reload`；保持 `node.unit_render_failed`、`node.unit_write_failed`、`node.daemon_reload_failed` 与底层 cause。
5. 不创建 Agent config，不 enable/start/restart 服务，不创建用户，不实现 Agent composition。配置缺失导致未来 Agent 启动失败是既定产品行为。
6. 不修改 Controller/PM03 bootstrap；C07-F05/C07-F09 不在本任务实现。

用户已明确批准删除 `xnode init --uds-socket`：该入口当前把自定义 socket 注入 `xnode-agent.service`；删除用于落实 Agent 只读固定 `/etc/xui/agent/config.json` 且无 CLI fallback 的 current 合同。旧调用在安装副作用前 unknown flag 失败，socket 必须写入固定 Agent JSON；不得保留兼容 fallback、静默 ignore 或 no-op flag。

## 路径与证据

- 允许修改：`cmd/xnode/bootstrap.go`、`cmd/xnode/cli_test.go`、`cmd/xnode/version.go`、`internal/node/install/templates.go`、`internal/node/install/units_test.go`、`internal/node/install/bootstrap.go`、`internal/node/install/bootstrap_test.go`、`docs/pm/PM01/README.md`、本文件；仅当最小编译确需类型定义时可加入 `internal/node/install/types.go`。
- 禁止修改：`internal/node/agent/**`、`internal/node/ipc/**`、Controller/PM03 bootstrap、shared contracts、migration、Agent composition、`PRODUCT.md`、`STATUS.md`、catalog、C07-F05/C07-F09 及其他 PM 产品代码。
- 最小验证：`go test ./internal/node/install`；`go test ./cmd/xnode`；精确无参数默认 ExecStart；保留 custom binary/user/description；首次及幂等重放仍写 unit 且 daemon-reload 次数不变；write/reload failure 保留原错误/cause；unit 不含 `--socket`、`--config`、`Environment=`；旧 flag 在所有副作用前失败。可附 `go test ./internal/node/agent`，只证明固定 loader 未改。
- 明确允许但尚未完成的技术债：无。
- 文档整理：Worker Ready 时更新本文件证据和 PM01 README；完全作废内容删除；普通 lifecycle 由 GitHub/Git 保存，不另建 archive。
- Ready 证据：实现 commit `dd91c5ec13a28bef1c880e2fb8d5bbe2c605a58b`；changed paths 为 `cmd/xnode/bootstrap.go`、`cmd/xnode/cli_test.go`、`cmd/xnode/version.go`、`internal/node/install/bootstrap.go`、`internal/node/install/bootstrap_test.go`、`internal/node/install/templates.go`、`internal/node/install/units_test.go`；`go test -count=1 ./internal/node/install` 与 `go test -count=1 ./cmd/xnode` 均通过。测试证明无参数 `ExecStart`、custom binary/user/description、0644 写入参数、首次/幂等写入和 daemon-reload 次数、write/reload cause 保留、unit 无 `--socket`/`--config`/`Environment=`，以及旧 `--uds-socket` 在副作用前 unknown flag 失败。
- 生命周期收口：PM 独立验收 exact PR head `07741f726c16bf11c724c7750ef358b08433d4b5` 通过；PR #1012 squash merge 为 `6ce2866169b034d6505bc071c9df043e0deb2a1f`，Issue #1011 已关闭。Worker Session `01a05549-9492-7c12-8284-deef3b1dee4b` 已归档，干净 worktree、本地分支和远端分支均已回收；无遗留项、approved debt 或 blocker。
- 上下文规则：遵守 `docs/README.md` 唯一启动链；历史无需读取。
- 文档冲突：无；若发现则写明路径、影响并上报 PM，不自行猜测。
- Zcode：Worker 不读取、管理或等待；发现候选只向 PM 返回短标记。
