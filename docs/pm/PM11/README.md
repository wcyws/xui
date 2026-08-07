# PM11 — Encrypted Relay & Repository

- 建议波次：Wave 4
- 范围规模：23 个 Function ID / 63 Function Points
- PM 工作区是持久记录，具体 Agent 会话可以在里程碑间结束并重新创建，不要求长期占用同一上下文。
- Worker 默认处理一个函数；确实不可分割时可处理一个最小内聚任务，并在任务说明中写清包含的 Function IDs。

## 任务目标

实现加密入口/落地 Relay、Relay Repository、部署顺序和 REST adapters。

## 边界

**负责：**
- `internal/controller/relay`
- `internal/controller/httpapi/relay`
- `internal/controller/store/relay`
- `migrations/controller/relay`

**不负责：**
- 公网订阅和商业中转服务
- 证书签发
- 复杂路由系统

## 输入与交付

**主要输入：**
- PM00 platform/store core
- PM04 client contract; PM17 draft contract
- PM05 protocol model
- PM06 compiler
- PM07 deployment

**主要交付：**
- 实现加密入口/落地 Relay、Relay Repository、部署顺序和 REST adapters。
- 自有路径中的接口、实现、迁移和必要验证说明。
- 给下游的短交接：可调用接口、DTO/command、已知限制和示例。

## 开发分段

1. **Relay Repository** — C01-F45, C01-F46, C01-F47, C01-F48, C01-F49
2. **Relay 模型、预设与部署顺序** — C20-F01, C20-F02, C20-F03, C20-F04, C20-F05, C20-F06, C20-F07, C20-F08, C20-F09, C20-F10, C20-F11, C20-F12, C20-F13
3. **Relay REST adapters** — C02-F41, C02-F42, C02-F43, C02-F44, C02-F45

这些分段是推荐顺序。代码现状允许时可以交错，但同一时间保持一个清晰的 Active Worker。

## Function 索引

| 模块 | 数量 | Function IDs |
|---|---:|---|
| C01 | 5 | C01-F45, C01-F46, C01-F47, C01-F48, C01-F49 |
| C02 | 5 | C02-F41, C02-F42, C02-F43, C02-F44, C02-F45 |
| C20 | 13 | C20-F01, C20-F02, C20-F03, C20-F04, C20-F05, C20-F06, C20-F07, C20-F08, C20-F09, C20-F10, C20-F11, C20-F12, C20-F13 |

详细签名、输入输出、调用关系和错误语义按需查询 `docs/catalog/active_function_ownership.csv` 与 `docs/source/planning_v2.0/03_FUNCTION_CONTRACT_CATALOG.md`。

## 协作关系

**实现依赖：**
- PM00 platform/store core
- PM04 client contract; PM17 draft contract
- PM05 protocol model
- PM06 compiler
- PM07 deployment

**主要被调用方：** PM00(10), PM17(4), PM05(3), PM04(1), PM07(1)

跨 PM 接口优先用小型 type/interface/DTO/command 说明解决；Reviewer 只在边界冲突或全局重新划分时介入，不作为日常审批人。

## Reference 提示

| 功能问题 | 项目 | 参考内容 |
|---|---|---|
| 一键中转流程 | `xeefei/X-Panel` | 入口/落地联动和产品步骤 |
| 协议字段 | `XTLS/Xray-core` | VLESS/RAW/REALITY/HY2 事实 |

只有文档不足且问题具体时才拉取源码到 `reference_projects/<owner>__<repository>/`。记录实际 commit 和查看文件即可，不需要额外审批脚本。

## 建议起步

1. `C01-F45` — `RelayRepo.Create(ctx, relay)`
2. `C20-F02` — `BuildRelayPreset(mode)`
3. `C20-F09` — `ValidateRelayEncryption(link)`

PM 开始时先核对真实代码和已有接口，再在 `workers/` 下写一个简短任务说明。任务完成后更新本文件的状态区。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。

## 当前状态

- 状态：未启动
- 当前任务：无
- 已完成能力：无
- 阻塞/待协作：无
- 建议第一项：`C01-F45`
