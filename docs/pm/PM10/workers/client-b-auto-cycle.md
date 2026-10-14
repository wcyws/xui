# Client B 显式 fixed 中央自动周期 — #2050

合同 v1，2026-10-15。唯一产品 [#2050](https://github.com/wcyws/xui/issues/2050)，PM tracking [#715](https://github.com/wcyws/xui/issues/715)，直属主线 [#1403](https://github.com/wcyws/xui/issues/1403)。唯一指派为 `/work/xui/.local/supervisor-client-b-cycle-20261015/assignment.md`；完整 Issue 与 accepted Reviewer 判断已由 PM 本人读取。本文件是唯一完整实施合同，具体提交与 PR 在发布回执中绑定。

## 角色、版本与交付结果

- integrating PM `PM10-2050`，直属 `SUPERVISOR` thread `01a13b6e-673c-7043-927f-05c8e6b141f5`；本人 thread `01a13c30-8945-7d82-9356-9ebff27a12f8`，首 turn `01a13c30-8a40-7340-ae24-16fae25df672`，capi 自有 `HOME=/home/capi`、`CODEX_HOME=/home/capi/.codex`，实际 `gpt-6.1-sol/max`、never/full。启动原件为 `/work/xui/.local/pm10-client-b-auto-cycle-2050/startup.json`，已本人 status 并继续。
- PM assigned `/work/xui/.worktrees/pm10-client-b-auto-cycle`，唯一产品 branch `codex/pm10-client-b-auto-cycle`，起点 `6e1ba9a47d36e036fd027b9069c41c8e9ff2963a`。PM 提交/发布完整合同后开唯一 PR，再从该实际 freeze commit 创建唯一 detached Worker 树；Worker 不创建产品 branch/PR。
- 唯一正式 Worker `WORKER-PM10-2050`，直属 `PM10-2050`，assigned `/work/xui/.worktrees/worker-pm10-client-b-auto-cycle-2050`。初始 `gpt-6.1-sol/high`、never/full：时间、身份、事务、F12、共享 SSH 与页面已有成熟 provider，目前无升档实证。允许升档由 PM 按 DELIVERY 在原未完会话下一 turn 配置，不并发补会话、不恢复 accepted Role。
- Worker 按 [唯一启动链](../../../README.md) 完整 USER_REQUIREMENTS/DELIVERY → Worker route → 本 task 与 PM10 当前合同，定向读下述产品/直接 provider/consumer、CODEX_ROLE_WORKFLOW/GITHUB。核本人真实 thread/非空 turn/config/持久列表、自有环境/认证、assigned detached HEAD 和 freeze 版本；先写本题 `worker/startup.json` 并本人 report status，回执实际取得的路径/commit。凭据不输出。
- 完整结果是：正常 Clients 明确 fixed 首 UTC/秒间隔 → 同 DB 持久计划 → 正常 Controller 独立中央检查 → 准确 B cycle/进度/未确认结果同事务 → 事务外原 F12/SSH/CLI/UDS/Agent/官方 Core → 本次安全结果与正常 UI、同 DB/key 新进程/browser 读回。产品、current/catalog 同一个 PR；PM 本人独立亲验、合并、Worker/必要资源收口后才能 delivered。

## 显式 B 计划与编辑

原 `GET/PATCH /api/v1/clients/{id}/traffic-policy` 的 Client policy 增加 `reset_policy`，GET 明确 fixed 或 null。PATCH absent 保留、null 明确关闭，启用值严格为 `{kind:"fixed",first_reset_at:<UTC RFC3339Nano>,interval_seconds:<正整数 int64 秒>}`。复用 `internal/contracts/trafficpolicy/node_cycle.go` 的原 FixedResetPolicy、严格三字段 decoder、canonical plan ID、相同内容及 LatestDue/Next 算术，不改 Node A provider。保 UTC 纳秒与精确整数，拒绝 unknown/duplicate/null 子字段、其它 kind、分数、非 UTC 与溢出。

原 quota/enabled/expiry presence 与初始化保持：新 B 行必须显式 quota 和 enabled，只有 plan 不创建默认 B；已有 B 可只改 plan。quota/enabled 的 null 不合法，expiry:null 只关闭 expiry。保存/关闭/换计划不清 cycle、不改 enabled/expiry，不从套餐、expiry、保存时刻或浏览器时区生成计划。固定控件不预填开关/首时刻/间隔。

新建或不同内容的计划，在**实际短事务合并时**首边界须未来。相同当前或刚关闭的最近内容复用其进度，即使 anchor 已过；quota/enabled/expiry-only 保存保计划/进度/结果。只存当前/最近一个可复用计划，不缓存无限旧计划；换不同计划使用新进度，上一自动成功结果仍保其原 plan_id 并明确为历史。

F03 setter 在原 caller DB 的一次 WithTx 内合并当时真实 policy/计划/进度，不把事务外预读旧对象整行写回。进入事务先取得 SQLite 写权，再消费原 ClientRepo.GetTx 核当下身份；repo leaf 接受同一个 tx。旧 Get 与 export 等纯读消费者保持有效；生产 root 明确注入原 transactor/GetTx，无默认业务值或另一个 DB。原 PutClientPolicy 的必要既有行为保留，调用关系按实际实现记录。保存成功后仍调用原 setter F12，Saved/Policy 与这次 sync/sync_error 分列。

## 中央检查、原子性与计量顺序

PM10 的小串行 B 检查由 PM00 `BuildController` 使用同 DB/原 Client 与 traffic repositories/原 F12/共享 SSH 构造注入，构造不读业务、不启动。`StartController` 在真实 child context 一次启动，首轮异步立即检查，后续固定内部 **1 秒** cadence；无用户配置、cron 平台、新 daemon、Node poll 驱动、Task/队列/outbox/全局 writer 或自动重试。cadence 不承诺边界实时完成，网络/失败可能延迟下一检查。

每轮候选仅为同库**当前真实 Client**且显式 active fixed 的 ID；不依赖 Node.List、Binding、B enabled/expiry/quota/Usage 或 SSH。删除保留的孤立 policy/history 不执行，不删除历史。候选只是预筛：每个 Client 在自己的一次原 WithTx 内取得写权，再以原 GetTx 核真实身份，重读当前 plan/progress，取最新 due；只有边界严格晚于该计划成功 last 才处理。

在该事务中仅清 `client_traffic_usage.cycle_uplink/cycle_downlink`，同时持久逻辑 reset_at、实际提交记录时间 committed_at、next、usage_present 和这次**已提交、同步收据未记录**的有限结果。实际提交时间指本次成功事务的记录时间，不冒称 SQLite 外部精确 fsync 时刻。后段任一 SQL/commit 失败全回滚、不推进进度；保原 cause。原 manual ResetClientCycle 自开事务，不能先调用它再分开写进度冒称原子。

无 Usage 是合法空周期，仍提交进度与 `usage_present=false`，保原 Usage null，不造零行/received_at；已有零 Usage 则 true。只清两 cycle 列，保 lifetime/history、每个水位、全部 source/source_updated_at/received_at、其他 Client/Node A/raw/身份/Binding/Draft/旧 Task。到期遗漏多个边界只清一次到最新，next=该最新边界之后一个固定间隔；重启、重复同 boundary/保存和时钟回拨不再清新量。

F11/manual/automatic 沿同库**成功写提交顺序**：F11 先提交再 due，该已记 cycle 被清；due 先提交再 F11，新 delta 留当前 cycle。ReceivedAt 原事务外采集位置和正 directional high-watermark 算法不改，不按源时间分桶，迟报增量进入当时当前 cycle。原 manual POST/Task/admission/旧 queued-running 分类 unknown 与不重放全部保持；manual 不推进、开启、关闭或重起 automatic plan/progress，automatic 不产生 manual Task。

先完成本轮所有候选的中央短事务，再对本轮成功提交项依次调用原 F12。个别 reset/F12 失败保真实阶段并继续其它 Client；网络不在中央事务内。检查和 F12 观察进程取消，已接受结果必要收尾使用有限时间完成；PM00 等待新循环真实结束后再解绑凭据失效/关闭共享 SSH，caller 最后关 DB。只传 context 或后台 goroutine 不等待不算退出闭环；不为取消加重放或无限 retry。

## 原 F12 与有限持久事实

成功中央事务结束后调用原 `SyncClientEligibility(ctx,clientID)`，按当时当前 B/ledger/now 和全部当前 Binding（含 disabled/空关联）沿既有认证 SSH+固定 JSON stdin→CLI/UDS→唯一 Node owner/官方 Core。并发 F11/setter/manual 后读取新状态符合原 F12 合同；不冻结旧 allow、不加全局序号/cache或修改原非原子纯资格读取。

清 B 不等于放行：disabled/expired/B0 仍由中心拒绝，A耗尽和本地到期仍由 Node 当前 F01/F05 拒绝；当前 blocked/partial/缺 source 不因 F12 保存成功复活。离线 Node 保最近收到 B，空 Binding 只返回真实 `nodes=[]`；not_applicable、saved、complete、partial、unavailable、transport failure/unknown 分列，不合成“全部已允许”。失败不回滚已经提交的 B。

存储只需当前/最近可复用 plan/progress、最近一个成功自动周期、至多一个关联失败。自动成功记录在中央事务先写 sync 未记录，F12 返回后仅按 exact client_id+plan_id+reset_at 关联条件写原 safe typed result/有限错误和记录时间；旧完成不能盖新周期或新 plan 进度。F11/setter/manual 的普通 F12 **不写**自动周期记录，不把旧失败补报成功。下一真实自动周期替换最近成功，失败与成功进度分开，无所有 attempt/history 框架。

重开读到已提交但无收据，只表示“中心已提交；那次执行未知/收据未记录”，不把 pending 当正在执行、不重清/重放旧 F12。结果写失败保真实 cause，已有 commit 与未记录状态保持，不声称持久成功；中心事务失败若能持久化关联失败，commit 三态据事实 false/null，提交不明不得猜 false。DB 无法记录时诊断说明材料里实际错误，不伪造已存记录。

## 唯一新纯读入口及安全 DTO

新增 bodyless `GET /api/v1/clients/{id}/traffic/cycle`，attached C02-F40→C23-F05；原 exact path ID、common envelope/request_id/no-store/错误 writer 保持。核当前真实身份并从**同一个已提交只读视图**读 plan/progress/结果/失败；单 SQL left join 可直接使用。若需短只读 tx，不调用 mutation WithTx，不因读而触发 due/F12/Task/SSH。真身份404、provider缺失503、真实 SQL/parse500 保原 cause，缺 policy/plan 是真实 null/未知。

公开 DTO 固定以下 JSON 字段（Go/SQL内部名称由 Worker按原风格实现）：

| 字段 | 含义 |
|---|---|
| `client_id` | 原样精确当前 Client ID |
| `reset_policy`、`plan_id` | 当前 active fixed及其 canonical ID，关闭/无计划均 null |
| `recent_plan_id` | 当前或最近可复用计划 ID；从未有计划 null，关闭保最近 ID |
| `next_reset_at` | 当前 active计划的下边界；关闭/无计划 null |
| `last_reset_at`、`last_committed_at` | 当前/最近可复用计划的最新成功边界及事务记录时刻；新不同计划尚无成功则 null |
| `last_cycle` | null 或最近成功自动周期，字段为 `client_id/plan_id/reset_at/committed_at/usage_present/sync/sync_recorded_at/sync_error`；关联可属旧计划，不能冒当前成功 |
| `last_failure` | null 或至多一个有限失败，字段为 `client_id/plan_id/reset_at/attempted_at/reset_committed/phase/code`；commit 是 null/false/true，安全 phase 为 `reset/sync/receipt`，code 为相应固定 `traffic.client_cycle_reset_failed/traffic.client_cycle_sync_failed/traffic.client_cycle_receipt_failed` |
| `read_at` | 本次正常读时刻，UTC RFC3339Nano |

所有未发生时间和未知结果为 null，不以空串/零造成功。`last_cycle.sync` 是原 `ClientEligibilitySyncResult` safe typed shape或null，`sync_error` 是原安全 code/message形态或null，`sync_recorded_at` 仅真实结果写成功非null；空 nodes保空。逐Node received/transport_error 的 original allowlist保目标、Client/内容标识、saved/applicability/execution、安全enforcement/recovery，核 exact Client/Node/policy关联。无 raw cause/SQL/凭据、stdout/stderr/config/命令。关闭或不同计划时 UI 明确历史 association；sync=null 且记录时刻null始终未知。

REST 增 `getClientCycle(clientId)` 和 typed carrier；quota/interval保现 `DraftNumber/LosslessNumber` 的 int64，UTC纳秒字符串不经 JS Date roundtrip。只接受实际形状及当前 exact目标/内部association，不放宽现接口；unavailable/mock仍真实 unavailable，不造演示计划/执行。

## 正常 Clients 操作

在实际已读 `identity.id` 下给原 B 编辑增加独立 explicit fixed 控件，编辑/保存失败保未保存 B 输入。独立 `ClientCyclePanel` 首次及用户 Refresh 读取，保存/中心commit/该次F12/历史与当前状态分别显示；结果 Refresh 不清身份/Binding/B输入，不进行 autosync/前端timer/retry。API来源/Client A→B→A/卸载隔离迟到读写。

原 identity、Binding、manual Task、`/traffic`账本与`/observation`历史保入口与语义。参考 `PolicyResults.tsx/ClientResetPanel.tsx` 的安全呈现，但不能为了复用 renderer伪造 Saved/Policy wrapper。零用量、旧same、HTTP200、SSH exit0均不推online/ready/当前执行。

## 精确实施子集与阶段单写

授权上限 allowlist version1，55精确路径，SHA256 `ef9441ed0e29ba8dc8d40a81c5a0b7ab5270bbd9f45f9c8d0182cc94e357bfd2`。预选实际实施子集为以下55路径（39产品/证明、16文档）；最终只提交实际必要差量。未列产品文件/整个目录无写权；本题 runtime统一 `/work/xui/.local/pm10-client-b-auto-cycle-2050/`，Supervisor包只读。

Worker阶段只写下面39产品/证明路径，并仅追加本task的“Worker证据与交回”段；PM不并发改Worker树。Worker不写其它15文档/current/catalog，不发第二PR。PM集成提交后单写16文档的最终整体语义；本task合同若需改变先发布新版并让原Worker fetch/read取得实际版本，普通内部名称/SQL择优无需改需求。

```text
internal/controller/traffic/client_policy.go
internal/controller/traffic/policy_service.go
internal/controller/store/traffic/client_policy.go
internal/controller/store/traffic/client_policy_test.go
internal/controller/traffic/client_cycle.go
internal/controller/traffic/client_cycle_test.go
internal/controller/traffic/schedule_client_cycles.go
internal/controller/store/traffic/client_cycle.go
internal/controller/store/traffic/client_cycle_test.go
migrations/controller/traffic/migrations.go
migrations/controller/traffic/client_cycle_test.go
internal/controller/app/migrations_test.go
internal/controller/app/controller.go
internal/controller/app/start_controller.go
internal/controller/app/start_controller_test.go
internal/controller/app/client_cycle_production_test.go
internal/controller/httpapi/traffic/policy.go
internal/controller/httpapi/traffic/client_cycle.go
internal/controller/httpapi/traffic/client_cycle_test.go
internal/controller/httpapi/router.go
internal/controller/httpapi/router_test.go
web/src/api/types.ts
web/src/api/ApiClient.ts
web/src/api/index.ts
web/src/api/restApiClient.ts
web/src/api/unavailableApiClient.ts
web/src/api/mockApiClient.ts
web/src/api/client-cycle.test.ts
web/src/pages/ClientsPage.tsx
web/src/features/traffic/ClientPolicyEditor.tsx
web/src/features/traffic/ClientCyclePanel.tsx
web/src/features/traffic/ClientCyclePanel.test.tsx
web/tests/PolicyEntryPage.component.test.mjs
internal/controller/httpapi/drafts/diff_integration_test.go
internal/controller/httpapi/clients/delete_test.go
tools/client-b-cycle-proof/README.md
tools/client-b-cycle-proof/input.example.json
tools/client-b-cycle-proof/run.py
tools/client-b-cycle-proof/browser.mjs
```

两个旧INSERT夹具**仅**把 `INSERT INTO client_quota_policies VALUES (...)` 改成显式原四列 `(client_id,quota_bytes,enabled,expires_at)`，不改断言/其它业务。新migration预选2016（当前空闲），仅append B forward definition，旧 migrations/Node A行不改；当前18项变19项、最高仍3008。

PM文档阶段精确路径：

```text
docs/pm/PM10/workers/client-b-auto-cycle.md
docs/pm/PM10/README.md
docs/pm/PM10/PLAN.md
docs/pm/PM00/README.md
docs/pm/PM09/README.md
docs/pm/PM04/README.md
docs/pm/PM16/README.md
docs/core/PRODUCT.md
docs/core/ARCHITECTURE.md
docs/core/DELIVERY_STAGES.md
docs/core/STATUS.md
docs/core/REFERENCES.md
docs/catalog/active_function_ownership.csv
docs/catalog/FUNCTION_CONTRACTS.md
docs/catalog/active_call_edges.csv
docs/catalog/API_COMMANDS.md
```

修改前读完整受影响章节/引用/owner，原位整体整理能力和剩余，保A/manual/F11-F12原有效事实，完成前不称已交。源CSV与MD镜像同版，永久ID/owner/points不变，name只追加实际attached方法且保manual入口名。实际受影响范围C23-F03/F08/F05/F11/F12、C00-F03/F04/F05、C02-F01/F40、C29-F08、C01-F02/F12、C22-F01；完整input/output/calls/caller/responsibility/state/debug/test/paths/task按实际增量更新。新增F03→C01-F02、F08→C01-F02与双方字段；已有边不重复，不加GET→mutation、C22→B reset、Node→central reset。未变provider不装成新交付。

## 必读 provider 与 Reference 采用

读取 PRODUCT 产品定义/Controller运行/两层流量/清零/相关非目标，ARCHITECTURE总体/Controller root/traffic与纯读/依赖，DELIVERY_STAGES流量纵链；catalog取上述Function完整源/镜像及真实直接provider-consumer与双方edge，不递归所有规划P0。

具体链：`traffic/client_policy.go/policy_service.go`及store leaf；原`store/core/transactor.go`、`store/clients/get.go` Get/GetTx；`store/traffic/reset_client.go/contributions.go`、`traffic/ingest_and_sync.go/client_eligibility.go/client_nodes.go/sync_client_eligibility.go`；原PM10 manual/F11/F12/账本/观察完整适用合同；`app/controller.go/start_controller.go`与正式root；HTTP policy/ledger/observation；现 REST/types、ClientPolicyEditor/NodeQuotaEditor/PolicyResults/manual panel。只读复用，未列provider不改。

固定Reference manifest为 `/work/xui/.local/supervisor-client-b-cycle-20261015/reviewer/reference/sources.json`，PM已核9来源hash并读实际源码；本题 `reference-selection.json`保存版本/读段/取舍。Worker亲读采用源，不只读摘要：

- Xboard `4f48e61a2cbc6db5338872b6bdb45ef954ec1256` 的 TrafficResetService/Kernel/ResetTraffic全文、User168–205：采用central dispatch与同DB reset+last/next、per-user失败继续；不能把事务外due预筛当防重复。拒套餐/banned/expired过滤、expiry/default/calendar anchor、manual重算next、cache/hooks/force-fix。
- 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e` 的traffic_writer/periodic_reset_job全文：采用真实Start/Stop排空及网络事务外分工；不引入global queue/Postgres死锁fallback，不重路由F11/manual/setter，不联清inbound/client、自动reenable/月末clamp或认“双清无害”。缓存位于原A reviewer Reference目录，ResetTraffic补源在本题Reviewer目录，具体绝对路径取manifest。
- A fixed pure provider原版本只消费时间/内容比较，不复制Node owner、Node wire/迁移、生产测试矩阵。

无业务/fallback/历史兼容删除授权；遇删除先说明作用/原因/影响，经PM→Supervisor→用户确认。普通技术先Reference自主择优，不因旧合同未命名SQL/Go类型问设计。真实新增产品路径须先以缺provider反证向PM，PM沿Supervisor补授权；不另开目标/辅助会话。

## 派工前 PM 亲验输入、证明与资源

PM已于派工前保存 `pm-input-preselected.json`、`pm-oracle-preselected.json`：Heron前缀Node/Client、interval **173秒**、独立UUID/端口、B quota **786432**、deplete **1572864**、probe **24576**，historical19/29、late13/17、expiry `2032-07-08T09:10:11.123456789Z`；新DB/key与PM独立output。anchor按启动前明确offset180秒物化并留原件，不抄Worker边界答案。Worker用不同Maple literal/间隔及全新DB/key，提供一份外置JSON可替换的normal production入口，不硬编码PASS/oracle；PM自己按预选输入运行。

唯一新增proof四文件写准确build/run/HTTP与browser输入、首tick/后tick完成屏障、真实F11/F12、sourcehash/argv/stdout-stderr-exit/DB/raw/截图/结果位置。可只读复用已有Node/observation helpers，不能改旧proof绕allowlist；正常Controller binary真Start循环是自动触发权威，测试时钟只用于回拨单项。观测overlay只能记录真实SQL/SSH，不替代业务；还须正常无overlay binary同DB/key新browser证据。失败run同样保输入、oracle、输出、cause和限制。

最小必要证明：

1. 正常嵌入SPA明确保存/readback；真实B耗尽新连接拒绝→Start自动中央commit→原F12同次完整收据→新连接marker恢复；disabled真实反例仍拒绝，A保持可用，不重跑A矩阵。
2. 无Binding/无Usage到期提交且null保持；离线目标中央commit=true、sync失败/未知与其它成功Node分别保留；当前孤立identity不作为候选。关闭/相同最近恢复、quota-only/manual保进度。
3. 真同库F11→due与due→F11、late入当前、同boundary新量不二清，历史/全部水位/源时间保持；missed只最新、同key重启/回拨不重清。
4. 真SQLite触发后段进度/结果失败，发生在cycle UPDATE后，证明cycle+progress全回滚且原cause保持；commit后F12失败和receipt持久失败保commit/unknown；普通duplicate F11成功不改旧cycle失败。无旧F12重放。
5. 同DB/key新normalController/browser回读精确association/commit/失败；GET/Refresh零写零SSH，后台loop与defaultpoll独立分类；真read500不伪造empty、显式恢复保其它未保存输入。
6. 旧DB前向升级保四字段B、A、null/零/history/其它schema行，reopen不重迁移；取消后真wait在pool/DB close前，原Task恢复/不重放保持。

运行本题meaningful domain/真SQLite/HTTP-REST/component/受影响Go-TS-normalbuild；不全量lint/覆盖率/acceptedA-manual-协议-Core全矩阵。不以synthetic sentinel或测试facade代真事务/生产证明。必要proof缺失或实现大改在原未acceptedWorker补齐，PM不accept后自行长期开发。

VM首选用户`10.1.2.22`，PM为唯一协调者：Worker阶段占用、完成释放后PM亲跑。第一次操作fresh核实际系统/进程/原文件，再用本题隔离runtime/newDB-key；不使用10.1.2.3。认证profile `/work/xui/.local/user-resources/node-test-vm-20261012.json`只内存读，不打印/写Git/GitHub/报告。五原文件 `/etc/xui/agent/config.json`、`/etc/xui/preserved-core.json`、`/var/lib/xui/state.db`、`/var/lib/xui/preserved-ledger-restriction.json`、`/var/lib/xui/preserved-identity.json`及旧key必须前后hash保全；shared根/c002/PM17/old-stack.bundle/旧.local/保全heads不动。

## Worker证据与交回

待唯一正式Worker附真实启动取得版、首个集成checkpoint、固定HEAD/diff/调用链、正常production输入与oracle/成功失败材料/验证、VM释放及必要资源清单。只向PM返回提交，无第二PR。report checkpoint不等批准，范围内自主推进；全能力证据与本题资源释放后一次delivered、自然final。PM验收前保持可返修，不把turn完成/receipt/idle当产品接受。


### WORKER-PM10-2050 交回（2026-10-15）

启动实际取得 detached `ab860a1857a989058ab91455efa320209fc0763a`，完整v1取得记录见 `/work/xui/.local/pm10-client-b-auto-cycle-2050/worker/startup.json`。本人原thread/model/effort/never-full和持久列表已核，认证只核归属不输出；唯一Issue2050/PR2051，无新branch/PR、辅助agent/目标。首集成checkpoint1415已交PM；产品固定提交`a8fb46440caccbe2664498a090af685cb2776aa6`，必要关联/测试与可替换proof提交`edd92b863a93f8341c954fe5cbcde866ee34bb3e`；proof准备顺序`742474877eca5a32d1acaaa0a2b2b48050d33322`，入口只保存checkpoint、不写Role状态`36c3dfa770d044df0a0ed04dc9eaec1ed9e2e129`。最终交回HEAD另在mailbox/delivery-evidence记录；只供PM审集成，不自accept/push。

实际新增调用与完整方法/文件hash见 `worker/fixed-source-dataflow.json`：生产`BuildController`用同DB的`NewTransactionalPolicyService`、`NewClientCycleService`；setter `SetClientPolicy`→原`WithTx`→`LockClientPolicyTx`→原ClientRepo `GetTx`→`GetClientPolicyTx/PutClientPolicyTx` merge，事务外仍原F12。`StartController` childCtx真实异步`Run`首查/1秒ticker与cancel/done等待；`CheckClientCycles`每当前真实ID先短事务`resetDue`，`CommitClientCycleTx`仅两cycle+progress+pending同事务，全候选中央完成后原F12，`RecordClientCycleReceipt` exact Client/plan/boundary，`RecordClientCycleFailure`有限关联。GET `ClientCycleHandler.HandleGetClientCycle`→service/repo同一个SELECT joined committed视图→必要parse/UTC-plan-boundary/内部safe F12关联→REST `getClientCycle`→正常`ClientCyclePanel`首读/manual Refresh；没有GET→写/SSH、Nodepoll→B自动、automatic→manual Task边。原四字段`PutClientPolicy`保plan字段；原A/manual/F11/F12与历史provider保留。PM单写其余current/catalog与双向edge。

正常成功原件 `/work/xui/.local/pm10-client-b-auto-cycle-2050/worker/run-maple71-07/`：该run源码为`74247487`，与最终入口的差量仅取消proof内hard-coded Worker报告及相应README，产品blob同版。`input.json/oracle.json`已在业务动作前物化，hash匹配；Maple71、quota655360、真实deplete1310720/probe20480，历史23/31、迟报17/19，与PM Heron173独立，全新DB/key。`first-auto-cycle.json`原F12同周期online complete/add_vless_user与offline transport_failed分别保留，Core新连接耗尽拒绝后恢复，disabled仍拒绝、A可用。`F11-history-late-order.json`真原repository 23/31→40/50、旧源时刻/重复水位保持、17/19进入当时cycle；真实Core量另经defaultpoll/SSH入F11。close/quota/same最近恢复/manual保进度，different-plan保old历史；真实SQL trigger在cycleUPDATE后ABORT回滚保cause、receipt持久失败commit真且unknown，普通F12不改旧周期，同key正常无overlay Controller与新browser纯读unknown不重放。停机跨2个71秒边界，`missed-only-latest.json`只到22:28:34Z，next22:29:45Z，新Core delta同boundary保持。`GET-vs-loop-vs-poll.json`3 GET事件仅query、0write/0SSH，loop/poll真实写/SSH独立；`real-parse500.json`及`browser-read-fail.png/.txt/.json`真500、未保存B输入保留，恢复后真实读取。全部argv/stdout/stderr/exit/sourcehash/binaryhash/DB/raw/screenshots见该run；`worker/delivery-evidence.json/evidence-hashes.json`精确索引。失败run01–06原件、cause与清理均保留；run05原Push finalize失败、run06原Node save失败对应VM根满，本题失败目录本地归档后回收恢复空间，不改业务/放宽成功断言。

验证见`worker/final-focused-go.log/ts.log/web-tests.log`与normal run build原件；真实SQLite新cycle测试、HTTP bodyless/cause/503、REST/component、Start异步与取消真wait、migration2016 old18/null-zero-history/reopen通过，old18实DB留`worker/worker-old18-upgraded.db`。回拨仅`TestClientCycleClockRollbackDoesNotReclear`注入时钟单项，VM时钟未改；不是用limitations代验。原四文件proof入口`tools/client-b-cycle-proof/`可替换JSON，PM本人报告其checkpoint。范围为39产品/proof中的38实际必要路径，加本交回段；无未授权路径/PM current/catalog改动。

本题资源已于22:29:59UTC通过checkpoint1424明确释放给PM：`run-maple71-07/release.json` success=true，所有本人local Controller/traffic进程和隔离Agent/Core停止，原先不存在的wrapper/unit/inbox移除，所有本题远端runtime本地归档后移除；五原文件及旧key前后hash全一致，原x-ui/Core保持。原件留Worker runtime，未碰10.1.2.3/旧.local/保全heads。剩余由PM独立亲跑Heron、current/catalog集成、产品接受/合并及本人accept-close处理；Worker能力实施与证明无未完债。

## PM独立验收与产品收口

PM 本人已审唯一 Worker 最终 detached `1b28c8837544aaecd6db7b10af0a865e95b8f7a3` 及其全部实际 provider/consumer/dataflow；38 产品/proof 文件 hash 与 integrating PM `382170563edfbdade6c0f571106895400462d491` 一致。产品实现在 `a8fb4644/edd92b86`，证明准备顺序与实际 Role 归属修正在 `74247487/36c3dfa7`；PM 按此同版于 `ccdcc40832d44344fdb907c597e2738de58c0286` 亲跑，后续只追加交回和授权 current/catalog，不改变已验产品。仅39产品/proof allowlist中的38实际必要路径，加本题16文档；未用 `internal/controller/app/start_controller_test.go`，最终54路径，无范围扩张、业务/fallback删除或重复目标/PR。

派工前冻结的 `pm-input-preselected.json` SHA256 `d5e2cd4ada6e03e8be9d055461145d2884941b718fd20228aac64e248bbc34c7`、`pm-oracle-preselected.json` 与实际物化/input/oracle/source/binary/argv/exit 索引见 `/work/xui/.local/pm10-client-b-auto-cycle-2050/pm/pm-independent-normal-acceptance.json`、`pm/pm-independent-normal-manifest.json`。独立运行 `/work/xui/.local/pm10-client-b-auto-cycle-2050/pm/run-heron173-01/` 于22:30:50–22:40:54UTC以 exit0 完整结束，使用 Heron真实身份/UUID、173秒、quota786432/deplete1572864/probe24576、history19/29和late13/17及全新 DB/key。首次UTC边界22:34:05Z、next22:36:58Z、事务记录22:34:05.466985573Z；官方 Core `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d` 由原Push/认证SSH/CLI/UDS/Agent实际使用。正常嵌入SPA显式保存；耗尽后新连接EOF，自动提交/原F12同次在线complete/add_vless_user与离线transport_failed各自保持，新连接24576恢复，disabled仍EOF，A可用。空Usage/空Binding到期成功且null保持，孤立identity无自动处理；原件为 `first-auto-cycle.json/first-empty.json/first-disabled.json` 与 probe stdout。

`F11-history-late-order.json`证明真原repository历史19/29在due前，迟报13/17在due后入当前cycle，水位32/46与旧源时刻、duplicate/旧cycle收据保持；真实Core量另由正常defaultpoll/SSH进F11。close/quota-only/recent恢复/manual不移动自动进度，different新计划保旧cycle为历史。`rollback-before.json/rollback-after.json/rollback-result.json`和原stderr证明先cycleUPDATE再真实SQL ABORT，cycle13/17及计划/旧成功结果全部回滚、commit=false与原cause保留；receipt触发器在真实commit/F12后失败，`receipt-failed.json/ordinary-F12-unknown.json/normal-samekey-reopen.json` exact旧结果为commit=true/sync=null，在普通F12及同key正常无overlay新进程/browser保持unknown且不重放。真实停机跨2个173秒边界只到latest22:40:13Z，next22:43:06Z、记录22:40:16.038713901Z；真实新Core delta进入当前cycle，重复边界与parse恢复只变read_at。

`GET-vs-loop-vs-poll.json`的3 GET事件全部query、0write/0SSH，中央loop与原defaultpoll均从真实stack分类其SQL/SSH，未关闭后台来造pure。真实`last_cycle`解析500、正常新browser显式Refresh/输入1234567保留与恢复有 HTTP/截图/文本原件；完整18表/schema/typed rows/BLOB保留，身份/Binding/凭据/Node A前后exact。最近原始snapshot BLOB3465 bytes与`persisted-raw.json`字节相同，SHA256 `59cfc3733d503abdd7d486db7f349d392231afa30235d365379d2ad9a3c57a10`。这里保全的是原字节和正常producer本义；生产poll造成真实新source/received时间与流量增长，无snapshot cache/伪静止。全部原件、source/binary/输入hash与237项最终manifest留本run。

旧18项DB由PM另一正常无overlay binary、同key二次启动前向只加2016：第一次1项、二次0项、总19/最高3008，旧17表旧列和其它schema/BLOB/源时间全部exact，旧B reset/recent为NULL、cycle表空，无默认计划/用量；原件索引 `pm/prior-db/pm-independent-upgrade-result.json`。PM先跑7包32顶层/16子例Go、REST/组件/TS/正常build；第二固定版新3包5顶层/5子例、REST/组件/TS亦PASS，真实normal run重建Controller/SPA/CLI/Agent。Start取消真wait用同库focused例确认loop/有限结果收尾在SSH/callerDB关闭前。未重跑原accepted A/manual/F11-F12/Core全矩阵；9个原provider字节保持及两旧HTTPfixture仅补4精确列、旧assertion不改，见 `pm/preservation-current.json`。

环境限制：VM时钟不改，回拨只有已亲跑 `TestClientCycleClockRollbackDoesNotReclear`；历史/迟报固定JSON只通过原F11 repository准备，而真实Core量走正常poll；观测binary仅记录真实SQL/SSH，正常无overlay同DB/key新browser另外证明。此固定计划不提供完整calendar、当前全局执行保证、同步历史/outbox/重试或自动Task。初始Node A setter缺source时如实返回saved+unavailable，随后原正常Push建立source再运行；不据初次保存冒Node已执行。PM无失败run；Worker失败01–06全部原件与cause保留，不放宽成功断言。

Worker已一次delivered1425，自然首turncompleted/error=null、无活动执行；本人独立实机已验证完整能力及本题VM停止/回收、五原文件/旧keyhash一致。首链checkpoint1427的索引写入曾被检查断言中断，已由1429 evidence-link-repaired补齐原`pm/pm-first-normal-checkpoint.json`并显式回执，不重跑实验或撤换事实。最终产品/current/catalog/API由唯一PR2051交付；精确merge、Issue当前事实、Worker accept-close/服务按原cwd归档与clean detached回收、产品branch及PM树clean结果最终在本题Issue/消息箱与`resource-closeout.json`记录。旧accepted Role和保全heads/shared资源保持，本文的实现/独立亲验不替代最终Git/生命周期核对。
