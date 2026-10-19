# 普通两 P0 入站显式本地单删与独立 Binding — #2124

## 结果、责任与版本

合同 v1（2026-10-19），产品基线 `d2b31fff7ac489416b3b017544af62cf4a677098`。唯一 integrating `PM16-2124` 直属稳定 `SUPERVISOR`；产品 [#2124](https://github.com/wcyws/xui/issues/2124)，领域 [#5](https://github.com/wcyws/xui/issues/5)，Supervisor tracking [#1403](https://github.com/wcyws/xui/issues/1403)。唯一产品分支 `codex/pm16-inbound-delete-2124`，PM assigned `/work/xui/.worktrees/pm16-inbound-delete-2124`。原指派 `/work/xui/.local/supervisor-inbound-lifecycle-20261019/assignment.md`；accepted Reviewer #2123 的原结论只读引用，不替代本人 spec/provider 阅读。

一个可验收结果：正常 Xray 当前 Node 明确选择一个普通 VLESS/Hysteria2 入站、识别对象并独立最终确认，只移除其 local typed 配置；呈现已读相关 Client/Binding，管理员通过原 Clients 明确取消目标 ID、完整保存剩余关联与原 Enabled；经原 Save、同 DB-key 新 Controller/browser 的实际控件重开、完整 Compile 闭环。原 typed JSON 和完整 assign 已能表达业务；本题价值是专用单对象/确认/成员责任交互，省去手改数组，不声称新增底层删除能力。

唯一正式 `WORKER-PM16-2124` 直属 `PM16-2124`，assigned `/work/xui/.worktrees/worker-pm16-inbound-delete-2124`，从包含本合同的冻结提交创建独立 **detached** 工作树；返回小步已验证 commits，不另建产品分支/PR。初始 `gpt-6.1-sol/high`、never/full、root 自有 `HOME=/root`、`CODEX_HOME=/root/.codex`：跨域语义和真实 provider 已核清，有界 local consumer 与正常证明方法可复用，默认档适用。PM Sol/max。创建请求/结果、真实 thread/非空 turn/config/cwd过滤持久列表在 PM assigned `.local/inbound-delete/worker-create/`，实际值以原工具为准。

用户要求摘要：最短链路、完整适用 spec、最小必要实现与证明；保原 Save/独立 Binding/显式 Push；不添加零 Binding gate、自动解绑或级联、partial API、第二真值/失效机制；不从协议/tag/无 Client/UI字段猜 managed 来源；不实现 C12-F03。无业务代码/fallback/兼容删除授权，无获准未完成债。旧 accepted 成果按版本复用，不重验迁移/网络/旧失败，不读其他 Role 全历史、capi 认证或个人 memory，不改治理/memory，不用辅助 agent 或 Zcode 填充工作。

## 唯一读取链与真实调用

各执行者本人从 assigned `docs/README.md` 唯一链 → 完整 USER_REQUIREMENTS/适用 DELIVERY → 本任务 Worker route；PM 再取 PM_INDEX/PM16 current。按动作完整读 GITHUB 及 WORKFLOW 连接、创建/通信/报告/验收/归档章节。完整取下列本题语义，不递归所有旧验收：

- PRODUCT：产品定义、Controller 运行/嵌入SPA/持久 key、P0、身份/raw、中心保存与应用、独立 A/B/清零、内部 Relay 凭据、非目标和硬边界。
- ARCHITECTURE：总体、垂直领域、单一生成路径中的 Draft/身份/Binding/Compiler 及依赖方向；PM16 WEB 的 typed workspace、Clients/Binding、production executable。
- [draft-workspace-ui](draft-workspace-ui.md) 完整消费行为及当前相关 consumer，[inbound-copy-form](inbound-copy-form.md) 完整 local/lossless/共享失效与原身份证明边界，[outbound-delete-form](outbound-delete-form.md) 明确对象/确认模式、共享生命周期和 local/typed/renderer 边界；只取其适用正文，不把旧来源限制套到本题。
- PM04 [client-binding-workspace](../../PM04/workers/client-binding-workspace.md) 的完整 assign、`[]`/false、悬空与 Compile 行为、原证明边界；[client-unassign-workspace](../../PM04/workers/client-unassign-workspace.md) 的独立整关系动作与保全边界。本题复用，不重新验旧远端证明。
- catalog C29-F04/F05 受影响完整字段与直接 edges，C12-F03 保原 planned pure 值边界；真实 Draft/Binding API wire 保持。CSV/MD 同文部分读一次，已知路径/task 差异由 PM 在同 PR 原位修正。

本人须定向实读完整相关源码：`XrayPage.tsx` 的 view/texts/formsEditKey/editGroup/pending/Save/reload/restore 与全部接线，原 InboundRealityEditor 的两生成 guard；`xhttpFields` 必要读取、原 Copy/Delete pattern；ClientsPage 的完整 BindingEditor、原 DTO/restApiClient draftRequest 与完整 assign；Draft HTTP handler/get/compile、`drafts/{types,get,patch,preview,frozen_compilation}`、store Draft Save/SaveTx 和 Client Binding upsert、app/controller 与 HTTP router 实际注册；BuildNodeIR、两 P0 builder、CompileInbounds/CompileNode/完整 maps/Trace/minimal routing 及用到的 typed/renderer。不得只读本摘要或 grep 命中代替正文。

真实链：`texts.inbounds → C29-F05 新入口 → editGroup('inbounds', next)/formsEditKey → C29-F04 原 Save → C02-F18 typed PATCH → C10-F02 → C01-F21/F22`；关联只读取本页已取得 `DraftView.node_clients`。原 Clients `C29-F08 → C02-F30 → C09-F04 → C01-F16` 独立完整 assign；GET Draft 与身份视图非原子冻结。原 Compile `C10-F06` 同 tx 保存 Document/全部 Binding/完整 GlobalClient → 仅 Enabled 投影/存在检查 → BuildNodeIR/C12-F09/F10/C17-F02 → 完整结果/maps/Trace。持久 InboundConfig 无 ClientRefs；身份仅由 PM04 投影。无新 provider/API/调用边，root/router/正常 polling 不改。

## 完整行为合同

1. 唯一业务源为当前 local `texts.inbounds`，不是最终 JSON/raw_patch/新缓存。初始无隐式选择，显示 Node/所选 ID/tag/protocol，明确选择实际对象后独立最终确认。仅 P0 VLESS/Hysteria2 为候选，其余不进入本专用交互。复用 `readXHTTPInbounds` 必要的 lossless 普通对象数组/string id-tag-protocol 表示；不扩完整 Core/业务 validator。所选 id/tag 为空或与其他对象相同，按成熟单删模式定位所选/冲突位置并阻止，避免把关联身份或确认目标解释成另一个对象；其他无关重复不做全局 gate。不 trim/补默认/猜来源。
2. 打开/选择/Review/Cancel 不改四组 local，不发业务 HTTP。独立最终确认只移除明确所选 index 的一个对象，结果仅交原 `editGroup('inbounds', next)`。幸存对象完整字段、协议/transport/security/advanced/Profile/opaque/unknown/absent/null/false/零值、精确 numeric token、列表/对象顺序保持；仅序列化空白差异允许。另三组文本原字节保持，不用普通 JS JSON roundtrip 舍入大数。不重写 ID/tag/出站/外部引用，不扫描 opaque 补业务、不重排补配置或删除其他对象。
3. 从原已读 `DraftView.node_clients` 呈现所选 ID 相关真实 Client/Binding，包含 disabled。只需安全 Client ID/Enabled/关联含义，不显示协议凭据/密钥。不新增 GET/轮询/冻结/第二 truth；说明这是已读取中心视图，非本次删除的原子快照，无匹配也不保证实时无引用。复用原 Clients 导航/编辑。配置删除不撤销身份或 Binding；独立关联须由管理员明确处理，同 ID 再用仍会匹配残留关联。
4. 删除不写 Binding，不新增“无 Binding 才可删除”的前置。管理员在现 Clients 选原 Client/Node，明确取消目标 ID，完整保存剩余 IDs 及原 Enabled；最后 ID 可以保存 `[]`，Binding 行仍在。整 Node unassign 是另一明确动作，不自动替代单 ID 取消。既有 #1801 允许配置与 Binding 暂未匹配：可先处理关联再 Save Draft，也可先 Save 后通过现 `Unavailable inbound` 控件取消旧 ID。不得把关联改写藏进新按钮。
5. 原 Save 仅发送本次改变组；目标 Document/version/updated_at 变化且 version+1，其他 Draft 列保持。Binding Save 只变明确 IDs、原 provider updated_at，保本次 Enabled 与 CreatedAt/其他关系。原 Validate/Compile 只读保存值，未 Save 仍旧产物。Enabled 悬空沿原 `drafts.preview_invalid`/HTTP 真错误、无编译产物；disabled 引用仍持久存在，Compile 成功不代表清掉全部关联。身份/凭据/其他 Node/Binding、A/B/账本/水位/历史、Task/revision/applied/schema 不改。保存/Compile 均不表示监听已关闭；只有原显式 Push 与实际成功才应用。
6. 新入口接原 formsEditKey/editGroup/pending 与 Node/API/目标/相关文本/Save/重读/恢复失效。全部实际受影响旧 Submit **含 no-op** 与新入口双向失效，两 REALITY 生成 guard 保持；失效选择/确认不得再消费旧目标。不建第二失效机制、通用状态机或 dialog 框架。原 Save 失败保 local 与 code/request_id，原表单/历史/恢复/Diff/JSON/其他出站操作保持，core/raw 独立编辑沿原机制。
7. 普通 local 交互不实现 C12-F03 落库/引用删除，不声称能机器识别任意 managed landing。PRODUCT 内部 Relay 生命周期保持；当前没有权威 Relay→landing producer/持久 ownership 映射，不能由 protocol/tag/无 Client/UI-only/opaque/相邻 service_uuid 推断。不为未来 Relay 造 schema/识别器/协议或放宽内部生命周期。
8. local 词法保真、原 typed DB 规范化、renderer 省略/默认/排序/Trace 分列。现 provider/Push 按未改版本复用，本题只交中央交互/持久/完整 Compile，不新增 Core网络/SSH/Node文件或 applied 声明。

## 允许路径与单写者

Worker tracked 产品只写以下五路径：

- 新 `web/src/features/xray/InboundDeleteEditor.tsx`、`web/src/features/xray/inboundDeleteFields.ts`。
- 现 `web/src/pages/XrayPage.tsx` 仅本入口接线、原读视图和共享失效。
- 新 `web/tests/InboundDeleteEditor.component.test.mjs`。
- 现 `web/tests/XrayPage.component.test.mjs` 仅本题公共行为/实际受影响最小模式。

另只写本文件最末“Worker 本人证据”节，合同正文 PM 单写。本人 assigned `.local/inbound-delete/` 可放本题 source/input/oracle/run/cache 及正常 ignored build 产物。禁止改 Clients/API/Go产品/schema/迁移/其他表单/helper/styles/package/lockfile/治理/memory；原样式直接复用。额外必要路径先给实际位置/反证/影响，由 PM→Supervisor 窄补授，不自行扩展，普通实现自主。

PM 同一产品 PR 单写 `docs/pm/PM16/{README.md,PLAN.md,WEB.md,REFERENCE_NOTES.md,workers/inbound-delete-form.md}`；`workers/draft-workspace-ui.md` 仅本 consumer 路由/边界；STATUS 仅当前协调/普通入站能力/剩余边界；ARCHITECTURE 仅单一生成相关 consumer 事实，无变化不强改。catalog `active_function_ownership.csv`/`FUNCTION_CONTRACTS.md` 仅 C29-F04/F05 的 responsibility/input/output/state_contract/debug_event/test/paths/active_worker_task 八字段和对应镜像。完整保既有能力、其余532行、所有其他字段/owner/points/calls/callers/edges/API/STATUS保全。原位修两行 Worker task 源镜像差异、F05 CrossNode/RAW paths 与丢分号，不另开治理任务或重开旧 accepted。

## 固定 Reference 与采用

本人核只读 clean 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e`：`frontend/src/pages/inbounds/InboundsPage.tsx` confirmDelete → `internal/web/controller/inbound.go` delInbound → `internal/web/service/inbound.go` DelInbound → `client_link.go` DetachInbound/真实关系 → `internal/web/runtime/local.go`/`internal/xray/api.go` RemoveInbound。Remnawave backend `b22970cc88481a7e278b5767721672a18f8b2ada`：config-profile.service updateConfigProfileTransactional/syncInbounds → diff-inbounds → repository deleteMany；prisma schema 的 Squad/Node 联结 Cascade、Host SetNull → start-all-nodes-by-profile → GetPreparedConfigWithUsers/UsersRepository 真实成员组装。Worker 自行核版本和上述完整相关源码，不冒用 PM 回执。

采用明确单对象/最终确认、配置与全局身份分开及真实关系投影。拒绝照搬自动 detach/tag级联/runtime重启、共享profile传播/自动停Node、HTTP Node拓扑。XUI 独立保存/暂未匹配/显式 Push 已决，Reference 不替代产品裁决。shared checkout只读，必要 git 信任仅单命令 `git -c safe.directory=<精确路径>`。

## 随交材料接口与派前独立预期

复用原正常生产方法，不另建实验室：只读 `/work/xui/.local/vless-delete/2115/PATH_MAP.md` → `worker-origin/materials/{README.md,run.py,prepare.go,audit.py,setup.sh,source-origin.json}` 的正常 embedded build/生产 migrations/新DB-key/动态完整快照/真实browser方法；原稿仅方法，不跑旧目标、不改/借旧 DB-key/封存 expected。必要 #2121 原件只沿 `/work/xui/.local/vless-node-reuse/2121/PATH_MAP.md`，旧迁移复合失败/Worker pre-fix exe缺项保留，不作为本题 RED。

Worker 随实现同时交各自 `.local/inbound-delete/materials/` 的最小完整源、README/前提/命令/真实结果和 source hash manifest；源码可在另一授权 checkout 参数化运行：

```sh
bash /ABS/materials/setup.sh
PLAYWRIGHT_BROWSERS_PATH=/ABS/materials/browsers /ABS/materials/venv/bin/python /ABS/materials/run.py --repo /ABS/checkout --input /ABS/oracle/input.json --oracle-dir /ABS/oracle --run /ABS/new-run --go /usr/local/go/bin/go
```

`--repo/input/oracle-dir/run/go` 为完整接口。用原 `web/build-production.sh`/正常 `web/xpanel-controller`，正常 polling 保启用。新 run-dir/DB 不存在；输入明确 `db_path/secret_key_file/controller_port`，预建新 key保原字节；无 key才本地mode600新建。记录每个实际 executed source/input/assertion/command/hash、全部原失败、完整 HTTP和local文本/快照/控件读值/trace/截图/新PID-profile/进程退出与端口回收。密钥不打印/进Git-GitHub。材料遗漏由原未验收 Worker 修，不留 PM 交付后重建。

input `inbound-delete-proof/v1` 明确三个 Node IDs/aliases、`clients` 完整六字段身份数组、`bindings` 完整 node_id/client_id/inbound_ids/enabled 数组、`baseline_document/empty_baseline_document` 四组、两 `delete_ids`（VLESS后HY2）、两 `keep_ids`、新DB/key/port及安全代表 `readbacks`。为沿用原 preservation seed，另给主 Client `client_id/name/email/entry_uuid/hy2_auth/entry_stat_identity`，含义与 clients[0]一致，不是产品wire别名。 `clients[0]/[1]/[2]`分别为Enabled A（两待删和两保留）/Enabled B（仅待删V）/disabled C（两待删）；`bindings`还含另Node保全关系。`keep_ids[0]/[1]`分别为保留V/H。`readbacks`精确键为 `vless_id/hy2_id/ws_path/ws_host/ocsp_stapling/hy2_timeout/sockopt_mark`：对应保留V的原WS/TLS证书uint64/Sockopt与保留H的原timeout代表控件，值由各作者独立提供，不能从实际回包生成。此材料接口只约束caller输入，不新增产品字段或表单行为。

oracle-dir 含 input、`expected-{baseline,after-vless,after-hy2}-document.json` 三完整 typed Document、同三阶段 `*-response.json` 完整十二字段 literal、同三阶段 `*-bindings.json` 全部关系选择（时间按原provider允许变化单独比较）、作者 source与seal。schema/值/类型/列表顺序精确比较；预期不能从实际回包倒填或调用新helper/Compiler生成。真预期错误保原失败/封存，凭具体 provider 反证作最小新版本。

PM **派前**本人 authored 不同 Grove/Birch/Heather/Sorrel/Thyme 输入、三完整 Document/三完整 full12/三 Binding 集和本人新 key、未创建DB，已封存于 PM assigned `.local/inbound-delete/pm-oracle-v1/seal.json`（作者 `.local/inbound-delete/author-pm-oracle.py`）。seal SHA256 `c178203a66368df243ed3211220ee7c5db6f554c0df8f9f65583a102e89c776e`。Worker 独立选择不同 Node/ID/port/Client/值并在本人运行前封存；不读取/借用 PM input、expected或key。只通过本段接口配合，普通材料实现自主。

## 最小完成证据与 PM 亲验

1. 公共组件：两P0明确空初选/Review/独立确认/Cancel、安全关联展示含disabled和已读非冻结限制、精确删一对象与完整local幸存值/精确大数/presence/顺序；必要所选身份歧义与非P0排除。Page实际受影响新旧Submit含no-op双向失效、相关text/Node/API/pending/Save/重读/恢复、两生成guard与原Save失败保local/code-request_id。受影响组件、TS、正常embedded build足够，HTTP模拟与生产分列，不重跑全仓Go/旧migration/网络矩阵。
2. 一个正常生产新场景：明确四入站（待删V/H与保留V/H）；真实 Enabled A 同含待删/保留，Enabled B仅含待删V，disabled C保待删V/H，另Node关系与非零身份/A-B/usage-watermark-history/Task/revision/applied/snapshot/BLOB预备并保全。第一次先V单删local/Cancel/未Save旧完整Compile → 原Save仅inbounds → Enabled悬空的真实Compile失败 → 原Clients分别取消A目标V保其余/原Enabled、B最后ID保存[]且关系仍在 → 原Compile完整after-vless。第二次先在原Clients A明确取消目标H保其余/Enabled → 新入口H单删/原Save。不得用直HTTP写Binding代替这些实际页面操作；disabled C全程保持。
3. 同DB-key正常退出后新Controller PID/新browser profile，实际新删除候选只余两保留对象，原 Basic 的ID/tag/listen/port/default_outbound_id、保留V的原代表transport/security/精确大数/advanced、保留H的timeout/TLS等本题输入控件真实回读。完整四组typed GET/Save Document与完整Compile全部十二字段/config/json/真实UUID-HY2Auth-CoreEmail-stat/全部maps/每条trace/保留显式路由精确对独立literal；不可只数少一个对象或读textarea替代控件。原Clients可见disabled两个Unavailable引用与B空行，成功Compile不清它们。
4. 动态全sqlite_master/每table-column-row-BLOB快照：local/Cancel/Compile/正常启停零业务写；每DraftSave仅目标Document/version/time且+1；每BindingSave仅明确IDs及provider updated_at，原Enabled/CreatedAt与其他行保持。准备与可能GET初始化、原polling独立行为分列，不将invalid SSH-key/sentinel隔离声称生产polling永不写。

PM独立审完整最终spec/diff/provider-consumer及全部实际executed source-input-assertion，然后以本人派前不同封存与新DB-key亲跑上述关键流程、检查原失败和限制；不拿Worker PASS替代判断，不默认重做未变历史。只交中心交互/持久/Compile，原Push未改能力复用。

## 通信与自然完成

唯一工具 `/work/xui/tools/role-mailbox/role-mailbox`，DB `/work/xui/.local/role-mailbox/state.sqlite3`；RPC用项目venv，root socket `/root/.codex/app-server-control/app-server-control.sock`。本人/上级标识如上。按 WORKFLOW 回执/报告：首核实际 thread/非空turn/model-effort/never-full/root环境/assigned detached-HEAD/允许路径与cwd过滤持久列表，保存 `.local/inbound-delete/worker-ready.json` 并status；已读缺项和真实理解如实列出。先attention，held结束；当前事项一次读逐条处理，完成动作才handle，交付独立验收后才accept。首次真实集成checkpoint给PM，非审批，无实际gating自动继续。

Worker完整实现/接线/最小材料/本人证据小步验证提交后report delivered并自然final，不建PR/merge/管tracking。PM串行集成唯一分支，独占指导返修、独立亲验、同PR必要current/catalog、exact-head review/merge/Issue同步、Worker独立验收/自然终态/精确archive及必要原source-input-expected-failure-DB/WAL/SHM-key-normalbinary-result manifest映射/资源回收。共享root永不回收，c002锁-ref、PM17保全树/refs、old-stack.bundle和旧OpenPR/保护heads不动，不global prune、不备份整checkout/cache/Git管理目录。

完整能力及本人应交清子链完成才向Supervisor delivered/自然final；不能停PR Ready或派工设置。PM原树/branch留Supervisor，本周期不追加Relay/Profile/partial/旧migration等非紧密任务。普通等待自然结束，必需机械收尾最多原settle一次，不轮询制造新turn；归档尾项按原工具独立持久保存。

## Worker 本人证据

Worker仅在本节记录本人实际阅读、来源/实现、已验证commits、完整参数化材料/命令结果/原失败及限制；不改上方PM合同。

- Worker 首核与本人理解：assigned `.local/inbound-delete/worker-ready.json`，真实持久 thread `01a153ed-d443-7320-baf1-b3f22a698276` / 非空 turn `01a153ed-d510-7ae0-ad6f-3aba21e30b2a`，live/本人 turn_context 核 `gpt-6.1-sol/high`、never/full、root 自有 HOME/CODEX_HOME、detached `023fd1c9` 及 cwd 过滤列表可见；无辅助 agent。
- 首步实现新 InboundDeleteEditor/inboundDeleteFields，以原 reader 和 lossless stringify 保单 index 删除；Node/所选身份、独立 Review/最终确认、原已读相关 Binding 含 false 及 Clients 完整处理提示；不写 Binding、不加零关系 gate 或来源猜测。XrayPage 仅原 formsEditKey/editGroup/pending 接线，原 Clients 导航复用。
- 独立组件与 `XUI_INBOUND_DELETE_ONLY=1 node web/tests/XrayPage.component.test.mjs`、`cd web && npm run typecheck` 已通过。Page 覆盖31个原入口 Submit（可 no-op 的均 no-op）双向失效、两 REALITY 迟到生成 guard、原 Save 失败保 local/code/request_id、text/Node/API/pending/Save/reload/restore。HTTP 为模拟，生产证明仍在实施。初次测试环境无 node_modules，按原 lock npm ci 后通过；Page 初版断言混用 JS number 与 LosslessNumber，原失败保 `.local/inbound-delete/page-test-first-failure.log`，仅修测试比较表示，不改产品。
- 已取得并集成 PM task-only `cd5a87e5` 为 `7be71867`，完整读取 readbacks 七键与三 Client 角色补充，原 Worker 末尾证据保持。首片产品/公共验证提交 `22fabbf9`；本人 `.local/inbound-delete/worker-ready.json` 已补齐实际阅读与理解，无剩余必读缺项。catalog CSV C29-F04/F05/C12-F03 完整字段及直接 edges 已读，MD同文逐字段 exact containment 核对；两行已知 task/paths差异交PM原权限处理。
- 本人实核 clean 固定 Reference：3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e`，实读 InboundsPage.confirmDelete→controller.delInbound→service.DelInbound→DetachInbound/ClientInbound真实关系与ListForInbound→Local.DelInbound→XrayAPI.RemoveInbound；Remnawave backend `b22970cc88481a7e278b5767721672a18f8b2ada` 的 updateConfigProfileTransactional/syncInbounds/diffInbounds/deleteMany、Prisma Squad/Node Cascade/Host SetNull、start-all-nodes-by-profile 与 GetPreparedConfigWithUsers/UsersRepository 实际成员流。采用明确对象/独立确认和配置/身份分开；不采用自动detach/级联、runtime重启/共享profile传播及无入站自动停Node，不把Reference变成本题产品行为。
- 随交最小完整源：本人 assigned `.local/inbound-delete/materials/{README.md,run.py,prepare.go,audit.py,setup.sh,source-origin.json}`。只读复用2115正常方法，未读借PM input/oracle/key或旧运行状态。README给完整前提及 `--repo/--input/--oracle-dir/--run/--go` 命令；`checks.json` 记录实际完整命令/失败/结果。material-manifest 与 run-v2/material-source 按SHA256逐文件核同，PM可直接参数化运行，不需重建入口。
- 本人独立封存 `.local/inbound-delete/worker-oracle-v1/`（Harbor/Meadow/Ridge、Amber/Copper/Iris/Lilac、Aster三身份，与PM不同），含input、三完整typed Document/三完整十二字段literal/三完整Binding集、作者源及seal；运行前新key/DB不存在。run-v1 已真实通过baseline/未Save完整Compile、V单删原Save/Enabled悬空500，随后原Unavailable checkbox点击后移出DOM，Playwright.uncheck后置检查超时；失败source/input/oracle/seal/log/DB-key/正常退出全部保留。仅caller改为实际click并核移出DOM；独立新run/DB-key的worker-oracle-v2重新封存，九份完整expected与v1逐字相同，未从actual倒填或调用产品helper/Compiler生成预期。
- `.local/inbound-delete/run-v2/result.json` 正常embedded SPA/原migrations/repositories/新SQLite-key生产流程PASS：V明确空初选/Review/最终确认只删local，Cancel与未Save旧完整Compile；原Save只inbounds；Enabled悬空真实HTTP500/INTERNAL_ERROR/request_id/无data；原Clients A取消Unavailable V保余三ID/Enabled、B最后ID取消保存[]且关系仍在；完整after-vless Compile。再由现Clients A明确取消尚存在H、独立H单删/原Save，完整after-hy2 Compile。disabled C全程双引用保持，另Node关系与原身份/独立A-B/贡献水位历史/Task-revision-applied保全。
- 同DB-key正常退出后Controller PID `1684845→1684977`/两个新browser profiles，实际新候选恰余保留V/H；原Basic两目标实际ID/tag/listen/port/default_outbound_id、原WS Host/Path、TLS证书ocspStapling `18446744073709551603`、Sockopt mark83、HY2 timeout47均控件回读，见 `run-v2/reopened-actual-controls.json`、截图与trace。五次成功完整full12及一次真失败、全部四组GET/Save Document/真实UUID-HY2Auth-CoreEmail-stat/三maps/每条trace/显式routing严格对独立literal；原Clients重开C disabled两个Unavailable与B=[]行保持。成功Compile不清引用、不确认运行已关闭。
- 动态全库46 schema对象/22表/49行/3 BLOB：local/Cancel/Compile/启停零业务写；两DraftSave仅目标document/draft_version/updated_at、各+1；三BindingSave仅明确目标inbound_ids/原updated_at，Enabled/CreatedAt/其他行全部保持。实际源/input/assertions/hash/HTTP/四local文本/快照/控件/截图trace/所有commands/正常binary/两进程exit0与端口24240释放见run-v2；原polling启用、prepared invalid SSH-key与sentinel零TCP连接仅本场景隔离，不称生产polling永不写。只交中央交互/持久/Compile，未改Push/Go/API/schema/C12-F03，旧迁移/Core网络/远端accepted矩阵未重跑，无材料债。

## PM 独立验收与产品边界

稳定 PM16-2124 的唯一正式继任本人按 assigned 唯一链完整读取本题适用合同，实读真实 local/Save/Client Binding/Frozen/IR/compiler/provider 和固定 3x-ui/Remnawave 删除、关系及运行链，完整审 Worker 两产品/证据提交与全部实际运行 source、输入、断言和原失败。产品只新增两个删除文件、原 XrayPage 三行同源接线和两定向测试；原 shared key/pending、两个 REALITY guard、Clients/REST/Go/schema/唯一生成来源保持。继任的实际读版与审查入口为 assigned `.local/inbound-delete/{pm-successor-pre-run-review.json,pm-worker-evidence-review.json}`；没有用 Worker PASS 代替本人判断。

本人使用原派工前 `.local/inbound-delete/author-pm-oracle.py`、`pm-oracle-v1/` 三完整 Document/三 full12/三 Binding 集和本人原新 key，于 `.local/inbound-delete/pm-run-v1/` **首次独立正常生产亲跑通过**。原 seal `c178203a66368df243ed3211220ee7c5db6f554c0df8f9f65583a102e89c776e`、作者、十个输入/预期文件、23 个 provider 与 key 逐项哈希未变，运行前原 DB 确认不存在；没有倒填 actual、预期修订或新造封存掩盖失败。Grove/Birch/Heather/Sorrel/Thyme 与 Alder/Beech/Cedar 身份、两种出站及数据均独立于 Worker。

正常 `web/build-production.sh` 嵌入 SPA/原 migrations/repositories/原 HTTP 的本人流程：VLESS 空初选/Review/最终确认只减一个 local、Cancel 与未 Save Compile 完整等于 baseline；原 Save 仅发送 inbounds，Enabled 悬空产生真实 HTTP500/INTERNAL_ERROR/request_id/无 data。原 Clients A 明确取消 Unavailable V 保余三 ID/Enabled，B 最后 ID 明确取消并保存 []、关系仍在；完整 after-vless Compile。再在原 Clients A 明确取消仍存在的 H，独立 H 单删/原 Save，完整 after-hy2 Compile。disabled C 两引用与另一 Node 的关系全程保持，成功 Compile 不清关联。

同 DB/key 正常退出后新 Controller PID `1690994→1691117`、新 browser profile 实际删除候选只余保留 V/H；原 Basic 的实际 ID/tag/listen/port/default_outbound_id、保留 V 的原 WS Host/Path、TLS certificate uint64 `18446744073709551615`、Sockopt mark237、保留 H timeout37 全部从原控件回读，原值和 local 文本保持。五次成功完整十二字段 config/json、真实 UUID/HY2Auth/CoreEmail/stat、三 maps、每条 trace 与保留显式路由精确等于原独立 literal。全四组返回 Document、重开 disabled 两 Unavailable 引用和 B 空行分别核对；实际原件为 `pm-run-v1/{result.json,reopened-actual-controls.json,cleanup.json}` 及完整 HTTP/快照/截图/trace。

全 46 schema 对象/22 表/49 行/3 BLOB 比较：10 个 pure 记录及正常启停零业务写；两 Draft Save 只目标 document/version/updated_at、各 +1；三 Binding Save 只明确 IDs/原 provider updated_at，原 Enabled/CreatedAt、其他身份/Node/关系、独立非零 A/B/贡献水位历史/Task/revision/applied 保持。两进程均 exit0，端口41457释放。本人另跑删除组件、`XUI_INBOUND_DELETE_ONLY=1` Page 的31原入口双向 Submit/no-op/两生成 guard/原 Save失败保 local-code-request_id，以及 `npm run typecheck` 全通过，记录在 `pm-checks.json`。组件 HTTP 模拟与真实生产材料分列。

Node/Core/API、中心身份、完整 Binding、历史 applied/revision/Task 和非零独立状态为明确准备输入，不冒充本题创建或运行交付；原 polling 启用，以原无效加密 SSH-key/sentinel 隔离、实得零连接，不据此声称生产 polling 永不写。local 词法保真、typed 持久规范化与 renderer 省略/默认/排序/trace 分列，只交中心交互/持久/完整 Compile；原显式 Push 的未改能力按版本复用，没有 Core/网络/监听关闭/applied 新声明。C12-F03/内部 Relay producer、Profile/partial/旧迁移网络仍归原边界，无本题债。

Worker 首次 caller 的 disappearing-checkbox 超时与原 source/input/seal/失败 DB-key 保留；第二次仅实际 click/消失检查修正，九份完整预期与首次字节相同。前任 whole-blob assert 原失败与错误 handle1867/status 同样保留：获准 Worker 末尾证据追加导致 blob 不同，合同正文相同，不是产品 RED，也没有据此验收。产品与必要 current/catalog 同一 PR；exact-head review/merge、Worker 业务验收/精确归档及必要原件资源映射取原 #2124/消息箱和 assigned `.local/inbound-delete/PATH_MAP.md`，PM 原树/branch 留 Supervisor 收口。
