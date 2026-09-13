# N01-F02 LoadAgentConfig

`LoadAgentConfig` 只读必需的 `/etc/xui/agent/config.json` 单一严格 JSON 对象。traffic_interval 默认 5s，显式值必须为正 duration；state_db_path 默认 `/var/lib/xui/state.db`，ipc_socket_path 默认 `/run/xui/agent.sock`，显式路径非空。core 对象仅含 type/api_address；P0 type 为 xray，api_address 必须显式为 loopback host:port，无默认端口。

未知字段、尾随 JSON、缺文件或无效值失败；不提供 env/CLI/备用文件 fallback。失败 code `node.agent_config_load_failed`，event `NODE_AGENT_CONFIG_FAILED`，op `agent.LoadAgentConfig`；保留 phase/path/field 和 cause，不包含配置内容。成功事件 `NODE_AGENT_CONFIG_LOADED` 不带值。

本次同时将共享 AgentHealth JSON 改为 core_type/core_healthy，N01 使用窄 CoreHealthProbe，具体 P0 probe 仍执行 `systemctl is-active --quiet xray.service`，N02 共用 DTO。

验证来源：实现 `beffaf4`，accepted head `819bd84d4e533d88962ea899038d3ab51a5042ea`。真实临时配置文件证明默认值、严格字段、错误/cause、只读和无内容泄露；health boundary 证明 N01→N02 core-neutral JSON。`go test ./internal/node/agent ./internal/node/ipc/common -count=1`、race、vet 和当次全量测试通过。

交付来源：[PR #686](https://github.com/wcyws/xui/pull/686)。
