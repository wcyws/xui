# N05-F05 ComputeNodeUsage

`ComputeNodeUsage(mode NodeUsageMode, deltas NodeUsageDeltas) int64` 为纯节点 A 用量计算。`NodeUsageMode` 是 shared `trafficpolicy.NodeUsageMode` 的 string-backed alias；`NodeUsageDeltas` 包含 int64 `Inbound`/`Outbound`。

| mode | 结果 |
|---|---|
| `max_in_out` | `max(Inbound, Outbound)` |
| `sum_in_out` | `Inbound + Outbound` |
| `outbound_only` | `Outbound` |

`NodeUsageModeInboundOutbound` 保留为 SUM 的兼容 alias。本轮不改任何 alias 或业务代码。完整 policy reader 负责配置校验，未来 N05-F01 提供显式 mode/deltas；函数不读 policy、无 I/O/日志/error 返回，非法直接调用当前会 panic，没有隐式模式默认值。

返回值作为 node 的独立 cycleDelta 交给 [N05-F04/N03-F12](n03-f12-n05-f04-independent-cycle-delta.md)；它不改变各 scope 的 directional raw/lifetime 统计，也不是跨节点 Client B 账本或已接通采集/enforcement 的证明。

## 固定版本证据

实现路径 `internal/node/traffic/node_usage.go`。初次 [PR #729](https://github.com/wcyws/xui/pull/729)、merge `95764e6e8df9f462d3ffceace18c7ef04326082f` 记录当时两个 mode 与 zero boundary 的 focused test/vet 通过；这不限制当前三模式。

[共享 policy/alias 交付](n03-f23-n03-f24-current-traffic-policy.md) 的 #769 保留 public 常量和 SUM 兼容 alias；[独立 cycle 交付](n03-f12-n05-f04-independent-cycle-delta.md) 的 #814 另证明 MAX/SUM/outbound-only 结果作为独立 cycle 形状写入。模式产品目标见 [PRODUCT](../../../core/PRODUCT.md#node-usage-计量模式)。

验证记录对应所列固定交付版本；本轮仅文档核对，未重跑产品测试。当前领域目标、缺口与完整索引见 [PM10 README](../README.md)。
