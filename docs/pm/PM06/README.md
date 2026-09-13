# PM06 — Xray Stream, Security & Compiler

- 建议波次：Wave 2
- 范围规模：37 个 Function ID / 108 Function Points
- PM 工作区是持久记录，具体 Agent 会话可以在里程碑间结束并重新创建，不要求长期占用同一上下文。
- Worker 默认处理一个函数；确实不可分割时可处理一个最小内聚任务，并在任务说明中写清包含的 Function IDs。

## 文档责任与恢复入口

按 [PM 路由](../../routes/PM_INDEX.md) 和 [DELIVERY 文档责任](../../core/DELIVERY.md#文档与完成责任)执行；模型、正式 Session、并发和合并规则只引用 DELIVERY，不从历史任务复制。

- PM 维护本 README 的领域合同、能力/阻塞、Worker 状态、接口交接和历史索引；创建 Worker 时明确允许文档路径及文档责任，验收时补齐 Worker 无权修改的领域索引与迁移。
- Worker 更新自己的任务文件、实际修改链路、Function Issue/PR 和最小验证证据；跨 ownership 的文档缺口给 PM 精确位置，不擅改全局 canonical。
- 完成前同时检查业务、接口、调用/数据流、current 与历史索引。普通产品 PR 的验收/返修/合并/收口由 integrating PM 完成，Supervisor 只核对高层生命周期。

[函数与调用导航](../../catalog/README.md)说明 active 字段和历史字段；本 README 的 Function 索引按 ID 定位 active 行。任务技术说明只保存仍有效的接口与必要证据；过时指令和错误合同删除，原始用户表达按全局对话索引保全。

## 任务目标

实现 Transport、Security、Advanced Stream、最终 Compiler、JSON、Diff 和配置测试输入。

## 边界

**负责：**
- `internal/xraymodel/transport`
- `internal/xraymodel/security`
- `internal/xraymodel/advanced`
- `internal/xraymodel/compiler`

**不负责：**
- 节点部署和进程控制
- 业务 Draft 持久化
- Web 表单

## 输入与交付

**主要输入：**
- PM05 已交付 `BuildNodeIR(NodeBuildInput) (NodeIR,error)` 同次 neutral/typed 节点聚合；caller 另传同次持久统计身份、显式 Core/version/APIAddress 与 patch presence/value

**主要交付：**
- 实现 Transport、Security、Advanced Stream、最终 Compiler、JSON、Diff 和配置测试输入。
- 自有路径中的接口、实现、迁移和必要验证说明。
- 给下游的短交接：可调用接口、DTO/command、已知限制和示例。

## 开发分段

1. **Transport** — C14-F01, C14-F02, C14-F03, C14-F04, C14-F05, C14-F06, C14-F07, C14-F08, C14-F09
2. **Security** — C15-F01, C15-F02, C15-F03, C15-F04, C15-F05, C15-F06, C15-F07, C15-F08
3. **Advanced Stream/Sockopt** — C16-F01, C16-F02, C16-F03, C16-F04, C16-F05, C16-F06, C16-F07, C16-F08, C16-F09, C16-F10
4. **Compiler、JSON、Diff 与校验结果** — C17-F01, C17-F02, C17-F03, C17-F04, C17-F05, C17-F06, C17-F07, C17-F08, C17-F09, C17-F10

这些分段是推荐顺序。代码现状允许时可以交错，但同一时间保持一个清晰的 Active Worker。

## Function 索引

| 模块 | 数量 | Function IDs |
|---|---:|---|
| C14 | 9 | C14-F01, C14-F02, C14-F03, C14-F04, C14-F05, C14-F06, C14-F07, C14-F08, C14-F09 |
| C15 | 8 | C15-F01, C15-F02, C15-F03, C15-F04, C15-F05, C15-F06, C15-F07, C15-F08 |
| C16 | 10 | C16-F01, C16-F02, C16-F03, C16-F04, C16-F05, C16-F06, C16-F07, C16-F08, C16-F09, C16-F10 |
| C17 | 10 | C17-F01, C17-F02, C17-F03, C17-F04, C17-F05, C17-F06, C17-F07, C17-F08, C17-F09, C17-F10 |

详细签名、输入输出、调用关系、错误语义和active/历史字段区别见 [catalog导航](../../catalog/README.md)；按本表Function ID定位，旧source仅作按需证据，不覆盖current合同。

## 协作关系

**实现依赖：**
- PM05 Xray IR

直接caller/callee与跨PM归属按 [active调用边](../../catalog/active_call_edges.csv)精确查询，避免在本页重复维护易漂移计数。

跨 PM 接口优先用小型 type/interface/DTO/command 说明解决；Reviewer 只在边界冲突或全局重新划分时介入，不作为日常审批人。

## Reference 提示

| 功能问题 | 项目 | 参考内容 |
|---|---|---|
| Transport/Security/Compiler | `XTLS/Xray-core` | 权威配置语义 |
| 表单与 round-trip | `MHSanaei/3x-ui` | 观察现代字段呈现 |

只有文档不足且问题具体时才拉取源码到 `reference_projects/<owner>__<repository>/`。记录实际 commit 和查看文件即可，不需要额外审批脚本。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。
- 本领域 current、任务证据、接口交接与历史索引已同步，跨 ownership 文档缺口已交给 owning Role 并记录处理状态。

## 当前领域合同（2026-09-12）

- 输入 PM05规范化配置与明确 Core元数据，输出该次中心配置的目标 Core JSON、校验结果与差异，供 PM17预览和 PM07 Push。
- 编译不连接 SSH、不修改运行状态或额度账本；配置检查成功不代表节点应用成功。P0只渲染 Xray，未实现的 Core不得伪装可用。

## 当前状态（2026-09-13）

本次 owning/integrating PM `01a09acd-39e0-75b2-b248-e2a7f94abd31`，assigned `/home/capi/.codex/worktrees/b9d5/xui`；真实 Astra/medium、danger-full-access/never、自有capi环境已核验。产品基线 `02f88452`，唯一分支 `codex/pm06-c17-f01-1245`；唯一Worker `01a09ad1-5f63-7ba2-953c-bc3676f82bcf` 已独立可见Active，assigned `3165/xui`、detached冻结提交 `f5f07756`；真实Luna/max/full-access/never与capi自身环境、sudo、工具链启动验收通过。唯一 [PR #1246](https://github.com/wcyws/xui/pull/1246)。tracking #298记录动态生命周期。

[C17-F10 BuildCompileTrace](workers/c17-f10-compile-trace.md) 已通过 PM 独立验收：[Function #1231](https://github.com/wcyws/xui/issues/1231) / [PR #1233](https://github.com/wcyws/xui/pull/1233) / [tracking #298](https://github.com/wcyws/xui/issues/298)。`BuildCompileTrace(node ir.NodeIR, config map[string]any) (TraceMap, error)` 按同次 resolved IR 的 tag/protocol/协议凭据定位最终 JSON，返回 node/inbound/outbound/client 稳定 ID 对应的 RFC6901 路径；不按旧下标猜测、不输出凭据，缺失/歧义为 DomainError 和 nil trace，输入不变。

PM `01a09a7a-8869-7e92-929a-246f947c2d3c` 在 assigned `9bf2/xui` 独立审阅全 7 路径 diff、真实调用/数据流，并以 Go1.27.1 运行本函数定向测试，通过真实 builder/compiler/ApplyRawPatch 到 final JSON 的路径回解析、重排、跨入站client及失败/无副作用验证。接受 compiler subtree `39bf55fcfe7b40ef44b9b5a7f6ce7ab5d077c852`。Worker `01a09a7e-7f5f-7ba0-a125-ae30ec9bed43`（assigned `2029/xui`）已自然返回 `e1b30a44`，native completed/error null 并归档列表确认；无待返回 Worker。模型/自身环境证据见任务，合并与分支/worktree终态见 tracking；PM生命周期交 Supervisor 决定。

已交付编译能力：

- [C17-F02 stable identities](workers/c17-f02-stable-identities.md)：#1212 / #1211，`CompileInbounds` 同次返回 JSON、ClientIdentities 和 InboundBindings，真实 SQLite/view 到官方Core统计/认证移除证据见任务。
- [C17-F06 local API](workers/c17-f06-local-api.md)：#1216 / #1215，显式loopback地址生成管理API/入站/前置规则，官方Core实际StatsService/HandlerService验证见任务。
- [C17-F07 ApplyRawPatch](workers/c17-f07-raw-patch.md)：#1228 / #1227，消费同次JSON、显式APIAddress与CompiledInbounds，唯一RFC7396 helper后保护必需API/统计/managed身份；合法高级字段保留、缺省patch与null区分。原独立官方Core验证与生命周期证据由任务和tracking保留，不恢复旧Role。

现有 C17-F03/04/05/08 及 Transport/Security/Advanced 能力按真实源码与 current Function 合同使用；早期有效基础证据：[C14-F01](workers/c14-f01-create-transport-299.md)、[C14-F03](workers/c14-f03-validate-transport-337.md)、[C15-F06](workers/c15-f06-generate-reality-short-id-305.md)。

## 下游交接

[Review #1235](https://github.com/wcyws/xui/issues/1235#issuecomment-5653079646) 已确定先 PM05 C11-F04 薄聚合，再 PM06 C17-F01；不是等待新产品裁决。PM05 已通过 #1242 交付 `BuildNodeIR(NodeBuildInput) (NodeIR,error)`，父包 `internal/xraymodel` 返回同次 `Resolved ir.NodeIR`、typed `Inbounds/Outbounds`、Warnings/Validation及仅覆盖neutral的fingerprint。Draft/carrier与按协议投影语义见 [C11-F04合同](../PM05/workers/C11-F04.md)，neutral NodeIR 不能替代 typed 列表。

C17-F01 正在唯一 [Function #1245](https://github.com/wcyws/xui/issues/1245) 实施，冻结接口为 `CompileNode(CompileInput) (CompiledNode,error)`，见 [任务合同](workers/c17-f01-compile-node.md)。compiler input 留在 PM06 包，消费 PM05 聚合及 caller 显式传入的 `[]ClientStatIdentity`、Core/version/APIAddress、patch presence/value。PM17 冻结并按实际 binding/入站投影 PM04 持久凭据与统计身份；C09-F08 view 不含凭据，也不保证跨 Draft/Client 原子快照。PM06 不读 DB、不生成身份或默认端口，不从 opaque profile 猜 typed 配置。

F01 装配既有片段、前置管理 API rule、区分未提供 patch 与 JSON null，patch 后核对完整 final identity maps；将聚合同次 neutral 视图和 final JSON 交 F10 并传播错误，失败不返回 partial。C10-F06 消费 F01 返回的 trace，不再直接调用 F10；PM10 C23-F09 消费同次 compiled artifact，不独立重编译。

PM17 Draft/preview/输入冻结、中心 target/API 元数据 provider，以及 PM03 C07-F06→PM01 N00-F01 同源 Agent 配置传写仍未实现。资格/N06-F05、Agent 与 Bundle/Apply 不由这些纯编译函数替代；无新 workaround 债。

Zcode按[公开协议](../../core/ZCODE_COLLABORATION.md)在自然调度/收口处理；F10收口 `none`：#291的完整编译及最终输出验收条件未满足，#287只给既有Reference ID补证据、无新增ID。

## 接口与任务证据

远端新增交付记录按 [固定提交的本领域证据目录](https://github.com/wcyws/xui/tree/9d1e38cf58e9fd40337b530a104032c1f7230cef/docs/pm/PM06/workers) 定向查阅。该目录保留实现与PR来源；其中旧Session、模型、派遣步骤和Slot目标不构成current执行指令，恢复只遵循上方现行合同和PM路由。

以下技术说明按Function/接口精确读取；实际实现状态以fresh代码为准，调用合同以本页和active catalog为准。

  - [c14-f01-create-transport-299](workers/c14-f01-create-transport-299.md)
  - [c14-f03-validate-transport-337](workers/c14-f03-validate-transport-337.md)
  - [c15-f06-generate-reality-short-id-305](workers/c15-f06-generate-reality-short-id-305.md)
