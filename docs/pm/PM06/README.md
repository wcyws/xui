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
- PM05 Xray IR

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

本轮唯一任务 [C17-F07 ApplyRawPatch](workers/c17-f07-raw-patch.md)，[Function #1227](https://github.com/wcyws/xui/issues/1227) / [tracking #298](https://github.com/wcyws/xui/issues/298)，唯一分支 `codex/pm06-c17-f07-1227`。PM06 `01a09a0a-0245-70c1-b317-604bc26ee636`，assigned `0bd4/xui`；capi 自有 HOME/CODEX_HOME/config/auth、实际 Astra medium/danger-full-access/never、sudo、GitHub wcyws、Go1.27.1 已核验。启动基线 aa6da6a4 干净，fresh 无重复任务。

用户已批准中心 managed 身份关系保护：高级配置不得增删用户或更改认证关系，连接/加密/路由等参数仍可修改。已实际读取 3x-ui `2730e4d0` 模板、DB 用户生成及 API/统计维护，与 Xboard `4f48e61` 订阅模板；采用模板与身份来源分离，拒绝照搬静默修复，无未决产品冲突。具体源码与冻结 `RawPatchConfig` 合同见任务；C11-F07 #1226 直接 provider 已具备。原 [PR #1228](https://github.com/wcyws/xui/pull/1228) 继续，唯一 Worker `01a09a36-356d-7f20-8d11-819cab4c1d0e` 已启动验收通过并 Active：assigned `e0fe/xui`、实际 Luna/max/danger-full-access/never、capi 自有环境、sudo UID0、Go1.27.1/GitHub 已核验；在冻结 `51a79411` detached 实现，由 PM 集成原 PR；不追加 Function。

[C17-F06 local API](workers/c17-f06-local-api.md) 已交付：PR #1216 MERGED `c6ed930f`，#1215 CLOSED。`CompileLocalAPI(address)` 返回显式 loopback API/Inbound/Rule、StatsService/HandlerService、内部 xui-api tag；非法地址零产物。前任 PM 独立官方 Xray26.7.28 实际统计/用户列表/移除验证通过，接受 compiler subtree `751f07b1`。前任 PM/Worker 已自然返回、归档和回收；不恢复旧 Role，证据见任务与 tracking。

已交付 [C17-F02 stable identities](workers/c17-f02-stable-identities.md)：PR #1212 MERGED、Function #1211 CLOSED；`CompileInbounds(inputs, identities)` 同次返回 JSON、ClientIdentities 和 InboundBindings。前任 PM/Worker 已完成、归档和回收，最终事实见 tracking #298；不恢复旧 Role。官方 Core 稳定身份及真实认证移除验证证据继续有效。

C17-F06 只生成显式 loopback API 的 api/inbound/rule；总装配 C17-F01、最终 patch 对应核对、资格、N06-F05、Agent、Bundle/Apply 仍不在本片范围。

现有 Transport/Security/Advanced 与 Compiler 能力按源码及 Function 合同定向使用；早期基础证据保留：[C14-F01](workers/c14-f01-create-transport-299.md)、[C14-F03](workers/c14-f03-validate-transport-337.md)、[C15-F06](workers/c15-f06-generate-reality-short-id-305.md)。旧 Session/历史 main SHA 不表示当前活动状态。

## 接口与任务证据

远端新增交付记录按 [固定提交的本领域证据目录](https://github.com/wcyws/xui/tree/9d1e38cf58e9fd40337b530a104032c1f7230cef/docs/pm/PM06/workers) 定向查阅。该目录保留实现与PR来源；其中旧Session、模型、派遣步骤和Slot目标不构成current执行指令，恢复只遵循上方现行合同和PM路由。

以下技术说明按Function/接口精确读取；实际实现状态以fresh代码为准，调用合同以本页和active catalog为准。

  - [c14-f01-create-transport-299](workers/c14-f01-create-transport-299.md)
  - [c14-f03-validate-transport-337](workers/c14-f03-validate-transport-337.md)
  - [c15-f06-generate-reality-short-id-305](workers/c15-f06-generate-reality-short-id-305.md)
