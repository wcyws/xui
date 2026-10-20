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

## 当前领域合同

- Relay配置先在中心持久保存，再由显式Push按入口/落地依赖应用；部分节点失败必须报告各节点实际运行结果，不能以单一成功掩盖半完成。
- 终端用户B在入口认证身份处计入，节点A各自计量；Relay服务身份不冒充普通用户B，避免同一用户跨跳重复记账。复用PM10身份/账本与PM07部署结果合同。
- 当前仅单层 VLESS+RAW+REALITY。link/两端 saved Draft 同库事务，可信内部投影贯通原编译、strict policy 和连续 owner；显式先 landing 真实 applied 再 source。Update 保身份；Delete 由用户先改存活引用并 Save，不自动切直连或级联。完整输入、允许路径、材料和亲验只取下方唯一任务。

## 当前状态

本轮由唯一 integrating `PM11-2143` 直属稳定 SUPERVISOR，执行 [#2143 正常单层 REALITY Relay](https://github.com/wcyws/xui/issues/2143)。已 accepted/archive complete 的 Reviewer #2142 核清跨域边界；PM 管一个正式 Worker、本人不同输入亲验、同一产品 PR 的 current/catalog、review/merge及资源收口。五旧仓储 PR 直接移植并保来源，原生成/Task/运行owner与账本直接复用。无批准产品债；合同冻结和启动不代表产品已交付。

仓储移植及 supplied-tx/前向3014已由PM审验集成，生产组合迁移实际26条/最高3014，重跑0条。run-01隔离清理误停正常源机后已停止实验；PM本人按限定事故授权恢复原 Agent/Core并实核当前限制、原状态及管理，事故原件保留。唯一 `WORKER-PM11-2144` 已同任务换任至 Astra/medium，原任自然结束并归档，隔离失败/cleanup/原件保留材料及新版实际工作集预算已由 PM 审查，现以 pm11-isolated-runtime-slot-02 明确交出原两机 worker目录/324xx 私有 tmpfs 单写时段；启动/每阶段仍须 fresh 核实际容量和正常服务保全，PM不并发操作远端。完整双端结果、PM不同输入亲验和产品合并/资源收口仍未交付，状态和证据只取唯一任务及原消息箱。

可信投影及正常 UI/顺序部署代码已集成供审阅，尚未完整接受。PM实际新库 CompilePreview 的“前置条件域名规则指向Relay、后置入口直连”反例已由原Worker修复，原反例本人重跑 GREEN，并通过相关三包；证据在PM本题 `.local/normal-reality-relay/{routing-review,pm-routing-green.log}`。全私有 tmpfs、精确 namespace/executable/pidfd 及原件完整取回后才关 keeper 的材料已集成，PM本人14项本地失败/retention检查通过；两机只读容量已核，新预算可执行判断和精确隔离权交出不代表实际挂载/峰值或产品成功；当前文档按原位wire/maps语义返修。catalog source/callee/edge/MD 依授权revision8按真实方法同步，不伪造独立内部阶段、GetTask轮询或constructor边；完整运行和独立亲验未完成。

## 接口与任务证据

唯一合同为 [normal-reality-relay.md](workers/normal-reality-relay.md)。真实启动、提交、亲验、合并和子链/资源终态取该任务、#2143 与消息箱；PM 启动 ready 在 assigned `.local/normal-reality-relay/pm-ready.json`。原2139/证书及旧运行证明按版复用，指定树/ref/原件不回收。
