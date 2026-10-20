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
| 中转配置交互 | `xeefei/X-Panel` | 固定源码实际证明单面板出站 CRUD、template 保存及另行本地 restart；双 Node 编排由 XUI 原 provider 集成，完整取舍见本题任务 |
| 协议字段 | `XTLS/Xray-core` | VLESS/RAW/REALITY/HY2 事实 |

实现细节按 [USER_REQUIREMENTS 的“参考项目与提问顺序”](../../user/USER_REQUIREMENTS.md#参考项目与提问顺序)执行：先实际阅读适用参考源码、模板与调用流程，再结合 XUI 择优；记录 commit、文件及采用/不采用原因。需要本地副本时放到 `reference_projects/<owner>__<repository>/`，不把本地未缓存当作没有参考。

## 生产入口

正常 Xray 工作区通过五个 Relay REST adapters 调用 `Service` 的 Create/List/Update/Delete 和 `Deployer.DeployRelayLink`。`BuildController` 将同一 service 注入 Validate/Preview/Frozen 与完整包成员验证；部署 handler 复用原 TaskRunner/Dispatcher/Push prepared executor。实际方法、字段和直接调用边分别取 [现行 API](../../catalog/API_COMMANDS.md#正常单层-vlessrawreality-relay-2143)、[函数合同](../../catalog/FUNCTION_CONTRACTS.md)与下方唯一任务。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。
- 本领域 current、任务证据、接口交接与历史索引已同步，跨 ownership 文档缺口已交给 owning Role 并记录处理状态。

## 当前领域合同

- Relay配置先在中心持久保存，再由显式Push按入口/落地依赖应用；部分节点失败必须报告各节点实际运行结果，不能以单一成功掩盖半完成。
- 终端用户B在入口认证身份处计入，节点A各自计量；Relay服务身份不冒充普通用户B，避免同一用户跨跳重复记账。复用PM10身份/账本与PM07部署结果合同。
- 当前仅单层 VLESS+RAW+REALITY。link/两端 saved Draft 同库事务，可信内部投影贯通原编译、strict policy 和连续 owner；显式先 landing 真实 applied 再 source。Update 保身份；Delete 由用户先改存活引用并 Save，不自动切直连或级联。完整输入、允许路径、材料和亲验只取下方唯一任务。

## 当前状态

正常单层 VLESS+RAW+REALITY Relay 已由唯一 integrating `PM11-2143` 与正式 `WORKER-PM11-2144` 接通，完整合同和证据取 [#2143 唯一任务](workers/normal-reality-relay.md)。五旧仓储 PR 原实现直接移植，supplied-tx adapter 与前向3014接入原生产组合迁移，实际26条/最高3014、重跑0条。原生成、Task、连续 owner 和账本直接复用；UI Save 与显式双端应用分开，Update 保身份，Delete 先由用户解除引用并 Save，再删除精确 owned 对象及分别 Push。无批准产品债。

PM 本人派前不同输入、新 DB/key/browser、325xx 完整运行已通过：同库原子失败/重开、真实双端出口、两端 A/入口 B去重、在线 service 排除、限制/离线/受限重建、真实失败顺序及完整包新成员兼容、正常维护/删除后双端 applied。前置条件路由反例与严格仅管理态 F05 均已返修并独立核验；必要 current/catalog 源、callee、edge及MD按精确授权闭合，永久 owner 与旧验收证据保持。Worker run-01 保全事故的限定恢复和 PM 初轮握手失败原件均保留，后续实验按实际容量/namespace隔离完成并排空，正常两机运行与旧资源继续保全；精确 PR/Role 及保留原件责任取原 Issue/消息箱，不以静态检查或单个 PASS 代完整验收。

## 接口与任务证据

唯一合同为 [normal-reality-relay.md](workers/normal-reality-relay.md)。真实启动、提交、亲验、合并和子链/资源终态取该任务、#2143 与消息箱；PM 启动 ready 在 assigned `.local/normal-reality-relay/pm-ready.json`。原2139/证书及旧运行证明按版复用，指定树/ref/原件不回收。
