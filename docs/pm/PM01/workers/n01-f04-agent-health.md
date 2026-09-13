# N01-F04 AgentHealth：只读健康查询

`internal/node/agent.HealthService.AgentHealth(ctx)` 接收 caller-owned、已打开的 Node state DB、Agent start time 与窄 CoreHealthProbe；共享输出为 `command.AgentHealth`。core-neutral DTO 更名的来源见 [N01-F02](n01-f02-load-agent-config.md)。

返回非负整秒 uptime、runtime goroutine 数、DB/Core 健康结果。DB probe 只检查原句柄活性，不重新打开、迁移、写入或关闭；顺序为 DB→Core。具体 P0 systemd probe 检查 xray.service。

失败返回已观察 partial result 和结构化 `node.agent_health_unhealthy`，op `agent.HealthService.AgentHealth`，保留 component 与底层 cause；不增加 retry、监控或生命周期管理。

验证来源：代码修正 `948fa076b9abbd0be066d44fc2b9180e046e7045`。真实临时 Node DB 测试证明 caller 句柄保持可用且未写 schema/business state；命令边界测试证明 systemd probe。affected tests、race、vet、当次全量测试通过。

交付来源：[PR #674](https://github.com/wcyws/xui/pull/674)。
