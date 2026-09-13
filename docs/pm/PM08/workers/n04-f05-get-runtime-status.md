# N04-F05 GetRuntimeStatus

`RuntimeStatusProvider.GetRuntimeStatus(ctx)`只读P0 xray.service的PID、RSS bytes、started_at和exit status。

数据源为systemctl show的MainPID、ExecMainStartTimestamp、ExecMainStatus；active PID读取/proc/<PID>/status的VmRSS。inactive/exited的PID0是正常状态，不读/proc/0；命令/读取/解析失败返回保留cause及module/function/unit/phase的错误。

实现路径 `internal/node/xray/runtime_status.go`；PR #693、merge `7bb9f2bbd0ab8fd156384a263a3ced097e4526b0`记录active/inactive、命令/解析/读取错误和external consumer proof通过。不含运行配置标识、完整Apply结果或生命周期mutation，上层须补齐其合同。

验证记录对应所列交付版本；本轮只整理文档，未重跑产品测试。当前分工和产品语义见 [PM README](../README.md)。
