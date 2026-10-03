# Node A 持久用量读取与显式周期重置

## 任务与分工（v1）

可验收结果：现 Nodes 选择真实 Node，按需 SSH 读取已持久四 scope；显式只清准确 Node A 本周期并原子保存 manual epoch，同一连续 owner 按当前 A/最近 B/本地到期实际施限；HTTP202 后手动读取真实 Task，另行显式刷新用量。产品与唯一 Worker 生命周期完整收口由 PM 负责。

Issue [#1831](https://github.com/wcyws/xui/issues/1831)，tracking [#715](https://github.com/wcyws/xui/issues/715)。integrating PM `PM10-1831`，直属 `SUPERVISOR`；唯一正式 Worker `WORKER-PM10-1831` 直属该 PM。唯一产品分支 `codex/pm10-node-a-traffic-1831`，基线 `147fddfedbf1a61358897ea547fa23f806c14eb6`。Worker assigned `/work/xui/.worktrees/pm10-node-a-worker-1831`，detached 于包含本合同的提交（精确 SHA、thread/turn/config 与启动回执在 Issue 和 PM `.local/pm10-1831/worker-created.json`）。Worker 初始 `gpt-6.1-sol/xhigh`、never/full：事务提交、同 owner 窗口、跨端失败收据与 Task 恢复共同变化，采用默认到上限内的中间档；无辅助 agent。

启动完整读取 docs/README 唯一链、USER_REQUIREMENTS、DELIVERY、本文件，以及 PRODUCT 的“两层流量与限制/流量计数清零语义/Node usage计量模式/中心保存与节点应用/Agent配置合同/Task列表API ownership”、ARCHITECTURE 总体框架/依赖方向/适配器注册节。catalog 按下列 Function 完整合同及直接 provider/consumer 读取，旧状态以本次获准合同修正；不展开已 accepted 历史 Role。通信使用 `/work/xui/tools/role-mailbox/role-mailbox`、共享 DB `/work/xui/.local/role-mailbox/state.sqlite3`，操作必须读 CODEX_ROLE_WORKFLOW 通信等待与续跑。首次核实际身份/环境/模型/权限/cwd/HEAD/列表可见并 report status；首次真实集成证据 report checkpoint，然后继续。反证交 PM 原位修合同，超授权由 PM 沿 Supervisor；仅等下级自然结束 turn。

涉及 C23-F04/F06、C02-F37/F38、N03-F14、N05-F08、N02-F12、N01-F01/F03、C29-F02、C00-F04/F05。永久 owner 不变。PM 独占所有 docs/catalog 与共享 composition；Worker 写下列产品路径及本人 `.local/`，证据由 PM 收入本合同。Worker 每验证一段小步提交；不另建 branch/PR。PM 负责独立 fixed-head 验收、唯一 PR、Issue/tracking/current、Worker 接受/自然 final/archive 读回、ignored 全量保全与 normal clean 回收。

## 精确路径

Worker 允许：
- `internal/node/agent/traffic_runtime.go`
- `cmd/xnode/traffic.go`
- `web/src/pages/NodesPage.tsx`
- `web/src/api/ApiClient.ts`
- `web/src/api/types.ts`
- `web/src/api/index.ts`
- `web/src/api/restApiClient.ts`
- `web/src/api/unavailableApiClient.ts`
- `web/src/api/mockApiClient.ts`
- `internal/contracts/traffic/reset.go`
- `internal/contracts/traffic/reset_test.go`
- `internal/node/state/counters/reset.go`
- `internal/node/state/counters/reset_test.go`
- `internal/node/agent/traffic_reset.go`
- `internal/node/agent/traffic_reset_integration_test.go`
- `internal/node/ipc/traffic/reset_handler.go`
- `cmd/xnode/traffic_reset.go`
- `cmd/xnode/traffic_reset_test.go`
- `internal/controller/traffic/node_traffic.go`
- `internal/controller/traffic/reset_node.go`
- `internal/controller/httpapi/traffic/node_traffic.go`
- `internal/controller/httpapi/traffic/reset_node.go`
- `web/src/features/traffic/NodeTrafficPanel.tsx`
- `web/src/features/traffic/NodeResetPanel.tsx`
- `internal/node/ipc/traffic/reset_handler_test.go`
- `internal/controller/traffic/node_traffic_test.go`
- `internal/controller/traffic/reset_node_test.go`
- `internal/controller/httpapi/traffic/node_traffic_test.go`
- `internal/controller/httpapi/traffic/reset_node_test.go`
- `web/tests/NodeTrafficPanel.component.test.mjs`
- `web/tests/NodeResetPanel.component.test.mjs`
- `web/tests/NodesPage.component.test.mjs`
- `web/tests/restApiClient.contract.test.mjs`

PM 独占共享装配及直接集成测试：
- `internal/node/agent/run.go`
- `internal/controller/app/controller.go`
- `internal/controller/app/start_controller.go`
- `internal/controller/httpapi/router.go`
- `internal/controller/httpapi/router_test.go`
- `internal/controller/app/node_traffic_integration_test.go`
- `internal/controller/app/node_reset_production_test.go`

本次所有文档只由 PM 落盘；具体授权为 Supervisor v1 `implementation-scope.json` 的 document paths / extra docs，catalog 22 行/字段及 F37/F38 DecodeJSON 正反边删除、F01 两路由/Services 事实补齐。既有业务/fallback删除没有授权。

只读复用：counter Get/AddDelta/List、core WithStateTx/Meta、共享 snapshot/command/task/bundle、原 F11/F12、polling/StoreSnapshot、quota/Core 算法。禁止所有 migration、go.mod/go.sum、工具#1821、PRODUCT/DELIVERY/routes/user/module-map/reference manifest 与保全树/ref/bundle/VM/shared .local 写入；保留 readonly Snapshot/readiness，自动周期和完整中心 snapshot 持久化仍后继。新测试清单是允许候选，不要求写齐。

## PM 实读接缝与装配签名

PM 实读 `traffic_runtime.go`：现 owner 串行 Apply/A/B/confirmation/tick，reset 在同循环新增 channel 请求；原 `reconcile(false)` 已有当前候选下 A false→true 的受控重建。`counters/repository.go` 精确行与 `core.WithStateTx` 支持同 tx cycle/epoch。`reset_client.go` 的本进程 admission、原 Dispatcher、取消后持久收尾与旧任务 unknown 可复用其模式，不修改通用 Task。

实证修正：`telemetry/store_node_snapshot.go` 已导入 controller/traffic，traffic 直接导入 telemetry parser 将形成循环依赖。PM 在 `app/controller.go` 注入小函数：先调用原 `telemetry.ParseNodeSnapshot(raw)`，只将成功 traffic section 的 Value 交领域；领域核 source/目标，原 parser 完全只读。它不是新 parser/cache/store。

为共享装配冻结下列公共 seam（内部方法由 Worker 自主）：

- `traffic.NewNodeTrafficReader(nodes, runner, parse)`；parse 为 `func([]byte) (trafficcontract.TrafficContributionSnapshot,error)`。service 暴露 `GetNodeTraffic(context.Context,string) (NodeTrafficView,error)`；NodeTrafficView 原 snapshot 六字段加 read_at。
- `traffic.NewNodeResetService(nodes, runner, creator, store, dispatcher)`；复用现 `PolicyNodeReader`/`EligibilityRunner` 和 Task store 小接口。暴露 `ResetNodeTraffic(context.Context,string) (task.Task,error)`、`HandleTask(ctx,task) error`、`RecoverInterrupted(ctx) error`，常量 `NodeResetTaskKind`。
- HTTP `NewNodeTrafficHandler(reader)` / `NewNodeResetHandler(resetter)`；接口名 `NodeTrafficReader` / `NodeTrafficResetter`，bodyless 路由由 PM 注册，31→33。
- `ipctraffic.NewNodeResetHandler(owner)`、`trafficcontract.NodeResetCommand`；owner 的 `ResetNodeCycle(context.Context,trafficcontract.NodeResetRequest) (trafficcontract.NodeResetResponse,error)`。八字段安全 DTO 可直接由 owner 投影；不得将内部 source/Plan/Core路径穿过 wire。

PM 会提交四个共享装配文件（RunAgent、BuildController、StartController、router）供 Worker 实际集成取版；其余公共函数名有实证不适合时先交 PM 修本合同，普通内部实现自主。

## 冻结读取合同

`GET /api/v1/nodes/{id}/traffic` bodyless，path是唯一目标。PM10 service先经同库 NodeRepo.Get，复用同一个 SSH manager的 `Run(ctx,nodeID,"xnode snapshot --json",nil)`；先检查 transport/ExitCode，再用现 C22-F03。只消费 `Traffic.Error=nil` 且真实目标与 `Traffic.Value.NodeID` 匹配、来源为 `persisted_node_counters` 的 traffic值。其他五段独立失败及缺/坏 runtime_confirmation 不否定这份已提交计数；整份协议不合法则原parser失败。

返回 common envelope 内 NodeTrafficView：**原六字段 `node_id/source/node/clients/inbounds/outbounds`，另加 `read_at`**。`read_at` 是 Controller本次成功读到数据的 UTC RFC3339Nano时间，绝不是 Core采样、source更新时间或全源原子时间。Node原字段为 inbound_total/outbound_total/cycle_usage/updated_at；三方向组为 scope_id/uplink_total/downlink_total/cycle_usage/updated_at；全部int64与原行时间保持。网页沿现 lossless-json/DraftNumber/BigInt显示精确bytes和便读单位。

Node两个历史通道是入站合计、出站合计；A cycle_usage是已经按当时有效 mode提交的用量，不在网页按当前mode从lifetime重算。现 NodeQuotaEditor 继续显示**中心已保存** mode/额度，该值不能冒充本次Node实际计量策略。方向组cycle是本地持久计数，不是全局Client B周期；B账本继续原Clients读链。

- Node=null表示准确Node计数缺失，A不可用；保留实际存在的clients/inbounds/outbounds，不补Node零行。正常[]与失败分开。
- 旧/很久未变的行保留值与原时间，标明“已持久记录；采集完整性和新鲜度未证明”。不使用90秒readiness规则丢弃累计，也不因刚读取或 reset更新了行时间宣称fresh采集。没有 collection-success来源就不添伪采集时间/完整状态。
- transport/非零退出/版本或结构/traffic错误/来源目标失配返回安全错误，UI当次unavailable；已存在旧读值只作为有原read_at的旧观察保留，不当当前值或填0。身份不存在404；依赖/远端观察不可用503；真实内部存储失败500沿common映射，不泄漏cause/stdout/路径。
- GET不写Node或中心状态、不调用F04/F11/F12、Stats、Push、reset；没有新Controller快照store、自动polling、缓存或重试。已有背景采集/贡献polling是独立流程，不归因于GET。

## 冻结周期事务与 epoch

保持 catalog `CounterRepo.ResetCycle(scope, epoch)`；本次 scope只允许准确 `{Type:"node",ID:authoritativeNodeID}`，epoch由同 Node owner生成 UTC `time.Time`，请求没有epoch、scope、reset-all或client输入。

新方法位于 `internal/node/state/counters/reset.go`，复用现 `core.WithStateTx` 的同一个 `*sql.Tx`：

1. 对**已有**准确Node行只 SET `cycle_usage=0` 和 `updated_at=epoch`，使用当前列RETURNING返回原结构。未匹配现存行时返回NotFound，不能Upsert/修补已有库。
2. 在同一事务向 `node_meta` UPSERT PM10领域 key `traffic.node_cycle_epoch`，value=epoch的UTC RFC3339Nano，updated_at按同次写入；值表示最后一次成功manual reset时间。必须在该Tx执行SQL，不能分开调用另一个连接的Meta.SetMeta假装原子。
3. 只有整个事务nil error才报告提交成功；任一步失败回滚周期与epoch，保原cause。不引入自动retry。epoch与counter分别成功不能当完成。

只改变此Node的CycleUsage/行写入时间及此单项manual epoch。Node两通道历史、两个LastRaw、XrayBootID、所有其他scope的lifetime/cycle/raw/boot/time、中心B账本/水位/原来源时间、A/B策略、身份/Binding/Draft/Bundle/运行标识均不作为reset写入目标。记录epoch不赋予读取或后续采样新的gate；旧库缺该key表示尚无已知manual reset，不补日期或初始化，原counter读写仍工作。

epoch不是Core boot、request_id、Task ID、策略content ID或定时周期版本；不用于跨请求排序/防重/分时记账，不扩成每counter字段，不让未来scheduled reset成为本次依赖。原manual操作只清**已持久周期**；没有对未采集流量进行实时截断或分时归属承诺。后续非reset Stats增量沿原同boot/raw算法和提交顺序进入当前周期；reset不主动采集来挪动raw baseline。因实际限制恢复需要受控重建Core而自然改变raw/boot，仍由既有增量逻辑保持XUI历史，不能误称reset SQL改了baseline。

## 同 owner 的真实运行接续与安全输出

RunAgent把 `traffic.reset` handler注入**现有** continuous owner；请求与独立Apply、A/B接收、tick、confirmation共用队列/排空。N05-F08业务在 `internal/node/agent/traffic_reset.go` 同owner执行；这是本次给PM10明确授权的PM01接缝，无须再造domain转发服务/回调框架只为满足目录名字。

先核明确本机目标、取消与已有counter，再执行上述短事务。**提交后**只用现 `reconcile(false)`读取原 immutable认证source、effective最近A/mode/B、准确零周期与新的now，执行F01/当前候选/F05。原收据仅在同一仍有效连续窗口内使用；失配/partial/受控恢复和blocked保持原1805/1809/1811规则。blocked或缺source不禁止准确counter周期独立提交，但执行unavailable且不解锁/无限重建；需要后继原显式Push建立有效窗口。

A耗尽→允许需要恢复业务handler时，复用现Node false→true分支：当前过滤候选与旧运行文件不同则走原完整来源+当前限制的受控重建，再F05。最近B的disabled/quota拒绝及本地到期仍生效；不能重启含被禁用户的旧文件，不能直接把enforcement row allowed改成true，不能用保存或旧Complete宣布已放行。独立Apply仍Previous=nil；确认链仍只认本人的有效连续窗口，不扩大旧Push unknown确认范围。

新 PM10共享小型DTO放 `internal/contracts/traffic/reset.go`，不改command/snapshot/task/bundle wire：

```json
{"node_id":"node-1"}
```

stdin/payload精确一字段，必需非null字符串，拒绝别名、额外scope/flags/epoch、重复字段及尾值；Node身份不匹配写前失败。CLI `xnode traffic reset --json` 使用canonical AgentConfig、原forwardCommand，原response先完整输出，失败仍非零退出。

Node安全data固定八字段：`node_id/reset_committed/reset_epoch/node_cycle_usage/execution/enforcement/recovery/failure_phase`。提交为null/false/true：null未取得提交证明，false仅确知未开始事务，true仅整个事务成功；true时epoch为本次已提交时间、node_cycle_usage=0表示本次提交点值，其他情形二者null。执行为not_started/complete/unavailable/partial/error；safe enforcement/recovery复用现trafficpolicy安全投影，不能输出内部Plan、原配置/maps、认证、API/binary/config路径。`Complete`只证明本次对应运行代的限制执行，不能推出所有用户允许或当前页面读取时仍为0。

失败cause留Go错误；common已有ok=false+有效data，CLI非零退出不能令Controller丢掉其中真实commit。Controller核本次固定目标/CLI关联、八字段语义及原安全报告，不把不合法或不匹配stdout拼成收据。transport/protocol不确定保received=null/transport_error；收到可信失败data则保其commit/partial/recovery，与传输错误同时保存。恢复成功也不抹去本次原失败，不把其Task转成无错成功。

## HTTP、Task 与现 Nodes 消费者

`POST /api/v1/nodes/{id}/traffic/reset` bodyless，不解释body ID/options。先同库Node身份检查，在原Dispatcher.Enqueue内由原TaskCreator创建 `kind=node.traffic.reset`、明确`node_id`、原九字段queued Task，并保存本进程一次性的taskID→精确nodeID admission。执行只取该admission，不能从持久payload/旧Task重建reset输入。现SSH manager一次固定Run+JSON stdin；中心不清A、不触发B reset或改策略。

安全payload为 `node_id/outcome/received` 和可选固定 `transport_error`，queued时received=null。outcome按真实阶段为queued/resetting/completed/reset_failed/enforcement_failed/cancelled/unknown；progress=0，不造phases/logs/百分比。仅可信received.reset_committed=true且本次执行完整无错才能Task success；Node commit但限制失败保true和报告，Task failed。未取得收据不能根据后来读到cycle0猜本次提交。

本进程旧queued/running在现StartController、原单Dispatcher启动前只分类failed/unknown，保已持久received，不发SSH或自动重放；取消后不启动新mutation，已接受/已执行的结果按原Task持久收尾，排空后才关SSH/DB。无需修改Task schema、generic registry/runner/重试或新增dispatcher。

Nodes仍使用真实列表中的所选ID；在原A编辑旁增加独立 `NodeTrafficPanel` 与 `NodeResetPanel`。首次选择/显式“读取节点用量”只调用GET；显式“重置此Node A本周期”展示清楚目标和“历史/用户B保留，其他限制仍有效”，一次点击表达操作意图，不增审批。202只显示原Task ID/queued；“读取重置Task”只按原ID、kind、目标关联解析本域typed结果，通用Tasks页仍opaque。另一个“刷新用量”显式GET，不自动刷新、poll、retry、reset或Push。切换/卸载后旧response不得覆盖新目标；错误保Node/A未提交输入、原Task关联和旧观察时间。

## 固定 Reference 实读与采用/不采用

所有所读文件均从固定官方raw取得并SHA256记录；本地所读文件逐字节匹配。只在本人允许的reviewer/reference写源副本，没有动shared reference checkout。Xray HEAD另核等于pin；几个面板checkout的旧Git元数据不可用于本轮HEAD声明，采用固定官方文件身份，不修复其Git目录。

| 固定源码与定向实读 | 本次判断 |
|---|---|
| Xray `5ca6f4b7d4dc20a881d4330e498892697627ec0c`：[Stats QueryStats](https://github.com/XTLS/Xray-core/blob/5ca6f4b7d4dc20a881d4330e498892697627ec0c/app/stats/command/command.go#L154) | reset=true实际Set(0)，false只读取。采用非reset采集和Node持久增量分工；manual A不能拿Core raw清零代替XUI cycle清零。上游Stats没有XUI历史周期合同 |
| Remnawave backend `b22970cc88481a7e278b5767721672a18f8b2ada`：[Node reset](https://github.com/remnawave/backend/blob/b22970cc88481a7e278b5767721672a18f8b2ada/src/modules/nodes/nodes.service.ts#L170)、[Node计数repo](https://github.com/remnawave/backend/blob/b22970cc88481a7e278b5767721672a18f8b2ada/src/modules/nodes/repositories/nodes.repository.ts#L164) | 明确Node目标、更新持久used量；说明manual reset不天然要求epoch体系。采用对象与计量责任分开；拒绝把它中心计数=0/boolean成功套成XUI节点已执行或历史/raw保留证明 |
| 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e`：[人工reset与writer](https://github.com/MHSanaei/3x-ui/blob/2730e4d071ae7d05225d44930463fccfa89b630e/internal/web/service/inbound_traffic.go#L643)、[整体reset时间](https://github.com/MHSanaei/3x-ui/blob/2730e4d071ae7d05225d44930463fccfa89b630e/internal/web/service/inbound_traffic.go#L796)、[运行apply](https://github.com/MHSanaei/3x-ui/blob/2730e4d071ae7d05225d44930463fccfa89b630e/internal/web/service/inbound_traffic_apply.go) | serial traffic writer、持久last reset time、事务后remote action有实际源码；采用“持久周期动作与后续实际动作分开”，据XUI同owner约束收敛接法。拒绝清全局贡献/基线、直接enable用户、商业模式、跨Node全reset或复制代码 |

这是参考与XUI合同结合后的技术推论：timestamp marker足够履行本次epoch合同，不等于所有参考都使用相同epoch。面板某些业务不同不构成用户必须决策的冲突。完整Source URL/commit/hash/local匹配见 `reviewer/reference/sources.json`；inbound.go/xray.go等额外取得文件仅用于定位，不宣称全仓逐行审核或复制外部代码。

## 最小生产证明与合理披露

PM/Worker 只围绕本结果证明核心状态转换，不重做已验历史矩阵；PM 独立验收下面三项。

1. **先证明最不确定接缝：真实Node SQL→同owner reset→F01/F05。** 用生产migrations/DB、canonical Agent、实际CLI/UDS和固定官方Xray；真实VLESS/HY2流量使A耗尽、业务新连接拒绝。明确A reset后已知周期事务为0、epoch同提交，历史/raw与B保留；当前B允许的用户恢复新连接，当前B拒绝/到期的另一用户继续拒绝，管理API/SSH保持可用。Core重建若发生记录真实boot变化与报告；再有真实流量后cycle继续计新增、历史延续。用实际Core/连接/SQL事实，不能timer、mock report或call-count冒充执行。
2. **证明准确事务保留/失败。** 一次真实SQLite失败（如隔离库epoch写入trigger失败）验证counter与epoch一起回滚；缺counter保持NotFound/不补零。同库重开验证已成功epoch/cycle和历史/raw/其他scope。没有额外全migration矩阵或coverage要求。
3. **证明正常用户入口与unknown。** 正常Controller同DB/共享SSH/单Dispatcher/HTTP和实际嵌入SPA，选择真实Node、读取四scope及原时间、显式reset→202→exact Task手动结果→明确GET刷新。包含一个真实离线/丢结果路径：无可信回执显示unknown，不自动重发；旧queued/running在Controller重开只分类，不再reset。已有可信Node commit但执行不可用的data必须可经非零CLI/Task保存显示，且不冒成功。页面大整数/null/旧行/失败保输入与迟到目标可用现UI惯例的最小证据，不新增mock成功或后台loop。

GET纯读由真实来源/调用链及有界同库观察证明；已有后台写入应独立披露，不能要求无关后台停止才假称全系统原子。当前计量完整性未知、按需读取在线要求、配置已Push的source前提、官方Core实际版本/资产digest、隔离system-manager或真实systemd的实际边界都写清；受控service fixture不称宿主systemd验收。没有必要为本题重新安装/回收父保全VM，PM仅使用其新获派且获准的验证环境。

最小定向编译/测试/SPA构建与生产浏览器证明由实际修改链决定。满足功能证据即收口；不造安全/健壮性专项、全量lint、大矩阵、无限恢复或新治理gate。


## 验证、交接与剩余边界

先证明真实 SQLite 周期/epoch→同 owner→官方 Core，再闭合读取/Task/Nodes。Worker 可复用既有生产 fixture/helper，但不改旧验收文件；需要生产注册时取 PM composition 提交。共享资源只读，所有新证据/脚本/临时依赖保存在本人 assigned `.local/`，最终列出所有 ignored 位置。服务管理隔离实际官方 Core，披露并不证明宿主 systemd/Bootstrap；不启保全 VM。

PM 已核上列固定 Reference artifacts SHA256 与原 sources.json 一致并实读 QueryStats、3x-ui reset/writer/事后执行与 Remnawave Node reset。采用明确目标、串行持久事务与执行结果分离；不采用清 raw/history、跨节点全 reset 或无条件 enable。读取 Node null/旧行/int64/来源时间由真实出口保持；最小 public-seam/浏览器证据足够即完成，不追加大矩阵。

完整 Controller latest/history snapshot、自动周期、持久同步监控与其他 unknown 不由本题交付。无当前用户待决策或获准未完成债。Zcode 无独立划算非关键包，本题事务/owner/执行/生命周期留 Codex；Worker 不读取或等待 Zcode。

## PM独立验收与交付

PM在固定产品head `8b2fb0292f9ce1013e19619e8eaf68c0c81a26ca` 独立审核调用链与实际执行。25个Worker产品/测试文件与其最终 `8f615608e2aa1782e7800fbf1f8c9e5b729e8a51` 逐blob相同；PM独占7个composition/直接验收文件，后续current文档不改变产品blob。原22行catalog delta加Supervisor F01/F02补齐共24行80字段，源CSV/MD逐字段匹配；17条新增、5条删除direct edges含两条bodyless→DecodeJSON，caller/callee两端一致，所有变更在一次授权路径内。永久owner、模块、migrations、原snapshot/readiness/F11/polling与公开发行不变。

- `TestNodeResetRequestExactTarget`、`TestResetCycleAtomicPreservationAndReopen`：精确输入、真实SQLite cycle/epoch同事务、epoch写失败整体回滚、缺准确行不补0、同库重开及history/raw/boot/其他scope保留，全部PASS。
- PM生产测试 `TestNodeResetRealSSHCore` PASS 19.26s，`TestNodeResetRecoveryNeverReplays` PASS 0.04s，无SKIP。实际Controller/migrations/共享SSH/CLI/UDS/连续Agent/官方Xray真实VLESS流量耗尽A后拒绝；明确reset提交epoch/cycle，允许用户恢复新连接，disabled/expired继续拒绝，history/B/原Bundle保持，后续增量进入当前cycle。真实已执行但丢SSH结果的Task为failed/unknown，无自动重发；移走真实source后，周期已提交但执行unavailable的原data经非零CLI保存在failed Task。启动前旧queued/running只分类unknown且保既有可信receipt。
- PM从同产品源码构建正常Controller executable与其嵌入SPA，用同真实环境运行浏览器。最终 `TestNodeResetEmbeddedSPA` PASS 15.01s，无SKIP：真实Node选择→四scope读取→bodyless POST202→exact Task手动GET→显式用量刷新；另实证source缺失时网页分别显示“已提交重置”与“unavailable/enforcement_failed”，A未保存输入123456789保持。没有自动Task读取、用量刷新、retry或Push。Go overlay只替换测试入口及嵌入构建产物，不替换产品handler/provider；浏览器使用实际HTTP而非route mock。
- Web `npm run build`（TypeScript+Vite）与REST合同、NodeTrafficPanel、NodeResetPanel、原NodesPage组件测试PASS；组件fixture仅补大整数9007199254740993/9223372036854775807、Node null仍保方向组、旧时间、失败保旧观察/输入/Task与迟到目标隔离，不冒充生产执行。router定向测试PASS，两个实际新路由的身份404也经production Services核实。

PM完整命令、日志、源码审阅/范围审计、构建产物和浏览器截图保存在本人 `.local/pm10-1831/`；真实成功及失败fixture保存在 `.local/t/`，最终浏览器fixture为 `ar-3175378800`。官方Xray为26.7.28 / 5ca6f4b，binary SHA256 `64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d`。本次实际协议为VLESS，不将已有HY2历史算成本轮；已有system-manager fixture隔离实际Core，不称宿主systemd或Bootstrap证明，不启动保全VM。A/B/身份/配置及已Push完整source为明确预备输入；持续采集会独立更新raw/boot/时间，reset SQL保留与后续正常计量需分别理解。GET只读持久观察，不证明采集freshness/完整性。自动周期、完整中心snapshot持久化及持久同步监控仍不在本题。

产品合并、Worker独立接受/自然终态/归档读回和所有ignored完整保全/normal clean回收的精确终态留 [#1831](https://github.com/wcyws/xui/issues/1831) 与 [tracking #715](https://github.com/wcyws/xui/issues/715)，不提前将Ready或setup当成整个目标完成。PM最终交付包含自身全部ignored位置，归档PM由Supervisor负责。
