# 显式重置一个全局 Client B 周期 — #1829

合同 v1，2026-10-04。能力目标、跨域授权与最小证明来自 [#1829](https://github.com/wcyws/xui/issues/1829)；tracking [#715](https://github.com/wcyws/xui/issues/715)，主线 [#1403](https://github.com/wcyws/xui/issues/1403)。本文件为唯一完整 Worker 合同。

## 角色、版本与可验收结果

- integrating PM `PM10-1829`，父 `SUPERVISOR` thread `01a102c2-f982-7d10-9ade-7ea21eafaf75`。PM thread `01a1030f-b1f9-7403-a86c-58a69fce9c3e`，实际首 turn `01a1030f-b2fe-7da3-bdf4-2f2d174f9df2`，Sol/max never/full，自有 root HOME/CODEX_HOME；脱敏运行证据在 PM assigned `.local/pm10-1829/startup-safe.json`。
- PM assigned `/work/xui/.worktrees/pm10-client-b-reset-1829`；唯一产品分支 `codex/pm10-client-b-reset-1829`，源基线 `44edd97d84857a05ef962cad1dfd9dd02976efa8`。合同提交后由 PM 创建唯一产品 PR，Worker 只返回提交，PM 独占集成、返修、独立验收和合并。
- 唯一正式 Worker `WORKER-PM10-1829`，直接上级 `PM10-1829`；assigned `/work/xui/.worktrees/worker-pm10-client-b-reset-1829`，从本合同精确提交 detached 启动。初始选 `gpt-6.1-sol/high`：事务、Dispatcher、F12 和 UI 均有成熟公共接缝，先行真实证明成立，当前无升档实证理由。允许的原会话下一 turn 升档只按 DELIVERY，由 PM 决定并记录。
- 统一 RM `/work/xui/tools/role-mailbox/role-mailbox`，DB `/work/xui/.local/role-mailbox/state.sqlite3`；通信见 [CODEX_ROLE_WORKFLOW](../../../core/CODEX_ROLE_WORKFLOW.md#通信等待与续跑)。先核本人真实 thread/非空 turn/config/never/full、自有 Linux 环境及认证归属、assigned cwd/detached/HEAD/独立列表可见，report status 保存取版回执，不输出 secret。
- 结果：已选真实全局 Client → 显式 reset → HTTP202/真实 Task → 同库 B 周期提交 → 当时当前 F12 → 既有 SSH/CLI/UDS/同 Node owner/官方 Core → 本次安全事实 → Clients 手动 Task 读取和已有账本显式刷新。首次真实集成 checkpoint 给 PM；PM 整能力及产品/Worker收口后才 delivered。

启动按 [docs/README](../../../README.md) 唯一链：完整 USER_REQUIREMENTS/DELIVERY、本合同、PM10 当前领域合同，PRODUCT“中心保存与节点应用/两层流量与限制/流量计数清零语义/Task 列表 API ownership”，ARCHITECTURE 总体/依赖方向及 Task、资格链；按下述直接 provider/consumer 定向阅读。动作只取 CODEX_ROLE_WORKFLOW/GITHUB；Worker 不读、不管理、不等待 Zcode。旧 #1827/#1809/#1811 是已交接口与证明，不恢复 accepted Role，不重新实施。

## 中心提交与真实 F12

`ContributionRepository.ResetClientCycle(ctx, clientID) (usagePresent bool, err error)` 绑定原 caller-owned Controller DB/transactor，在一次原 `WithTx` 中只执行：

```sql
UPDATE client_traffic_usage SET cycle_uplink = 0, cycle_downlink = 0 WHERE client_id = ?
```

`RowsAffected > 0` 只表示有用量行；仅 nil error 证明提交完成。缺用量行是合法空周期/no-op，`usagePresent=false`，保 Usage null，不补零行、不造采集或 reset 时间。零行存在时 `usagePresent=true`。身份检查由 reset service 复用同库 ClientRepo.Get，不能用账本空推定缺身份。只保原 ID，不 trim/别名。

不读旧 usage 后整行覆写；原 F11 SQL/水位及同库事务不改。SQLite 的写事务确定成功提交顺序：先入账再 reset 则该增量属于被清周期，先 reset 再入账则新 delta 属于新周期；出现原 SQLite 事务错误如实失败并保因，不加自动 retry 或默默丢账。history/lifetime、usage.received_at、所有 watermarks/source/source_updated_at/received_at、其他 Client、A/raw/身份/Binding/策略/Draft 均保持。没有 Node/Core reset 命令。

reset 提交后且事务已结束，只调用原 `SyncClientEligibility(ctx, clientID)`。该调用即时读当前 policy、cycle、now 与全部当前 Binding 候选；保 disabled→expired→quota_exhausted、B0、缺 Usage 按0和非原子 policy/ledger 读取合同。按 Node 去重，不能按 Binding.Enabled/入站空/历史水位过滤。Node 同 owner 以当前 A、最近 B、本地到期和原完整 source/effective 限制真实执行；允许 B 不能无条件放行，不能用旧成功 cache 或旧 Bundle 种子覆盖已收资格。

缺 policy 不阻止独立周期 mutation：已有 Client 的 reset 可提交，然后原 F12 真实返回 eligibility 失败；Task 保 `reset_committed=true` 和安全失败，UI 指向既有策略编辑，不能创建默认 B 或改 enabled/expiry/quota。缺 Binding：原 F12 返回 `nodes=[]`，只证明中心周期已处理且无目标，不能称全部节点执行。当前真实 source 没有该成员保 not_applicable；缺 source、partial、失败/丢回包保原逐 Node received/transport_error，不把发送或保存当执行。提交后失败不回滚账本、不重放 reset；后续原 polling/F12 可按当前账本接续，不新增恢复监控、重试框架或专用循环。

## Task 生命周期与冻结安全结果

`ResetClientTraffic(ctx, clientID) (task.Task,error)` 先用同库 ClientRepo.Get 检查已有身份，然后在现 Dispatcher.Enqueue 回调里用原 TaskCreator 持久化 exact kind **`client.traffic.reset`**、`node_id=null`、安全初始 payload，并挂接本进程 taskID→clientID 的一次性私有 admission。只从该 admission 执行，不用持久 payload 重建破坏性输入。共享 tasks/core repository、registry、runner、Dispatcher 与九字段类型只读复用，不改 Task schema/protocol/status 或泛用 retry 行为。

领域 payload 精确字段：

```json
{"client_id":"client-1","outcome":"queued","reset_committed":null,"usage_present":null,"sync":null}
```

- `client_id` 为本次精确全局目标；`reset_committed` 为 null/false/true：null 是尚未确认中心提交，false 只用于已知未开始 mutation，true 只在 reset repository nil error 后成立；不能根据 cycle0 猜某次提交。
- `usage_present` 为 null 或已提交结果的 bool；`sync` 为 null 或原 `ClientEligibilitySyncResult`，保其 `client_id/policy_id/nodes/failure_phase?`，每 Node 原 `node_id/received/transport_error?` 和安全 enforcement/recovery 全部原样，不另造同步状态缓存。
- `outcome` 为 queued/resetting/synchronizing/completed/reset_failed/sync_failed/cancelled/unknown；非成功时可加 `error_code`，仅固定安全 code，不持久原 cause/stdin/stdout/config/认证/路径。

真实 Task 状态仍 queued/running/success/failed，HTTP GET 原 success→succeeded。创建时 phase 沿原 TaskCreator 空字符串、progress=0，不伪造阶段数组或百分比。handler 以原 UpdatePayload 依次实际保存 `resetting`（操作前）、`synchronizing`（提交后，true 与 usage_present 已知）、最终 `completed/reset_failed/sync_failed/cancelled/unknown`；progress 本任务始终0，不造工作量。

| 事实 | 最终 Task/领域结果 |
|---|---|
| reset 与 F12 均返回 nil | success；phase/outcome completed；reset_committed=true；sync保原所有目标或真实空，逐 Node complete/not_applicable 各自解释 |
| admission不存在或进程旧任务 | failed/unknown；固定 `traffic.reset_input_unavailable` 或 `traffic.reset_process_interrupted`；不重做 reset |
| mutation前明确 ctx cancel/身份已不存在 | failed/cancelled 或 reset_failed；reset_committed=false；无SQL/F12；安全 `traffic.reset_cancelled`/`traffic.reset_client_unavailable` |
| reset repository error | failed/reset_failed；reset_committed=null；安全 `traffic.client_cycle_reset_failed`；保Go cause，显式读账本核当前事实，不自动重试或宣称已提交 |
| 中心已提交、F12失败/取消/丢结果 | failed/sync_failed；reset_committed=true；保完整sync各Node已知/partial/unknown；安全 `traffic.reset_sync_failed`；不回滚、再reset或清其他结果 |
| 已提交但安全结果持久化失败 | runner真实failed/旧可见phase；未持久true就不能在UI猜中心提交；沿原读侧显示未知，不为补结果重放 |

结果持久收尾复用 Bootstrap 的 `context.WithoutCancel` + 5秒边界，runner再写原终态。不能在取消后继续新 mutation；已取得结果保留。HTTP request context只用于检查/创建，执行用进程ctx，断开浏览器不取消已接受任务。

`RecoverInterrupted(ctx)` 仅列本 kind 的旧 queued/running，写 failed/unknown 安全结果；保先前持久 reset_committed=true、usage_present/已知sync，未确认则null，不以旧queued猜从未提交。它不重新 reset/SSH，也不消费持久payload为执行输入。在 StartController 的原 Push/Bootstrap 分类旁执行本域分类，三域分类后只 Start 一次原 Dispatcher。退出取消排空后再关 SSH，caller随后关 DB。generic Task retry 不获得 admission，不能把旧 payload 变成新 reset。

## HTTP 与 Clients 手动读取

- 仅 `POST /api/v1/clients/{id}/traffic/reset`，path 是唯一目标；bodyless，无 DTO/选项，不读取或解释 request body，不调用 DecodeJSON，不采纳 body ID/reset flags/aliases。客户端发送空 body。common envelope/request_id原样，成功 HTTP202 返回完整持久 queued 九字段 Task；不是完成结果。
- 缺 Client 为404 NOT_FOUND；本域 provider/Dispatcher不接受为503 UNAVAILABLE；已知冲突409 CONFLICT；其他检查/创建失败500 INTERNAL_ERROR；都用现 common安全映射，不输出cause/secret。Task及创建后错误从原 GET `/api/v1/tasks/{id}` 手动读取，不能把HTTP202映射为reset完成。
- 在现 Clients **已读 identity.id** 下加独立 reset 控件，目标 ID清楚可见、按钮“重置 B 本周期”；提示“只重置此 Client B 本周期，历史和节点 A 不变，其他限制仍有效”。显式点击是操作意图，不增额外产品审批框架。
- 返回202后保 exact Task ID，显示queued及原phase/progress，按钮按该ID“读取重置 Task”。无自动poll/重试/reset/Push。仅本域且 kind、client_id 与当前控件目标关联时解析上述固定安全结果；原通用TasksPage仍opaque，不改。未知/不匹配载荷只显示原Task与无法确认，不猜Node状态。
- 已提交/节点每项保存-适用-执行及安全失败各自显示；空目标明确未执行，reset0或succeeded不作为所有Node放行。该次结果不是当前状态。原账本“刷新账本”显式重读核中心cycle/history，不自动刷新或把旧账本当reset之后读回；只引用既有 ClientTrafficPanel，不改其读合同。
- HTTP/Task读取失败保身份/Binding/B编辑和当前目标；POST结果丢失显示接受/提交未知，不能自动再发。切换目标/卸载后旧response不得覆盖新目标；不从localStorage/旧receipt重建reset或持久执行成功。
- ApiClient新增 `resetClientTraffic(clientId): Promise<Result<TaskRecord>>`；REST用空body/encodeURIComponent/原lossless响应，unavailable和mock接口明确unavailable，不新增mock reset成功或删除旧mock/fallback业务。领域 TypeScript result只对应真实Go安全输出，不扩通用TaskRecord。

## 精确 allowlist 与单写者

Worker 独占以下代码/必要直接测试，PM 独占全部 docs。文件名单是授权，不要求为数量凑文件。新增必要目录外路径先逐文件给PM原因/调用关系/影响，PM沿Supervisor补授后才改；原范围内普通实现自主。

```text
internal/controller/traffic/reset_client.go
internal/controller/traffic/reset_client_test.go
internal/controller/store/traffic/reset_client.go
internal/controller/store/traffic/reset_client_test.go
internal/controller/httpapi/traffic/reset_client.go
internal/controller/httpapi/traffic/reset_client_test.go
internal/controller/app/controller.go
internal/controller/app/start_controller.go
internal/controller/app/client_reset_integration_test.go
internal/controller/app/client_reset_production_test.go
internal/controller/httpapi/router.go
internal/controller/httpapi/router_test.go
web/src/pages/ClientsPage.tsx
web/src/features/traffic/ClientResetPanel.tsx
web/src/api/ApiClient.ts
web/src/api/types.ts
web/src/api/index.ts
web/src/api/restApiClient.ts
web/src/api/unavailableApiClient.ts
web/src/api/mockApiClient.ts
web/tests/ClientResetPanel.component.test.mjs
web/tests/restApiClient.contract.test.mjs
```

PM文档精确授权：`docs/pm/PM10/{README.md,PLAN.md,workers/client-b-reset.md}`；`docs/pm/PM16/README.md`仅入口事实，`docs/pm/PM00/README.md`仅实际composition/Task生命周期；`docs/core/{STATUS.md,ARCHITECTURE.md}`仅本能力/剩余边界；catalog源 `active_function_ownership.csv`、镜像 `FUNCTION_CONTRACTS.md` 精确C23-F08/C02-F32/C29-F08/C02-F01/C00-F04/C00-F05行为/输入输出/调用/状态/路径/证据，C23-F12/C06-F01/C06-F03/C01-F12/C02-F02/C02-F03仅本题真实caller/callee必要字段；`active_call_edges.csv`仅上述真实边；`API_COMMANDS.md`仅此POST及领域Task事实。bodyless须删F32→DecodeJSON旧错误边及正反向token，owner/points/ID不变。既有镜像其他不一致不是本题扩权，不改其无关正文。

禁止改共享Task/core、schema/migrations、Node/runtime/SSH、其他PM源码/文档/通用Tasks页、工具/mailbox#1821、PRIVATE源码/public release H/R或保全资源。Node A reset/读侧、自动周期、CRUD/Binding mutation、Profile/证书/安装发行、持久同步监控均不做。业务/fallback删除未授权。

## 最小真实证明与 Reference

PM派工前 `.local/pm10-1829/probe/main.go` / `probe.log` 已用生产migrations14项/2014、原Controller DB/F11/ledger/transactor及真实registry/runner/Dispatcher/F12生产repositories/SSH构造证明：cycle归零history50/80及watermarks/时间不变；迟报+20/+30进新周期且duplicate精确不变；reset writer与原F11交错提交后cycle7/11、history77/121；no Binding真实nodes=[]，Task queued→success。此为公共接缝证明，不宣称HTTP/远端或网页已交，Worker从此继续完整结果。

Worker最小实现证明：真实Controller/migrations/SQLite/F11、目标隔离、无用量/真实零、迟报/duplicate、失败不扩散；真实HTTP202→Task→reset→原F12→SSH/CLI/UDS/Agent/固定官方Xray（26.7.28/5ca6f4b），B耗尽先拒、新周期后在允许A/启用/expiry下真实新连接可用，至少A耗尽或disabled/到期之一真实反证仍拒；原raw/lifetime/水位/A保留。失败/unknown留中心已提交与实际其他Node结果，旧queued/running重开不清新用量；同Dispatcher取消/退出排空不越SSH/DB关闭。真实嵌入SPA显式选Client/reset/202/手动Task/显式账本刷新及真实失败保原编辑。只选这些核心状态转换，不重跑旧VM/全历史/安全矩阵；未改Node/SSH/Core代码引用前序证据。

可定向复用 `app/center_push_integration_test.go` 的真实SSH/CLI/UDS/Core/system-manager隔离辅助，以及 `node/agent/{eligibility_sync,policy_entry}_integration_test.go` 的独立Node/proot5.4 harness；它们只读，不运行完整旧场景或放宽产品来源条件。测试临时源码/脚本/cache、运行证明和ignored仅本人assigned `.local/1829/`，无测试专用生产接口。

PM本任实读 Xboard `4f48e61a2cbc6db5338872b6bdb45ef954ec1256` `app/Services/TrafficResetService.php`：performReset(:34)在DB事务处理u/d及结果，canReset/manualReset(:399/:408)采用商业active/plan条件。采用显式人工操作与中心短事务；拒绝套餐条件、定时器、reset_count/next_reset_at、Redis/hook及其u/d丢history口径。XUI已决只清cycle，不把禁用或缺B策略当不能清独立周期。源码读取以单命令safe.directory指定只读共享固定checkout，无仓库/全局配置修改；未复制Reference代码。

Task真实起点已读 `bootstrap/service.go`、`tasks/{create,registry,run,dispatcher}.go`、`store/tasks/update_payload.go`、`app/start_controller.go`；采用原admission/安全结果/启动前分类及排空，不扩框架。原F12完整接缝与安全九字段received见 [client-eligibility-sync](client-eligibility-sync.md#4-精确-wire安全返回和最小-carrier)，A/B当前合同见 [explicit-policy-entry](explicit-policy-entry.md#4-b-保存后复用真实-f12完整保留-partial)。Worker按当前问题实读直接源码，不以本摘要代替源码。

PM独立核fixed head/diff/allowlist与生产provider/consumer，亲验关键执行和嵌入SPA；足够即收口。代码与必要current/catalog同唯一产品PR，merge/Issue/tracking、Worker accepted/自然final/archive读回、全部Worker ignored完整保全校验后normal clean回收齐备才报整能力delivered。PM自身由Supervisor接受归档，PM树所有ignored保留并给完整位置。Zcode本题事务/生命周期/enforcement不合准入，无独立划算产品包，不拆getter/mock填队列或等待；公开队列观察保存在PM `.local/pm10-1829/zcode-intake.json`，不用旧数量冒当前事实。

## PM独立验收与交付

PM在本 assigned 产品代码 `cb3b6fcf` 独立验收；与唯一Worker固定 `fdd30360ac8f13064e8a7d6f2e2ed5a00c0cbe97` 的21个实际修改代码文件逐blob核对。本合同22路径内完成，无补授或共享Task/core/schema/Node/SSH改动。Worker原样取得PM先前六文档，最终current/catalog由PM在同一 [产品PR #1830](https://github.com/wcyws/xui/pull/1830) 收口；永久owner、Function ID和points不变。

独立证据保留在 `/work/xui/.worktrees/pm10-client-b-reset-1829/.local/pm10-1829/acceptance/`：

- `focused-go.log`：真实BuildController/router/SQLite/migrations/F11，202 queued九字段和固定安全初始结果→真实终态；目标隔离、空用量/真实零、迟报/duplicate、history/水位/时间保持、SQL失败和已提交但结果未持久的未知。旧queued/running及无admission不重放，真实Dispatcher退出取消排空且queued mutation未开始；原StartController与router受影响检查通过。
- `real-core.log`：官方 Xray26.7.28/5ca6f4b，binary SHA256 `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d`。同库真实HTTP/Task→reset→F12→加密Controller凭据及host-key/SSH→CLI/chroot/UDS/RunAgent→实际Core/API/新VLESS连接。B耗尽先拒，reset后新连接可用；disabled再reset仍拒。当前disabled/空Binding的离线SSH目标不被过滤，失败Task仍保已提交及另一Node实际complete、离线未知。精确A cycle/lifetime/raw/boot、raw Bundle、中心history/watermarks/received_at均保持；Controller/Agent收集退出后caller DB仍可用。
- `ui-component.log`、`ui-rest.log`、`ui-ledger-regression.log`、`ui-build.log`及`vet.log`：新reset组件/REST与原账本受影响检查、生产TypeScript/Vite构建和traffic/store/httpapi vet通过。组件/REST结果明确属于fixtures，不冒作远端实证。
- `browser-proof.log`、`browser-requests.json`及`browser-success.png`、`browser-sync-failure.png`、`browser-network-failure.png`：本PM从集成代码另构建production Vite产物，经 `embed-overlay.json` 编入独立Go executable，真实StartController/SQLite/Task/F12。浏览器选真实Client只点击一次bodyless POST、得到queued202/准确ID后手动GET；原账本只在显式刷新后核cycle0/history。真实缺策略产生已提交sync_failed；真实进程退出后GET/POST网络失败保身份、Binding、未保存quota/enabled/expiry，接受/提交未知且无重试。PM实读截图及请求记录；通用TasksPage不改。

实跑命令为 `go test -count=1 -v` 对app/httpapi/traffic/store新reset及原StartController/BuildRouter的定向项；`XRAY_BINARY=<上述PM官方Core> go test -count=1 -v ./internal/controller/app -run '^TestClientResetRealSSHCore$'`；定向 `go vet`；上述三项Node测试、`npm run build`、`go build -overlay ...`和独立浏览器脚本。全部必要检查通过，Core项没有skip。第一次PM浏览器temp路径使Chrome Unix socket超长，留 `browser-proof-long-path.log`；改用本人assigned `.local/bt/` 短temp后通过，未改产品代码。

证明前置输入为已迁移中心/Node、实际初始化、显式身份/Binding/A/B/Draft/Core/API及正常Push；仅复用已有system-manager隔离helper，未启动旧VM、未运行历史整矩阵、未声称宿主systemd或Bootstrap在本次重验。optional广泛app vet的原 `center_push_integration_test.go:616/695` stopAgent/lostcancel诊断已记录于Worker证据；该文件相对baseline blob不变，本题未改，不能据定向PASS称全仓vet通过。Node A reset/读取、自动周期、持久同步监控、CRUD/Binding partial及其他既定后继边界不扩。

产品merge/Issue/tracking、Worker独立accept/自然final/精确archive读回及全部ignored保全后normal clean的最终事实仅在 [#1829](https://github.com/wcyws/xui/issues/1829)/[tracking #715](https://github.com/wcyws/xui/issues/715) 与原Role消息箱登记；不为追加SHA或归档流水另开PR。完整Worker ignored和PM本人ignored证据均保留并在终包给出完整位置，PM自身由Supervisor接受归档。
