# PM11 — Encrypted Relay & Repository

- 建议波次：Wave 4
- 范围规模：23 个 Function ID / 63 Function Points
- PM 工作区是持久记录，具体 Agent 会话可以在里程碑间结束并重新创建，不要求长期占用同一上下文。
- Worker 按可验收结果组织任务，所涉 Function IDs 用于合同与 ownership 定位；任务粒度、跨域授权和反证处理统一见 [DELIVERY](../../core/DELIVERY.md#pm-与-worker-的实际工作方式)。

## 文档责任与恢复入口

按 [PM 路由](../../routes/PM_INDEX.md) 和 [DELIVERY 文档责任](../../core/DELIVERY.md#文档与完成责任)执行；模型、正式 Session、并发和合并规则只引用 DELIVERY，不从历史任务复制。

- PM 维护本 README 的领域合同、能力/阻塞、Worker 状态、接口交接和历史索引；创建 Worker 时明确允许文档路径及文档责任，验收时补齐 Worker 无权修改的领域索引与迁移。
- Worker 更新自己的任务文件、实际修改链路、Function Issue/PR 和最小验证证据；跨 ownership 的文档缺口给 PM 精确位置，不擅改全局 canonical。
- 完成前同时检查业务、接口、调用/数据流、current 与历史索引。普通产品 PR 的验收/返修/合并/收口由 integrating PM 完成，Supervisor 判断能力目标、关键路径、任务价值与粒度并纠偏，职责统一见 DELIVERY。

[函数与调用导航](../../catalog/README.md)说明 active 字段和历史字段；本 README 的 Function 索引按 ID 定位 active 行。任务技术说明只保存仍有效的接口与必要证据；过时指令和错误合同删除，原始用户表达按全局对话索引保全。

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

详细签名、输入输出、调用关系、错误语义和active/历史字段区别见 [catalog导航](../../catalog/README.md)；按本表Function ID定位，旧source仅作按需证据，不覆盖current合同。

## 协作关系

**实现依赖：**
- PM00 platform/store core
- PM04 client contract; PM17 draft contract
- PM05 protocol model
- PM06 compiler
- PM07 deployment

直接caller/callee与跨PM归属按 [active调用边](../../catalog/active_call_edges.csv)精确查询，避免在本页重复维护易漂移计数。

跨 PM 接口优先用小型 type/interface/DTO/command 说明解决；Reviewer 只在边界冲突或全局重新划分时介入，不作为日常审批人。

## Reference 提示

| 功能问题 | 项目 | 参考内容 |
|---|---|---|
| 一键中转流程 | `xeefei/X-Panel` | 入口/落地联动和产品步骤 |
| 协议字段 | `XTLS/Xray-core` | VLESS/RAW/REALITY/HY2 事实 |

实现细节按 [USER_REQUIREMENTS 的“参考项目与提问顺序”](../../user/USER_REQUIREMENTS.md#参考项目与提问顺序)执行：先实际阅读适用参考源码、模板与调用流程，再结合 XUI 择优；记录 commit、文件及采用/不采用原因。需要本地副本时放到 `reference_projects/<owner>__<repository>/`，不把本地未缓存当作没有参考。

## 建议起步

1. `C01-F45` — `RelayRepo.Create(ctx, relay)`
2. `C20-F02` — `BuildRelayPreset(mode)`
3. `C20-F09` — `ValidateRelayEncryption(link)`

建议起步仅为原始依赖顺序；恢复前先核对真实代码和已有接口，不重复派遣已完成能力。新Worker任务在 `workers/` 下按PM路由模板落盘，完成后同步本文件与任务证据。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。
- 本领域 current、任务证据、接口交接与历史索引已同步，跨 ownership 文档缺口已交给 owning Role 并记录处理状态。

## 当前领域合同（2026-09-12）

- Relay配置先在中心持久保存，再由显式Push按入口/落地依赖应用；部分节点失败必须报告各节点实际运行结果，不能以单一成功掩盖半完成。
- 终端用户B在入口认证身份处计入，节点A各自计量；Relay服务身份不冒充普通用户B，避免同一用户跨跳重复记账。复用PM10身份/账本与PM07部署结果合同。

## 当前状态

本轮修订中心保存/Push和Relay身份记账合同，不宣称实现或运行验收；实际能力与依赖按fresh代码/Issue核对。

本轮仅文档修订，没有启动正式PM/Worker或核验远端GitHub生命周期；活动任务、分支、PR与实现进度仍按唯一启动链fresh查询。

## 接口与任务证据

暂无本目录Worker任务文件；新任务使用PM路由模板，先落盘明确输入输出、允许路径与证据。
