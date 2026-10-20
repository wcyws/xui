# Dashboard 每 Node 最近采集在线 Client 身份 — #2075

当前后继：[#2077每Node在线身份接收历史](node-online-history.md)已复用本题完整raw/原安全投影供正常Statistics回看原ClientID/数量/三时间与真实续页、同库重开；[#2079跨Node最近保存身份总览](../../PM16/workers/dashboard-online-overview.md)已由integrating PM16在Dashboard原各卡同份GET直接取原ID并集与全部来源/时间/覆盖，PM独立正常生产亲验取该唯一任务。以下#2075原冻结/验收事实保持原版本，其不做历史/跨Node只界定原片；当前安排取STATUS，自然人数/精确连接及专属来源仍原owner。

## 唯一结果与责任

合同 v1.1（仅补原Agent snapshot既有测试的直接受影响键断言路径，行为/结果不变），源基线 `a07c98eaf6663f352b13680a4234849e33e75388`。Integrating `PM09-2075`，直属 `SUPERVISOR`；唯一 [#2075](https://github.com/wcyws/xui/issues/2075)，领域 [#805](https://github.com/wcyws/xui/issues/805)，持续 [#1403](https://github.com/wcyws/xui/issues/1403#issuecomment-6215993197)。本轮完整授权为 `/work/xui/.local/supervisor-online-observation-20261016/assignment.md`；只读来源判断为同目录 `reviewer/findings.md`，不是实现或验收。所有 `.local` 和 Reference 入口以 `/work/xui` 为根。

正常 Dashboard 每 Node 显示固定官方 Xray 最近一次采集、按同次实际运行来源精确映射的 GlobalClientID 去重列表及数量，保留 Node `observed_at`、中心 `received_at`、本次 `read_at`。名称为“最近采集在线 Client 身份”。这是 Core 跟踪的身份观察；不代表自然人数、设备/IP/连接数、业务成功或现在在线，不跨 Node 求和称人数。

一个正式 Worker 完成本结果的代码、生产接线与参数化可运行材料。PM 负责冻结合同、跨域 current/catalog、本人独立生产亲验、唯一产品 PR 合并、Worker 验收归档及必要资源收口；完整目标全部完成才 delivered，无获准未完成债。永久 owner 不变。已交 #2074 等不重做，不恢复或联系 accepted Reviewer/其它 Role，禁止辅助 agent。

PM 文档追加授权：原链指令 `sup2075-user-next-cycle-manual-capi-20261016` 仅追加 `docs/archive/2026-10-16_USER_NEXT_CAPI_HANDOFF.md`、`docs/archive/README.md` 的原文入口及 `docs/core/STATUS.md` 当前协调段，随原 PR #2076 集成。完整原文见[唯一入口](../../../archive/2026-10-16_USER_NEXT_CAPI_HANDOFF.md)；不改本产品、Worker 或通用交付规则，不现在迁移账号。

PM assigned `/work/xui/.worktrees/pm09-node-online-observation-2075`，唯一分支 `codex/pm09-node-online-observation-2075`。Worker assigned `/work/xui/.worktrees/worker-pm09-node-online-observation-2075`，从本合同冻结提交 detached 启动，返回提交供 PM 集成，不另建 Issue/分支/PR。本人 `WORKER-PM09-2075`，parent `PM09-2075`，共享消息箱 `/work/xui/.local/role-mailbox/state.sqlite3`。所有创建、通信、验收与归档只用 `/work/xui/tools/role-mailbox/role-mailbox`；按 [WORKFLOW 通信](../../../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑)首次核验后 status、首次真实集成 checkpoint、完整结果 delivered 后自然 final；checkpoint 非审批。

PM 初始 `gpt-6.1-sol/max`：来源/范围已核，为有界跨域集成。Worker 初始 `gpt-6.1-sol/high`：产品/来源已冻结，普通实现和关键 seam 证明在同一结果内，先用 current 默认；必要升档只在原 thread 自然新 turn，沿 [DELIVERY](../../../core/DELIVERY.md#role-模型与-session-生命周期)。root 自有环境、never/full；实际启动 thread/非空 turn/config/持久列表证据保存原 Issue/消息箱与本题 local，不预写 materialized。

## 直接读取的规范与来源

唯一启动 [docs/README](../../../README.md) → USER_REQUIREMENTS/完整适用 DELIVERY → 本合同。直接完整读 PRODUCT 的产品定义、Controller运行、高级身份、中心保存与应用、两层流量、清零、Core扩展、Agent配置及 Dashboard readiness；ARCHITECTURE 的总体框架、Controller最近观察链、配置单生成路径/连续 owner/运行确认、依赖方向。CONFIG_FIELDS §9.1 两协议身份；不能以本合同、Reviewer或既有代码替代 spec。

按 [catalog导航](../../../catalog/README.md)读完整适用 CSV 与同文 MD：C17-F05/F07、N04-F06、N01-F01、N10-F06/F07、N02-F08、C22-F03、C03-F04/C02-F10、C29-F01；直接依赖 C17-F02/F01/F06、C01-F35/F36、C22-F02/F04 按实际链读取。原 [F05](../../PM06/workers/C17-F05.md)、[F07](../../PM06/workers/c17-f07-raw-patch.md)、[Stats provider](../../PM08/workers/n04-f06-query-stats.md)、PM08 README 当前来源/实际 loaded binding、PM09 README F06/F07/wire/parser 与[最近详情](node-latest-details.md)合同、[Dashboard资源](../../PM16/workers/dashboard-node-resources.md)冻结行为直接适用；旧验收只按其版本复用，不继承旧派工/全矩阵。

实际代码起点：compiler `policy_stats.go/apply_raw_patch.go`；Xray `stats.go/loaded_core.go/get_xray_boot_id_provider.go`；Agent `run.go/traffic_runtime.go/runtime_confirmation.go`；deploy `current_bundle_source.go` 与 `xrayconfig/runtime_source.go`；metrics `node_snapshot.go/get_node_snapshot.go`；snapshot handler；Controller parser/saved_observation/observation_view/poll_node_snapshot；原 Node detail GET/root 与 Web `NodeResources`/REST validator。原 poller、writer、HTTP router/root/CLI 只读复用，不能据规划边冒真实调用。

Reference 必须自己实读适用函数，核固定 checkout/blob：

- `/work/xui/reference_projects/Xray-core`，26.7.28 `5ca6f4b7d4dc20a881d4330e498892697627ec0c`：`infra/conf/policy.go`、`app/dispatcher/default.go` getLink/WrapLink/trackOnlineIP、`app/stats/online_map.go`、`stats.go:GetAllOnlineUsers`、`app/stats/command/command.go` 对应 RPC；必要两协议 dispatch 按 Reviewer §4 定向读。它是最高来源。完整 key 为 `user>>>EMAIL>>>online`；GetAllOnlineUsers 只返 Count>0 keys；GetStatsOnline 为去重来源 IP 数，不能当连接数。
- `/work/xui/reference_projects/MHSanaei__3x-ui`，`2730e4d071ae7d05225d44930463fccfa89b630e`：`internal/xray/api.go:GetOnlineUsers`、`internal/web/service/xray.go:ensureStatsPolicy/GetOnlineUsers`、需要时 traffic job/process capability。采用实际 flag、进程能力、单次 RPC；拒绝强写 patch、delta/grace/fallback/IP 控制或额外平台。
- `/work/xui/reference_projects/remnawave__backend`，`b22970cc88481a7e278b5767721672a18f8b2ada`：`src/queue/_nodes/processors/record-user-usage.processor.ts`、nodes CountOnlineUsers handler/NodesSystemCacheService。panel 固定 `79a7542f5929734a67b8bfb5c381261aff0d9584` 为文档仓库；其 online 是活动/缓存与跨 Node 求和，不能照称精确连接或自然人。采用原身份/来源/时间分列，拒绝 Reset delta、失败写零、Redis/回连。

## 冻结行为与数据流

1. 新 `CompilePolicyStats` 在 level0 两 traffic flag 外开启 `statsUserOnline=true`。`ApplyRawPatch` 在最终实际 managed user 所属各 level（absent为0，原uint32语义）核 online=true，连同原两方向 flag 使用原字段错误，false/null/删除/未启用不静默修复。原 API/identity/advanced/patch presence 合同保持。旧 revision/Bundle 不改写，不自动 Push；用户显式新 Compile/Push 后获得新能力。
2. `StatsProvider` 增附属只读 `GetAllOnlineUsers(ctx) ([]string,error)`，复用现私有官方 command client、caller canonical endpoint，不改 QueryStats/reset/protobuf/依赖。合法成功空为非nil []，真实 dial/RPC/Unimplemented 保 cause，无 retry/fallback。
3. **最先证明 Agent seam。** 观察请求进入原唯一 owner，与 Apply/tick 串行。只读核 canonical `core.api_address`、实际 loaded binary/config、运行固定版本、该代有效配置实际 managed levels online capability及同次身份 source，RPC前后核同代。`ReadTrafficRuntimeBundle` 仅配对来源，不独立证明当前代；持久 running 行、PID/文件或成功空不足。可复用 owner 已亲历安装产生的 boot/file/source 证据，具体最小方法由 Worker 实查选择；不得以 `RuntimeConfirmation.Confirmed`、`window.confirmable`、配额 complete/允许或计量成功作为在线定义，不直接复用带此 gate 的 `checkWindow`。来源缺证据时独立 unavailable，不“修复”运行状态。读取绝不调用 reconcile/CollectTraffic/Apply/Restore/F05、不改变 window/blocked。新 online flag 不加入全局 MatchRuntimeSource 旧流量 gate，不拒绝/重建旧合法配置。首次 seam 反证立即回 PM，普通可行修正继续，不在未经证明的代际假设上堆后续代码。
4. 完整返回 key 按同次 source 的 `ClientIdentities` 精确映射 ClientID；同Client跨入站/协议/多连接仅一身份。不得从中心当前 Binding/Draft、display email、流量行或字符串前缀重建归属。未知非空 key 使该次在线段 unavailable，不能静默丢后声称完整；Relay 内部身份不能猜为 GlobalClient。不采集/公开 IP。
5. metrics 增独立可缺 `XrayOnline` collector/section，wire 名 `xray_online`，仍在 `snapshot.xui/v1`。成功 value 至少含 `node_id/source/revision_id/core_type/core_version/observed_at/client_ids`；source 固定为 Xray online RPC，`client_ids` 为排序、去重、非nil数组，UI 数量取其长度；没有第二计数账本。内部保 cause，IPC/API只安全有限原因码，不公开 boot、file、endpoint、认证或原RPC key。Go布局可最小调整，原五段、health、confirmation、cycle含义保持。
6. 同代/实际启用/身份映射已核且 RPC 成功的空才 0/[]。旧Agent缺段、未启用、unsupported/Unimplemented、缺来源、跨代、真实读取错各为独立 unavailable；新段格式错按已有可缺扩展方式只隔离本段。可消费成功 NodeID 按原完整观察目标检查关联真实 transport target；不弱化原完整raw校验。其他观察、Apply/计量不因在线不可用失败。
7. F06组合→F07原样返回→原snapshot handler/registry/UDS/CLI→默认30秒共享SSH polling/parser→同库完整latest/raw→原 C03-F04/C02-F10安全GET→Dashboard 原 NodeResources **同份GET**。完整历史raw自然保段，不加endpoint、表、迁移、账本、poller/timer/SSH pool或Statistics在线历史产品。GET不触发SSH、业务写、Task、保存或采集；原后台计量/poll写另列。
8. NodeResources显示“最近采集在线 Client 身份”、原ClientID列表/身份数、原Node观察时刻及中心接收/读取时刻；未知/失败不能填0。旧记录是历史观察，时间不改写，不造freshness状态机。保原source/Node/刷新（含ABA）/unmount迟到隔离、显式重读和其它独立观察/健康/流量。一个Node失败不遮其它Node。

## 精确单写路径

Worker 仅写以下代码与最小测试，生产路径一个writer；PM 在自己的树写所有docs/catalog。新增同结果文件若确需普通命名调整先报 PM 原位明确，不授权整目录。

- `internal/xraymodel/compiler/policy_stats.go`、`apply_raw_patch.go`，直接受影响既有 `policy_stats_test.go/apply_raw_patch_test.go/apply_raw_patch_integration_test.go`（实际存在者）。
- 新 `internal/node/xray/online_stats.go`、`online_stats_test.go`。
- 新 `internal/node/agent/online_observation.go`、`online_observation_test.go`，`traffic_runtime.go/run.go`，必要本题 `online_observation_integration_test.go`；另 `internal/node/agent/run_test.go` 仅更新既有 snapshot 键断言9→10及加入xray_online的三字段形态检查，保原来源/行为测试。原写流程算法不改。
- 新 `internal/node/metrics/online_observation.go`、`online_observation_test.go`，`node_snapshot.go/node_snapshot_test.go`；`get_node_snapshot.go` 原透传优先复用，确需小接线限本段。
- `internal/node/ipc/telemetry/snapshot_handler.go/snapshot_handler_test.go`。
- `internal/controller/telemetry/parse_node_snapshot.go/observation_view.go/saved_observation.go`，本题 `online_observation_test.go`（可包含 parser/target/safe projection），直接受影响既有 parser/view测试。
- `internal/controller/nodes/get.go`、`internal/controller/app/node_detail_integration_test.go`。
- `web/src/api/types.ts/restApiClient.ts/node-detail.test.ts`、`web/src/features/dashboard/NodeResources.tsx`、`web/tests/DashboardNodeResources.component.test.mjs`。
- 必需 `tools/verification/node-online-observation.py`、`node-online-observation.browser.mjs`、`node-online-observation.example.json`。Worker自有 `.local/` 与 `/work/xui/.local/node-online-observation/worker/` 写运行输入/材料/终包；不能写 PM 分区或读取 PM 独立秘密输入。

禁止改 migrations/第二DB、ledger/counter/资格/reset/Apply/F05算法、全局source gate、Agent配置源、共享Bundle schema、Relay生产、其它页面或旧保全资源。无业务删除授权；fallback/备用流程删除按原链说明作用/原因/影响并请示，不能用重构绕过。

PM 唯一文档落点为本合同与PM09 README；同产品PR同步 assignment 明确的 PM06 F05/F07及README、PM01/02/08/16 README、PM16 WEB、STATUS/ARCHITECTURE/DELIVERY_STAGES/API_COMMANDS。本题catalog只改 assignment所列 Function/字段、真实直接边及PM01/02/06/08/09/16 outcome；CSV与MD同文、真实caller双向与edges核对，ID/数量/points/永久owner/owned_paths保持。旧无关catalog详略不顺手清理。Worker以终包给实际字段/路径/直接边建议；PM负责最终文档判断。

## 随交材料与最小充分证明

交参数化 driver、样例、确切正常命令与材料目录，接受外部 Node alias、两Client完整身份/凭据、入站/端口、业务markers、全新DB/key与输出目录；不得硬编码 Worker 断言使 PM 换输入失效。正常 Controller **嵌入SPA**、默认后台polling，Clients/Binding/Draft Save/Compile/显式Push；实际 opaque NodeID从正常创建回包取得。不得 seed online/raw/中央表或用fixture在线列表替真实来源。

1. 外部VM固定官方Core，C1两条同非loopback源真实VLESS代理业务流（同时跨两个入站），C2真实HY2代理业务流；真实目标收到三条独立marker并持流到默认poll及正常Dashboard消费。两C1连接/跨入站只计一个，初始恰C1/C2两个身份。
2. 同canonical endpoint官方 `xray api statsgetallonlineusers` 完整keys→snapshot CLI stdout→中央完整raw→安全HTTP→DOM精确ID/时间对应。官方 `statsonline -email <稳定identity>` 仅旁证两条同IP流仍1；关一条C1仍有C1，关完C1只C2，全部结束后可信成功0/[]。保存实际marker收取/流生命周期/命令与观察，不以PASS代证据。
3. 官方Core旧配置未启用时成功空仍 unavailable；新Compile/显式Push启用后空才0。一次真实Core/RPC不可用仅在线段失败；Core新代不继承旧在线，真实流量恢复后才出现。旧Agent缺段/Unimplemented最小技术检查，无旧部署矩阵。不重跑已交Core/配额/2074矩阵。以实际状态/read trace证明读取没触发恢复/改变A-B/Apply，区分后台原写入。
4. 同DB/key新正常Controller/browser回看原记录/观察和接收时间；一个真实存储读取失败及显式恢复。保现source/Node/ABA/刷新/unmount隔离的必要组件证据。读取窗口仅GET、无新Task/显式SSH/业务写；原后台poll/计量单列，必要时以暂停外部业务源/正常停启进程做静态读回，不改生产调度默认值。
5. 必要公共Go seam、REST validator、组件、TypeScript与正常build足够。行为测试应证明用户结果/真实provider consumer，不增加call-count/私有helper矩阵、全量lint/coverage或新验证平台。小步提交，验证完成的功能及时提交；终包列固定commit、实际路径、命令/结果、Reference取舍、限制/反证、资源/恢复清单。

PM派工前已独立选择 Juniper 输入、两稳定Client与真实凭据/markers、oracle及新DB/key入口，受限保存 `/work/xui/.local/node-online-observation/pm/{selection.json,oracle.json,controller-key.b64,preselection-hashes.json}`；selection SHA256 `29f5e579294fd9fd3ef3aa73bf79d2c89908aa4dfc564142bcc2d64306d63306`，oracle SHA256 `eb81dc1b7eb5fee6ef16b6cac8818df188a13a3c94f435f85742a3998c2b1527`。Worker选择不同 alias、ClientID/stat identities、凭据/markers/端口与DB/key，只交参数接口，不读取PM selection。PM先审实际输入/断言/观察与spec、diff/生产provider-consumer，再本人使用预选输入亲跑；缺约定材料返原未accepted Worker补，PM自身探针错误本人修。

## VM与结束边界

VM `10.1.2.22` 本题独占控制权已由Supervisor交PM。本合同启动正式Worker后，VM唯一写入者为Worker；PM明确收到完整材料及VM控制权交回后才亲验。使用current授权/既有受限profile，不输出秘密；先核原服务/端口/挂载/文件，保原资源/字节，收尾列精确变动与旧状态。Docker本题无必要，不使用。共享根、refs/bundles/lock及旧 `.local` 永不回收，不打包完整项目。

PM能力冻结与本人集成证据沿原report；重要事项按原消息ID处理，未阻塞继续。完整亲验、current/catalog同PR、合并、Worker验收归档及资源收口全部完成后本任自然结束，不追加其它P0。跨Node在线去重/在线历史仍PM09/PM16后继；自然人数缺独立身份规则，精确连接/每入口归属缺producer、C22-F07连接/traffic历史、Relay PM11、PM10 calendar/reset轨迹与当前全局执行保原owner。Zcode none，无已冻结且划算独立机械包，不制造sidecar。

## 实现与 PM 独立生产验收

Worker 固定代码/材料 `f4de80ff3dec026fd68ba4551a318afac3ce275b` 已由 PM 审查并集成至 `f992fbbd60402e4cadfcb5a3c00c340e0ce6e8ac`；29 个代码/材料文件逐字节一致，后续仅文档集成。实际只读入口 `trafficRuntime.CollectXrayOnline` 经原 owner 的 `onlineCalls` 到 `observeOnline`，附属 `StatsProvider.GetAllOnlineUsers`；`ParseNodeSnapshot`、`observationTargetMatches` 和 `NewSavedObservationViewReader` 承接完整保存/安全详情，NodeResources 消费原同份 GET。完整七字段、有限安全错误及原 snapshot/HTTP 形式见 [API 合同](../../../catalog/API_COMMANDS.md#公共-wire-字段)。

参数化入口为 [driver](../../../../tools/verification/node-online-observation.py)、[正常浏览器检查](../../../../tools/verification/node-online-observation.browser.mjs)、[外部输入样例](../../../../tools/verification/node-online-observation.example.json)。确切构建/运行命令、环境准备与失败史在 `/work/xui/.local/node-online-observation/worker/delivery.md`。运行使用正常嵌入 SPA、原默认30秒中心 poll、官方 Core 26.7.28/5ca6f4b；supported `xnode init` 和已有官方 Core 是环境准备，不宣称重验 Bootstrap 下载。

PM 本人使用派工前封存的不同 Juniper 输入、全新 DB 与预选 key 正常执行，退出0；真实 Node 创建回包为 `2cbeff13711b8925453e8c13420038e3`。C1=`pm2075-juniper-c1` 跨两入站的两条同源 VLESS 流，C2=`pm2075-juniper-c2` 为 HY2；初始、重启前、重启后三个三流并存阶段，各流均覆盖保存样本的观察时刻且有 heartbeat，目标共收到三阶段9个不同 marker。官方 C1 `statsonline` 为1，身份数取列表长度。以下均为2026-10-16 UTC，CLI/snapshot为邻近观察，表中时间属于实际保存的同份 raw/HTTP/DOM：

| 业务阶段 | 身份列表 | Node observed_at | 中心 received_at |
|---|---|---|---|
| 三条流 | C1、C2 | 14:22:54.024617477 | 14:22:54.029740401 |
| 关一条C1 | C1、C2 | 14:23:23.971473668 | 14:23:23.97721827 |
| 关完C1 | C2 | 14:23:53.978253783 | 14:23:53.982052315 |
| 全部关闭 | [] | 14:24:23.974062995 | 14:24:23.978730469 |

旧 flag 的官方成功空在新 Controller/正常 Dashboard 为 `not_enabled`；显式新 Compile/Push 后空才0。真实 Core 不可用经默认 poll 保存 `generation_changed`，system/traffic 仍独立成功，恢复后显式 Push。仍有C1/C2活流时重启，官方新代在 owner 启动前先空；新代可信空于14:25:53保存，新真实流于14:26:23恢复两身份，14:26:53最终成功空。同 DB/key 新 Controller/browser 保原 raw/观察和接收时间，原30秒GET只推进 read_at；真实无效存储 received_at 触发原读取解析 HTTP500/正常失败界面，恢复原时间后同页显式重读成功。57条浏览器请求全为GET，静态读取窗口完整逻辑DB/schema逐项相同；原后台计量/poll另列，不把其写入归因于GET。

PM 原件为 `/work/xui/.local/node-online-observation/pm/independent-run/`，各成功阶段 `*-official-online.json`、`*-snapshot.json`、`*-stored-raw.json`、`*-http.json`、`*-browser-detail.json`、`*-correspondence.json` 及DOM/截图保全；独立 oracle 比对、原时间/raw SHA、实际持流和完整DB检查见同级 `../independent-audit.json`。Worker原件为共享 `worker/run7/`，PM审计为 `pm/worker-material-audit.json`。PM 固定官方Core/SQLite/RunAgent/UDS公共owner目标与直接受影响RunAgent检查通过（13.412s），证明未知身份整段失败、外部换代拒绝、真实配额报告失败/blocked后仍可只读可信空且无服务/SQLite变化；相关compiler、parser/guard/安全投影、同库详情、REST/组件、TS与正常生产构建通过，日志在PM分区。不宣称全仓或旧Core/Quota矩阵通过。

VM 原目录、两binary、两unit已恢复；停止后与还原启动前的8个关键文件hash完全一致，原服务active、其它既有PID/端口及挂载保持，本题远端/本地端口已释放。精确资源入口见 `pm/resource-closeout.json`；旧资源和共享证据保全，无Docker。合并、Worker验收归档与最终控制权交回取原Issue/消息箱，不能从本段亲验推定其生命周期已完成。

## #2143 Relay 直接兼容

只排除同代可信 service map 精确匹配的官方 Core GetAllOnlineUsers key；普通用户仍准确映射 ClientID，其它未知 key 保 identity_unknown/unavailable。不得按 relay 前缀/UUID 忽略未知项，不把本段成功代替配额/确认或现在在线保证。 该直接接缝的实现及验收状态只取 [唯一 Relay 任务](../../PM11/workers/normal-reality-relay.md)；本次同步不改旧验收证据或扩大旧证明边界。
