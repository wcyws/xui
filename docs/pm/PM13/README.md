# PM13 — System Operations

- 建议波次：Wave 4
- 范围规模：30 个 Function ID / 90 Function Points
- PM 工作区是持久记录，具体 Agent 会话可以在里程碑间结束并重新创建，不要求长期占用同一上下文。
- Worker 默认处理一个函数；确实不可分割时可处理一个最小内聚任务，并在任务说明中写清包含的 Function IDs。

## 任务目标

实现 Debian apt/kernel/tuning/custom command 的 Controller/Node 垂直功能和 REST/IPC adapters。

## 边界

**负责：**
- `internal/controller/systemops`
- `internal/controller/httpapi/systemops`
- `internal/node/systemops`
- `internal/node/ipc/systemops`

**不负责：**
- DD/重装
- 任意远程命令平台
- 企业审计系统

## 输入与交付

**主要输入：**
- PM00 task contracts
- PM01 node platform
- PM03 transport
- PM09 event contract

**主要交付：**
- 实现 Debian apt/kernel/tuning/custom command 的 Controller/Node 垂直功能和 REST/IPC adapters。
- 自有路径中的接口、实现、迁移和必要验证说明。
- 给下游的短交接：可调用接口、DTO/command、已知限制和示例。

## 开发分段

1. **Controller 系统操作编排** — C25-F01, C25-F02, C25-F03, C25-F04, C25-F05, C25-F06, C25-F07, C25-F08, C25-F09, C25-F10, C25-F11
2. **Node 系统操作实现** — N11-F01, N11-F02, N11-F03, N11-F04, N11-F05, N11-F06, N11-F07, N11-F08, N11-F09
3. **REST/IPC adapters** — C02-F49, C02-F50, C02-F51, C02-F52, C02-F53, N02-F15, N02-F16, N02-F17, N02-F18, N02-F19

这些分段是推荐顺序。代码现状允许时可以交错，但同一时间保持一个清晰的 Active Worker。

## Function 索引

| 模块 | 数量 | Function IDs |
|---|---:|---|
| C02 | 5 | C02-F49, C02-F50, C02-F51, C02-F52, C02-F53 |
| C25 | 11 | C25-F01, C25-F02, C25-F03, C25-F04, C25-F05, C25-F06, C25-F07, C25-F08, C25-F09, C25-F10, C25-F11 |
| N02 | 5 | N02-F15, N02-F16, N02-F17, N02-F18, N02-F19 |
| N11 | 9 | N11-F01, N11-F02, N11-F03, N11-F04, N11-F05, N11-F06, N11-F07, N11-F08, N11-F09 |

详细签名、输入输出、调用关系和错误语义按需查询 `docs/catalog/active_function_ownership.csv` 与 `docs/source/planning_v2.0/03_FUNCTION_CONTRACT_CATALOG.md`。

## 协作关系

**实现依赖：**
- PM00 task contracts
- PM01 node platform
- PM03 transport
- PM09 event contract

**主要调用方：** PM01(5)

**主要被调用方：** PM03(11), PM00(10), PM09(8)

跨 PM 接口优先用小型 type/interface/DTO/command 说明解决；Reviewer 只在边界冲突或全局重新划分时介入，不作为日常审批人。

## Reference 提示

本 PM 默认不需要外部源码。优先依据 XUI 契约和 Debian/Linux 标准行为实现。

## 建议起步

1. `N11-F03` — `ListKernels()`
2. `N11-F01` — `AptUpdate()`
3. `C25-F01` — `GetSystemInfo(nodeID)`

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
- 建议第一项：`N11-F03`
