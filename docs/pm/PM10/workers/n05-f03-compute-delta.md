# N05-F03 ComputeDelta

`ComputeDelta(lastRaw,currentRaw int64,bootChanged bool) int64`是纯delta provider。

- boot不变且currentRaw>=lastRaw：返回差值。
- boot变化：返回currentRaw，作为新counter生命周期新增量。
- boot不变但raw下降：按意外清零返回currentRaw，保留XUI已持久化历史累计，不重复加入旧raw。

输入按 Xray 非负 raw counter 使用，以上分支输出非负；函数不裁剪或校验任意负数输入。主动reset只改XUI cycle usage，不清历史total或Core raw/baseline；跨节点 reset 的离线迟报按中心收到时间计入新周期。

实现路径 `internal/node/traffic/delta.go`；PR #723的稳定实现 `58f4d6ab2a178a22259f7dceaf52b49d0ebce3c5`记录增长/不变/boot变化/raw下降focused tests通过。N05-F01提供输入，N05-F04累计，当前pure leaf不代表持久记账完成。

验证记录对应所列交付版本；本轮只整理文档，未重跑产品测试。当前分工和产品语义见 [PM README](../README.md)。
