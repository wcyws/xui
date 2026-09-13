# N04-F10 GetXrayBootID

```go
func GetXrayBootID(pid int, starttime uint64) string
```

以十进制pid:starttime标识Xray进程counter生命周期，starttime为Linux /proc/<pid>/stat clock ticks。相同输入稳定，PID或starttime变化则不同。无I/O、hash、随机数或额外validation。

未来N05-F01读取process事实后使用该provider，不由本函数自行读取/proc。实现路径 `internal/node/xray/get_xray_boot_id.go`。

PR #712、merge `ba79692402de28ecf0452212ca772cb0193cf7ab`记录相同输入稳定、PID/starttime变化及external consumer tests通过；counter采集/累计主链不在本leaf完成范围。

验证记录对应所列交付版本；本轮只整理文档，未重跑产品测试。当前分工和产品语义见 [PM README](../README.md)。
