# 历史 Document 恢复为新的已保存 Draft

## 结果与执行入口

合同 v1，能力 [#1849](https://github.com/wcyws/xui/issues/1849)，唯一 Worker [#1850](https://github.com/wcyws/xui/issues/1850)，tracking [#1253](https://github.com/wcyws/xui/issues/1253)，母目标 [#1403](https://github.com/wcyws/xui/issues/1403)。integrating PM `PM17-1849` 直属 `SUPERVISOR`；Worker `WORKER-PM17-1850` 仅由 PM 管理。

可验收结果：现 `/xray` 或 `/nodes/:nodeId/xray` 选择持久 Node，发现真实历史、明确选版并确认，仅将历史 `Frozen.Draft.Document` 四组恢复为新的中心已保存 Draft。后续沿原校验/预览及原显式 Push，Push 冻结恢复后的 Document 与当下身份/Binding，创建新的 revision。

唯一产品 branch `codex/pm17-revision-restore-1849`，源基线 `e82d4808a10a8f4ec0289106b98e14049509dcce`；PM assigned `/work/xui/.worktrees/pm17-revision-restore-1849`。Worker assigned `/work/xui/.worktrees/worker-pm17-revision-restore-1850`，由 PM 从包含本合同的提交分配 detached 树，返回 commits，不另建产品 branch/PR。精确冻结 commit、thread/turn、列表与启动配置在 #1849/#1850 回执及 PM `.local/pm17-revision-restore-1849/`。

Worker 初始 `gpt-6.1-sol/xhigh`、never/full：同库存储/保存、REST/SPA 及当前身份与新历史的纵向接线需要共同判断，采用允许的中间档。PM 初始/实核 `gpt-6.1-sol/max`。使用 capi 自有 `/home/capi` 与实际 `/home/capi/.codex` config/auth；root 能力由 sudo 提供，凭据只核 metadata。

启动按 [docs/README](../../../README.md) 唯一链，完整读本任务及 PM17 README 当前领域合同。通信只用 `/work/xui/tools/role-mailbox/role-mailbox`，唯一 DB `/work/xui/.local/role-mailbox/state.sqlite3`；操作按 [CODEX_ROLE_WORKFLOW](../../../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑)。Worker 已由 create 登记，不 register；核 actual thread/turn/model/effort/权限、cwd/detached/HEAD、列表、自有环境及规则版本，写本人 `.local/revision-restore-1850/STARTED.json`，report status 附路径。首次真实集成证据按 [DELIVERY checkpoint](../../../core/DELIVERY.md#能力检查点) 给 PM；明确冲突暂停对应部分并沿 Worker→PM→Supervisor，其他工作继续。没有辅助 agent 授权，Worker 不管理 Zcode。

## 完整行为合同

### 列表

- `Repository.ListRevisions(ctx,nodeID) ([]drafts.NodeRevision,error)`，只读生产 migration2009 的 `node_revisions`，无 TxRunner 要求。读取原 `revision_id/node_id/frozen/created_at`，复用现 Frozen 解码与 UTC 时间解析，核持久 Node 与 Frozen Draft/Compiled 一致。按实际 `CreatedAt` 从新到旧、同时间 opaque `RevisionID` 升序稳定排序；空集非 nil `[]`，失败零集合且无 partial。
- `drafts.NewRevisionListService(repository).ListRevisions(ctx,nodeID)` 一次调用 F25，返回真实集合/原错误，不创建或重编译历史。
- `httpdrafts.NewListRevisionsHandler(lister)`，bodyless `GET /api/v1/nodes/{id}/revisions`；只投影 `RevisionSummary{revision_id,node_id,draft_version,created_at}` 四字段，draft_version 来自原 Frozen Draft，时间来自历史 CreatedAt。200 原 common envelope，真实 empty 为 `[]`；错误沿现 common 映射。列表含可能只完成 Prepare 的历史，不能标为全部已应用版本。完整 Frozen/Clients/凭据/配置不进入 public 列表。
- `ApiClient.listRevisions(nodeId): Promise<Result<RevisionSummary[]>>`，同源、编码 path、无 body，无分页/筛选/revision_number/成功标签。

### 恢复

- `drafts.NewResetService(revisionReader,patcher).ResetDraftToRevision(ctx,nodeID,revisionID) (drafts.Draft,error)`；复用现 `RevisionReader.GetRevision`，先取原 typed Frozen，再核 Draft/Compiled 属于明确目标 Node；异 Node 为 Conflict/409，missing 保 NotFound/404 与 cause，均不保存。ID 原样传递，不 trim 或重建 ID。
- 只把历史 `Document.Inbounds/Outbounds/Core/RawPatch` 四组以非 nil Patch 字段交原 F02 `PatchDraft` 一次。历史 schema、NodeID、version、创建/编辑时间及 LastAppliedRevision 不写回；当前 schema 及其他持久字段继续由现 Draft/保存链承载。原 F02 获取当前版本加一、F22 真实保存/readback；缺 Draft 沿 F02 原初始化后首次保存 version2，无新增 CAS 或跨调用事务。
- `httpdrafts.NewResetHandler(resetter)` 为 F09 附属薄 HTTP adapter，`POST /api/v1/nodes/{id}/draft/restore`，唯一业务 body 字段 `{"revision_id":"明确历史ID"}`。common.DecodeJSON 及现 WriteAPIResultContext，200 data 为真实保存 Draft；空/无 revisionID 为 Invalid/400，坏 JSON 沿原 common，unknown 字段不成为业务输入。nil 依赖为 Unavailable，provider/保存失败保原 code/cause，直接方法可观察 writer error。不借 C02-F24 的 Task/rollback route。
- `ApiClient.restoreDraft(nodeId,revisionId): Promise<Result<NodeDraft>>` 仅发上述 POST，复用原 lossless response/request 与 Result/error 边界，不增加 schema 或身份 DTO。
- 恢复请求不编译、不创建 revision/Task、不发 SSH/Node Apply；保存成功只表示中心持久化。当前 Client/凭据/stable ID/stat/Binding 保持，被删除身份不复活；applied、A/B、资格及全部累计/周期/贡献水位/raw、不可变历史保持。
- 下一次原显式 Push 重新冻结恢复 Document 与当前身份/Binding；新的 revisionID 代表新组合，不能称重跑旧 Frozen.Compiled。原结果确认才推进 applied。历史没有的入站仍被当前 enabled Binding 引用时、raw patch 与管理认证冲突、缺 Profile 时沿原真实编译失败，不自动清 Binding、修 patch、补认证或默认值。

### 网页

现 Draft workspace 内增加 `DraftRevisionsPanel`，显式读取历史、显示安全元数据并选择明确 revisionID。确认文字说明替换中心保存内容及本地四组编辑文本；取消不保存。

列表、选版、取消及列表/恢复失败保留本地四组文本与选择，错误真实可见；本地 JSON 尚无效也能选择/确认历史。成功依据返回 Draft 刷新四组、version/time/applied，保现 node_clients 只读视图，失效旧 validation/preview/Diff，并显示“已保存，尚待显式 Push”。列表本身不保存，不自动 Push/保存/轮询。切 Node 后旧目标响应不覆盖新编辑。原 rich/mock/snapshot/live-task 业务保留；新增 mock/unavailable 方法诚实返回 unavailable，仅维持接口编译。

## 真实依赖与读取范围

完整读 PRODUCT 的“产品定义/P0功能/高级配置与用户身份/中心保存与节点应用/两层流量与限制/流量计数清零语义/不可违反的产品边界”；ARCHITECTURE 的“总体框架/Controller垂直领域/单一生成路径/依赖方向”。catalog 经 [导航](../../../catalog/README.md) 取本能力 C01-F25/C10-F11/C10-F09/C02-F23/C29-F04 及直接 provider/root/common 的完整适用行、镜像、边与 [API](../../../catalog/API_COMMANDS.md)；本合同落实 assignment 对尚未实现签名的普通技术冻结。

最短生产链为 XrayPage→REST→BuildRouter/Services→同 DB List/Reset→GetRevision→PatchDraft→GetOrCreate/Save；之后原 Preview→CompileFrozen→CreateRevision→Prepare/Task/SSH/Node/Finalize。直接只读源码：

- `drafts/{document,types,revision,patch,preview,frozen_compilation,create_revision,diff}.go`，`store/drafts/{repository,get,get_revision,revision,save,applied}.go`，真实 migrations2008/2009/2013。
- `httpapi/drafts/{get,handler,validate,compile,diff}.go`，`app/controller.go`、`httpapi/router.go` 及现 XrayPage/ApiClient/REST lossless 边界。
- PM04 `store/clients/{get,binding,update,delete}.go` 及 README“PM17生产消费”：当前身份/Binding/stat 的真实事务读路；PM07 `deployment/push.go` Prepare/HandleTask/Finalize 与 README 生产入口及 #1823 当前确认段；PM10 `traffic/matched_policy.go` 和 Node `trafficpolicy/eligibility.go` 当前限制读路。provider 全已在 main，原历史 fixture 与其他 owner 实现不重建。

Reference 实际 checkout/采用边界见 [REFERENCE_NOTES](../REFERENCE_NOTES.md#历史恢复的实现依据)。Worker 定向读 3x-ui 的 `xray_setting.go`、`xray.go` 及 `frontend/src/hooks/useXraySetting.ts` 保存/读取流程；Remnawave backend `config-profile.service.ts` 与 `get-prepared-config-with-users.handler.ts` 当前用户注入。按 current REFERENCES 自主补足普通技术，记录实际 commit/文件与采用理由。

## 精确写入范围

Worker 代码：

```text
internal/controller/store/drafts/list_revisions.go
internal/controller/store/drafts/list_revisions_test.go
internal/controller/drafts/list_revisions.go
internal/controller/drafts/list_revisions_test.go
internal/controller/drafts/reset_to_revision.go
internal/controller/drafts/reset_to_revision_test.go
internal/controller/httpapi/drafts/list_revisions.go
internal/controller/httpapi/drafts/list_revisions_test.go
internal/controller/httpapi/drafts/reset_to_revision.go
internal/controller/httpapi/drafts/reset_to_revision_test.go
internal/controller/app/controller.go
internal/controller/app/controller_test.go
internal/controller/app/draft_revision_restore_integration_test.go
internal/controller/httpapi/router.go
internal/controller/httpapi/router_test.go
web/src/pages/XrayPage.tsx
web/src/features/xray/DraftRevisionsPanel.tsx
web/src/api/ApiClient.ts
web/src/api/types.ts
web/src/api/index.ts
web/src/api/restApiClient.ts
web/src/api/unavailableApiClient.ts
web/src/api/mockApiClient.ts
web/tests/restApiClient.contract.test.mjs
web/tests/XrayPage.component.test.mjs
web/tests/XrayRevisions.component.test.mjs
```

Worker 文档仅本任务的实际实现/Reference/证据段。PM 串行维护 PM17 README/PLAN/REFERENCE_NOTES、PM16 README/draft-workspace-ui 的本次 consumer、ARCHITECTURE 单一路径、STATUS 本能力、assignment 精确 catalog 源/镜像/直接及 reverse 边、API 两入口、既有 Reference 条目实际观察。永久 ownership、Function/points 不变；共享 XrayPage/ApiClient/Services/router/catalog 全由本 integrating PM 单写链负责，无第二 owner 并行写入。

保持现 migrations/schema/go.mod、Compiler/IR、Client repositories、deployment/Bundle/Traffic/Node、Task/envelope、启动/版本/Bootstrap 只读。无业务/fallback/兼容删除授权，不实现 C19-F08/C02-F24 直接历史部署、完整表单或 Profile provider。

## 足以完成的证据与收口

1. Worker 在真实 Controller/生产 migrations/SQLite 上创建两个可区分历史，再改变当前身份/Binding；真实 HTTP 列表、选定历史恢复、新保存 version/readback/同库重开；原历史和当前身份/Binding/策略账本保持，恢复零 Task/SSH/Apply。原编译用当前认证，历史缺入站保真实失败；原 Push 消费新保存输入，真实成功确认由 PM 生产亲验。
2. 相邻失败只证明 missing/错 Node 无写、实际 SQL 保存失败不冒成功；新增网页/REST seam 证明列表/选版/取消/恢复失败保输入、成功真实刷新/失效旧结果、路径编码与安全四字段。运行受影响 Go 包、现 Web typecheck/build/REST 与组件检查；不扩全协议/unknown/覆盖率矩阵。
3. PM 独立检查 exact head 的 diff/生产调用与数据流，并在正常 executable 嵌入 SPA、真实 Controller/SQLite 上亲验页面发现/确认/恢复、重开与原显式 Push→Task→SSH/CLI/Agent/官方 Core→当次新 revision confirmed。Node/身份/Draft/策略为明确预备输入，system-manager 隔离须说明，不据此证明 Bootstrap 或完整 Node 自治。
4. Worker 本结果完整后 report delivered，附提交顺序、exact final head、验证/限制与整个 local 证据，随后自然 final，不等 accept。PM 独立验收、同一产品 PR 合并、#1850 与旧 #212/#213 承接、Worker final/accept/archive、资源保全/回收后，整个 #1849 才 delivered 给 Supervisor；Supervisor 管 PM 最终验收/归档。

旧 #213 仅承接按 Node 纯读、empty[]、UTC/错误无 partial 的有效成果；旧 revision_number/payload/stack 不适用 typed schema，不合旧栈。#215 仍以 #213 head 为依赖，保留其远端 head 与全部旧树/ref/bundle/VM/shared.local。共享 `/work/xui` 永不回收；本次新 PM/Worker local 在回收前整体保全并提供小型路径映射。PM07 `center-push-1789.md` 过时“无production handler”句只交 owner 记录，不越权改文件或重派已交任务。

Zcode 本次 fresh 四工作状态为空；恢复/共享装配/必需依赖同属主线，无可隔离且更便宜的独立包，保留 Codex 主线。无获准未完成债。

## 实现与验证证据

由 Worker 随实际完成填写；PM 生产验收与 Git/Role 最终事实在 #1849/#1850 和本任务证据入口记录。

下述启动/交付段保存本次任务事实；代码与文档的当前可用合同以上文为准，最终 Git/Role/资源状态只取原 Issue 终包。


### Worker 实现与验证（2026-10-04）

已实现 production2009 typed 历史纯读、List/Reset服务、两个薄HTTP、原同库Controller/router及现XrayPage明确选版/确认。列表解析UTC后按实际时间降序、ID升序tie，public仅四字段；恢复原样传ID，F24核归属后把四组非nil Patch交F02一次，version/readback/初始化由原保存链承担。没有migration/schema、Compiler/身份/部署、Task/envelope或业务/fallback删除。

网页显式Load/选择/Confirm，取消与失败保四组文本和选择，未完成JSON也可恢复。成功只接返回Draft并保node_clients，旧validation/preview/Diff失效，标明仍需显式Push；切Node后旧列表/恢复响应隔离。新mock/unavailable方法诚实不可用，原rich/mock/snapshot/live-task保持。

实际Reference读取：3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的 `internal/web/service/xray_setting.go`、`xray.go` 和 `frontend/src/hooks/useXraySetting.ts`；Remnawave backend `b22970cc88481a7e278b5767721672a18f8b2ada` 的 `config-profile.service.ts` 和 `get-prepared-config-with-users.handler.ts`。采用明确保存/失败传播与运行准备时读取当前身份；不采用模板healing、自动运行/节点更新、默认注入或mutable profile替代历史；无源码复制/pin变更。实际checkout/文件哈希见本cwd `.local/revision-restore-1850/reference-checkouts.json`。

新场景 `TestDraftRevisionRestoreProductionPersistence` 用真实BuildController/14项生产迁移/SQLite创建两个可区分历史，再修改当前身份及Binding，HTTP四字段列表/恢复新保存/readback/同库重开通过。完整表快照证明列表纯读、恢复只改Draft，身份/Binding/A/B/贡献账本/历史/Task保持；missing404/错Node409无写，SQLite trigger实际Save失败500并保持provider code/cause/零值。缺Draft沿F02保存version2。原Compiler用当前UUID，历史缺入站、仅改managed认证的完整raw配置和缺Profile均保持真实失败。原Prepare读取恢复后的保存Document/current身份并产生新的revision；未运行SSH/Node Apply成功，PM负责正常executable嵌入SPA/browser/Core生产亲验。

验证：store/drafts、drafts、httpapi/drafts、httpapi包通过；app只运行本次新场景和受影响BuildController/原Draft接线、Diff检查，未重跑旧生产Core fixtures。Web typecheck/build、REST合同、XrayPage、XrayRevisions、现Diff REST/组件均通过；新网页证明为模拟REST seam，不能冒称生产应用成功。

证据统一保留于本cwd `.local/revision-restore-1850/`：STARTED.json、first-integration.log、restore-final-integration.log、go-packages.log、go-app-affected.log、web-typecheck.log、web-build.log、web-rest.log、web-xray.log、web-revisions.log、web-diff.log、reference-checkouts.json、DOCUMENT_HANDOFF.md及最终DELIVERED.json。精确commit顺序/head/范围检查由最终文件及消息箱交付回执引用，不预写PM验收/合并。catalog差异与正确Node只读路径已交PM处理；所有shared/旧资源及新local保全，回收由PM先整体保存后进行。

## PM独立验收与交付

PM 在集成后的产品实现 `b956f1fa213ef20c516c3f26ebd08ea73e329f02` 独立审查实际 diff、同 DB 装配与输入/输出链，运行受影响 Go 包/Controller 检查及 Web typecheck、生产构建、REST 与 Xray/Revisions/Diff 组件检查，均通过。唯一 Worker 的原 turn 已自然 final；消息箱 delivered 不作为自动验收。

新的生产场景使用原 `web/build-production.sh` 产出的正常 `cmd/xpanel-controller` 嵌入 SPA、14 项生产迁移/真实 SQLite；浏览器请求均真实同源，未拦截或模拟 API。准备两条可区分 typed 历史，随后用原 HTTP 更新当前认证、删除另一身份并把当前 Binding 指向历史没有的入站，再由原实际 Push 建立第三条已确认 applied 基线。页面列表安全四字段，明确选版/取消保留四组无效本地 JSON；确认后返回 version4→5、真实保存时间、原 applied，四组来自选定历史。全表比较证明恢复只写 node_drafts，当前身份/凭据/stable stat/Binding、A/B/资格/累计/周期/贡献水位/raw/全部历史和 Task 不变；Node 全表、运行配置/服务/boot 保持，恢复零 SSH command/SFTP upload/Node Apply。

正常 Controller 关闭、重开后，Draft 的 Document/version/time/applied 完全保持。原 Compile 对当前 Binding 缺入站真实 HTTP500；恢复/编译均未修复关联。场景随后显式调用原 assign 修正当前关联，再从原 Deployments 页面显式 Push，202 九字段 queued Task 经真实 SSH/SFTP→CLI/chroot→UDS/RunAgent→官方 Xray `26.7.28/5ca6f4b` 完整成功，手动 exact-ID Refresh 显示 succeeded/applied。新的 revision 与选版历史、其他历史及原 applied 都不同，包含恢复 Document 和当前 UUID/stable stat；原历史不变，被删除身份未复活，实际 Core 配置仅当前认证，当前 VLESS 认证可转发、旧认证被拒绝。保存和后续 applied 更新均未改恢复后的版本与 Document。

最小生产证据：PM `.local/pm17-revision-restore-1849/{independent-acceptance.json,production-proof.json,browser-proof.json,production-proof-run.log}`，完整场景根 `.local/t/r-1563505001/` 含两张页面截图及全部原始输入/数据库/日志；只公开摘要与哈希，不输出 DB/密钥。Worker `.local/revision-restore-1850/` 保留 missing404/错 Node409/实际 SQL trigger 保存失败500无写及原 raw 管理认证/Profile 失败、自证与范围检查。资源最终保存位置、PR exact head/merge、Worker accept/archive、旧212/213承接及215 head 保全在 [#1849](https://github.com/wcyws/xui/issues/1849)/[#1850](https://github.com/wcyws/xui/issues/1850) 终包和 tracking1253 互链。

预备与限制：Node/service、身份/Binding/策略及 typed Draft 是明确场景输入；systemctl/busctl 隔离宿主但执行真实官方 Core，Agent 计量间隔显式一小时以隔离恢复请求的状态窗口，Controller 原生产 polling 未改变。不据此证明 Bootstrap、宿主 systemd 或完整 Node 自治；没有重跑旧全协议/unknown矩阵。首次场景因 fixture PATH 缺 `/usr/sbin/chroot` 无法观察 Node，修正 fixture PATH 后上述新场景通过，首次失败与完整资源保留，未改生产程序。

源/镜像精确 delta 及八条新增、两条移除的直接边保持 Function 数量/永久 ownership/points不变；F09 领域只调 F24/F02，附属 HTTP 才调 DecodeJSON/WriteResult。旧213按 Node 纯读、empty[]、UTC/错误无 partial 成果已承接；旧 revision_number/opaque payload/schema 不适用而不合旧 stack。其远端 head `5cf9d059b299fcd02196bd309c4da9af0658b1a1` 作为 open215的依赖保全，旧树/ref/bundle/VM/shared 均保持。PM07旧任务过时“无 production handler”句保留 owner handoff，不改其代码/文档或重启已 accepted Role。
