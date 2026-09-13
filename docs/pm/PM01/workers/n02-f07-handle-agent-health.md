# N02-F07 HandleAgentHealth

`common.NewAgentHealthHandler` 接收窄 AgentHealthProvider callback（context→command.AgentHealth,error）并返回现有 command.Handler。生产 N02 只依赖共享 DTO 和 callback，不 import N01 Agent package。

handler 用 json.Unmarshal 解码完整 CommandRequest，不重复版本验证；成功解码后调用 provider 一次，成功和 partial health 均编码现有 DTO，provider error identity 原样返回。malformed JSON 返回 nil response 和 `node.ipc_agent_health_request_invalid`、event `CMD_AGENT_HEALTH`、op `ipc.HandleAgentHealth`，保留 cause，不调用 provider、不回显 payload。

共享 DTO 的 core-neutral 更名见 [N01-F02](n01-f02-load-agent-config.md)；N02-F03 在最终失败 envelope 中忽略 partial bytes。

验证来源：实现 `df93c5d0cbb7930c2258c82806fa34916e505280`，accepted head `c114b28ba163aead269c6da0c4f415cab7ce1bec`。真实 N01 provider→N02 adapter boundary 及成功/partial/malformed/exact-once 测试通过；affected tests、race、vet 和当次全量测试通过。

交付来源：[PR #678](https://github.com/wcyws/xui/pull/678)。
