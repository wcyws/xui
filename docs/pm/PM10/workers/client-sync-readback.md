# Client B 最近已登记同步尝试持久回看 #2168

合同 v1，2026-10-23。唯一能力 [#2168](https://github.com/wcyws/xui/issues/2168)，tracking [#1403](https://github.com/wcyws/xui/issues/1403) / [#715](https://github.com/wcyws/xui/issues/715)。Integrating `PM10-2168` 直属稳定 `SUPERVISOR`；完整高层指派为 `/work/xui/.local/supervisor-client-sync-20261023/pm-task.md`，精确上限 `pm-allowlist.json` revision1。已接受 Reviewer #2167 的 `report.md` / `sources.json` 是判断和源码定位，不是本题产品验收；原 accepted Role 不重开。

## 结果、角色与启动

正常 Clients 的实际 Client 下，普通 B 同步后刷新、换浏览器或同 DB/key 新 Controller，仍能纯读每 Client 最近一次成功登记尝试的实际资格、完整候选集合、该次逐 Node 安全结果及与本次中心资格/当前候选集合的比较。中心保存、Node 收到/执行、记录写入和本次读取分别成立；历史 same/complete 不确认当前在线或全局执行。没有获准未完成债。

PM assigned `/work/xui/.worktrees/pm10-client-sync-readback-2168`，唯一产品 branch `codex/pm10-client-sync-readback-2168`，初始 base `21b877eee5742702a125ae19feffd3d45dca81be`。PM 独占 current/catalog、集成判断、独立亲验、唯一 PR 合并及子链/资源收口。唯一正式 `WORKER-PM10-2168` 直属 PM，assigned `/work/xui/.worktrees/worker-pm10-client-sync-readback-2168`，从本合同提交 detached 返回 commits，不建第二产品 branch/PR，不使用辅助 agent。

PM 默认 `gpt-6.1-sol/max`，Worker 初始 `gpt-6.1-sol/high`：有界业务、四构造与最不确定接缝已核清，采用默认；两者 never/full、自有 root HOME/CODEX_HOME/认证，不复制他人凭据。后续升档/生命周期只取 DELIVERY；不按阶段或时长换任。

Worker 沿 assigned `docs/README.md` 唯一启动链 → USER_REQUIREMENTS → DELIVERY 完整适用正文 → 本文件作为 route。核真实身份、thread/非空 turn/model/effort/权限、自有环境、assigned clean detached/实际冻结 HEAD、允许路径与当前 GitHub/Role，首次 `report --kind status` 后自主继续。唯一 mailbox `/work/xui/tools/role-mailbox/role-mailbox`，DB `/work/xui/.local/role-mailbox/state.sqlite3`，本人 `WORKER-PM10-2168` / 上级 `PM10-2168`；通信、回执、checkpoint、异常、收口分别取 CODEX_ROLE_WORKFLOW 对应完整章节。

适用 spec 必须直读，摘要不替代正文：PRODUCT 产品定义/Controller/P0、中心保存应用、两层流量/清零、Controller/Node 恢复权威；ARCHITECTURE 总体/Controller process 的实际同库装配与来源、依赖方向；PM10 当前领域合同及 `client-eligibility-sync.md` 完整生产/wire/owner 顺序、`client-observation.md` 完整行为、`client-b-auto-cycle.md` 与 `calendar-auto-cycle.md` 完整现行行为。PM00 同库装配、PM09 Store/raw、PM16 策略/Client 观察相应 current 单元及下述 Function/API 完整适用合同一并读取。旧验收正文只按未变版本复用，不继承旧权限/资源票。

## 统一 F12 写入与顺序

1. 唯一 writer 在原公开 `EligibilitySynchronizer.SyncClientEligibility`，直接复用原 getter、C09-F07、Run/安全解析与返回；纯 `GetClientEligibility` 及全部 read-only caller 不登记。四个生产构造均显式注入该代 caller DB 的真实 recorder：controller.go 的 setter/manual/cycle 和 probePoller，production_polling.go 的 fallback 与 recovery。构造仅注入，不新建 DB/资源/后台 loop。
2. 原资格及 Binding 预读后、首条 Node 命令前登记唯一 attempt、真实时间、原调用实际使用的资格、distinct 完整候选集合；不额外重算输入。预读失败也记录当时可知值：资格尚未取得为 null，目标尚未取得为 null，确实空目标为 []。Binding 包括 disabled/空 InboundIDs，不取历史水位当目标，不按 readiness 过滤。
3. 每 Client 只存一行最近成功登记的尝试；最近按同库成功登记写的顺序定义，不按 hash、完成时间、Node 时钟或对象内存排序。登记成功时 sync/recorded_at/error 均为 null。无 last-success、全 history、outbox、重试或全局网络锁。
4. F12 返回前，用 exact client_id + attempt_id 条件保存完整原 safe result、安全 sync_error 及真实记录时刻。旧 A 登记→新 B 登记/完成→A 晚完成，保 B；B 登记但结果未存也保 B 未知，不退回 A complete。匹配零行表示已被替代，不是存储错误。A 的原 caller 仍得到 A 的真实返回。
5. attempt 只关联中心记录，不是 policy 版本，不进入 Node wire、不改变 Node 唯一 owner 的实际接收保存顺序，不承诺跨 Node 同时执行。所有网络均在 SQL 外。
6. 登记或完成 SQL 错误向 recorder 调用处保原 cause，固定安全阶段诊断单列；不静默称已持久。登记失败后仍走原 F12，旧行只称最近成功登记历史，不声称覆盖全部调用；最终写失败保已登记未知。保原 F12 返回形状、业务 error/cause、逐 Node 事实，不把记录错误混成 Node 执行失败或新增同步准入。
7. 不回滚中央保存、F11 入账、manual/cycle commit；原 Task、exact automatic plan/boundary、Node raw/history 各自保持。普通后续成功不补写旧失败/未知，新表不伪造 Task/plan/boundary。缺收据只称未知，不显示“仍运行”；重开不重放。
8. 新表前向 migration 2018 `create_client_sync_state`（派前本域及全 Controller migrations 无此编号）。不改旧 migration/runner，不加改变删除行为的 FK/cascade。整库备份自然携带；恢复仍原整轮纯 F11→cycle→F12，新代 recorder 取新 DB，不重做灾难恢复平台。

具体 SQL/Go 布局由 Worker 自主选择。优先 Repository 的窄 Begin/Finish/Get、原 exact cycle 条件写及 safe decode/association；不伪造 ClientCycle wrapper 复用。旧三参数构造的既有独立消费者/测试保留；生产四处必须显式接真实 recorder，可采用独立 recorded constructor 等最小兼容接法，不扩大旧 caller 文件。

## 纯 GET 与完整 wire

bodyless `GET /api/v1/clients/{id}/traffic/sync`，归附属 C02-F40→C23-F05。只取原 native PathValue id/request context，无新别名、query/body 或 DecodeJSON。原 common envelope/request_id/no-store；empty id400、真实 Client 缺404、缺依赖503、真实读/存储 decode/关联错误500且无 data，原 cause/writer error 保留。无记录 HTTP200，view.last_attempt=null；不回填。

data 的字段固定，不加方便别名：

| 字段 | 含义 |
|---|---|
| client_id | 精确当前真实 Client |
| center_b | 原 CenterBObservation：value / unknown_reason / read_at；value 为原 B eligible/reason/nullable expires_at，缺 policy 为 client_policy_missing 未知 |
| current_target_node_ids | 原 C09-F07 当前全部 Binding distinct NodeID，保真实 [] |
| last_attempt | null 或下列七字段对象 |
| last_attempt.attempt_id / attempted_at | 唯一中心关联与真实尝试登记时间 |
| last_attempt.eligibility | null 或原 ReceivedEligibility 五字段 client_id/policy_id/eligible/reason/expires_at，精确来自那次 F12 |
| last_attempt.target_node_ids | null、[] 或那次完整 distinct 候选集合 |
| last_attempt.sync | null 或原 ClientEligibilitySyncResult，保持原 safe typed shape、nullable received、有限 transport_error/failure_phase 与完整关联 |
| last_attempt.sync_recorded_at / sync_error | null 或真实结果写入时间 / 原 PolicySyncError{code:traffic.policy_sync_failed,message:policy synchronization failed}；存储失败不能伪写成已记录失败 |
| eligibility_comparison / targets_comparison | 各为 same/different/unknown |
| read_at | 本次读完时刻，不刷新任何历史时间 |

last_attempt 严格保上列七键。所有时间保 UTC RFC3339Nano；expiry 按精确 instant 比，null 是无到期。资格比较只比较 eligible/reason/expiry，任一未知为 unknown；目标两边已知才按集合比较，顺序不同不判变化。旧目标移除仍完整保留那次结果；新目标明确不在旧尝试。same 不比较 quota 数值、Binding.enabled/inbounds、实际配置或当前执行。getter/Binding/record 分别读，不称全局原子快照、不设 freshness gate。

## 正常 Clients 消费

独立 ClientSyncPanel 挂实际已读 identity.id。初次与显式刷新各一次 getClientSync；加载、无记录、已登记结果未知、已记录失败/partial、真实读错分列，显示原时间/资格/目标/逐 Node 安全结果和两种比较。错误不借旧成功冒本次可读，显式刷新可恢复；保父级身份/Binding/B 所有未保存输入。Client/API 含 ABA、刷新、卸载使迟到响应失效。

窄导出/直接复用 PolicyResults 中真实 NodeResult 呈现，不构造假的 SavedPolicy。原 editor receipt 的局部生命周期保持，新持久区独立。mock/unavailable 新方法真实不可用。GET 零业务写、SSH/采集/F11/F12/due/Task/Push/reset；无新 timer、缓存、自动 retry、同步按钮。

## 已先证接缝与固定复用

PM 派前使用原公开 F12 的私有 hook overlay、真实生产迁移 SQLite/资格与 Binding repository、两个独立 synchronizer/DB 连接，阻塞旧 A、B 后登记先完成、再放 A；并用真实 SQLite trigger 拒绝登记/最终写、原 transactional PolicyService 保存和同 DB 重开。`assigned .local/pm10-client-sync-2168/seam/run-01/result.json` exit0：保 B、旧 caller 得 A、完成写失败保持未知、登记失败不替换旧行且原 transport cause 保留、中心 Saved/error 语义不变、空与未知分开。source/overlay/DB/diagnostics/命令原件在同目录；这是接缝原型，未声称生产新表/GET/browser/真实 Node 已验。Worker 用正式实现的公开接缝/真实 SQLite 复证，不把原型当产品 PASS。

PM 已核 Reviewer fixed References 的 HEAD/逐文件 hash 并读相应实际方法。采用 XUI 原 F12/安全 DTO、Binding/getter、cycle exact 关联写、观察比较和真实 renderer；外部没有同拓扑可直接移植 carrier，故只补缺失有限存储/consumer，不重做同步：

- Xboard MIT `4f48e61a2cbc6db5338872b6bdb45ef954ec1256`：UniProxyController 全入口、ServerService.getAvailableUsers/processTraffic/touchNode、User.isActive/isAvailable、Server lastCheckAt/lastPushAt/status。资格、关系、上报/访问时点分开；cache/ETag 不作逐 Client 执行收据，不移商业/HTTP 拓扑。
- Remnawave backend AGPL-3.0-only `b22970cc88481a7e278b5767721672a18f8b2ada`：UsersService.updateUser→Add/Remove handler→NodesQueuesService→NodeUsersQueueProcessor→Axios request/add/delete，start-node 实际状态写段。保存/排队/远端结果分开，不移 BullMQ/Redis/事件机制。panel `79a7542f5929734a67b8bfb5c381261aff0d9584` 仅 metadata，不混 SHA。
- 3x-ui GPLv3 `2730e4d071ae7d05225d44930463fccfa89b630e`：ClientController.update→UpdateByEmail/Update→UpdateInboundClient、Node mark/clear dirty/sync-state/pending、ReconcileNode/syncOne。ClearNodeDirty 的 captured 条件更新交叉印证；直接采用 XUI 已有 exact 条件 SQL，不移毫秒 dirty ID/全 Node reconcile/retry/online gate。
- SQLite 官方 UPSERT/RETURNING：单行替换、精确条件、语句/事务完成与 RETURNING 发出分开。具体固定文件/完整读取段取 Reviewer sources.json。Worker 自己读适用源并在证据记录实际采用/必要差异，不能只写“参考过”。

## 单写路径

Worker 仅获下列 18 production + 14 validation/material 候选的实际最小子集；现 client_observation.go 无须改，可在同包直接复用已有 helper。新实际依赖先报精确路径/调用证据，PM 沿 Supervisor 窄补授权再写：

```text
internal/controller/traffic/sync_client_eligibility.go
internal/controller/traffic/client_sync.go
internal/controller/store/traffic/client_sync.go
internal/controller/store/traffic/client_cycle.go
migrations/controller/traffic/migrations.go
internal/controller/httpapi/traffic/client_sync.go
internal/controller/httpapi/router.go
internal/controller/app/controller.go
internal/controller/app/production_polling.go
web/src/api/types.ts
web/src/api/ApiClient.ts
web/src/api/restApiClient.ts
web/src/api/mockApiClient.ts
web/src/api/unavailableApiClient.ts
web/src/api/index.ts
web/src/features/traffic/ClientSyncPanel.tsx
web/src/features/traffic/PolicyResults.tsx
web/src/pages/ClientsPage.tsx
internal/controller/traffic/client_sync_test.go
internal/controller/traffic/eligibility_sync_integration_test.go
internal/controller/store/traffic/client_sync_test.go
migrations/controller/traffic/client_sync_test.go
internal/controller/httpapi/traffic/client_sync_test.go
internal/controller/httpapi/router_test.go
internal/controller/app/client_sync_integration_test.go
internal/controller/app/migrations_test.go
web/src/api/client-sync.test.ts
web/src/features/traffic/ClientSyncPanel.test.tsx
tools/client-sync-proof/README.md
tools/client-sync-proof/input.example.json
tools/client-sync-proof/run.py
tools/client-sync-proof/browser.mjs
```

Worker 可写本文件末尾“Worker 实现与证据”一节，派工后 PM 不并发改本文件；其它 docs 均 PM 单写。client_cycle.go 只允许抽取可复用 safe decode/关联单元，保原 codec/history；不修改 Node/Core、旧 ledger/reset/cycle 业务、其它 caller、依赖 manifest 或通用 Role 规则。业务/fallback 删除仍须沿链经用户确认；普通修正自主选择。每个功能验证后小步提交，必要变化及时报告，不以 setup/Ready 结束。

PM 同唯一 PR 整理 allowlist 的13文档、11准确 catalog 行/指定字段、API 和三个已登记 Reference metadata。完整 Function 单元为 C23-F12/F05、C02-F40、C29-F08、C00-F04、C02-F01、C23-F03/F08/F11、C22-F02/F04；直接 C09-F07 只读。CSV 源与 MD 镜像同文只读一次，永久 ID/owner/points/calls/edges/module map 保持；确有新实际调用边先报双方证据。唯一完整合同在本文件，README/PLAN/其它 current 只路由和说明来源/边界；修已证过期 calendar 句及旧手动协调安排，不重写 #1809/#2016/#2050 历史验收，不删除当前执行/readiness/applied 仍缺的边界。

## 材料、不同输入与最小独立验收

Worker 交实现、全部必要装配和正常生产可运行材料四文件；复用 `tools/client-b-cycle-proof/run.py` 的现有 preparation/正常 Controller/嵌入 SPA/原 F12，`tools/client-observation-proof/db.py` 的完整 schema/表/typed 值/BLOB 快照；资源部分参考已交 `tools/calendar-cycle-proof/run.py` 与 `tools/verification/core-update.py` 的私有 namespace/SSH、预算/纳管/排空，旧 helper/原件只读，不复跑旧产品。新薄入口接受外部 input/run-root/Core/browser/binary 路径；不用产品输出生成 expected，不 fixture 写 last_attempt 冒 F12。新 Go/环境入口确实必需而名单不足时先沿原链窄补，不长期留给 PM 自造。

PM 派前封存于本人 assigned `.local/pm10-client-sync-2168/pm-input-v1.json` / `pm-oracle-v1.json` / `input-seal.json`；Worker 用 input.example 中不同的 Tern 输入，PM 用独立 Lark 输入，Client/Node/UUID/B/纳秒 expiry/端口均不同。绝对运行锚点/编译产物路径可在运行时传入，不改已封业务预期；auto 首 UTC 按独立 offset 在构建后、动作前落原件。

必要最小证明：

1. 正常生产 Controller/嵌入 SPA、新 DB/key，实际 Clients 保存→原 F12→认证 SSH/CLI/UDS/Agent/官方 Core 至少一真实安全收据与一明确失联目标→纯 GET。区分中心 Saved/该次 Node 事实/记录时刻；空候选不称全体成功。
2. 原正常 F11/polling、manual Task、一个自动周期均经统一 recorder；普通后续成功不改原 Task/exact cycle 的失败/未知，raw 仍是原 snapshot 时点。四构造及恢复新代 DB 接点定向核源码和最小装配调用，不重跑完整恢复矩阵。
3. 同 DB/key 新正常 Controller PID/新 browser 读回原 attempt 与历史时间；后台真正产生新 F12 时按真实来源记录，不能误判 GET 写入。
4. 资格差异/精确纳秒 expiry，当前目标增减、disabled/空 Binding、无记录/结果未知、真实 SQL/解码/关联读错500无data及显式恢复；保存未提交编辑保持。REST/组件定向证明来源/Client ABA/卸载迟到隔离。
5. 正式 F12+真实 SQLite 独立实例 A/B 次序、B 未知不退回 A、登记/完成真实错误与原 cause 分工、旧非零库前向迁移/重开保全。SQL 顺序试验明确非真实 Node。
6. 新 GET 全部实际表/schema/列值/BLOB 前后保持；若有正常后台写，按真实 SQL/SSH 栈/时间/来源分开，不排除新表/Task/raw 凑零写。可复用既有只观察 overlay，原 provider/default scheduler 保持；正常无 overlay binary 也须重开消费。

材料保留原输入/oracle、源/二进制/helper hashes、逐命令 stdout/stderr/exit、HTTP/browser/截图、完整 DB/raw Node receipt、全部失败原件和资源退出。PM 独立审 spec/fixed diff/所有本题材料输入源码断言后换派前输入亲跑关键链。相关 Go/REST/组件/TS 和正常 build 足够，不全仓 lint/覆盖率/重复旧矩阵；缺材料返原未 accepted Worker 补齐。

## 本题新资源及 lease

唯一远端 `10.1.2.22`：新独占 `/run/xui-client-sync-2168`、`/sys/fs/cgroup/xui-client-sync-2168`，必要私有 holder/namespace/mount，候选端口35200–35239。PM 2026-10-23 首次只读基线核两路径不存在、候选监听空、正常 Agent810558/Core810606/SSH352 的 start/hash/config/DNS/保护监听；root Available0，/run现有可用42897408字节，不能拿它当新 tmpfs 容量。原件 `vm-baseline.json`。此读数不预授权未来首写，必须 fresh 再核。

预选本题 ceiling 内 memory.max=402653184（384MiB）、tmpfs=201326592（192MiB）、swap0、pids96；实际 binary/setup/动态文件 + 进程预算必须先算并证明 fit。fresh MemAvailable 至少536870912字节，所有直接 stdin/SFTP writer 和后代在第一 runtime 页写入前入 child 并核真实 charge；仅 host available/RSS 不足。预算不足在既有432/224MiB上限内由 PM 调整并 checkpoint，超上限/冲突只停对应现场上报精确差异。不要先写 boot/大文件再纳管。

Worker 候选 SSH35200/inbound35201/API35202/local echo35203/Controller35204；PM 不同35220/35221/35222/35223/35224。首次正式远端写 lease 尚未授出：Worker 先完成本地实现/材料与实际大小，给 PM 预算及将执行的精确 setup/cleanup；PM fresh 核后通过原 mailbox 明确交 Worker。Worker 报 lease 已交回、实际排空/原件接管后 PM 才运行独立现场，严禁两 writer 并发。lease 是已授权资源的串行交接，不请求用户重复批准。

不写 .3/source，不挤正常服务造空间。正常 Agent/Core/SSH/config/443/DNS、私钥ACME/counter-source/raw、原VM数据、所有旧 trees/refs/原件及耗尽旧票保持；不访问 accepted Worker 私有原件。精确结束核本题 Controller/Agent/Core/holder/端口/mount/namespace/空 child 后，只清可证归属的新临时资源；DB/raw/失败原件保在各自树，PM接管保全及解除条件明确。

## 交付与收口

首次真实生产集成用 Worker→PM checkpoint，PM 能力级亲验用 PM→Supervisor checkpoint；都不增审批。Worker 交 fixed commit、完整材料/运行结果/失败与未测限制后 delivered 并自然 final。PM 继续独立亲验、授权文档同 PR、fixed-head review/合并、Issue关闭/远端head确认、唯一 Worker accept/archive 与精确资源收口。整项能力全部完成才 PM delivered→稳定 Supervisor 验收；普通 status、setup 或 PR Ready 不作完成。真实范围/关键业务或删除待决沿原链，独立本地工作继续。

## Worker 实现与证据

本地实现 `89da8780`：原公开 F12 在原预读后登记一次，命名返回值的有限收尾按 exact Client/attempt 完成；每 Client 单行 2018 carrier。四处生产构造显式注入本代同库 Repository，旧三参数独立 caller 保持。原 safe cycle decoder 仅抽出 receipt/Node-Client-content 关联单元，原周期 codec/history 不变。附属纯 GET、REST guard、独立 ClientSyncPanel 挂正常 identity，直接导出/复用 PolicyResults.NodeResult，无伪 Saved wrapper。

本次直接复用原资格 getter/C09-F07/原 F12 Run 与安全解析、观察的资格比较/精确 expiry、cycle 条件 SQL 与安全 decoder、正常 renderer。固定 Reference 实际 HEAD/逐文件 hash 与 Reviewer sources 完全匹配，原件 `.local/client-sync-worker-2168/reference-verification.json`：Xboard MIT `4f48e61a2cbc6db5338872b6bdb45ef954ec1256` 的 UniProxyController user/push/status、ServerService getAvailableUsers/processTraffic/touchNode、User isActive/isAvailable、Server lastCheckAt/lastPushAt/status；Remnawave backend AGPL-3.0-only `b22970cc88481a7e278b5767721672a18f8b2ada` 的 updateUser→Add/Remove handler→enqueue→node-users processor→Axios request/add/delete 及 start-node 结果状态段；3x-ui GPLv3 `2730e4d071ae7d05225d44930463fccfa89b630e` 的 update→UpdateByEmail/Update→UpdateInboundClient 完整方法、Node dirty/sync-state/pending、ReconcileNode/syncOne。外部无同拓扑有限逐 Client carrier 可直接移植，采用保存/通信/远端结果分工与 captured 条件更新比较，未复制外部代码；不移 cache/商业资格/在线 gate/BullMQ/Redis/dirty-retry。SQLite 官方 UPSERT/RETURNING 核到语句完成与结果发出/事务提交分开，本实现用 Exec 完成而非把 RETURNING 行当 commit。

本地定向验证：正式 SQLite 两独立连接/F12 的 A晚完成/B complete与unknown、真实登记/完成 trigger失败及原 transport cause/诊断分工、原 Saved保留与 recovery本代同库、null/[]、纳秒 expiry/完整旧目标、存储严格解码/关联/重开、旧非零库2018前向迁移、HTTP500无data/明确恢复、GET query_only、REST与组件Client/API ABA/卸载、原PolicyEntry组件/TypeScript/normal Web及嵌入正常 Controller build 均已通过。全部命令/退出与 stdout/stderr 在 `.local/client-sync-worker-2168/validation/`、`assets/`。开发中 ApiError 测试字段错误、异步 act 等待方式错误、首次缺 tsc/paramiko已修复；失败原件/环境安装记录保留，未混作产品成功。router原基线78断言按 PM 指令窄修为本题92，迁移精确list/table仅加2018/本表。

可运行材料四文件在 `tools/client-sync-proof/`：原 preparation/正常 binary 与完整 schema-typed-row-BLOB snapshot直接复用，资源只用新 child/私有 mount；所有 direct writer 先入 child、核 membership/charge 后首写，private SSH后代继承。独立 Tern input/oracle/binary/source hashes、实际文件/过程预算及完整 setup/cleanup源码在本树 `.local/client-sync-worker-2168/budget-*`。本地预算：setup文件峰值122918158 bytes、动态16MiB、过程估算144MiB，合计273913102 bytes，选384MiB memory/192MiB tmpfs/swap0/pids96；真实现场须 fresh MemAvailable至少536870912 bytes并测实际charge/峰值。

后续自查提交 `df14c50d` 仅拒绝未知资格/已知候选及结果phase的存储关联矛盾，并禁止 runner 自动生成 helper 目录 bytecode；对应 Go/REST/TS 已过，正常/observed binaries均从此产品重建。最新预算/source/binary hash和完整将运行 setup/cleanup 为 `budget-04`。只读 `preflight-01` exit0：MemAvailable596357120 bytes、rootAvailable0、正常Agent810558/Core810606/SSH352及实际Core cmdline的5323-byte配置hash均符合冻结基线。

`local-normal-smoke-01` 已实跑正常无overlay executable、新DB/key的正常HTTP保存→原F12真实空目标登记→纯GET→同DB/key新正常PID回读，全部27实际表/schema/typed值/BLOB前后零差量。新Chrome实际嵌入SPA选择该Client、读取/显式刷新持久区并保未保存身份/B输入通过，PNG/DOM/HTTP原件及正常PID退出0保在同目录；该本地证明明确无Node/SSH，不冒远端成功。

PM以 `pm10-2168-worker-lease-01` 授出串行现场后，`run-01` 完成首写fresh gate、child先纳管/真实charge、隔离初始化和原正常Push，但Chrome因长TMPDIR的Unix socket路径过长启动失败，未报B现场PASS。全部失败、DB、HTTP/命令和远端独有动态原件已保全为该run的private-originals.tar.gz/retained-manifest.json/retained-originals；正常Controller退出0、精确holder1283110释放、空child/root删除，正常Agent/Core/SSH和actual Core配置前后相同。foundation峰值134713344、退出前峰值143302656 bytes，oom/max均0。工具报告2287已明确交回lease-01，其后无远端写。

材料修正 `09603c99` 使用本进程dirfd短 `/proc/<pid>/fd/<fd>` 指向assigned本run browser-tmp；真实Chrome启动/页面/退出通过，并以原DB只读复制、全部Node endpoint改loopback:1的本地fixture亲跑完整production browser read/refresh和三个原编辑保留通过（browser-local-fixture-01）。此材料验证不冒Node产品证据。首写preflight另显式断言memory/pids controllers。当前剩余仅PM fresh交下一lease后跑新现场、原件保全/精确退出与交回，再完成最终交付；无delivered/accepted声明。

`run-02` 在 lease02 下首次真实贯通正常嵌入SPA保存Tern B→原F12→认证SSH/CLI/UDS/Agent/官方Core的complete安全收据及失联目标→GET，原件为production-checkpoint.json（checkpoint2296，非验收）。真实最终SQL trigger失败后新attempt保持unknown、manual失败Task及一个自动失败cycle亦已保全；随后default polling F12断言失败，exit1，未继续纯GET/重开/读错依赖。实际轮询已执行三次但无流量，真实snapshot Clients为空；原链无Client便无F12，属于材料缺流量。全部失败/DB/raw及独有动态原件逐hash保全，正常Controller退出0、精确holder1285316/空child/root释放，正常服务及actual Core配置保持；peak180649984/max及oom0。2297已明确交回lease02，其后无VM写。

本轮材料补实际child内受控4096字节HTTP source与原VLESS probe，保持正常30秒轮询；过程估算160MiB，原setup字节不变。另用正常DELETE解除失联Binding后普通同步成功，核旧失败Task/cycle保持，再变更当前候选作读取比较；停本题Agent/Core后等原poll完成health失效再作全表快照，真实后台来源仍独立保留。GET观察断言要求非空实际来源栈，避免空集通过。复建原件provenance-lease02证明normal/observed/Node/Agent与当前源码逐hash相同，prepare driver共享包变动后已重建且字节不变，run02使用这五个fresh文件；Go1.25只识别.git目录而跳过worktree文件，故内嵌vcs标记是父仓库base，不能作为Worker源码版本。af12526f已补observed binary实际hash入manifest。当前生产代码仍df14等价；未完成部分继续待PM下一明确lease。
