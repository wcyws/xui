# PM17 — Drafts, Revisions & Configuration Workspace

- 建议波次：Wave 2
- 范围规模：23 个 Function ID / 65 Function Points
- PM 工作区是持久记录，具体 Agent 会话可以在里程碑间结束并重新创建，不要求长期占用同一上下文。
- Worker 默认处理一个函数；确实不可分割时可处理一个最小内聚任务，并在任务说明中写清包含的 Function IDs。

## 文档责任与恢复入口

按 [PM 路由](../../routes/PM_INDEX.md) 和 [DELIVERY 文档责任](../../core/DELIVERY.md#文档与完成责任)执行；模型、正式 Session、并发和合并规则只引用 DELIVERY，不从历史任务复制。

- PM 维护本 README 的领域合同、能力/阻塞、Worker 状态、接口交接和历史索引；创建 Worker 时明确允许文档路径及文档责任，验收时补齐 Worker 无权修改的领域索引与迁移。
- Worker 更新自己的任务文件、实际修改链路、Function Issue/PR 和最小验证证据；跨 ownership 的文档缺口给 PM 精确位置，不擅改全局 canonical。
- 完成前同时检查业务、接口、调用/数据流、current 与历史索引。普通产品 PR 的验收/返修/合并/收口由 integrating PM 完成，Supervisor 只核对高层生命周期。

[函数与调用导航](../../catalog/README.md)说明 active 字段和历史字段；本 README 的 Function 索引按 ID 定位 active 行。任务技术说明只保存仍有效的接口与必要证据；过时指令和错误合同删除，原始用户表达按全局对话索引保全。

## 任务目标

实现 Node Draft/Revision 生命周期、校验/编译预览/差异及 Draft Repository/REST adapters。

## 边界

**负责：**
- `internal/controller/drafts`
- `internal/controller/httpapi/drafts`
- `internal/controller/store/drafts`
- `migrations/controller/drafts`

**不负责：**
- 全局 Client 身份管理
- 最终 Xray 字段事实
- 部署执行

## 输入与交付

**主要输入：**
- PM00 platform/store core
- PM05 Xray IR contract
- PM06 compiler contract for validation/preview

**主要交付：**
- 实现 Node Draft/Revision 生命周期、校验/编译预览/差异及 Draft Repository/REST adapters。
- 自有路径中的接口、实现、迁移和必要验证说明。
- 给下游的短交接：可调用接口、DTO/command、已知限制和示例。

## 开发分段

1. **Draft/Revision Repository** — C01-F21, C01-F22, C01-F23, C01-F24, C01-F25, C01-F26
2. **Configuration Workspace 服务** — C10-F01, C10-F02, C10-F03, C10-F04, C10-F05, C10-F06, C10-F07, C10-F08, C10-F09, C10-F10, C10-F11
3. **Draft/Revision REST adapters** — C02-F17, C02-F18, C02-F19, C02-F20, C02-F21, C02-F23

这些分段是推荐顺序。代码现状允许时可以交错，但同一时间保持一个清晰的 Active Worker。

## Function 索引

| 模块 | 数量 | Function IDs |
|---|---:|---|
| C01 | 6 | C01-F21, C01-F22, C01-F23, C01-F24, C01-F25, C01-F26 |
| C02 | 6 | C02-F17, C02-F18, C02-F19, C02-F20, C02-F21, C02-F23 |
| C10 | 11 | C10-F01, C10-F02, C10-F03, C10-F04, C10-F05, C10-F06, C10-F07, C10-F08, C10-F09, C10-F10, C10-F11 |

详细签名、输入输出、调用关系、错误语义和active/历史字段区别见 [catalog导航](../../catalog/README.md)；按本表Function ID定位，旧source仅作按需证据，不覆盖current合同。

## 协作关系

**实现依赖：**
- PM00 platform/store core
- PM05 Xray IR contract
- PM06 compiler contract for validation/preview

直接caller/callee与跨PM归属按 [active调用边](../../catalog/active_call_edges.csv)精确查询，避免在本页重复维护易漂移计数。

跨 PM 接口优先用小型 type/interface/DTO/command 说明解决；Reviewer 只在边界冲突或全局重新划分时介入，不作为日常审批人。

## 分阶段依赖说明

- Draft/Revision Repository 和基础 patch/replace 可以先实现。
- PM05 [C11-F04](../PM05/workers/C11-F04.md) 与 PM06 [C17-F01](../PM06/workers/c17-f01-compile-node.md) 已分别由 #1242/#1246 交付；C10-F06 后继直接消费 CompileNode 的 final JSON/maps/warnings/Validation/Trace，不重调 F10。
## Reference 提示

| 功能问题 | 项目 | 参考内容 |
|---|---|---|
| Node/Config/Revision 关系 | `remnawave/panel` | 观察配置对象和版本关系 |
| 编辑与 round-trip | `MHSanaei/3x-ui` | 字段编辑、Raw JSON 和预览 |

只有文档不足且问题具体时才拉取源码到 `reference_projects/<owner>__<repository>/`。记录实际 commit 和查看文件即可，不需要额外审批脚本。

## 建议起步

1. `C01-F21` — `DraftRepo.GetOrCreate(ctx, nodeID)`
2. `C01-F22` — `DraftRepo.Save(ctx, draft)`
3. `C10-F01` — `GetOrCreateDraft(nodeID)`

建议起步仅为原始依赖顺序；恢复前先核对真实代码和已有接口，不重复派遣已完成能力。新Worker任务在 `workers/` 下按PM路由模板落盘，完成后同步本文件与任务证据。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。
- 本领域 current、任务证据、接口交接与历史索引已同步，跨 ownership 文档缺口已交给 owning Role 并记录处理状态。

## 当前领域合同（2026-09-12）

- 中心服务持久保存Node配置与修订，UI缓存不是唯一来源；保存返回已保存内容/标识但不更改节点运行配置。
- PM17 保存并向 PM05 提供按 stable ID 对齐的完整 typed inbound/outbound carrier，包括实际 transport/security/advanced 及协议 arm；opaque Profile.Config 不自动成为字段 provider，不发明 profile 覆盖优先级。
- 本次编译冻结 PM04 凭据、绑定与统计身份。按实际 inbound/protocol 投影 VLESS `Identity.uuid` 或 HY2 `Identity.hy2_auth`，保持 ClientID；同次 `ClientStatIdentity` 另传 PM06。C09-F08 不含凭据且不是跨 Draft/Client 原子快照，所需读接口由 PM04 提供，不让 compiler 再查 DB。
- 配置/编译输入所属持久记录承载显式 Core type、target version、APIAddress 与 raw patch presence/value（未提供不同于 JSON null）；PM07 Push 固定这些值。API 地址同源交 PM03→PM01 写入 canonical Agent config，不补默认端口、不扩张 PM02 Node patch 字段。
- 向PM07提供本次Push所选的确定配置内容与标识，编译/差异由PM05/PM06提供；已保存目标与节点实际运行标识分开，应用结果不能覆盖未Push的新编辑。
- Draft/Revision不拥有用户身份、额度账本或部署执行；Traffic策略由PM10独立保存，节点手工配置不反向合并中心。

## 当前状态

[Tracking #1253](https://github.com/wcyws/xui/issues/1253) 与 [C01-F21 task](workers/c01-f21-persistent-draft.md) 是本轮恢复入口。按 [accepted Review #1249](https://github.com/wcyws/xui/issues/1249#issuecomment-5653618308)，唯一首片为真实 typed Draft GetOrCreate 与生产 migration 注册；F22 修改保存、C10 同次冻结/投影、预览及 Push 尚未交付。本片只有 GetOrCreate 空态，不生成业务默认用户/监听；Core metadata 初始未配置，raw patch presence/null/value 无损。

已交付 provider：`xraymodel.BuildNodeIR(NodeBuildInput) (NodeIR,error)` 和 `compiler.CompileNode(CompileInput) (CompiledNode,error)`，精确合同见上方两个 task。PM04 仓库已有凭据与统计身份，C09-F08 view 不含凭据；后继同次读取需要 PM04 自己提供 tx-bound 入口，PM17 持有同一短事务，不复制其 SQL/可变身份。

PM `01a09aff-188a-7b21-9566-ff704133c403`，assigned `/home/capi/.codex/worktrees/9181/xui`，Astra/medium/full-access/never；capi 自有 HOME/CODEX_HOME/config/auth 与 sudo 已核验。基线 `07220bf8762555c1482e1851daab53aeaef623b6`。唯一分支 `codex/pm17-c01-f21-196`，产品 [PR #1254](https://github.com/wcyws/xui/pull/1254)。正式 Worker `01a09b05-41d4-7f92-9b34-9dee3bc0796f` 已 materialize/native active，assigned `/home/capi/.codex/worktrees/2456/xui`，实际 state Luna/max/disabled（完全访问）/never；任务冻结提交 `1c0f110c5b29bb865881e4c2dffc0a4157ddef53`。其启动回执已收齐：capi uid1002、自有 HOME/CODEX_HOME、config/auth owner capi:root mode600、sudo -n 通过；启动核验通过。

## 接口与任务证据

- [C01-F21 typed Document / GetOrCreate task](workers/c01-f21-persistent-draft.md) → [Function #196](https://github.com/wcyws/xui/issues/196) → [唯一替代 PR #1254](https://github.com/wcyws/xui/pull/1254)；旧 [#197](https://github.com/wcyws/xui/pull/197) 已按 #1249 保全关闭。
- 六级旧 stack exact heads/逐级独有提交及 base 关系见 task 和 [tracking 保全记录](https://github.com/wcyws/xui/issues/1253#issuecomment-5653647172)。`/tmp/xui-pm17-f21-preservation` 保存 bundle/patch/metadata，`refs/pm17-preserve/pr-*` 保留；#197 分支作为 #201 base 暂停保留，其余五级不自动 rebase、不清理或称已验收。
- Document 保存配置与引用，不含 GlobalClient/Binding/ClientRefs 第二份可变真相；typed arm 复用现有 PM05 类型，领域 JSON schema/version 与中立编译输入分开。Reference 实读证据与采用/拒绝理由见 task。
- PM00 app migration 两文件仅本片单次特许，永久 ownership 不变。无 Save/Revision/Apply/HTTP/BuildController 空装配，也不改 PM04/05/06 产品或 go.mod/go.sum。
