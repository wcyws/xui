# 指定 Node 解除独立 Client Binding

## 执行合同 v1（2026-10-04）

可验收结果：正常 `/clients` 明确选择真实 Client 和已保存 Node，读取现有独立 Binding，确认只解除该 Node → 附属 bodyless DELETE → 同库删除精确 `(node_id, client_id)` → 真实报告与重读/重开保持 → 原 Compiler 仅在目标 Node 排除该身份 → 用户原显式 Push 后远端移除，另一 Node 的同一身份仍可用。repository/测试/PR本身不是整能力交付。

直接上级 `PM04-1852`；Worker `WORKER-PM04-1852`。能力与 Worker 同一 [Issue1852](https://github.com/wcyws/xui/issues/1852)，[tracking830](https://github.com/wcyws/xui/issues/830)，母目标1403。唯一产品分支 `codex/pm04-client-unassign-1852`；PM assigned `/work/xui/.worktrees/pm04-client-unassign-1852`，clean基线 `231ff5137bfb27c72269bd380184257c91f1923b`。Worker assigned `/work/xui/.worktrees/worker-pm04-client-unassign-1852`，由 PM 在本合同冻结提交分配 detached 工作树，连续返回提交，不另开产品分支/PR。

初始及最近配置 `gpt-6.1-sol/high`、never/full，capi 自有 `/home/capi` 与 `/home/capi/.codex` 的 config/auth、sudo 能力。理由：现有独立 Binding schema 上单行 CRUD，复用既有 HTTP/DTO/Web 状态，普通技术没有新业务选择，按 [DELIVERY](../../../core/DELIVERY.md#role-模型与-session-生命周期) 默认档；出现实际难点再沿原 thread 下一自然 turn 升档。真实 thread/turn/模型/环境/权限/HEAD/独立列表保存各自 `.local/pm04-client-unassign-1852/STARTED.json` 并 report status；PM登记启动回执于README/tracking。

唯一消息箱入口 `/work/xui/tools/role-mailbox/role-mailbox`，DB `/work/xui/.local/role-mailbox/state.sqlite3`。按 [通信与续跑](../../../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑) report/ack/checkpoint/delivered，首次真实集成证据向 PM checkpoint。Worker 仅受 PM 控制；无辅助 agent。

## 必取完整合同与实际源码

启动 [docs/README](../../../README.md) → 完整 USER_REQUIREMENTS/DELIVERY → 本文件作为 Worker route。取 [PRODUCT](../../../core/PRODUCT.md) 产品定义/P0、身份、高级配置、中心保存与应用、两层流量/清零、不可违反边界；[ARCHITECTURE](../../../core/ARCHITECTURE.md) 总体、垂直领域、单一生成路径、依赖方向。Function索引 C01-F20/C09-F06/C29-F08 与 C00-F04/C02-F01/C02-F03、实际直接provider C01-F16/F17 及同类 C09-F04/C09-F03、C02-F29/F30，按 [catalog导航](../../../catalog/README.md) 完整读取 CSV 与同文镜像、direct/reverse edges、wire；不读旧source补造业务。

读实际 `clients/{types,assign_client,delete_client}.go`，`store/clients/{repository,binding,list,delete}.go`（GetBinding 在 binding.go；节点/Client列表在 list.go），2003/2004 schema；现 ClientsPage/API 与 assign/delete；同库 app/controller、httpapi/router；原 `drafts/frozen_compilation.go` 与 `deployment/push.go`。实际存在文件才引用。普通技术 Reference 见 [PM04记录](../REFERENCE_NOTES.md)，Worker 同样实际读对应源码段。提交/发布/收口按 GITHUB；Worker 不读/管理/等待 Zcode。

## 业务与最小技术冻结

- 全局 Client 八字段/凭据/stable ID/stat、其他 Node/Client Binding、Draft Document/version/applied、独立 A/B/资格、历史累计/周期/贡献水位/raw、不可变 revision 全部保持。Enabled=false 和空入站也是可解除的持久 Binding。
- 仅删除当前 Binding；不隐式清 B 或历史，不发 SSH/F12/Task/Apply/Push，不修改禁用/空入站等替代语义。后续重新 assign 使用原入口；历史贡献不是自动重建关联来源。业务/fallback/兼容代码无删除授权。
- F20 `Repository.DeleteBinding(ctx context.Context, nodeID, clientID string) error`：caller-owned 已迁移同 DB 上一次参数化 `DELETE FROM node_client_bindings WHERE node_id = ? AND client_id = ?`，SQLite单语句自动提交为真实持久结果。直接 ExecContext/RowsAffected 足够，不增加 WithTx 编排、CAS、预读或恢复层。非空 ID 原样传递，不 trim/归一化。零行 NotFound（保 sql.ErrNoRows cause），SQL/提交失败保 cause、非成功；成功只记录 opaque node/client IDs 的 `BINDING_REPO_DELETE`，不日志凭据。
- F06 `ClientUnassigner.UnassignClientFromNode(ctx context.Context, nodeID, clientID string) (DeleteReport,error)`，`NewClientUnassigner(repository)` 的窄接口仅 DeleteBinding。F20返回成功后才给 `DeleteReport{ClientID: clientID, AffectedNodeIDs: []string{nodeID}}`；错误零 report/provider error。domain 只依赖 F20，不依赖 common/HTTP/Draft/Traffic。
- F06附属 `NewUnassignHandler(ClientUnassigner)` / `HandleUnassignClient`，`DELETE /api/v1/clients/{id}/bindings/{node_id}`；path唯一目标，body/query不作输入，不 DecodeJSON。成功200 common data精确 `{client_id,affected_node_ids:[目标node_id]}`，复用现 deleteResponse 字段，不更改全局Delete入口。缺失404、invalid400、unavailable503、SQL/internal500，保持原 cause/request_id/writer error。
- PM在现同 DB clientRepository 构造 NewClientUnassigner 注入 `Services.ClientUnassigner` 并注册一条 route；现38 routes变39，其他注册/装配保持。
- Web `unassignClient(clientId,nodeId): Promise<Result<ClientDeleteReport>>`，两个原 ID 分别 encodeURIComponent、bodyless DELETE；真实 report 必须匹配 ClientID及唯一目标Node，失败/失回包诚实。mock/unavailable仅维持新接口明确 unavailable，旧 rich/mock/fallback 保留。
- UI确认显示实际 Client ID/name/email 与 Node ID/alias/host，明确“只解除本节点”。取消/失败保持目标、identity/Binding/B输入；成功仅清该 Binding 持久展示并保全局身份选择，显示中心已解除/尚需显式Push。保原 assign表单与其他 Node可用性，原Compiler/Deployments导航复用；无自动retry/poll/Push或新持久pending状态。切目标/卸载/API变化隔离迟到结果；只处理已有页面实际异步边界，不建新状态框架。

## 精确单写路径

Worker仅写以下路径，PM不同时修改这些产品文件：

```text
internal/controller/store/clients/delete_binding.go
internal/controller/store/clients/delete_binding_test.go
internal/controller/clients/unassign_client.go
internal/controller/clients/unassign_client_test.go
internal/controller/clients/types.go  # 仅报告注释/必要类型，字段行为不变
internal/controller/httpapi/clients/unassign.go
internal/controller/httpapi/clients/unassign_test.go
web/src/pages/ClientsPage.tsx
web/src/features/clients/ClientUnassignPanel.tsx
web/src/api/ApiClient.ts
web/src/api/types.ts
web/src/api/index.ts
web/src/api/restApiClient.ts
web/src/api/unavailableApiClient.ts
web/src/api/mockApiClient.ts
web/tests/restApiClient.contract.test.mjs
web/tests/ClientsPage.component.test.mjs
web/tests/ClientUnassign.component.test.mjs
docs/pm/PM04/workers/client-unassign-workspace.md  # 仅本次证据/反证尾段
```

PM仅写共享 `internal/controller/app/{controller.go,controller_test.go,client_unassign_integration_test.go}`、`internal/controller/httpapi/{router.go,router_test.go}`；按实际依赖把精确装配提交通知 Worker fetch/read/cherry-pick，不能顺带集成未验产品。PM维护 `docs/pm/PM04/{README.md,PLAN.md,REFERENCE_NOTES.md}`；旧 `workers/client-binding-workspace.md` 仅新增本解绑消费/未完成边界；PM16 README仅C29-F08消费；STATUS仅Client/Binding和partial缺口；ARCHITECTURE仅单一生成路径解绑与原Compiler/显式Push。

PM获准catalog源/镜像/direct/wire仅 C01-F20/C09-F06 实际签名/input/output/errors/path/test/state/task、C29-F08本consumer、C00-F04/C02-F01真实装配/route/calls、C02-F03附属HTTP反向caller。新增 C29-F08/C02-F01/C00-F04→C09-F06，保F06→F20；F06→F03明确只属附属HTTP。直接单语句实现不增F20→F02，不改C01-F02/C02-F02。全部callee reverse与镜像闭环、永久owner/Function/points保持，其他行不动。

其他 store/clients、Draft/Compiler/IR、deployment/Bundle/Traffic/Node/Task、migrations/go.mod/common envelope/启动版本只读复用。不得扩大目录或删除原业务；真实ownership/业务冲突沿 Worker→PM→Supervisor，普通技术/环境自主处理。

## 最小证明与完成责任

Worker以真实SQLite/2003/2004和新增HTTP公开契约证明：同一Client双Node且另有Client，仅少目标行，disabled/空Binding可删；精确错目标/缺失与实际SQL失败无误删/无报告；重新打开同库持久结果一致。Web只证明本题确认、取消、失败保输入与成功真实结果/其他Node，并回归受影响的原页面/REST。TypeScript/生产build和受影响Go包足够，无覆盖率/全矩阵。PM装配就绪后 Worker第一次真实router/SQLite消费者证据发checkpoint，持续完成自己的同一任务。

PM独立亲验正常Controller executable的嵌入SPA/SQLite：网页实际选择/确认、真实SQL失败保输入、同库页面/进程重开，只目标Binding变化，身份/其他Binding/Draft/applied/策略/全部账本历史相同；解绑期间零Task/SSH/F12/Apply。原Compiler目标排除、另一Node仍含身份；新鲜原显式Push前目标旧认证仍可用，成功Push后目标拒绝、另一Node同身份仍可用。Node/SSH/Draft/A-B/Core预备输入与system-manager隔离明确披露；不重跑1835/1849、保全VM、全协议/unknown矩阵。

Worker最终包给连续fixed commits、逐路径变化、真实最小结果/日志及剩余项/反证；report delivered 后自然 final，不等PM accept，不自归档或强删资源。PM检查diff/数据流并独立生产验收，能力级checkpoint后继续唯一产品PR/文档与Issue收口；Worker自然终态核实再accept/archive及精确列表读回。全能力与全部尾项完成才PM delivered。

Worker所有新 local/ignored（包括自动工具元数据、依赖、产物、临时文件和空目录）限assigned树，首次和final保存完整资源清单、symlink原值和小路径映射；无凭据/DB或大manifest输出。PM整体保全每项并验证后normal回收Worker干净树，不清shared/旧资源；PM自身全部资源交Supervisor保全后最终回收。

旧224/225仅定向读旧225 exact head `23602ba0d761fc0baa22ee027ef1967258ccd909` 的参数化复合键/缺失/失败/持久成果：采用精确单行与真实结果，旧类型/大型防御/WithTx编排不照搬，F19已交不重做。新能力真实承接后PM可superseded关闭224/225，原225 head/ref明确保留。旧213→Open215、203/205/207/211、六preserve refs及所有旧树/ref/bundle/VM/shared `.local`保持。

## Worker 实施证据

正式 WORKER-PM04-1852 已沿原 thread 完成本合同 Worker allowlist；启动真实元数据在 assigned `.local/pm04-client-unassign-1852/STARTED.json`，actual thread `01a105b4-d183-7a41-a8dc-ce8e1684f6ee`、turn `01a105b4-d24a-70e3-8e02-a63e87a4f88d`、Sol/high、never/full、capi 自有环境与 sudo/独立列表已核。基线 e849c749 含规则231ff513及1848祖先。

已 fetch/read 来源装配 `4cf9179e5840d97c52b7685bff4713e310f3f41d`，本 detached 实际 cherry-pick `6154c92fb5d572254c09dd9c164be73ceab76eb4`，五个 PM-owned 文件未自行修改。Worker backend `cdb920d7` 完成同 DB 单语句精确删除、单次 F20/domain report 及附属 HTTP；随后 Web commit 完成 bodyless 精确 REST 和确认解绑页面。完整连续 fixed commits、逐路径变化、验证命令/日志及最终 HEAD 在 assigned `.local/pm04-client-unassign-1852/DELIVERY.md`。

真实 `TestClientUnassignProductionPersistenceAndCompiler` 和 router encoded path/context/report 已通过并向 PM 发首次集成 checkpoint：真实 SQL 失败保全状态，成功仅少一 Binding，全表身份/其他关联/Draft/applied/原不可变 revision/策略/全部账本历史保持；原 Compiler 仅目标 Node 排除该身份，另一 Node 保持，同 DB 重开一致。独立 store 测试证明 disabled/空入站可删、错复合键/缺失保 sql.ErrNoRows、SQL 失败零 report 且 cause 保留；F06仅调 F20一次，HTTP原 request_id/cause/writer error 与状态映射保持。日志分别 `first-integration.log`、`go-store.log`、`go-affected.log`。

REST 合同、原 ClientsPage 回归、新 ClientUnassign 页面确认/取消/失败和失回包保 identity/Binding/B 编辑、成功真实目标及其他 Node、Node/API/卸载迟到隔离均通过；TypeScript 和生产 build 通过。日志 `web-rest.log`、`web-page.log`、`web-unassign.log`、`typecheck.log`、`build.log`。组件以公开 HTTP fixtures 验证交互，不冒称浏览器/SQLite 持久证明；真实 SQLite/Compiler 由正常 BuildController 集成证明。

实际源码反证：本树 `binding.go` 有 UpsertBinding/scanBinding，没有实现 GetBinding。页面复用真实 DraftView/ListBindingsByNode 读链，没有补 F17 或恢复旧 stack；已给 PM 指明合同点名错误，正文修正归 PM。固定 Reference/旧225实读、采用/拒绝理由在 `REFERENCE.md`，未复制代码或修改共享 Reference。

没有获准未交债。正常 executable 的嵌入 SPA 浏览器及远端真实 Core/原显式 Push 前后认证亲验由 PM 按上文合同独立完成；Worker 不据组件或 Compiler PASS 宣称该能力终验/合并。未删除原业务/fallback/兼容、未新建产品 branch/Issue/PR 或辅助 agent，无自动 SSH/F12/Task/Push。

全部本次 local/ignored 依赖、缓存、产物、工具元数据、临时文件/空目录和 symlink 原值见 assigned `.local/pm04-client-unassign-1852/resources-final.json`；首次快照 `resources-start.json`、小映射 `resource-map.md`。本树完整保留交 PM 保全后 normal 回收，旧资源未动。
