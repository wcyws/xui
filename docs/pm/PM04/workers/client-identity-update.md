# 全局 Client 身份编辑与显式 Push

合同 v2，2026-10-04；Issue [#1833](https://github.com/wcyws/xui/issues/1833)，[tracking830](https://github.com/wcyws/xui/issues/830)。 integrating PM04-1833，直属 SUPERVISOR；永久 PM04/PM16/PM17 ownership 不变。授权源为 `/work/xui/.local/supervisor-client-update-20261004/assignment.md` v2（decision675）。

## 可验收结果与范围

现 `/clients` 明确选择真实 Client，独立编辑 name/email/vless_uuid/hy2_auth，保存、列表刷新、按 ID 重读及同库重开均读取持久值。保存回包给出本次实际全部 Binding 节点（含 disabled），说明中心已保存、本工作区未为此保存 Push、后续节点运行未核对；不从旧 applied 推断已采用新身份。原 Compiler/Push 读取新凭据，稳定 ClientID/stat 身份/created_at、Binding、A/B/历史/raw 不变；显式 Push 前原节点配置保持。

涉及 C01-F13、C09-F02、C02-F28 与 C29-F08 身份编辑子集。主链为 Clients→C02-F28→C09-F02→同库 C01-F02 WithTx / C01-F12 GetTx / C01-F13 UpdateTx / C01-F19 ListBindingsByClientTx；生产装配由 PM 在 C00-F04/C02-F01 接入。原 C10-F06 在独立短事务中读取真实 Client，再交 IR/Compiler；不修改该消费者源码。不是全部 Client 管理或完整 C29-F08。

不增 Delete、partial Binding、Profile、自动 Push/重试/轮询、认证生成/规范化/别名/默认设置、schema/migration、pending 表、事件框架、持久同步状态或旧 Task 扫描；没有获准未交债。不删业务/fallback。超授权反证沿 Worker→PM→Supervisor，独立工作继续。

## 启动、职责与单写者

唯一产品分支 `codex/pm04-client-identity-update-1833`，冻结来源 `5acf30d06fce7b9ae1b19dab85ed04ca28d92fc4`。PM assigned cwd `/work/xui/.worktrees/pm04-client-identity-update-1833`；正式 Worker 在 PM 分配的 `.worktrees/worker-pm04-client-identity-update-1833` detached checkout 返回小步提交，不另开分支/PR。创建的精确 task commit 见 Issue/启动请求。

PM thread `01a103cf-d4e8-7812-81eb-2b13dd1e9c95`，初始 Sol/max；唯一正式 Worker 默认 `gpt-6.1-sol/high`，普通领域 CRUD/REST/React，可据 [DELIVERY](../../../core/DELIVERY.md) 反证在原 thread 自然后继 turn 升档。无辅助 agent/Reviewer。正式 thread/turn/config/权限/自有环境/独立可见的实际证据在 PM `.local/pm04-1833/startup.md` 与 Worker 启动回执，不把初始选择当实际核验。

Worker route 是本文件；先按 [docs/README](../../../README.md) 完整 USER_REQUIREMENTS/DELIVERY，再本合同及直接接口/下述 Reference。必读 PRODUCT“高级配置与用户身份”“中心保存与节点应用”“两层流量与限制”；ARCHITECTURE“总体框架”“Controller 使用垂直领域包”“Xray 配置有单一生成路径”“依赖方向”；catalog 导航及以上直接链完整合同。planned wire 由本新接口精确冻结，旧 Create/Get/List wire 不变。

消息箱本人 `WORKER-PM04-1833`、父 `PM04-1833`；共享 DB `/work/xui/.local/role-mailbox/state.sqlite3`，RM `/work/xui/tools/role-mailbox/role-mailbox`。通信、初次 status、重要 checkpoint、attention→处理→handle、自然结束及恢复只遵循 [CODEX_ROLE_WORKFLOW](../../../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑) 和 DELIVERY。Worker 首次真实集成证据 checkpoint→PM，后续继续授权工作；Worker 不管理 Zcode。PM 冻结与能力集成 checkpoint→Supervisor，非审批。

PM 独占全部 docs/catalog、共享 app/router、唯一 PR/独立终验/merge/Issue/tracking/Worker 接受归档资源收口。Worker 不写文档或共享 composition；必要文档/装配交接给 PM。任务内接口修正由 PM 原位发布精确版本并通知 Worker 实际取得与回执，不另派。

## 精确 PATCH 与响应

`PATCH /api/v1/clients/{id}`，path 精确目标。body 必须是非空对象，只允许精确小写 `name`、`email`、`vless_uuid`、`hy2_auth`；至少一项。遗漏保持持久值；显式 null、空字符串、首尾空白 invalid，沿既有 `validClientText` 原样字符串风格；不 trim，不自行解析/生成协议凭据，不额外要求 email/UUID 格式。id/stat/created_at/updated_at 或其他未知 key 均 INVALID_ARGUMENT。重复同名字段遵循现 Go JSON/Assign map 解码：最后一个值生效，最后 null 无效；不另建重复 key 框架。

空/损坏 body、错误字段类型、非对象、trailing 值沿 common.DecodeJSON 为 HTTP400 API_BAD_JSON；`null`/`{}`、语义字段问题 HTTP400 INVALID_ARGUMENT。原 common decoder、envelope、request_id 及 writer error 保持。领域 NotFound→404 NOT_FOUND；两个协议字段的真实 UNIQUE 冲突→409 CONFLICT，原 driver cause 保留；依赖不可用→503 UNAVAILABLE；SQL/读取/commit 失败→500 INTERNAL_ERROR、原 cause 保留且回零值。消息只含安全描述和 opaque ID，日志、错误 context、Issue/终包不写协议凭据。

成功 HTTP200 common `data` 为 `{"client": <原八字段Client响应>, "affected_node_ids": [<node_id ASC>]}`。无 Binding 的真实已存在 Client 给非 nil 空数组。保留全八字段命名/纳秒 UTC 时间；这是新 PATCH 包装，不改变已有 GET/List/Create。列表行继续只显示 ID/name/email。

## 同库事务与持久语义

新增 domain `ClientPatch` 四个 presence-aware 字符串指针、`ClientUpdate{Client GlobalClient, AffectedNodeIDs []string}`；HTTP 自身记录原 key/null，service 不接收稳定字段。`NewClientUpdater(transactor, repository)` 消费显式接口；`UpdateClient(ctx, clientID, patch)` 在**一次**现 core.WithTx 中依次 GetTx→merge 四字段→UpdateTx→ListBindingsByClientTx。查询/解码/唯一冲突任一失败回滚，成功 commit 后才返回更新实体和本次绑定事实。失败不能返回未知为空，不能提交后因独立关联查询失败伪报未保存；没有非 Tx 调用冒作同事务。

C01-F13 提供完整实体 `Update(ctx, GlobalClient)` 与 caller-owned `UpdateTx(ctx, *sql.Tx, GlobalClient)`。仅更新 name/email/vless_uuid/hy2_auth/真实 repository UTC updated_at；ID 为目标，stat/created_at 与 caller timestamps 均不写，返回真实持久八字段。standalone Update 经现注入 TxRunner，UpdateTx 不新开/结束事务；按 ID 不存在为 NotFound 且保留 sql.ErrNoRows cause，不 upsert。既有唯一索引负责冲突，错误分类直接识别 SQLite UNIQUE，非凭据值比较/泄露。

现 F19 增 `ListBindingsByClientTx` 与共用 queryer 的小读接缝；原直接 DB 入口/缺失/完整实体/node_id 顺序/disabled/空集/cause 保持，Tx 入口仅使用传入 tx。不计算资格、不读水位或运行状态。Update readback 可复用 GetTx，必须在 catalog 记录真实直接边。

## 页面行为

身份编辑独立于创建表单、Binding/B/账本/reset，四字段从已读真实 Client 起始；ID/stat/created_at 只读。保持每个已明确选择 Client 的未提交身份输入（页面生命周期内），刷新列表/读取失败/切回目标不覆盖；无 localStorage。保存只发四项身份 PATCH 一次，不自动 retry。成功使用真实回包更新该目标持久显示及编辑值，刷新原列表；不调用原 loadIdentity 清掉 Node/Binding/B 输入，不触发策略/F12/SSH/Push。

保存错误保输入并显示 code/request_id；网络/无可信回包说明保存结果尚未核对，可由用户显式重读，不能断言没有保存。目标切换/卸载/API 更换后迟到响应不能写当前 Client 或其编辑/待 Push 说明。结果只说明**本次保存**的实际关联节点和未由此入口 Push，后续运行未核对；重开/重读只显示中心已加载及应用未核对，不缓存“已同步”。给原 Xray compile 与 deployments 显式 Push 导航，不新增 Push 动作。既有 fallback 保留。

## Worker 精确 allowlist

- `internal/controller/clients/types.go`、新增 `update_client.go`、`update_client_test.go`。
- `internal/controller/store/clients/` 新增 `update.go`、`update_test.go`；既有 `list.go`、`tx_read_test.go`（仅 F19 Tx 接缝/直接证明），必要 `get.go` 小改仅复用读取。
- `internal/controller/httpapi/clients/` 新增 `update.go`、`update_test.go`；既有 `handler.go` 仅共享八字段映射必要小改。
- `web/src/pages/ClientsPage.tsx`；新增 `web/src/features/clients/ClientIdentityEditor.tsx`。
- `web/src/api/ApiClient.ts`、`types.ts`、`index.ts`、`restApiClient.ts`、`unavailableApiClient.ts`、`mockApiClient.ts`（新操作 unavailable，不伪造状态）。
- `web/tests/ClientsPage.component.test.mjs`、新增 `ClientIdentityEditor.component.test.mjs`、现 `restApiClient.contract.test.mjs`。

除此之外不写产品/文档；所有自有 ignored/cache/依赖/fixture/Reference 副本在 assigned `.local`。精确 allowlist JSON 由 PM 生成于启动目录。小步完成验证即提交，报告 commit/paths/验证/反证，不 merge/关闭/回收自身工作区。

PM 另独占授权 app/controller.go、httpapi/router.go/router_test.go、新增 app/client_update_integration_test.go；PM04 README/PLAN/本任务，PM16 README/WEB.md 新 consumer、PM17 README 原 compiler 消费、STATUS 其余编辑 Update 事实、ARCHITECTURE 新装配；四 catalog 文件只改本链 source/mirror/双向直接 edges/API。永久 owned paths/counts/points/modulemap 和其他契约不改。 v2 精确补授仅增加 C09-F02 debug_event/MD Result-debug 的实际保存事实纠正，以及 C01-F13/F19 name/MD heading 追加实际 Tx 签名和必要直接锚点同步；不增 Function、不改原接口/ID/owner。此为 PM 文档元数据授权，Worker 实现合同及 allowlist 不变。

## Reference 与旧成果

PM 本轮本人实读固定官方源，副本和 SHA256/URL 在 PM assigned `.local/pm04-1833/references/sources.json`；只研究，不复制代码：

- 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e`：`frontend/src/pages/clients/ClientFormModal.tsx` onSubmit 650–799、`frontend/src/hooks/useClients.ts` hydrate/update 310–354；`internal/web/service/client_crud.go` Update 559–806、UpdateByEmail 1133–1142；独立 ClientRecord 与入站关系的 `model.go`。采用明确已有目标/提交、失败保编辑、成功刷新、共享身份全部实际关联范围。拒绝 email 作为 XUI ID/stat、凭据生成/trim、商业流量默认值、自动 fanout/apply 与脏状态框架。
- Remnawave backend `b22970cc88481a7e278b5767721672a18f8b2ada`：`src/modules/users/users.service.ts` updateUser 138–259、`prisma/schema.prisma` Users/UserTraffic 46–106 与 InternalSquadMembers/Inbounds 381–422、update DTO。采用稳定用户 ID、凭据/关系/流量分离及读取现身份再保存，拒绝自动事件下发、状态/商业资格副作用、拓扑/schema。
- Xray-core `5ca6f4b7d4dc20a881d4330e498892697627ec0c`：`infra/conf/vless.go` user/account Build、`infra/conf/hysteria.go` user Auth 与 protocol.User Email。认证与统计 Email 是不同投影；XUI 必须继续用独立 XrayUserStatIdentity。最终协议语义以此高于面板。

Worker 实读所用固定源码，再自主处理普通实现。历史只定向审 PR203 head `85985b07e9c4aeee0da52a21ec3f425e905e748c` 的唯一 Update diff；采用原样更新、真实时间/created_at 保持、事务失败不变/同库重开/cause 的有效成果，适配当前四字段/clients 表/stat 和新 HTTP409。不合旧 global_clients/VLESSID 或整条依赖栈。PM 已 fresh 核 Open PR205 base 正是旧 Update branch，承接完成后仅关闭 #202/203并解释；其 ref/head 和所有旧树/bundle/VM/.local 保全，不处理其他旧栈。

Zcode 本轮公开四状态 fresh 空；本链需先冻结并立即共同消费，事务/共享装配/新接口和 consumer 不具独立隔离且低准备成本的包。留 Codex 主线，不拆 mock/sidecar 填队列、不等待外部。

## 最小证明与完整交付

Worker 做真实 migrated SQLite public-seam update/service（四字段/partial/稳定字段/冲突回滚/关联含 disabled/关联失败回滚/重开），HTTP 聚焦新 PATCH 边界及 envelope/cause；REST exact PATCH/wire 与页面失败保编辑、迟到目标/独立 Binding/B。编译/组件/typecheck 足够，不加安全专项/大矩阵。

PM 在最终 fixed product head 独立审 diff/allowlist/装配和正常 executable **嵌入 SPA**→真实 HTTP/SQLite：选择已有 Client→四字段保存→列表/GET/同库重开；两个实际 Binding/稳定 ID/stat/created_at/B账本保持；保存无 SSH/Task/Push、节点原配置不变；原显式 Compiler 使用新凭据及稳定 maps。一次真实失败保输入/无串目标，足够后停止扩矩阵。

PM 对身份变化做原生产 Push 的核心转换证明，使用合法隔离验证输入/真实官方 Core与明确披露 system-manager fixture，不启动保全 VM，不重跑 #1831/自治/Bootstrap/unknown 全历史。原 applied/历史快照只随真实显式 Push 事实推进，不由身份保存伪造。fixture 及证据全放 assigned `.local`，凭据不进截图/公开日志或终包。

唯一产品 PR 与 current/catalog 同轮→PM 独立接受 fixed head→merge→Issue/tracking/current→Worker delivered/自然 final、PM accept、精确 archive 及列表读回、全 ignored 逐项保全和 normal 干净工作树回收→PM 全能力 delivered 后自然 final。PM 自己的 accept/archive/ignored保全由 Supervisor，不等 accept、不自归档。具体最终 SHA/turn/归档/资源记录在 Issue/终包，current 不预写未来事实。

## PM独立验收与交付

PM 实施与首次独立验收产品代码 `c67edb0c9ce9b7f09be9fdcc7f1e7ad6396e8c99`；唯一 Worker final `abf548592002ee58fe60a5210a43d704e68e9c03` 的四个 allowlist 提交已依次承接。合同 v2 已实读 assignment decision675 补授；catalog 仅改指定直接链，534 Function/永久 owner/points/owned paths 不变，11 行 source/mirror 全字段和六条新增双向直接边逐项核对通过。

PM 定向检查 domain/store/HTTP/router/app 全真实 migrated SQLite public seam：四字段/partial、稳定 ID/stat/created_at、真实 UNIQUE 与关联 decode/commit 失败回滚、原八字段 Get/List/同库重开；新 route count34、common errors/cause/writer。原 PreviewService 在同 DB 短事务产生真实 VLESS UUID 与 HY2 auth JSON 和稳定 maps，未改 Compiler/Push 源码。Web 身份编辑/整页/REST 三个直接验证及 TypeScript/生产 Vite build 通过。命令与安全结果留 PM assigned `.local/pm04-1833/{pm-integration-test.log,pm-web-test.log,pm-web-typecheck.log,pm-web-build.log,catalog-audit.json}`。

PM 本人运行正常 `cmd/xpanel-controller` executable 的原嵌入 SPA→浏览器→真实 HTTP/SQLite；实际既有 Client、两个真实 Binding（一个 disabled）。真实 409 唯一冲突保输入/code/request_id，修正后四字段保存、列表及目标 Get 一致；未提交 Node/Binding/B 输入保持，两个 Client 草稿切换/列表刷新保持且另一目标未写。保存回包列全真实节点，不宣称新身份已应用；正常进程停止/同库重启、新页面明确选择后四字段仍在且应用未核对。

真实运行转换复用原 HTTP202/Task→SSH/SFTP→构建的原 xnode CLI→UDS→同 NodeDB 的连续 Agent→官方 Xray `26.7.28 / 5ca6f4b`（SHA256 `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d`）。先显式 Push 旧身份 R0，中心编辑后真实旧 VLESS 连接仍可用、新凭据拒绝；原 Compiler 已生成新凭据/稳定统计 maps。保存期间完整 SSH 请求计数、SFTP/Apply/snapshot、Task 数、Node active config、applied、Binding/A/B政策与账本/history/raw 均保持。再原显式 Push R1 succeeded/applied，旧凭据拒绝、新凭据真实 TCP echo 可用；R0 immutable Bundle 未改。

隔离边界明确：服务管理命令使用原合法 system-manager fixture，真实启动/停止官方 Core、读取真实 PID/API；不是宿主 systemd/Bootstrap 或保全 VM 验收。正常 Controller 原生产 polling 完成首次观察后，在本次保存窗口实核没有新 SSH；未改 scheduler。Agent 使用已支持的显式一小时采集间隔，周期没有作为成功证据。验证 overlay 只载入该 fixed source 的 Vite assets 与本地测试 verifier/SSH 请求计数观察，不替换任何产品 service、router、provider、Compiler 或 Push。浏览器没有 route mock；修复本地 TMPDIR 下 Chromium shared-memory 权限失败后使用原 `/dev/shm` 临时内存，实际缓存/fixture/产物仍在 assigned `.local`。只截无凭据的 Client 列表。

生产证据 `.local/pm04-1833/live-proof.log` 和 `.local/t/u-677575798/{proof.json,browser-proof.json,saved-list.png,controller.log,browser.log}`；验证代码、assets overlay、真实 executable/Core 和全部尝试树均保留在本人 assigned `.local`。最终产品 PR exact-head 接受、merge、Issue/tracking830、Worker 自然 final/accept/archive 列表读回及全 ignored 保全 normal 回收以 [#1833](https://github.com/wcyws/xui/issues/1833)/[tracking830](https://github.com/wcyws/xui/issues/830) 最终回执为准，不预写未来状态。PM 自身资源由 Supervisor 接受保全，不自归档。
