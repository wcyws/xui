# PM13 — System Operations

- 建议波次：Wave 4
- 范围规模：30 个 Function ID / 90 Function Points
- PM 工作区是持久记录，具体 Agent 会话可以在里程碑间结束并重新创建，不要求长期占用同一上下文。
- Worker 默认处理一个函数；确实不可分割时可处理一个最小内聚任务，并在任务说明中写清包含的 Function IDs。

## 文档责任与恢复入口

按 [PM 路由](../../routes/PM_INDEX.md) 和 [DELIVERY 文档责任](../../core/DELIVERY.md#文档与完成责任)执行；模型、正式 Session、并发和合并规则只引用 DELIVERY，不从历史任务复制。

- PM 维护本 README 的领域合同、能力/阻塞、Worker 状态、接口交接和历史索引；创建 Worker 时明确允许文档路径及文档责任，验收时补齐 Worker 无权修改的领域索引与迁移。
- Worker 更新自己的任务文件、实际修改链路、Function Issue/PR 和最小验证证据；跨 ownership 的文档缺口给 PM 精确位置，不擅改全局 canonical。
- 完成前同时检查业务、接口、调用/数据流、current 与历史索引。普通产品 PR 的验收/返修/合并/收口由 integrating PM 完成，Supervisor 只核对高层生命周期。

[函数与调用导航](../../catalog/README.md)说明 active 字段和历史字段；本 README 的 Function 索引按 ID 定位 active 行。任务技术说明只保存仍有效的接口与必要证据；过时指令和错误合同删除，原始用户表达按全局对话索引保全。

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

详细签名、输入输出、调用关系、错误语义和active/历史字段区别见 [catalog导航](../../catalog/README.md)；按本表Function ID定位，旧source仅作按需证据，不覆盖current合同。

## 协作关系

**实现依赖：**
- PM00 task contracts
- PM01 node platform
- PM03 transport
- PM09 event contract

直接caller/callee与跨PM归属按 [active调用边](../../catalog/active_call_edges.csv)精确查询，避免在本页重复维护易漂移计数。

跨 PM 接口优先用小型 type/interface/DTO/command 说明解决；Reviewer 只在边界冲突或全局重新划分时介入，不作为日常审批人。

## Reference 提示

实现细节按 [USER_REQUIREMENTS 的“参考项目与提问顺序”](../../user/USER_REQUIREMENTS.md#参考项目与提问顺序)执行：先实际阅读适用参考源码、模板与调用流程，再结合 XUI 契约和 Debian/Linux 标准行为择优；记录 commit、文件及采用/不采用原因。

## 建议起步

1. `N11-F03` — `ListKernels()`
2. `N11-F01` — `AptUpdate()`
3. `C25-F01` — `GetSystemInfo(nodeID)`

建议起步仅为原始依赖顺序；恢复前先核对真实代码和已有接口，不重复派遣已完成能力。新Worker任务在 `workers/` 下按PM路由模板落盘，完成后同步本文件与任务证据。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。
- 本领域 current、任务证据、接口交接与历史索引已同步，跨 ownership 文档缺口已交给 owning Role 并记录处理状态。

## 当前领域合同（2026-09-12）

- 系统操作通过既有Task/SSH/IPC返回真实阶段和结果；用户明确触发的危险操作保持目标明确，不因断连自动重复执行。
- 会影响Core运行的操作必须保留中心目标配置、节点持久账本与已知限制，恢复后按PM08/PM10确认状态，不绕过额度停用。

## 当前状态

本轮补齐运维与单配置/额度恢复接口责任，不宣称系统操作已实现或运行验收。

本轮仅文档修订，没有启动正式PM/Worker或核验远端GitHub生命周期；活动任务、分支、PR与实现进度仍按唯一启动链fresh查询。

## 接口与任务证据

远端新增交付记录按 [固定提交的本领域证据目录](https://github.com/wcyws/xui/tree/9d1e38cf58e9fd40337b530a104032c1f7230cef/docs/pm/PM13/workers) 定向查阅。该目录保留实现与PR来源；其中旧Session、模型、派遣步骤和Slot目标不构成current执行指令，恢复只遵循上方现行合同和PM路由。

[C25-F01 GetSystemInfo](workers/c25-f01-get-system-info.md)、[C25-F04 ListAvailableKernels](workers/C25-F04.md) 与 [C02-F50 HandleKernelList](workers/C02-F50.md) 保存现有 leaf/HTTP 接入证据，不表示安装、重启、Task/UI 运维整链完成。
