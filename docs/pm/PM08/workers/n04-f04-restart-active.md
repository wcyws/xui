# N04-F04 RestartActive

`(*RuntimeStatusProvider).RestartActive(ctx)`精确执行 `systemctl restart xray.service`，成功后调用N04-F05 GetRuntimeStatus返回状态。

restart失败不查询status，保留cause及module/function/unit/phase；status失败透传其cause/context。不修改配置或账本。

实现路径 `internal/node/xray/restart_active.go`；PR #699、merge `b7fcf94381192443ef37b6763ed099b76a3c4b16`记录fake-runner exact restart、restart→status、失败短路和cause/context测试通过。N04-F09/N09-F06等上层流程须按当前合同重新施加已知限额；本leaf单独成功不能证明额度保持。

验证记录对应所列交付版本；本轮只整理文档，未重跑产品测试。当前分工和产品语义见 [PM README](../README.md)。
