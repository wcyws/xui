# N04-F11 ReadRecentLogs

`(*RuntimeStatusProvider).ReadRecentLogs(ctx, lines)`使用既有runner精确执行 `journalctl -u xray.service -n <lines> --no-pager`，返回原样 `LogChunk{Content string}`。

lines<=0在执行前返回phase=validate错误；正数直接作为-n参数。命令错误保留cause及module=xray/function=ReadRecentLogs/unit=xray.service/phase上下文。

实现路径 `internal/node/xray/recent_logs.go`；PR #702、merge `424ce04043a992ddfd89f4656e1ea1e5a0ff9a8a`记录exact命令、输出、边界和cause tests通过。当前只读日志provider，不含HTTP/UI/IPC stream或任务日志持久化。

验证记录对应所列交付版本；本轮只整理文档，未重跑产品测试。当前分工和产品语义见 [PM README](../README.md)。
