# 已保存配置对中心最后确认应用版本的结构化 Diff — #1837

## 目标、职责与当前任务

合同 v1；integrating PM `PM17-1837`，直属 `SUPERVISOR`；能力 [#1837](https://github.com/wcyws/xui/issues/1837)、领域 [#1253](https://github.com/wcyws/xui/issues/1253)、母目标 [#1403](https://github.com/wcyws/xui/issues/1403)。源基线 `c237004ee169db89513a7605efcd2fd23ff8ed84`，唯一产品 branch `codex/pm17-draft-diff-1837` → main，唯一产品 PR 由 PM 创建、终验、合并。

结果：现 Xray 工作区显式读取当前中心已保存配置及引用身份，对本次读取的 `last_applied_revision` 原不可变版本，显示业务对象/字段与最终 JSON 的增删改及双方出处。不是浏览器未保存文本的比较，也不证明 Node 此刻仍运行该版本。涉及 C01-F24/C10-F07/C02-F21 及 C29-F04 的 Diff consumer 子集。

PM assigned `/work/xui/.worktrees/pm17-draft-diff-1837`，正式 thread `01a10454-8d1b-7962-b0c0-49fb6816a551`，实核 Sol/max、never/full、自有 root HOME/CODEX_HOME/认证。唯一 Worker 标识 `WORKER-PM17-1838`，直属 `PM17-1837`；assigned `/work/xui/.worktrees/worker-pm17-draft-diff-1837`，从含本合同的冻结提交分配 **detached** 树，不建立第二条产品 branch/PR。Worker task [#1838](https://github.com/wcyws/xui/issues/1838)；启动 exact commit、thread/turn/实际配置由 PM 在 #1837/#1253 与自有 `.local/pm17-draft-diff-1837/` 登记。

Worker 初始 `gpt-6.1-sol/xhigh`、never/full：数值/presence 保真、两层差异及前后端状态需共同判断，选择默认至上限之间的 xhigh；不创建辅助 agent。当前与原 turn 恢复规则只引 [DELIVERY](../../../core/DELIVERY.md)。通信只用 `/work/xui/tools/role-mailbox/role-mailbox`，原箱 `/work/xui/.local/role-mailbox/state.sqlite3`；操作见 [通信与续跑](../../../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑)。首次启动核本人配置/独立可见性/cwd/detached/HEAD/环境/指派 hash 并 report status。

## 完整适用合同与生产链

从 [docs/README](../../../README.md) 完整 USER_REQUIREMENTS/DELIVERY 进入本任务；读 PM17 current 的领域合同/接口示例，本文件全文，以及 PRODUCT“高级配置与用户身份”“中心保存与节点应用”“两层流量与限制”“流量计数清零语义”，ARCHITECTURE“总体框架”“Xray配置有单一生成路径”“依赖方向”。完整直接 provider 合同为 [F06 Frozen](c10-f06-frozen-compilation.md#冻结范围)、[F23 typed revision](c01-f23-create-revision.md#冻结合同)、[F08](c10-f08-create-revision.md#冻结最小合同)；现网页保存/编译消费见 [PM16 task](../../PM16/workers/draft-workspace-ui.md#完整消费行为)。只读相关 current，不展开全部 PM/历史。

唯一根链：`PreviewService.CompileFrozen(ctx,nodeID)` 一次短事务读取 Draft/Bindings/完整 Clients，事务后真实 IR/CompileNode → 同次 `Frozen.Draft.LastAppliedRevision` → `Repository.GetRevision` 原不可变 Frozen → `DiffService.DiffAgainstApplied` → 已注册 GET → `restApiClient.diffDraft` → 原 Xray 工作区。历史不使用当前身份重编译，不重读 Draft/applied 拼接快照；历史不可变读取不增跨库事务。PM 在同库 BuildController 复用既有 preview/repository 注入 DiffService，BuildRouter 注册原规划 endpoint。C09-F08 不含凭据且不原子，本题调用改为 C10-F06；其他 future caller 保留。

纯读：不得初始化/保存 Draft、生成 revision/Task、推进 applied、写身份/Binding/A/B、调用 SSH/Push。无新持久状态/migration、默认值、缓存、polling、retry、Profile、版本列表/恢复或完整表单。

## GetRevision 精确合同

`(*storedrafts.Repository).GetRevision(context.Context, string) (drafts.NodeRevision,error)`。直接 caller-owned DB `SELECT revision_id,node_id,frozen,created_at FROM node_revisions WHERE revision_id=?`，不用 WithTx，不要求 tx runner；缺行 NotFound 并保留 `sql.ErrNoRows` cause。只读 typed Frozen 原值，经现 `decodeFrozenCompilation`/UseNumber 保 Config 大数、Compiled.JSON 与 RawPatch 数字文本/三态。CreatedAt 按 RFC3339Nano 解析并 UTC，源 Draft 时间保持。

沿 repo 现风格处理无效 ID/context/取消/缺 DB；编码、SQL、时间或持久 NodeID/Frozen.Draft.NodeID/Compiled.NodeID 不一致为真实读取失败，零 NodeRevision、稳定 `drafts.revision_repo_get_failed`/`REVISION_REPO_GET`，保 cause，诊断只含 op/phase/opaque IDs，不回显配置/凭据。不复验 Compiler，不插入/补全旧行或修历史。

旧 #210/PR #211 (`cf9c871c6cfb46436c8e3829fb144452e7d200d1`) 仅承接纯读、missing cause、UTC、无需 tx 的有效观察；其旧 Revision/Payload/RevisionNumber schema 不采用，不盲合旧 stack。#211 是 OPEN #213 的 base；所有指定旧 refs/树/bundle/VM/shared.local 保全，PM 仅在新完整成果交付后关闭 #210/#211 superseded，不删分支/ref/旧树。

## DiffService 与两层差异

公共构造 `drafts.NewDiffService(compiler FrozenCompiler, revisions RevisionReader) *DiffService`；窄接口分别只需 `CompileFrozen(context.Context,string)(FrozenCompilation,error)`、`GetRevision(context.Context,string)(NodeRevision,error)`；方法 `DiffAgainstApplied(context.Context,string)(DraftDiff,error)`。

先取得一次真实 Frozen，成功后只取其中 applied ID；为空返回明确不可比较状态。非空读原 revision，必须历史 Frozen.Draft.NodeID 与 Compiled.NodeID 同本次 nodeID；错 Node 返回 CodeConflict，details 只给 node/revision/phase，不比较错误历史。不用 DraftVersion 相等跳过身份或 JSON 差异。provider/当前真实编译失败原 cause，零 DraftDiff；历史 JSON 解码/投影失败真实私有错误，不能降为 no changes。

差异方向为 **历史 applied → 当前中心已保存输入**。响应 Go/JSON 字段固定：

```text
DraftDiff {
  node_id: string,
  status: "compared" | "no_applied_revision",
  current: {node_id:string, draft_version:int64, updated_at:RFC3339Nano},
  applied: null | {node_id:string, revision_id:string, draft_version:int64, created_at:RFC3339Nano},
  changed: null | boolean,
  business_changes: BusinessChange[],
  json_changes: Change[]
}
Change { operation:"add"|"remove"|"replace", path:string, before?:JSON, after?:JSON }
BusinessChange { section:"core"|"raw_patch"|"inbounds"|"outbounds"|"bindings"|"clients",
                 object_id?:string, operation, path, before?, after? }
```

`compared` 时 applied 完整且 changed 为两个数组任一非空；相同返回 false 与 `[]/[]`。`no_applied_revision` 时 applied/changed 均 null，两个数组仍为 `[]`，UI 明确“无中心确认应用版本，无法比较”，不能显示“无差异”。current/applied 提供各自真实 Node/version/时间，不用当前时间伪造来源。

JSON 层只比较历史 `Frozen.Compiled.JSON` 与本次 `Frozen.Compiled.JSON` 原产物；按 JSON 对象递归并字典序遍历 key，数组按原位置递归、尾部增删，不排序/集合化数组。不产可执行 patch，不引入 LCS/move/copy 或恢复机制。路径遵循 [RFC6901](https://www.rfc-editor.org/rfc/rfc6901) 转义 `~0/~1`，根路径空串。类型变化是 replace，缺 key 与 null 不相等。数字用 UseNumber，保精确数字文本比较与输出；无 float64 舍入，`2.370` 与 `2.37` 可作为数字文本变化，不承诺数学数值归一。对象空白/key 顺序不制造差异。before/after 用 RawMessage 保数值，缺侧字段省略，实际 null 必须输出 `null`；不以 omitempty 吞 false/0/null。

业务层读取同次源 Document、Bindings、完整引用 Clients，与历史 Frozen 对应值比较，不从最终 JSON 反建业务层。core/raw_patch 保原 typed 字段及 presence/value；inbounds/outbounds 按稳定 ID 对齐原完整 carrier，新增/删除给完整对象，已有对象递归定位字段。单独 path `/order`（无 object_id）报告 inbound/outbound ID 原顺序改变，避免 keyed 对齐吞顺序。bindings 按 ClientID 对齐，只比较 NodeID/ClientID/InboundIDs/Enabled；clients 按 ID 对齐，只比较 Name/Email/VLESSUUID/HY2Auth/XrayUserStatIdentity。对象 ID 为 object_id；对象内 path 从空根起。client/binding 本身读取顺序及 CreatedAt/UpdatedAt、Draft version/time/applied 不作为业务差异；它们不是配置改变。Binding.InboundIDs 与所有字段内数组保持顺序。业务层即使 JSON 不变也保真实源变动；无协议、用户、策略的第二份权威。

## HTTP 与网页消费

`httpapi/drafts.DraftDiffer` 窄接口是 DiffAgainstApplied；`NewDiffHandler(differ)`/`HandleDiffDraft(w,r)` 与现 handler 相同的 ServeHTTP/error cause/writer 处理。bodyless `GET /api/v1/nodes/{id}/draft/diff`，无输入 override，不调 DecodeJSON。成功共用 200 envelope；missing Draft/revision 404 NOT_FOUND，wrong Node 409 CONFLICT，generic invalid 400 INVALID_ARGUMENT、unavailable 503 UNAVAILABLE；当前 Compiler/私有码沿现 common 映射（通常 500 INTERNAL_ERROR），保 code/request_id/safe details，不新建 common code。无 applied 是 200 的明确不可比较 DTO。

API 方法 `diffDraft(nodeId): Promise<Result<DraftDiff>>`，路径编码，同源 GET 无 body，沿现 lossless parse/stringify；DTO parser核结果必须可区分两个状态、正确出处和 change 的 absent/null，不把 malformed/no-applied 错包当空差异。新 mock/unavailable 方法如实 unavailable，保原 mock/rich/fallback。

在当前 DraftEditor 增显式 `Compare saved Draft with last confirmed applied revision` 动作。每次一次后端 GET，独立显示本次 current/applied 元数据、业务与 JSON 两组变更（operation、section/object/path、before/after，缺侧明确 missing）。保大数与 null；有差异/确实无差异/无应用版本/错误各自真实。文案明确 saved backend input、unsaved text excluded、central confirmation does not prove live Node state。不会先 Save/reload/compile browser 文本；即使本地编辑 JSON 暂时不合法，只读比较仍可运行。

比较不覆盖/保存本地编辑。操作开始清旧 Diff；错误、保存/重读、Node 切换使旧结果不能冒当前；编辑可清旧结果，且未保存提醒保留。pending 时沿现忙态禁重复/切换，卸载后的结果不能落入新 Node。原 Save/validate/compile/显式 Push link 及 rich/mock 区保留，不增编辑器/依赖。

## 单写者、Worker 子集与完成证据

Worker 可写：`internal/controller/drafts/**`、`internal/controller/store/drafts/**`、`internal/controller/httpapi/drafts/**` 中本 GetRevision/Diff/直接测试；`web/src/pages/XrayPage.tsx`、`web/src/features/xray/**`、`web/src/api/{ApiClient.ts,types.ts,index.ts,restApiClient.ts,mockApiClient.ts,unavailableApiClient.ts}` 及 `web/tests` 本 consumer 直接测试；本 task **Worker 证据**章节和自己的 ignored `.local/`。不改变现保存/compile/revision/apply业务；不能改 app/router/catalog/current/package/migration/PM04/PM10/compiler/Node/Push 或删除业务/fallback。确需多路径/合同修正先向 PM 给证据。

PM 单写生产 app/controller.go、controller_test.go/本 Diff integration test，httpapi/router.go/router_test.go 及指派的 PM17/PM16 current、STATUS/ARCHITECTURE、本 task 其他章节与精确 catalog/API字段。完整允许路径以 #1837 指派为准，不扩权。Worker 首次 handler→真实 migrated SQLite/Draft/Client/CompileFrozen/revision 的集成证据 report checkpoint；PM 能力级正常 Controller/嵌入 SPA 证据再给 Supervisor checkpoint，无 blocker 继续。

最小证明：真实生产 provider 建 revision/applied 基线（明确披露这是准备数据，不称本题 Node Apply）；随后保存 Draft/实际更新身份，业务和最终 JSON 差异准确，未改 DraftVersion 的身份变化仍可见，原历史/同库重开不变；相同、raw 三态/大数/数组顺序、缺 applied/错误历史 Node/真实编译失败按关键行为证明。所有 Diff 前后 Draft/Client/Binding/applied/Task/revision/A/B 持久内容和数量不变；缺 Draft 不初始化。Go只跑本包及实际受影响 app/router，Web typecheck/build/直接 REST与组件行为；无全仓、覆盖率或额外矩阵。

PM 独立检查 exact head diff/provider-consumer/数据流，亲验正常 Controller+migrations+SQLite+生产嵌入 SPA 的来源、业务/JSON差异、关键失败与纯读，以及本地未保存文本/错误/切换不冒旧结果。无需 SSH/Node Apply/旧 VM/fixture。证据全在各自 `.local/`，不输出凭据/DB。Worker 小步验证后提交，返回有序 commit/路径/最小验证与证据，delivered 后自然 final；不创建PR、不等待PM批准。PM 集成唯一产品PR、终验/merge/current/tracking、旧210/211替代，随后 Worker 自然终态/accept/archive读回及干净树回收（ignored先整体保全），才整个能力 delivered。PM 自身归档/资源交Supervisor，所有指定旧资源原样保全。

Zcode：规划 fresh 四公开 label 的 Issue/PR 均空；GetRevision/DTO/UI 是同一主线结果必需项，准备/验收与直接实现相比不节省成本，不拆出去等，不造mock/sidecar任务；none。

## Reference

实际 pin/文件与采用拒绝见 [REFERENCE_NOTES](../REFERENCE_NOTES.md)，Worker 自己读取适用源码后在下节记简短结论。参考只支持普通结构/交互选择，XUI applied/pure-read/身份来源以本合同与 PRODUCT 为准。

## Worker 证据

唯一 `WORKER-PM17-1838` 于 2026-10-04 完成本任务子集；直属 PM17-1837。实际 thread `01a1045c-fac4-7812-8d71-a9aa131f3716`、首 turn `01a1045c-fb89-7081-b5c6-af26db44791c`，`gpt-6.1-sol/xhigh`、never/danger-full-access；root 自有 HOME/CODEX_HOME/config/auth，未输出认证内容。assigned cwd、detached 基线 `c4dc40a01c4cbe35244d0c00f5b2b501a3f3bac9`、v1 原任务 SHA256 `922642e2654c0604ef7636ad5733213177316be395bbd49e8deb678cd46d37f0` 与 thread/list 独立可见性已核；入口/规则哈希和实际 turn metadata 见 [startup.json](../../../../.local/pm17-draft-diff-1837/worker-evidence/startup.json)。未创建辅助 agent、第二 branch/PR，也未 push。

已验证提交按次序交 PM 集成：

| Commit | 结果与路径 |
|---|---|
| `958e9741a4a7f71007a46316bf8d2267445450ec` | store/drafts `get_revision.go` 与直接测试：caller-owned DB 原 Frozen 读取，无 tx runner；完整载体/UseNumber/RawPatch、缺行 cause、UTC、读取失败零值、重开不变。 |
| `22b10292ae602678681db7cdc5151a91ba6e2928` | domain drafts `diff*.go` 与 HTTP drafts `diff*.go`：一次当前冻结、原 applied 历史、业务/最终 JSON 两层结构化差异及 bodyless adapter，含真实新库集成。 |
| `1ddf331c21227a4f81a8bd9af584c458991fb5aa` | 六 API 文件、XrayPage、新 `features/xray/DraftDiffPanel.tsx` 与两个直接 Web 测试：lossless DTO、显式只读比较、真实来源和四种结果、保留未保存文本、清旧结果与卸载隔离。 |

文档提交与 exact final head 在 [delivery.json](../../../../.local/pm17-draft-diff-1837/worker-evidence/delivery.json) 和原消息箱 delivered 中绑定；本节以外冻结任务正文不变。app/controller、router、current/catalog、migration/compiler/身份/策略/Push 未修改；没有删除业务或 fallback。

Reference 自己实读并核 pin：3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的 JsonEditor、useXraySetting、XrayPage，采用显式读/保存分离与只读值展示，不引入其编辑器、默认模板和保存重启；Remnawave panel `79a7542f5929734a67b8bfb5c381261aff0d9584` config-profiles 文档及 backend `b22970cc88481a7e278b5767721672a18f8b2ada` entity/repository，采用明确实体/引用来源，不把 mutable update 当历史；jsondiff `cc662875ff5888a22ab73d512826040d81b67811` differ/equal/pointer 与 [RFC6901 §§3–4](https://www.rfc-editor.org/rfc/rfc6901#section-3)，采用 sorted key union、UseNumber 与 pointer 转义。本题数组按原索引展示增删，未采用可执行 patch 的重复 removal/`-` append、LCS/move/copy，也没有新依赖或复制 Reference 源码。

最小验证：

- `go test ./internal/controller/store/drafts ./internal/controller/drafts ./internal/controller/httpapi/drafts -run '^(TestGetRevision|TestDiff)' -count=1` PASS，见 [backend-tests.log](../../../../.local/pm17-draft-diff-1837/worker-evidence/backend-tests.log)。公共 DiffService 证明 exact numbers/数字文本、missing/null/false/0、转义与根路径、数组位置/尾增删、稳定 ID/对象顺序、忽略时间与读取顺序、raw 三态和源层独有变更；真实失败不降为无差异。
- [diff_integration_test.go](../../../../internal/controller/httpapi/drafts/diff_integration_test.go) 在全新临时 SQLite 用生产 OpenControllerDB/14 条 migrations（2014）、Draft/Client/Binding providers，一次原 CompileFrozen → 原 RevisionService 创建一次历史并 SetAppliedRevision **准备中心基线**；这不是 Node Apply。随后真实 ClientUpdater 在相同 DraftVersion 改身份，PatchService 保存配置，两层准确返回；历史原值及同库重开不变。每次 handler GET 前后 fingerprint 全部迁移表内容及数量（A/B/Task 有准备数据），成功/无 applied/404 缺 Draft或历史/409 错历史 Node/真实 Compiler500 均不写。日志 [diff-http-integration.log](../../../../.local/pm17-draft-diff-1837/worker-evidence/diff-http-integration.log)；首次真实集成 checkpoint 已经原箱报告，message `691`，无 blocker 继续 Web。
- Web `npm run typecheck`、`npm run build`、`node web/tests/draftDiff.contract.test.mjs`、`node web/tests/XrayDiff.component.test.mjs` PASS；原 `restApiClient.contract.test.mjs` 与 `XrayPage.component.test.mjs` 直接回归 PASS。见 [typecheck](../../../../.local/pm17-draft-diff-1837/worker-evidence/web-typecheck.log)、[build](../../../../.local/pm17-draft-diff-1837/worker-evidence/web-build.log)、[REST](../../../../.local/pm17-draft-diff-1837/worker-evidence/web-diff-contract.log)、[component](../../../../.local/pm17-draft-diff-1837/worker-evidence/web-diff-component.log)。Web 直接测试模拟 REST，仅证明 DTO 和交互，不冒称生产嵌入 SPA 终验；组件证明 invalid unsaved 文本仍可比较且不保存/覆盖、双方元数据、大数与缺侧、真实四态/错误、edit/save/reload 清旧结果、pending 禁重复/切换、切 Node 后 late 响应不显示且不解除新 Node 忙态。

Worker 数据流与授权路径自查完成；无未完成债。PM 接 `NewDiffService(preview, repository)` → `NewDiffHandler` 到唯一生产 Controller/router，进行独立正常嵌入 SPA 验收、唯一 PR/merge/current/tracking 与 accept/archive/资源收口。本 Worker 不执行 SSH/Push/旧 VM/旧 stack fixture，也不管理其他 Role 或 Zcode；现所有 ignored/旧资源保留，自己的 `.local/worker-pm17-1838/` 供 PM 随工作树整体保全。

## PM独立验收与交付

PM 在唯一产品 branch 按序集成 Worker exact final `12cdd6d16884d9f812f0058abf480f986618057c`，19 个产品代码 blob 与 Worker 完全一致；冻结正文未改。PM `d26f8e75` 在正常 BuildController 同 DB/preview/repository 构造 DiffService，经 Services.DraftDiffer 注册 bodyless GET；route_count=36。唯一 Worker 已自然 final/completed、由 PM 独立验收 accept（原消息 692）；归档读回、资源保全/回收、唯一 PR merge 及旧210/211替代以 [#1837 最终回执](https://github.com/wcyws/xui/issues/1837) 为准，不恢复1835或旧 stack。

PM 亲验生产 `web/build-production.sh` 构建的 executable 内嵌 SPA `/nodes/diff-good/xray`，正常 Controller、14 条 migrations/SQLite、真实 PM04 身份与原 IR/Compiler：10 项证明、8 次网页 bodyless Diff GET，另缺 Draft GET。相同返回 compared/false；未保存 core 文本 `{` 保留且不进入比较；生产 PATCH 身份在 current/applied DraftVersion 均2时仍显示 clients/VLESSUUID 和最终 JSON 的真实变动；网页 Save raw_patch 后 current=3/applied=2，业务和 JSON 两层准确保大数 `9007199254740993123→9007199254740993124`、转义 pointer、false/0、缺侧/null及数组顺序。raw patch 对象 null 由原 merge 语义处理，业务源层仍保留，最终 JSON 层只比较实际编译产物。无 applied 是显式无法比较；缺历史404、错 Node409、真实 Compiler500和缺 Draft404保持失败，页面无旧结果。每次比较前后所有14张迁移表的逻辑内容及数量指纹完全相同；无 Draft 初始化、保存、Task/revision/applied/策略变化。原历史 Frozen 同库经 GetRevision 重开 7477 字节完全相同，SHA256 `f17e541f3d65fed0a7d66675b68b14bfa4345e571edd58f72eb417579b24bac5`。

基线是全新自有 SQLite 中用原 production CompileFrozen/CreateRevision/SetAppliedRevision 显式准备，缺历史/错 Node 两个负例仅 fixture SQL；不称 Node Apply。正常 executable 的既有 startup polling 对预备回环 port9 返回 connection refused，无 Node 会话/Apply；Diff 本身不连接 SSH/Push。没有跑旧 fixture、VM或 Apply 矩阵。真实 HTTP 来源和浏览器证明见 [验收摘要](../../../../.local/pm17-draft-diff-1837/accepted-run/spa-acceptance.json)、[历史重开](../../../../.local/pm17-draft-diff-1837/accepted-run/history-proof.json)、[两层页面](../../../../.local/pm17-draft-diff-1837/accepted-run/spa-two-layers.png)，5 张截图、请求及各次全库指纹保留在同目录，配置/DB/凭据不公开。

PM 定向 Go 覆盖 drafts/store/drafts/httpapi/drafts 及真实 app/router；[app integration](../../../../internal/controller/app/draft_diff_integration_test.go) 从真实持久 Node/身份/关联经生产路由证明相同、相同版本身份变动、原历史、缺 Draft与编译失败全表不写。Web typecheck、两个 Diff REST/组件测试、既有 REST/Xray 直接回归及 production build 均通过；REST fixture只是直接测试，生产终验另有上述嵌入 SPA 证据。Worker 子集接受依据见 [PM验收包](../../../../.local/pm17-draft-diff-1837/pm-worker-acceptance.json)，完整 Worker ignored 树保全为 `.local/pm17-draft-diff-1837/worker-resources.tar.gz`，短证据副本在 `worker-evidence/`。

完整精确 DTO/差异/HTTP 行为仍以本文件冻结章节为准；当前消费与接口见 [PM17](../README.md)、[PM16 WEB](../../PM16/WEB.md)、[API目录](../../../catalog/API_COMMANDS.md)。授权 catalog 仅纠正 F07→F06、bodyless F21 移除 DecodeJSON 规划边与实际装配/网页 caller，不改任何 Function ID、points或永久 owner；其余业务目标不扩入。
