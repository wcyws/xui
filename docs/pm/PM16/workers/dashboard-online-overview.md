# 正常 Dashboard：跨 Node 最近已保存在线 Client 身份去重总览 — #2079

## 唯一结果、责任与版本

合同 v1，源基线 `6c2b56c7e1d0954ff66d4a0b24aca515fbc0c5fe`。Integrating `PM16-2079` 直属稳定 `SUPERVISOR`；唯一 [#2079](https://github.com/wcyws/xui/issues/2079)，领域 [#5](https://github.com/wcyws/xui/issues/5)，原 [#1403 周期](https://github.com/wcyws/xui/issues/1403#issuecomment-6220278837)。完整能力授权 `/work/xui/.local/supervisor-online-overview-20261017/assignment.md`，本周期边界为同目录 `cycle.md`。

正常 Dashboard 直接消费全部配置 Node 各卡本次已有 `getNodeDetail` 成功原 ClientID 集合，取跨 Node 并集，显示准确去重身份数、全部原 ID、每个 ID 的全部实际来源 Node，以及各来源原 source/revision/Core/version、Node observed_at、中心 received_at、同次详情 read_at 和成功覆盖范围。不同 Node 是不同时间的最近已保存观察；不称共同瞬时快照、当前全局在线、自然人数、设备/IP/连接数、持续在线或业务成功。

PM 独占本合同和获授权 current/catalog，管理唯一正式 Worker，独立审 spec/diff/provider 与参数化材料后本人用派工前不同输入/新 DB-key 亲跑、合并唯一产品 PR、验收 Worker 并完成必要资源收口。Worker 单写代码/参数化生产材料，不写 PM 文档或 PM 分区，不另建 Issue/branch/PR。全部新链使用 capi 自有 HOME/CODEX_HOME/认证和既有 daemon、never/full；root 能力用 sudo，不复制旧认证。禁止辅助 agent，不恢复 accepted，不管理独立文档 Supervisor。

PM assigned `/work/xui/.worktrees/pm16-dashboard-online-overview-2079`，唯一产品分支 `codex/pm16-dashboard-online-overview-2079`。正式 Worker `WORKER-PM16-2079`，parent `PM16-2079`；PM 在本合同提交后先分配 `/work/xui/.worktrees/worker-pm16-dashboard-online-overview-2079` detached 树，再创建持久非空 turn。PM 默认 `gpt-6.1-sol/max`：现成来源与有界前端消费，无新跨域裁决；Worker 默认 `gpt-6.1-sol/high`：来源/行为已核清，普通实现与必要证明同一结果。后续配置取 [DELIVERY](../../../core/DELIVERY.md#role-模型与-session-生命周期)，只能原 thread 必要新 turn 生效。

统一 `/work/xui/tools/role-mailbox/role-mailbox`，DB `/work/xui/.local/role-mailbox/state.sqlite3`。适用 [WORKFLOW](../../../core/CODEX_ROLE_WORKFLOW.md) 的连接、工作树、创建、回执报告、管理和收口章节；首次核验后 status，首次真实 Worker 集成 checkpoint，完整结果 delivered 后自然 final。PM 启动证据 `/work/xui/.local/supervisor-online-overview-20261017/pm/startup-verification.json`；Worker 启动/取版及实际配置证据放自己的共享 worker 分区。checkpoint 非审批，未阻塞继续。

## 必须直接读取的完整适用规范与实际来源

唯一启动 [docs/README](../../../README.md) → 完整 USER_REQUIREMENTS、适用完整 DELIVERY → Worker 本合同；PM 路由为 PM_INDEX → PM16 README 当前任务/边界/Dashboard。完整适用 PRODUCT：产品定义、Controller 运行、P0/高级身份、中心保存与应用、两层流量、清零、Core 扩展、Agent 配置、Dashboard persisted Snapshot readiness；ARCHITECTURE 总体框架、Controller process/recent observation 与 Node 接收历史边界、依赖方向。不能以本合同或既有代码替代 spec。

直接读 PM16 README 当前领域/边界/Dashboard，WEB 的 API boundary 与 Node saved details，PM09 README 已交在线来源/历史段。完整来源 [#2075 冻结行为与数据流](../../PM09/workers/node-online-observation.md#冻结行为与数据流)及实际交付边界；[#2077](../../PM09/workers/node-online-history.md)只取已交结果与证明边界。旧 source/双协议/代际/历史亲验按未变版本复用，不重跑或恢复旧 Role。有效正式 Reviewer `/work/xui/.local/supervisor-online-observation-20261016/reviewer/findings.md` 的来源/比较/剩余 owner 按版本复用，不重审全 P0。

按 [catalog 导航](../../../catalog/README.md)完整读 C29-F01 与直接 provider C28-F02、C02-F10、C03-F04、C01-F36，核 CSV 与 FUNCTION_CONTRACTS 同文及现有直接边。已实核这五行无正文差异；实际继续复用 C29-F01→C28-F02 目录及 C29-F01→C02-F10→C03-F04→C01-F36 安全详情，无新跨 Function 调用。

实际消费：`web/src/pages/DashboardPage.tsx` 的 DashboardPage→HealthCards→HealthCard→NodeResources；`NodeResources.tsx` 原逐卡 GET、局部重读/refresh generation、独立原在线 section；`NodeTrafficQuota.tsx` 同份详情及独立 A 读取。只读核 `web/src/api/types.ts/restApiClient.ts` 的 SavedXrayOnline/SavedObservation/SavedNodeDetail、原 validator/getNodeDetail，`internal/controller/nodes/get.go`、`telemetry/{saved_observation.go,observation_view.go,parse_node_snapshot.go}` 原完整目标检查/可缺段/安全投影。真实原 getNodeDetail 已保证 NodeID/source/Core/version、成功完整原 ID 集合与时间；本题不复制 validator 或重建身份来源。

## 输入、输出与冻结行为

输入为当前 ApiClient、C28-F02 本次成功完整 Node 卡目录、每卡原 getNodeDetail 同一次请求结果、原 refreshKey/局部显式重读生命周期。输出是这些当前可用成功观察的原 ID 并集及完整来源明细，另保目录与每 Node 的读取/观察可用性；没有持久化、第二计数、后台 writer 或当前身份目录依赖。

1. 直接以原 `client_ids` 字符串相等去重，不 trim、case-fold、按 email 重联或按当前 Client/Binding 裁剪。一个原 ID 在多个 Node 仅计一次，所属 Node 列完整可查；每份成功观察独立保 source、revision_id、core_type/core_version、observed_at、received_at、read_at，不把读取时间替代观察/接收时间。全部 ID 与实际来源均可读，不做 topN 或静默截断；显示顺序及组织由 Worker 自主择优。
2. 目录读取成功、至少一个配置 Node、本次全部 Node 详情的在线段成功，才可称成功覆盖全部已配置 Node 的最近保存观察。并集为空仅在这些全部成功空观察下显示总数 0/[]。没有配置 Node 独立显示，不以 0 冒成功观察。
3. 缺观察、旧缺在线段、段 error/value:null、HTTP/validator 错误与未完成请求不能填零。部分来源成功可显示已取得并集及明确部分覆盖/成功数与完整 Node 分母、未取得 Node 和原因；无成功来源显示不可用而不显示总数 0。即使部分成功集合为空也不称跨 Node 零。目录加载/失败不能称全体已齐或让旧目录冒本次成功完整目录。
4. 复用 NodeResources 原每卡详情 GET 和它的同次 read_at；跨卡传递/提升该次读取状态是本题普通技术选择，不新增重复 getNodeDetail、目录/身份查询、timer、poller、cache/请求平台或通用状态框架。原 Dashboard 30 秒 refreshKey 和两原局部详情重读按钮继续更新原卡与总览；A 独立重读不额外取详情。页面读取仅纯 GET，无 SSH、Task、采集、Apply/Restore/reset 或保存。
5. API 换源（含 A→B→A）、目录变化、30 秒刷新、显式重读、Node 移出/移入与卸载隔离迟到结果。当前新读开始或失败后，原成功数据不能继续冒成本次完整结果；成功覆盖及集合只来自当前对应请求。普通最小局部状态即可，不为未遇到的情况新建恢复机制。
6. 保原逐卡最近在线/资源、管理健康、代理选择/Cancel/Save/手动 Task、system/Xray/traffic 与独立 A 及其错误/时间/精度/刷新。原健康/代理与观察语义互相独立，不从本总览推 ready/代理成功/当前施限。不得删除原业务、fallback 或备用流程；如确需删除，先说明作用/原因/影响沿 Worker→PM→Supervisor 确认。

## 固定 Reference 与取舍

Worker 需自己定向实读并核指定工作字节，不改全局 safe.directory/归属；可用单命令 `git -c safe.directory=<确切仓库>` 只读核验。

- Xray `/work/xui/reference_projects/Xray-core` 26.7.28 `5ca6f4b7d4dc20a881d4330e498892697627ec0c`：完整 `app/stats/online_map.go`、`stats.go:GetAllOnlineUsers`、`app/stats/command/command.go` 对应 RPC。Count>0 返回原身份 keys；IP refcount/Count 不是连接数或自然人数。采用稳定原身份集合，不采集 IP、不将节点数量相加冒去重。
- Remnawave backend `/work/xui/reference_projects/remnawave__backend` `b22970cc88481a7e278b5767721672a18f8b2ada`：完整 `src/modules/nodes/nodes-system-cache.service.ts`、`queries/count-online-users/count-online-users.handler.ts`。它对 connected nodes 缓存数求和、缓存失败可为0，没有原身份并集；采用各来源/时间的明确分工，拒绝数量求和、活动 delta/缓存错误填0、Redis/回连。

PM 已核五个上述文件工作字节与指定 Git blob 相等，证据 `/work/xui/.local/dashboard-online-overview/pm/reference-verification.json`。旧 Reviewer 只证明旧来源与比较，不替代本题产品验收。

## 精确代码、材料与文档单写路径

Worker 只写：

- `web/src/pages/DashboardPage.tsx`、`web/src/features/dashboard/NodeResources.tsx`；可新 `web/src/features/dashboard/OnlineIdentityOverview.tsx` 及必需同题纯函数 `onlineIdentityOverview.ts`。命名必要调整由 PM 原位落本合同，不扩大功能。
- `web/src/pages/DashboardPage.test.tsx`、`web/tests/DashboardNodeResources.component.test.mjs`、必要新 `web/tests/DashboardOnlineIdentityOverview.component.test.mjs`；原 `web/tests/DashboardNodeTrafficQuota.component.test.mjs` 仅直接受影响才改。
- 新 `tools/verification/dashboard-online-overview.py`、`dashboard-online-overview.browser.mjs`、`dashboard-online-overview.example.json`。可复用旧 verification 的适用输入/函数/生产链，但不改旧已交脚本，不复制旧全矩阵。
- Worker 自有 `.local/` 与 `/work/xui/.local/dashboard-online-overview/worker/`；禁止读取 PM 秘密预选输入或写 PM 分区。

正常 npm/Go build 可生成 ignored 产物，不提交构建产物。禁止修改 API/types/validator、后端/Node/Compiler/账本/计量/Apply/身份来源、配置/调度、go.mod/package 依赖或通用 Role 规则。发现具体前提不符先给反证及最小调整，普通范围内修正归 PM。

PM 独占本合同、PM16 README 当前任务/摘要/Dashboard 与 WEB 消费段；PM09 README 在线已交/剩余 owner、两个 online task 仅后继导航/剩余边界（旧冻结/验收不改）；STATUS 当前协调及 Dashboard 能力/剩余、ARCHITECTURE Controller最近观察消费/剩余、DELIVERY_STAGES Node最近完整观察纵向链。catalog CSV+MD 只 C29-F01 的 input/output/responsibility/state_contract/test/paths/active_worker_task/debug_event；实际直接边变才同步 C02-F10/C28-F02 called_by 与 active_call_edges；active_module_map 只 PM16 outcome，ID/owner/points/owned_paths 不变。所有在同唯一产品 PR。

用户完整接管原文 `/work/xui/.local/supervisor-online-overview-20261017/user-request.txt` 无损存一次到 `docs/archive/2026-10-17_USER_CAPI_TAKEOVER.md` 并入 archive/README。当前协调原位替换旧 #2077 的手动停止限制：本轮手动切 capi 已由用户完成，接下来自动，PM 不创建 Supervisor。不改通用规则，不将已交 Statistics 写成全项目未交或把本片称整个 Dashboard 完成。

## 参数化材料、派工前独立输入与最小证明

driver 接受外部 `--input/--out/--db/--key/--profile/--binary/--node-binaries/--core-binary/--playwright-module`（必要 browser 路径/Chrome 参数），输入含 resource_tag/http_port/target_port、两 Node alias/api_port/vless_port/socks_ports/inbound_id/client_ids、全局 Client id/name/email/vless_uuid/统计身份、独立 markers。sample 使用自己的不同值。opaque NodeID 只能由正常创建回包取得，不在输入中假造。

PM 派工前已封存不同 Cedar/Larch、三个真实身份（共享一个及各 Node 独有一个）、四个 marker/独立端口、新 DB/key/输出目录与 oracle，受限 `/work/xui/.local/dashboard-online-overview/pm/{selection.json,oracle.json,controller-key.b64,preselection-hashes.json}`。selection SHA256 `870144e9d52dfd7f65c859b085da61541db5c7702af6f4078be23bce33e7a8a7`，oracle SHA256 `611e2575c1278ddfd14e2ed3d9ffe9c860662280bec10384aa1ea654d1a7f2cb`。Worker 用自己的不同 Node/Client/stat identity/认证、markers、端口及新 DB/key，不读取 PM selection；返回外部参数接口，不能只有固定 PASS 或只改 alias 就称独立。

1. 正常 Controller binary 嵌入本题 SPA、默认30秒 poll/原认证 SSH→CLI→Agent→官方 Core 26.7.28 产生至少两个真实独立 Node 身份/配对 source 的保存观察。通过原 Clients/Binding/Draft Save/Compile/显式 Push 与非 loopback 的实际 VLESS marker 持流，A 观察为共享+独有A，B 为同共享+独有B；每卡2并集3，共享身份完整来源 A+B。旧双协议/代际矩阵按已交版本复用，不为纯消费重跑。禁直接 seed/修改在线 raw 或假 RPC 替 producer。
2. 仅有一台获授权 VM，允许最短串行初始化两套真实 Node state/source 后产生各自原默认 poll 观察；不同 Node 观察无需同一时刻。准确记录 opaque NodeID、各自初始化/source/revision、实际网络/VM拓扑、持流 marker 与观察时间，不能把同 VM 的串行独立实例称两台 VM 或当前共同在线。原目标检查必须通过，不能复制 A raw 改 NodeID 冒 B。
3. 对同份保存 raw→原 HTTP→原逐卡/新总览核全部原 ID、并集/完整来源与各观察原七字段/三时间。正常页面实际30秒刷新与原显式重读更新，成功空/缺观察/失败覆盖标签、目录加载/失败/无Node及直接迟到影响通过必要公共组件证明。一个真实详情读错及同页显式恢复必须生产亲跑，不能只 route mock。
4. 同 DB/key 新正常 Controller/browser回看原身份/Node source/observed_at/received_at；read_at 是新的同卡本次读取时间。静态读取窗口完整逻辑 DB/schema 前后相等与浏览器全 GET；原默认后台 poll/Node计量写分列。可正常停源/进程取得静态读窗口，不改生产默认调度或增加审计平台。
5. Worker 提供正常构建/运行确切命令、实际输入/断言、raw/HTTP/DOM/必要截图、请求/持流与限制及资源恢复清单。必要 Dashboard/NodeResources/直接影响quota组件、TypeScript、正常 production build足够；不做全量lint/覆盖率/固定测试数量。小步提交，返回精确代码/材料 commit 与路径、实际 Reference 取舍、遗留/反证及 VM 控制权交回。

PM 先独立审完整 spec、最终 diff/provider-consumer、材料输入/断言与真实观察，再本人使用预选输入亲跑新增关键链，保存独立审计与能力 checkpoint。材料缺约定内容返原未 accepted Worker补，PM 自己一次性探针错误本人修；证据充分即收口，不追加验证平台。

## VM、保全与完成边界

VM `10.1.2.22` 从 Supervisor交PM；创建Worker后本题唯一VM写入者为Worker，Worker交完整材料/资源恢复/控制权后PM才亲验，最终PM准确交回Supervisor。受限 profile `/work/xui/.local/user-resources/node-test-vm-20261012.json`，只读取凭据，不打印/入 Git/报告；`10.1.2.3` 不操作。完整 USER_REQUIREMENTS VM任意用途授权保持，但本题原服务/文件/无关资源保全必须兑现。

PM已只读核原 Debian12、xray/xnode-agent active/enabled、固定官方Core与七个静态关键文件hash、挂载/无关PID。root盘已满，`/dev/shm`现有tmpfs约480MiB空闲、`/run`约96MiB；Worker先核实际空间与原服务/目录，最小临时空间方案自行选择，必要把原指定文件树原样临时保全并准确恢复，不删除旧证据、不新建mount/VM或改产品。原四树 `/var/log/xui /var/lib/xui /etc/xui /opt/xui`、两binary、两units与state.db停止时字节保真；恢复启动前核八文件/原树，启动后原state自然写入不冒字节冻结。证明原件给精确保全映射，本题临时运行binary/端口退出。

共享根、c002锁/ref/归档、PM17 refs、old-stack.bundle、指定旧树/`.local`、独立文档Supervisor保全；不回收全项目或恢复accepted。无获准未完成债。完整独立验收、同PR current/catalog、产品合并、Worker验收与必要资源收口完成才PM delivered并自然final；仅归档尾项准确单独登记，不阻业务。本周期不追加其他能力，由Supervisor到界正常自动交接。

剩余owner：自然人数需独立真实身份规则并沿Supervisor裁决；精确连接/每入口归属与 C22-F07 专属connection/traffic来源仍PM09/PM16，Relay仍PM11，calendar/reset轨迹及当前全局执行/applied仍PM10/相关owner。#2075/#2077已交来源与历史保持。本题Zcode none，无独立机械包，不造sidecar。

## 实际实现材料与 PM 独立验收

代码 `185da99d` 集成为 `1dc026e6`，参数化材料 `55271d4e`/`45ee3425` 集成为 `33331aaa`/`08d8817b`；实际仅 DashboardPage/NodeResources 增原同次读取回传与局部世代状态，新 OnlineIdentityOverview 直接取原字符串并集。原 provider/API/types/validator/直接边、backend/账本/采集/timer/缓存/依赖未改，无业务删除。C29-F01 仍经原 C28-F02 全Node目录和 C02-F10→C03-F04→C01-F36 安全观察，无新调用。

PM 本人已审完整适用 spec、固定 Reference、最终 diff/provider-consumer、参数化 driver/browser 的外部输入及断言，再用派工前封存 Cedar/Larch、共享及各独有身份、四不同 marker、新 DB/key 亲跑正常 embedded SPA/default poll/真实官方 Core，完整入口 exit0。根级 markers 只按原顺序映射至各 Node 输入，原选择值及 selection/oracle/key 未改；`input-adapter-audit.json`记录映射。正常 binary 用 `PATH=/usr/local/go/bin:$PATH CGO_ENABLED=0 bash web/build-production.sh`，正常 xnode/xnode-agent 分别 build 原 cmd；Go1.25、Node26.8.2/npm12.2.0，本地标准Chrome。Controller binary SHA256 `12d09645bda3e1b64e9d65910c12972d2365b8c11f2e301122f68a0daa6d4332`，官方Core26.7.28 SHA256 `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d`。

确切输入/命令/原件都在受限 `/work/xui/.local/dashboard-online-overview/pm/`：`selection.json`、`oracle.json`、`controller-key.b64`、`run-input.json`、`normal-run-command.sh` 与 `normal-run/`；正常参数化源码即本合同允许的三份新 verification。VM profile 仅运行时读既有受限入口，不打印/入 Git。不同于 Worker Maple/Spruce 的 stat/认证/marker/端口及新 DB-key，原封存hash见上节，PM没有只换 alias。

真实正常 Credential/Node/Client 创建、Binding、Draft Save/Compile/显式 Push 和 supported InitNode 建立两份独立配对 state/source；官方 Core VLESS 从本机经非loopback VM连接取得四个原 marker 并持流心跳跨保存观察，官方 RPC→CLI/Agent→原30秒poll/raw→HTTP→逐卡/总览完整 DOM 对应通过。唯一 VM10.1.2.22 串行两套独立Node初始化/source，不是两台VM或同一瞬时。正常创建回包的不同 NodeID、各 revision/采样时间如下：

| Node | NodeID | revision | Node observed_at UTC | 中心 received_at UTC | 原 ClientID |
|---|---|---|---|---|---|
| Cedar saved online PM2079 | `bb338eefc1e6cff113afe0b03249dba0` | `87fb3d8f7ec1cbe1db30e6df5b97ae03` | `2026-10-16T17:48:50.304908205Z` | `2026-10-16T17:48:50.312113749Z` | pm2079-cedar-only, pm2079-shared |
| Larch saved online PM2079 | `5def2e0ab1fc7946ea2cf5fd22a9603b` | `817a2021673a9fcb710b58f0a331b092` | `2026-10-16T17:49:50.118273202Z` | `2026-10-16T17:49:50.126446812Z` | pm2079-larch-only, pm2079-shared |

每卡2、并集3为 `pm2079-cedar-only`、`pm2079-larch-only`、`pm2079-shared`；共享ID的全部Cedar+Larch来源、原七字段和各三时间逐格与同次原 GET核对。本人已看正常 `first-real-union-initial.png`。真实首Node成功空+另一未采集只报部分覆盖；全部成功空、缺旧段/段error/null/加载/目录错/无Node及迟到由最小公共组件证明，未合成在线raw替来源。原健康/proxy/选择Cancel/Save/手动Task、资源和traffic-quota公共行为、TypeScript、正常 production build本人通过。

实际30秒每Node恰一次原详情GET、两原资源/流量重读各一次、A独立重读不取详情，59条浏览器API全GET。真实received_at读错触发原500 INTERNAL_ERROR/request_id，当前错不冒旧完整集合；准确恢复后同页显式重读回并集3，未改在线raw，fault前后完整逻辑库一致。同DB/key新正常Controller/browser保原身份/全部source和observed/received，read_at是新的同次卡读取。静态GET窗口和重开保持46schema对象、22表、76行/全部列/BLOB逐项相等；只在准备阶段正常PATCH测试Node ssh_port=1停止成功接收，原defaultpoll/Node计量及来源不匹配诊断分列，不把后台写归GET或声称正常后台静止。

原VM停服务八文件及完整树 bytes/metadata 恢复启动前逐项相等，原xray/xnode-agent active/enabled，mount及无关listener PID保持；两正常Controller退出0、本题本地HTTP/SOCKS与远端API/VLESS/target端口退出。本题唯一/dev/shm目录在精确本机 `vm-originals.tar.gz`/`vm-new-runs.tar.gz`保全后删除，精确映射见 `normal-run/vm-path-map.json`。PM随后fresh核原七静态文件/服务/端口相符，运行中state自然写不冒冻结；旧树/`.local`/c002/PM17 refs/bundle均未动。

独立结论原件为 `pm/acceptance.md`、`independent-acceptance-audit.json`、`code-provider-review.json`、`material-review.json`、`worker-final-review.json`、`pm-component-checks.json`、`resource-final-audit.json`，`normal-run`保每Node raw/http/correspondence/marker持流、各 browser requests/http/checks/DOM/截图、fault/get full-db与VM manifest/tree/资源退出。Worker完整交包为 `/work/xui/.local/dashboard-online-overview/worker/delivery.md`/`verification-summary.json`，原链结果已审，不替代PM新输入亲验；首次真实集成及PM能力checkpoint已按消息箱报告。完整成果与必要 current/catalog 同一 [产品 PR #2080](https://github.com/wcyws/xui/pull/2080)，精确 merge、Worker accepted/archive 与最终资源交回事实只取原 Issue/消息箱，不在commit预写生命周期。无未完成债；旧#2075/#2077证明按版本复用，人数/精确连接/专属来源和当前全局执行等仍原owner。
