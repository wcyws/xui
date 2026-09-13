# PM07 — Controller Deployment & Push Planning

- 建议波次：Wave 3
- 前置契约里程碑：PM08 开始 Bundle Apply 前，提前落盘最小共享 Bundle contract
- 范围规模：18 个 Function ID / 66 Function Points
- PM 工作区是持久记录，具体 Agent 会话可以在里程碑间结束并重新创建，不要求长期占用同一上下文。
- Worker 默认处理一个函数；确实不可分割时可处理一个最小内聚任务，并在任务说明中写清包含的 Function IDs。

## 文档责任与恢复入口

按 [PM 路由](../../routes/PM_INDEX.md) 和 [DELIVERY 文档责任](../../core/DELIVERY.md#文档与完成责任)执行；模型、正式 Session、并发和合并规则只引用 DELIVERY，不从历史任务复制。

- PM 维护本 README 的领域合同、能力/阻塞、Worker 状态、接口交接和历史索引；创建 Worker 时明确允许文档路径及文档责任，验收时补齐 Worker 无权修改的领域索引与迁移。
- Worker 更新自己的任务文件、实际修改链路、Function Issue/PR 和最小验证证据；跨 ownership 的文档缺口给 PM 精确位置，不擅改全局 canonical。
- 完成前同时检查业务、接口、调用/数据流、current 与历史索引。普通产品 PR 的验收/返修/合并/收口由 integrating PM 完成，Supervisor 只核对高层生命周期。

[函数与调用导航](../../catalog/README.md)说明 active 字段和历史字段；本 README 的 Function 索引按 ID 定位 active 行。任务技术说明只保存仍有效的接口与必要证据；过时指令和错误合同删除，原始用户表达按全局对话索引保全。

## 任务目标

实现Core版本发现、中心部署计划、Bundle、显式Push与应用结果/恢复API。

## 边界

**负责：**
- `internal/contracts/bundle`（唯一落盘负责人）
- `internal/controller/coreversions`
- `internal/controller/deployment`
- `internal/controller/httpapi/deployment`
- `internal/controller/httpapi/slots`

**不负责：**
- Node 侧运行配置应用
- Xray IR 字段定义
- UI 页面

## 输入与交付

**主要输入：**
- PM00 task/store core
- PM03 SSH transport
- PM17 revision contract
- PM06 compiler
- PM08 对 Bundle Apply 语义的评审；Wave 3 编排阶段再消费 PM08 node deployment command contract

**主要交付：**
- 实现Core版本发现、中心部署计划、Bundle、显式Push与应用结果/恢复API。
- 在 PM08 Bundle Apply 前先落盘最小 `manifest/apply-result` contract，包含 schema/version、目标Node/本次配置标识、Core metadata、opaque Core JSON、可选独立策略和逐阶段真实Apply结果。
- 自有路径中的接口、实现、迁移和必要验证说明。
- 给下游的短交接：可调用接口、DTO/command、已知限制和示例。

## 开发分段

0. **共享 Bundle contract** — core-neutral、不新增 Function ID；PM07 落盘，PM08 评审，必须早于 PM08 的 N08 Apply 实现
1. **Core版本与Push计划** — C18-F01, C18-F02, C18-F03, C18-F04, C18-F07, C18-F08
2. **部署编排与回滚** — C19-F01, C19-F02, C19-F03, C19-F04, C19-F05, C19-F06, C19-F07, C19-F08
3. **Deployment/运行配置 REST adapters** — C02-F22, C02-F24, C02-F33, C02-F34

这些分段是推荐顺序。代码现状允许时可以交错，但同一时间保持一个清晰的 Active Worker。

## Function 索引

| 模块 | 数量 | Function IDs |
|---|---:|---|
| C02 | 4 | C02-F22, C02-F24, C02-F33, C02-F34 |
| C18 | 6 | C18-F01, C18-F02, C18-F03, C18-F04, C18-F07, C18-F08 |
| C19 | 8 | C19-F01, C19-F02, C19-F03, C19-F04, C19-F05, C19-F06, C19-F07, C19-F08 |

详细签名、输入输出、调用关系、错误语义和active/历史字段区别见 [catalog导航](../../catalog/README.md)；按本表Function ID定位，旧source仅作按需证据，不覆盖current合同。

## 协作关系

**实现依赖：**
- PM00 task/store core
- PM03 SSH transport
- PM17 revision contract
- PM06 compiler
- 最小 Bundle contract 无需等待 PM08 实现；由 PM08 评审语义
- Wave 3 deployment 编排依赖 PM08 node deployment command contract

直接caller/callee与跨PM归属按 [active调用边](../../catalog/active_call_edges.csv)精确查询，避免在本页重复维护易漂移计数。

跨 PM 接口优先用小型 type/interface/DTO/command 说明解决；Reviewer 只在边界冲突或全局重新划分时介入，不作为日常审批人。

## Reference 提示

本轮已实际阅读的 [Xboard流量/用户同步](../../core/REFERENCE_2026-09-12_XBOARD.md) 与 [1Panel配置应用](../../core/REFERENCE_2026-09-12_1PANEL.md) 提供固定commit、文件与采用/拒绝理由；按具体接口问题精读，不照搬商业模型或通信拓扑。

| 功能问题 | 项目 | 参考内容 |
|---|---|---|
| 版本与安装布局 | `XTLS/Xray-install` | 版本发现、systemd、目录 |
| 配置测试与进程参数 | `XTLS/Xray-core` | 权威运行行为 |

只有文档不足且问题具体时才拉取源码到 `reference_projects/<owner>__<repository>/`。记录实际 commit 和查看文件即可，不需要额外审批脚本。

## 建议起步

1. `BUNDLE-CONTRACT` — 落盘最小 `manifest/apply-result`，邀请 PM08 评审；这是 PM08 Apply 的前置条件，不占 Function ID
2. `C18-F01` — `ListConfiguredXrayVersions()`
3. `C18-F02` — `FetchOfficialVersionList()`

建议起步仅为原始依赖顺序；恢复前先核对真实代码和已有接口，不重复派遣已完成能力。新Worker任务在 `workers/` 下按PM路由模板落盘，完成后同步本文件与任务证据。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。
- 本领域 current、任务证据、接口交接与历史索引已同步，跨 ownership 文档缺口已交给 owning Role 并记录处理状态。

## 当前领域合同（2026-09-12）

- 输入为目标 Node、中心本次配置标识、Core类型与目标配置、需要同步的独立策略；PM17提供持久化内容，PM05/PM06编译，PM03传输，PM08检查并应用。
- 保存与 Push分开。Push冻结本次内容后才发起部署，节点只有一套运行配置；不提供用户 A/B Slot选择、切换或双槽管理流程。
- PM07唯一维护 `internal/contracts/bundle`。Bundle不再以 Node/Slot A/B与 `SwitchAfterApply`定义目标；具体 wire与迁移由后续实现任务同步，旧实现字段只作现存代码事实，不是继续开发的合同。
- 结果至少表达目标 Node、本次配置标识、实际运行配置标识、阶段及真实应用/恢复结果；检查失败不提交有效配置或策略，确认运行结果与已知限制后才能成功。回执未知交由 PM09读实际标识核对，不虚报成功。
- PM10唯一提供策略文档；重复Push、切换Core进程或应用失败不得清零用量或绕过已知节点/用户限制。

## 当前状态

已交付core-neutral Bundle容器基础，详见 [core-neutral correction](workers/bundle-core-neutral-correction.md)。现存Manifest的Slot/SwitchAfterApply及stage-slot/switch仍属旧实现，需要按上方单配置合同迁移；不能据旧round-trip测试宣称新Push主链完成。共享Bundle仍由PM07唯一落盘，PM08/PM10评审其消费边界。

本轮仅文档修订，没有启动正式PM/Worker或核验远端GitHub生命周期；活动任务、分支、PR与实现进度仍按唯一启动链fresh查询。

## 接口与任务证据

以下技术说明按Function/接口精确读取；实际实现状态以fresh代码为准，调用合同以本页和active catalog为准。

  - [bundle-core-neutral-correction](workers/bundle-core-neutral-correction.md)
