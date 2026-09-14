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
- PM05 [C11-F04](../PM05/workers/C11-F04.md) 与 PM06 [C17-F01](../PM06/workers/c17-f01-compile-node.md) 已分别由 #1242/#1246 交付；C10-F06 直接消费 CompileNode 的 final JSON/maps/warnings/Validation/Trace，不重调 F10。
## Reference 提示

| 功能问题 | 项目 | 参考内容 |
|---|---|---|
| Node/Config/Revision 关系 | `remnawave/panel` | 观察配置对象和版本关系 |
| 编辑与 round-trip | `MHSanaei/3x-ui` | 字段编辑、Raw JSON 和预览 |

按 USER_REQUIREMENTS 的参考优先顺序，遇到实现细节先阅读适用 Reference 源码/模板，再结合 XUI 需求择优；仅在查证后仍存在具体产品取舍时上报。记录实际 commit 和查看文件即可，不需要额外审批脚本。

## 本轮交付

本轮已实现并通过PM独立验收 [C10-F01 GetOrCreateDraft / #1289](workers/c10-f01-get-or-create-draft.md)，tracking [#1253](https://github.com/wcyws/xui/issues/1253)。冻结读取服务返回持久Draft与独立只读NodeClients视图；F21初始化明确未配置，F08身份不写回Document，不承诺跨调用原子性。仅get.go/get_test.go，后继C02-F17消费。

C02-F20 [#1284](https://github.com/wcyws/xui/pull/1284)已交付，生产preview router/app已由 [PM00 #1286](https://github.com/wcyws/xui/pull/1286) 实际消费，merge `0f51283ff59d1a2a54b32f2c850b9ae55b550571`；POST从同一已迁移DB/tx构造PreviewService并返回真实完整产物与Trace。
PATCH已由 [F18 #1278](https://github.com/wcyws/xui/pull/1278) 和 [PM00 #1280](https://github.com/wcyws/xui/pull/1280) 接入真实BuildController/BuildRouter；不是Push或节点Apply。F02/F03/F06/F21/F22有效接口和证据继续保留，不恢复旧stack或旧Role。

## 完成定义

- 本范围的用户可见能力和核心内部能力已连通。
- 下游需要的接口和示例已经交接。
- 关键路径有足以证明行为的编译、单元或最小集成验证。
- 未把相邻 PM 的业务逻辑吸收到本范围。
- 使用过 Reference 时，已记录 commit、查看文件、采用和拒绝内容。
- 本领域 current、任务证据、接口交接与历史索引已同步，跨 ownership 文档缺口已交给 owning Role 并记录处理状态。

## 当前领域合同（2026-09-13）

- 中心服务持久保存Node配置与修订，UI缓存不是唯一来源；保存返回已保存内容/标识但不更改节点运行配置。
- PM17 保存并向 PM05 提供按 stable ID 对齐的完整 typed inbound/outbound carrier，包括实际 transport/security/advanced 及协议 arm；opaque Profile.Config 不自动成为字段 provider，不发明 profile 覆盖优先级。
- 本次编译冻结 PM04 凭据、绑定与统计身份。按实际 inbound/protocol 投影 VLESS `Identity.uuid` 或 HY2 `Identity.hy2_auth`，保持 ClientID；同次 `ClientStatIdentity` 另传 PM06。C09-F08 不含凭据且不是跨 Draft/Client 原子快照，所需读接口由 PM04 提供，不让 compiler 再查 DB。
- 配置/编译输入所属持久记录承载显式 Core type、target version、APIAddress 与 raw patch presence/value（未提供不同于 JSON null）；PM07 Push 固定这些值。API 地址同源交 PM03→PM01 写入 canonical Agent config，不补默认端口、不扩张 PM02 Node patch 字段。
- 向PM07提供本次Push所选的确定配置内容与标识，编译/差异由PM05/PM06提供；已保存目标与节点实际运行标识分开，应用结果不能覆盖未Push的新编辑。
- Draft/Revision不拥有用户身份、额度账本或部署执行；Traffic策略由PM10独立保存，节点手工配置不反向合并中心。

## 当前状态

本轮PM `01a09c5e-dcf0-7400-8879-167602a594d2`，assigned `/home/capi/.codex/worktrees/052e/xui`；真实Astra/medium/danger-full-access/never及capi自有HOME/CODEX_HOME/config/auth ownership、sudo uid0、GH wcyws已核验。fresh基线 `e8fd55a93c347eea84eb4121c9e047e937a2e1fc`，Function #1289 / [PR #1290](https://github.com/wcyws/xui/pull/1290)，唯一分支 `codex/pm17-c10-f01-1289`。唯一Worker `01a09c6b-b15e-7b70-8d3c-9d0cb1eb0ef2` 已自然完成并归档（native completed/error=null、archived list回读确认），assigned `/home/capi/.codex/worktrees/71d8/xui`；真实Luna/max/danger-full-access/never、自有capi环境/sudo uid0/GH已核验，从冻结commit `87eae2e9579974f81b50e5e4fba12a0fd8bbb2ad` detached实施，最终 `d14f7b96fb65f8ffe91c5fa520b9ccaf084cceeb`；无Active Worker。冻结合同及当前证据见[F01 task](workers/c10-f01-get-or-create-draft.md)。

F01 PM独立验收fixed `d14f7b96fb65f8ffe91c5fa520b9ccaf084cceeb`：五项TestGetOrCreateDraft*、gofmt/diff-check通过。真实production migration2008/SQLite/F21/F08及Client repo，创建空态、原值保存后reopen、最新身份及绑定顺序/Enabled/InboundIDs、错误零view/cause、F08失败不回滚初始化均证明。产品树 `250dd9fd4bf46525246de0b18385700f856684b8`，日志 `/tmp/xui-pm17-f01-evidence/pm-tests.log`；产品仅get.go/get_test.go，验收后仅文档更新。[PM独立验收](https://github.com/wcyws/xui/pull/1290#issuecomment-5655945670)已发布；Worker归档后71d8目录/worktree登记均无，不推断移除主体。原PR/branch/PM工作树最终状态同步tracking #1253。

F20 [PM独立验收](https://github.com/wcyws/xui/pull/1284#issuecomment-5655362586) fixed `5a0dcb23bf1885ebb86830d44b64fe749cefd8a4`：assigned f96d fresh运行7项TestHandleCompileDraft*、gofmt/diff-check PASS。真实HTTP→F06→生产migration/SQLite/PM04→BuildNodeIR/CompileNode，最终JSON与config等价、真实UUID及Trace精确指针、成功和失败持久不变/reopen、缺Draft零插入、缺Profile真实失败均证明。Worker final与验收adapter树同为 `2c42acb624d4570a015ded961e2a38cd1bcf0233`；final与验收差异仅task文档，无产品变化。日志 `/tmp/xui-pm17-f20-evidence/pm-tests.log`。两产品文件compile.go/compile_test.go；domain drafts/store/既有PATCH/common/router/app/migration不变。

F20 README/task/catalog已随#1284收口，生产preview已由#1286消费。前轮PM/Worker自然结束归档及分支/worktree终态见[tracking最终回执](https://github.com/wcyws/xui/issues/1253#issuecomment-5655383179)。全局STATUS/archive由Supervisor维护。

F18 / #1277 CLOSED / [#1278 MERGED](https://github.com/wcyws/xui/pull/1278) `99f94bda`；[PM独立验收](https://github.com/wcyws/xui/pull/1278#issuecomment-5654986123) fixed `da9aded44d86689342ee68ad94065bbf993011b8`，5项HTTP测试证明真实保存、版本2至7、RawPatch三态大数、坏输入不写。验收/final/merge adapter树 `bb69302f64c074e02ea19bcc0a78a18da3ffe898`，前轮Role与分支已收口，完整合同和证据见[F18 task](workers/c02-f18-patch-draft-http.md) / [最终回执](https://github.com/wcyws/xui/issues/1253#issuecomment-5655007804)。该handler已被PM00 #1280实际消费，merge `0ff2f4c795fef5f804ab82dbe89a8a70db9cbe16`；[装配验收](https://github.com/wcyws/xui/pull/1280#issuecomment-5655134613)与[收口](https://github.com/wcyws/xui/issues/17#issuecomment-5655162562)为持久依据。

C10-F02 / #1273 CLOSED / [#1274 MERGED](https://github.com/wcyws/xui/pull/1274) `94515d2c`，[F02 task](workers/c10-f02-patch-draft.md)保留独立验收fixed `e9d8987f`、真实连续patch→reopen及4项测试证据；drafts树 `e6b71099bc899a11d84d4fb820464d992a73c979`。前轮PM/Worker已结束归档，本轮不重新实施。

C10-F03 / #1269 CLOSED / [#1270 MERGED](https://github.com/wcyws/xui/pull/1270)，merge `51b460e3471036dba287cd9c2e0dbba2d4dbdf2f`；完整替换保留caller Version，真实保存与独立验收见 [F03 task](workers/c10-f03-replace-draft.md) 和tracking。旧Worker自然完成并归档；不会重新实施。

[C10-F06 / #1263](workers/c10-f06-compile-preview.md) 与 [PR #1264](https://github.com/wcyws/xui/pull/1264) 已合并收口；固定验收/产品树/生命周期见 task 与 tracking [最终回执](https://github.com/wcyws/xui/issues/1253#issuecomment-5654355055)。无旧 Active Worker。

已实现 `drafts.NewPreviewService(tx, draftReader, clientReader)` 与 `CompilePreview(ctx,nodeID) (compiler.CompiledNode,error)`；store/drafts 新增 `GetTx(ctx,tx,nodeID)` 纯读。同一 WithTx 读取持久 Document 和 PM04 真实 bindings/GlobalClient，成功结束后按 Enabled/显式 InboundIDs 与实际协议投影，独立统计身份另传，再一次 BuildNodeIR→CompileNode。Core/target/API/patch 来自同次 Document；旧未实现 target 参数依据 #1249/F21 持久同源合同精确化，不引入 override。没有 Profile provider 时保留真实 resolver 引用失败，不捏造 Profile。完整路径/边界/最小验证见 task。

C01-F22 / [#200](https://github.com/wcyws/xui/issues/200) / [PR #1259](https://github.com/wcyws/xui/pull/1259) 已合并收口，独立验收见 [task](workers/c01-f22-save-draft.md) 和 tracking；无旧 Active Worker。

`Save(ctx context.Context, input drafts.Draft) (drafts.Draft,error)` 已实现真实单次 WithTx UPDATE 并读回，保存 caller Version、数据库 CreatedAt 和本次 UpdatedAt；NotFound 不插入，结构/编码失败不改原行，错误零值且保留 cause/不回显 document。RawPatch absent/null/value、大数文本、typed/Core 原值保存；不编译、不补默认或推进 applied。产品仅新增 store/drafts/save.go、save_test.go，repository.go/F21/types/schema/app 均未改。

F21 [#1254](https://github.com/wcyws/xui/pull/1254) 已 MERGED、#196 CLOSED，交付 `storedrafts.NewRepository(db,tx)`、`GetOrCreate(ctx,nodeID) (drafts.Draft,error)` 与生产 migration 2008。实体及 Document 字段、schema/serialization 见 [F21 task](workers/c01-f21-persistent-draft.md)。新建明确未配置空态，无 Core/版本/API/用户/监听默认值；RawPatch 三态与大数文本保持。F21 独立验收及已结束 Role/清理证据留在 task 和 tracking，不恢复旧 Role。

PM05 BuildNodeIR、PM06 CompileNode 已交付。PM04 #1262 已补事务读取，C10-F06 已实际消费；完整替换 service C10-F03 已交付；PATCH的HTTP/app已由#1280装配；preview已由#1286生产装配；其余 C10 编辑服务、PM07 Push 与 PM03→PM01 同源 Agent writer 留后继。F22 保存不推进 applied、不改 PM04/PM10，preview 同样无持久副作用。

## 接口与任务证据

- F22 固定验收 head `7e46aa629e73fa13b779b521c8f0cb8b995fd6a3`、Worker final `eadb0086b22faa37c7303b75087b543c64f1c7c4` 与 merge store/drafts tree 同为 `5f58fe7c9b7e6bc5e98fd02a70ade07103b76025`；真实迁移→创建→保存→reopen、typed/Core/patch、失败保行通过，证据见 [F22 task](workers/c01-f22-save-draft.md) / [PM 验收](https://github.com/wcyws/xui/pull/1259#issuecomment-5653885476)。旧 Role 归档、本轮旧分支已清理，不恢复。
- 六级 stack exact heads/逐级独有提交及base关系见 [F21 task](workers/c01-f21-persistent-draft.md#旧-stack-保全) 和 [tracking保全记录](https://github.com/wcyws/xui/issues/1253#issuecomment-5653647172)。F21/F22 保全时 bundle verify complete history，GitHub 与 refs exact；`/tmp/xui-pm17-f21-preservation` 和 `refs/pm17-preserve/pr-*` 保留。#197/#201 分支及后四级不自动 rebase/清理，不称已验收。
- C10-F06 Reference 实读 3x-ui `2730e4d` 的 xray.go/setting.go，采用持久配置与中心身份分离、逐入站协议投影，拒绝默认端口/展示身份/资格副作用/healing；详见本次 task。无新 Reference ID、无 pin 变更、无 workaround。

## 下游最小消费示例

F01 为下一 C02-F17 提供读取接口（HTTP/router/app 尚待该后继交付）：

```go
tx := storecore.NewTransactor(db)
reader := drafts.NewGetService(
    storedrafts.NewRepository(db, tx),
    clients.NewNodeClientListReader(storeclients.NewRepository(db, tx)),
)
view, err := reader.GetOrCreateDraft(ctx, nodeID)
```

`db` 由caller迁移和持有。`DraftView`仅 `Draft drafts.Draft`（JSON `draft`）与 `NodeClients []clients.NodeClientView`（JSON `node_clients`）；嵌套身份复用PM04原字段/顺序，不包含协议凭据。编辑保存使用 `view.Draft`；NodeClients只读、不进入Document。F21缺行创建version1未配置空态，已有配置/version/时间原样；其后F08读取失败返回零view和原error，已经提交的初始化保留。无跨调用原子性或编译/Push快照承诺，不调用Save或推进applied。完整合同及最小验证见[F01 task](workers/c10-f01-get-or-create-draft.md)。

F20 已由PM00 #1286在真实Controller中接线：

```go
tx := storecore.NewTransactor(db)
preview := drafts.NewPreviewService(tx, storedrafts.NewRepository(db, tx), storeclients.NewRepository(db, tx))
mux.Handle("POST /api/v1/nodes/{id}/draft/compile", httpdrafts.NewCompileHandler(preview))
```

PM00 #1286已在Services注入 `httpdrafts.DraftCompiler`，BuildController用同一已迁移DB/transactor构造preview，BuildRouter注册上述method/path。handler本身不创建依赖。请求body `{}`；common.DecodeJSON解码空结构，unknown字段与null依既有decoder接受但不成为override；空body/错误类型/尾随值400。成功200 common envelope的data保留全部12项CompiledNode，顶层snake_case，`json`为最终JSON对象（RawMessage）、其余嵌套结构按provider原值；包含真实config/maps/warnings/validation/trace。错误沿common映射且直接方法保留cause，不增加API_DRAFT_COMPILE错误码。真实HTTP/DB验证及自然收口见[F20 task](workers/c02-f20-compile-draft-http.md)。

F18 HTTP adapter 已由 PM00 #1280 在真实Controller中接线：

```go
repository := storedrafts.NewRepository(db, storecore.NewTransactor(db))
patcher := drafts.NewPatchService(repository)
handler := httpdrafts.NewPatchHandler(patcher)
mux.Handle("PATCH /api/v1/nodes/{id}/draft", handler)
```

`httpdrafts` 为 `internal/controller/httpapi/drafts`。PM00 #1280已在 `httpapi.Services` 注入 `DraftPatcher`，在 `BuildController` 使用已迁移的同一DB和现有transactor构造repository/service，在 `BuildRouter` 注册上述method/path。handler不会创建repository或数据库；真实Controller HTTP保存与reopen由该PR独立验收。

body例：`{"outbounds":[],"raw_patch":{"present":true,"value":null}}`；其他两组保留，`[]`清空出站，raw patch明确为JSON null。移除raw patch用 `{"raw_patch":{"present":false,"value":null}}`；省略raw_patch保留原组。成功data为真实 `drafts.Draft`，snake_case字段与typed Document保持一致；空body错误，空对象则保存递增。四组null拒绝，未知字段按既有adapter忽略而不修改身份/策略/版本。详细错误/版本/事务边界见[F18 task](workers/c02-f18-patch-draft-http.md)。


局部编辑保存：

```go
tx := storecore.NewTransactor(db)
repository := storedrafts.NewRepository(db, tx)
patcher := drafts.NewPatchService(repository)
saved, err := patcher.PatchDraft(ctx, targetNodeID, drafts.Patch{
    Outbounds: &editedOutbounds,
})
```

`db` 为已完成真实Controller migration的数据库；caller明确提供目标和编辑后的完整typed outbound列表。其余Inbounds/Core/RawPatch保持已保存值，F02读取版本后加一并持久返回；指向空列表可清空，nil字段保留。Core与RawPatch同样按完整字段组显式替换。Patch无Version/Schema/Traffic Policy/Quota/PM04身份字段；F18/#1280已把该service接入真实Controller HTTP；Push留后继。F21缺行初始化为1，本次patch保存为2；空Patch仍递增。两个repo调用各自事务，无跨调用原子性/CAS或并发合并保证。

完整替换保存：

```go
tx := storecore.NewTransactor(db)
repository := storedrafts.NewRepository(db, tx)
replace := drafts.NewReplaceService(repository)
saved, err := replace.ReplaceDraft(ctx, drafts.Draft{
    NodeID: targetNodeID, Version: version, Document: document,
})
```

`db` 为已迁移的真实 Controller DB，目标 Draft 必须已存在；需要初始化时由 caller 显式调用 GetOrCreate。caller 决定目标 NodeID/Version，Document 整份替换；返回数据库实际值，missing 返回 NotFound。C08-F05/C10-F04/C27-F06 后继接入必须遵循此责任，本片没有实现这三个 caller。基础 schema 可保存尚未可编译的编辑，实际编译检查仍由预览承担。

既有编译预览：

```go
tx := storecore.NewTransactor(db)
preview := drafts.NewPreviewService(tx, storedrafts.NewRepository(db, tx), storeclients.NewRepository(db, tx))
compiled, err := preview.CompilePreview(ctx, nodeID)
```

`db` 为已完成真实 app migration 的同一 Controller DB。Draft 必须已由 GetOrCreate/Save 配置；目标/Core/API/patch 从保存值读取。接口返回完整 `compiler.CompiledNode`，无外部 Profile provider 时传播真实引用错误。此示例是可用的 repository 配套形状；F20消费该service，preview生产router/app已由PM00 #1286接入。

Zcode 回执：`none`（F01为C02-F17下一必需provider；fresh #287仅新增Reference ID触发，本次沿用3x-ui，无新ID）。既有#291/#1265已由PM06独立验收合mirror，不是本片依赖。

### C02-F17 当前交付（2026-09-14）

GET `/api/v1/nodes/{id}/draft` 已由 PR #1294 合并（产品树 `8b7f97d1`）。Worker `01a09eb0` 在 Luna 403 后按既有授权于同一任务切换 Terra/max，最终自然完成并归档。PM fixed head `8b7f97d1` 独立运行 `/home/capi/.local/go1.27.1/bin/go test -count=1 ./internal/controller/httpapi/drafts`（全部通过）及 `git diff --check`。适配器一次调用 F01，返回真实 DraftView；F01 缺行初始化、F08 失败保留初始化，适配器自身不新增副作用。PM00 后续负责 router 装配。Zcode: none（该 provider 已由 Codex 主线完成，无需投递）。
