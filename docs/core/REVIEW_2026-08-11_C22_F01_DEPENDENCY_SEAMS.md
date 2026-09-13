# C22-F01 / NodeSnapshot 跨模块合同

本文件只保留依赖与快照语义，当前函数输入输出和调用以 [FUNCTION_CONTRACTS](../catalog/FUNCTION_CONTRACTS.md) 为准。

## Ownership 与依赖

- PM02 拥有 Node persistence / C01-F10；PM09 scheduler 消费真实节点列表，不复制节点存储。
- PM03 拥有 SSH connection/command，返回真实 stdout/stderr/exit；PM09 不旁路传输模块。
- PM09 拥有 NodeSnapshot 共享 wire、节点生产者、Controller parser/store、PollNode 与 scheduler，使生产、解析、保存、错误和离线语义保持一致。
- PM00 消费 polling capability；按照 [PRODUCT](PRODUCT.md)，polling 缺失或初始化失败不阻断 Controller HTTP/API/SPA，相关读端显示真实 unavailable。

## NodeSnapshot 有效语义

- 节点生产、Controller解析和存储共享一份PM09维护的版本化合同，不建立相互竞争的类型。
- 原始 JSON 可用于调试，不从解析后的值重新拼造原始结果。
- 真实采集项保留各自时长、错误与可用性；缺失能力不填零冒充有效状态。
- 不支持或无效 wire 返回解析失败。
- command/parse失败按PollNode合同记录节点观察结果，不停止其他节点轮询；Controller存储失败保留诊断，不能误报为远端离线证据。
- 快照携带节点实际配置标识、Core状态、累计贡献与限制执行结果，按当前PRODUCT/PM09/PM10合同消费；展示聚合不替代中心用户账本。
- 不以fake/no-op采集器、固定JSON或测试provider宣称生产链已连通。具体字段与实现进度由当前合同和代码核对，不使用旧阶段阻塞和下一任务安排。
