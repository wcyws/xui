# N05-F05 ComputeNodeUsage

`ComputeNodeUsage(mode NodeUsageMode,deltas NodeUsageDeltas) int64`只选择相加或outbound。

NodeUsageMode底层bool，仅inbound+outbound与outbound-only；NodeUsageDeltas包含Inbound/Outbound int64。mode由本地policy提供，函数不读取policy，无I/O、日志或error。

实现路径 `internal/node/traffic/node_usage.go`；PR #729、merge `95764e6e8df9f462d3ffceace18c7ef04326082f`记录两种mode与zero boundary的focused test/vet通过。结果服务Node A，不是跨节点Client B；不能把纯计算provider当作采集/enforcement已接入。

验证记录对应所列交付版本；本轮只整理文档，未重跑产品测试。当前分工和产品语义见 [PM README](../README.md)。
