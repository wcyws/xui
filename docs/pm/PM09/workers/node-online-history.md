# 正常 Statistics：每 Node 在线 Client 身份接收历史 — #2077

当前后继：[#2079 Dashboard跨Node最近已保存身份去重](../../PM16/workers/dashboard-online-overview.md)已由integrating PM16直接消费各卡原详情，PM独立正常生产亲验取该唯一任务；本题已交每Node接收历史/完整raw与原独立亲验保持。以下#2077冻结与验收按原版本复用，其中root/手动切capi只属于原周期；当前用户已完成手动接续、后续自动安排取STATUS/#1403。自然人数/精确连接/入口归属与F07专属来源及calendar/reset/当前执行仍原owner。

## 结果、责任与版本

合同 v1，源基线 `5413250b0ffcd19c140d0fd4751d87e864556c19`。唯一 [#2077](https://github.com/wcyws/xui/issues/2077)，领域 [#805](https://github.com/wcyws/xui/issues/805)，持续目标 [#1403](https://github.com/wcyws/xui/issues/1403)。Integrating `PM09-2077` 直属稳定 `SUPERVISOR`；唯一跨域授权 `/work/xui/.local/supervisor-online-history-20261016/assignment.md`，自然周期边界为同目录 `cycle.md`。永久 PM09 telemetry、PM16 Web、PM00 router ownership 不变。

一次结果：原完整 raw 接收历史 → 原 resource-history GET 增加 `xray_online` → 正常 Statistics 原资源面板显示每点原 ClientID 列表/去重身份数、来源与观察/接收/读取时间、真实续页和同库重开。复用 #2075/#2076 来源与 #2067 历史链，不重做 #2060 至 #2076，不新建 writer、采集、schema 或 endpoint。C01-F38/C22-F07/C29-F11 与 C02-F01 附属 HTTP 是索引，不拆 Function 派工；无获准未完成债。

本 Role 用户要求/提醒：完整读适用 spec/真实 provider-consumer/固定 Reference；未知与失败不补零，旧点不冒现在在线、自然人数、IP、连接数或业务成功。接收范围不冒 Node 发生期，两点不推中间上线/下线时刻、持续在线或时长。普通实现自主，关键业务/ownership 冲突、缺允许路径和未授权业务删除沿 Worker→PM→SUPERVISOR；checkpoint 纠偏非审批，未阻塞继续。已 accepted/独立文档 Supervisor 不恢复管理；禁止辅助 agent，不用 Docker。当前 root Supervisor 是前任正常自动创建的继任；本周期及必要收口后由用户手动跨用户 capi，不再自动创建下一 Supervisor，现在不迁移或复制认证。

PM assigned `/work/xui/.worktrees/pm09-node-online-history-2077`，唯一产品分支 `codex/pm09-node-online-history-2077`。唯一正式 Worker `WORKER-PM09-2077`，parent `PM09-2077`，由 PM 分配 `/work/xui/.worktrees/worker-pm09-node-online-history-2077`，从本合同冻结提交 detached 启动，返回提交供 PM 集成；不另建 Issue/branch/PR。PM `gpt-6.1-sol/max`，Worker 初始 `gpt-6.1-sol/high`：来源、业务及接口已核清，余下是有界读侧集成及最小正常运行材料，采用 current 默认。配置后续只按 DELIVERY 沿原 thread 自然新 turn 保持或升档。

root 自有 HOME/CODEX_HOME/认证、never/full；PM 原生非空 turn/config/列表和 clean 基线已实核，原始入口 `/work/xui/.local/node-online-history/pm/{self-live,self-metadata,self-list,self-native-config,active-role-bindings}.json`。Worker 创建/首次核验回执及后续精确版本取原 Issue/消息箱，不预写 materialized。统一 `/work/xui/tools/role-mailbox/role-mailbox`、共享 `/work/xui/.local/role-mailbox/state.sqlite3`；首次核验后 status，首次真实集成 checkpoint，完整结果 delivered 后简短自然 final。通信取 WORKFLOW 的连接/回执报告/管理/收口适用章节。

## 唯一启动与完整适用正文

assigned `docs/README.md` → USER_REQUIREMENTS → DELIVERY 完整启动范围 → 本合同；PM 另取 PM_INDEX/PM09 README。GITHUB、WORKFLOW 按动作完整读。直接读 PRODUCT 产品定义、P0、Controller 运行、高级身份、中心保存与应用、两层流量/清零、Core/Agent、Dashboard readiness、非目标/不可违反边界；ARCHITECTURE 总体/Controller runtime/Node 历史/依赖方向；STATUS 当前协调/相关能力/主链缺口/保全；DELIVERY_STAGES 遥测纵向链。

PM09 README 目标/边界/在线与 resource-history；PM16 README/WEB/PLAN 的 Statistics、online 与剩余；完整读 `node-online-observation.md` 和 `node-resource-history.md` 的当前合同正文，旧验收按未改版本复用、不通读重跑。catalog README，完整适用 C01-F38/C22-F07/C29-F11/C02-F01 附属 HTTP，以及直接 provider C22-F03/C01-F07/C22-F06；CSV/MD 同文核对后读一次，以真实代码核直接边，不把规划边当生产调用。

真实起点：`telemetry/{resource_history,parse_node_snapshot,observation_view,saved_observation,poll_node_snapshot}.go`，`store/snapshots/traffic_history.go`；`dashboard/node_resource_history.go` 及同名 HTTP、app/controller.go、production_polling/router；StatisticsPage、NodeResourceHistory/Chart/Details、types/restApiClient 与现 SavedXrayOnline 校验。writer/parser/guard/root/router 只读复用，不改来源或原错误规则。

## 固定 Reference 与取舍

PM 已直接读下列函数及其调用流程，并核实际文件等于固定 blob，证据 `pm/reference-read-check.json`；Worker 本人也须直接读。共享 checkout 只读，命令级 safe.directory，不改全局 Git：

- `/work/xui/reference_projects/Xray-core`，26.7.28@`5ca6f4b7d4dc20a881d4330e498892697627ec0c`：`app/stats/stats.go:GetAllOnlineUsers`、`online_map.go`、`command/command.go:GetAllOnlineUsers/GetStatsOnline`。实际只返回 Count>0 身份 key，IP refcount 不是连接数；本题沿已交精确 ClientID 映射，不改 Core 或重做 producer。
- `/work/xui/reference_projects/MHSanaei__3x-ui` @`2730e4d071ae7d05225d44930463fccfa89b630e`：`internal/web/controller/node.go:history` → `service/node.go:AggregateNodeMetric` → `metric_history.go:append/aggregate`，`frontend/src/pages/nodes/NodeHistoryPanel.tsx:fetchSeries/refresh`。采用实际 Node/metric/原时间和正常 API 消费；拒绝平均分桶/固定60点冒全范围、Number补零、失败回空、15秒新 timer、内存层/retention 平台。沿 XUI 已有持久 raw/原安全 DTO/固定上界分页完成最短消费。

Remnawave 活动缓存与求和不能替代精确身份观察，旧来源判断按 #2075 已核版本复用；本题不重查或采用其 online 定义。无新关键业务选择，不请用户设计 UI。

## 精确范围 GET 与安全 wire

原 **`GET /api/v1/nodes/{id}/resource-history?resource=system|xray|xray_online&from=...&to=...&limit=...&cursor=...`**，bodyless、common envelope/request_id，成功和失败 `Cache-Control: no-store`。原 system/xray、traffic/scope/B/mode 参数、DTO 和行为保持；无新 route 或生产 composition 变更。

1. resource 必需，准确三值；from/to 必需带时区 RFC3339/Nano，正规化 UTC、from<to、严格 `[from,to)`。limit 省略200、显式1..500；cursor 省略初页、显式非空。重复/空/畸形值或 cursor 不匹配400 INVALID_ARGUMENT；沿现参数解析，不加别名。
2. 合法参数/cursor后 Node.Get，再同库 C01-F38 QueryTraffic。Node缺失404，provider缺失503，真实SQL/存储时间/完整raw/parser/成功关联段目标破坏500 INTERNAL_ERROR/generic、无部分页，内部保原cause；不跳坏点、不把读错回空。traffic/system/xray独立段失败不遮合法online，完整校验/目标guard不弱化。
3. received_at/sample_id升序、初页最大sample-ID固定上界、严格keyset与limit+1真实续页保持。直接沿原v2 resource cursor，准确绑定resource/Node/正规化范围/上界/最后位置；xray_online与system/xray/traffic/scope/B互不通用，不无理由升级旧cursor。相同身份集合/时间的不同原sample仍逐个保留；显式重读才取新上界。
4. 每份raw先原ParseNodeSnapshot→observationTargetMatches→projectObservation，再选safe.XrayOnline；直接复用原安全映射，无raw反射或当前Client/Binding查询，不重建/裁剪历史身份。

HTTP200 data：

```text
{ node_id, resource:"xray_online", from, to, read_at,
  items:[{sample_id:decimal-string, received_at,
    section:null | {
      value:null | {node_id,source,revision_id,core_type,core_version,
                    observed_at,client_ids:[原ClientID...]},
      duration_ns:decimal-string,
      error:null | 安全xray_online原因码
    }}],
  next_cursor:opaque-string|null }
```

成功 value 七字段沿原值：source=`xray.stats.GetAllOnlineUsers`、core_type=`xray`、core_version=`26.7.28`；原排序去重非nil client_ids，不新增count字段，数量取长度。duration_ns沿现safe projection的精确有符号十进制string、非时钟；error沿现有限 `xray_online.{source_unavailable,not_enabled,unsupported,generation_changed,read_failed,identity_unknown,invalid}`，未知内部错误映射read_failed，不泄RPC key/IP/boot/路径/认证。

旧raw缺段固定 **section:null**，不造value/duration或补0；原可缺坏段沿现parser/safe projection为value:null、error=xray_online.invalid（parser既有的0耗时不称原成功采样耗时）。其它错误同样value:null，保安全原因及原可消费duration。只有成功且client_ids=[]才是可信0。items:[]表示本范围无接收记录/尚未采集，与存在sample但section:null或error清楚区分；没有旧配置回填。read_at是本页读取完成，received_at是原中心接收，observed_at是原Node观察，各自显示。

附属 `GetXrayOnlineHistory(ctx,nodeID,NodeResourceHistoryQuery)`（或等价最小方法）归C22-F07，共用原NodeResourceHistoryReader/DTO/QueryTraffic/projector；HTTP原接口增加本方法并按第三resource分派。无新层、cache、writer或时态状态机。

## 正常 Statistics 消费

原资源面板选项加“在线 Client 身份”，共享真实Node选择、独立原resource/from/to/limit及显式查询/重读/继续加载。初始不查，无新timer。说明UTC接收范围、每点历史身份观察而非连续状态轨迹；不跨Node合计、追人、累计会话或推在线时长。

按实际received_at画离散身份数点，成功每点取原列表长度；成功空画0，缺段/错误不画0，不插值/连线/平均/抽样/相同值去重。表及完整可读详情显示原sample_id、全部ClientID、source/revision/Core/version/observed_at、received_at/read_at、duration/状态；不是只给opaque JSON。保已加载数量/首尾时间、还有记录/本次快照耗尽，首批不冒整个范围。每页read_at按原面板语义表示最后读页，原点的observed/received时间不改写。

原source含ABA/Node/resource/范围/limit/显式重读/续页/unmount隔离迟到；续页失败保原点/cursor/未读完和显式恢复，重读取新上界。system/xray和独立traffic/scope/B/mode正常行为保持。REST校验真实匹配的resource/Node/范围、nullable段/安全online字段和精确时间/整数，必要时在原文件内提取同一validator，原Node详情验证不变；mock/unavailable诚实不可用。

## Worker 精确代码与材料允许路径

Worker单写下列代码/必要最小验证，PM单写所有docs/catalog；不授权整个目录：

- `internal/controller/telemetry/resource_history.go`、新 `resource_history_test.go`；仅确需同一安全online映射最小复用时 `observation_view.go`、`observation_view_test.go`，不改旧语义。
- `internal/controller/dashboard/node_resource_history.go`、新 `node_resource_history_test.go`；`internal/controller/httpapi/dashboard/node_resource_history.go`、新同名test。
- `internal/controller/app/node_resource_history_integration_test.go`；`internal/controller/httpapi/router_test.go`仅必要现接口适配/本route证明。生产root/router只读。
- `web/src/features/statistics/NodeResourceHistory.tsx`、`NodeResourceHistoryChart.tsx`、`NodeResourceHistoryDetails.tsx`；`web/src/pages/StatisticsPage.tsx`仅本题说明/必要最小接线。
- `web/src/api/types.ts`、`restApiClient.ts`、`node-resource-history.test.ts`；`ApiClient.ts`、`index.ts`、`mockApiClient.ts`、`unavailableApiClient.ts`仅确需现方法类型/诚实不可用适配。
- `web/tests/NodeResourceHistory.component.test.mjs`、`StatisticsPage.component.test.mjs`仅必要受影响回归；`web/src/styles.css`仅本面板必要样式。
- 新 `tools/verification/node-online-history.py`、`node-online-history.browser.mjs`、`node-online-history.example.json`，按需不强制全建；只读复用旧online-observation/resource-history helpers，不改旧proof。普通自有.local/build可用；持久材料独占 `/work/xui/.local/node-online-history/worker/`。

禁止修改Node/Compiler/Stats/Apply/Agent/流量算法、store/schema/migration/poller/F11/F12/latest/readiness、Task/SSH、其它页面或保全资源；无新timer/writer/聚合/retention/依赖升级/平台。无业务删除授权，必要删除先说明作用/原因/影响，沿原链处理；缺路径给准确文件/变化/原因，不自行扩权。

## 随交参数化材料与派工前独立输入

交可直接运行的入口、样例、准确命令和前提；最小CLI接受 `--input --out --db --key --profile --binary --node-binaries --core-binary --playwright-module`，可明确浏览器executable参数。输入JSON键固定为 alias/resource_tag/http_port/api_port/vless_port/socks_port/target_port/inbound_id/client/marker/from/to/limit；client是原CreateClient字段id/name/email/vless_uuid/hy2_auth/xray_user_stat_identity。动态NodeID只取正常创建回包。VM准备复用#2075已交InitNode/固定Core支持方式，客户端、Draft/Binding/Compile/显式Push使用正常入口；本题仅一条真实VLESS持流，不重做旧双协议/跨入口/代际全矩阵。

PM派工前已选不同Alder alias/原ClientID、完整新认证/稳定identity/marker/端口、独立新DB与key：受限 `/work/xui/.local/node-online-history/pm/{selection.json,oracle.json,controller-key.b64,preselection-hashes.json}`。selection SHA256=`3d504ef8d2eb7e32962722826fada450591f10e4d6699aba1732e074f3edbe52`，oracle SHA256=`9fc7801717f681028d8f832d8476a3bfa6ee714d95cff4f0f442d33cfaf77ef5`。预期非空恰原client.id，关流成功后[]；原raw对应三时间/固定上界limit1与半开边界、重开保持、GET完整逻辑DB/schema保全口径均预定。DB=`pm/controller.sqlite`、key如上，尚未建库；秘密不入Git/GitHub。Worker选择自己的不同输入/DB-key/端口，不读PM独立输入；PM不读Worker秘密输入替代独立选择。

最小充分证明：

1. 新正常embedded SPA Controller/默认30秒poll/原SSH-CLI-Agent，外部VM固定官方26.7.28实际VLESS持流跨默认poll，目标收到本次marker；至少一份可信非空history，关闭流后至少一份可信成功空history。不得seed在线/raw/history或用旧DB冒新证明。保存本次官方RPC/CLI/raw/DB/HTTP/正常Statistics的原字段、hash与真实流生命周期。
2. 正常资源面板选xray_online、limit1真续页，sample_id/七字段/数量/三时间/可读全ID/实际横坐标对应raw；准确半开范围，显式重读新上界。同DB-key新Controller/browser回看相同sample_id/received_at/observed_at而read_at独立。
3. 一次真实存储读失败→安全500→同页显式恢复；续页失败保已读点/原cursor/未读完。静态GET窗口全逻辑DB所有schema/表/列/行/BLOB相等，原GET不触发SSH/Task/写；原正常后台poll/计量独立分类，不声称整个进程零后台活动。
4. 未采集/空范围、旧缺段、错误/invalid、traffic失败但online成功、成功空、准确target/parser整页失败、resource cursor隔离及迟到，用最少公共reader/HTTP/REST/组件补证。合成输入标明，不扩真实Core失败矩阵。必要Go公共集成/受影响HTTP、REST/组件/TS/正常build足够，不全仓lint/coverage，不写私helper/call-count镜像测试。

Worker小步提交，首次真实集成checkpoint后继续；完整交付需固定commit、实际输入/命令/断言/输出/限制、provider-consumer、VM恢复与资源清单。PM先独立审spec/diff/材料输入断言和实际生产链，再本人用上述预选输入亲跑关键链；缺材料返原未accepted Worker补，不先accepted再长期代开发证明。

## VM、文档及结束边界

VM10.1.2.22控制已由Supervisor交PM；PM只读preflight保服务/端口/挂载和八关键文件入口 `pm/vm-preflight.txt`。正式Worker启动后VM唯一控制者为Worker，收到材料及明确交回后才由PM亲验，最终PM交回Supervisor。受限profile `/work/xui/.local/user-resources/node-test-vm-20261012.json` 不输出秘密；rootfs紧张，复用原#2075支持的/run暂存和固定Core，不改旧资源/服务/挂载。旧目录、CLI/Agent、配置、units、Core/state原字节保全、精确恢复及服务/端口退出须有原件，不打包整repo/node_modules；必要源码/binary/输入/失败史/DB-key在回收树前保全并给路径映射。

PM单写本合同/PM09 README当前任务；PM16 README/WEB/PLAN的Statistics/online/剩余；旧node-online-observation.md/node-resource-history.md仅current后继导航/边界、旧冻结和验收事实不改。全局STATUS本链能力/剩余及当前手动capi安排时态、ARCHITECTURE/DELIVERY_STAGES本链事实、API_COMMANDS原resource-history第三resource准确DTO/错误/兼容。独立文档Supervisor、通用Role规则、唯一用户原文/archive索引保持。

catalog四文件仅assignment所列：CSV/MD的C01-F38、C22-F07、C29-F11、C02-F01，字段input/output/responsibility/state_contract/debug_event/test/paths/active_worker_task/calls/called_by_or_actor；C22-F06仅共享形状/回归说明、system原义保持。真实直接edge若原已覆盖不造新边；module map仅PM09/PM16本结果outcome，534ID/永久owner/points/owned_paths保持。PM交实际字段清单、CSV-MD同文与双方边检查，不顺手清无关catalog。

整个目标须本人亲验、同一产品PR完整current/catalog、合并、Worker业务验收/真实终态/归档、必要资源/Git收口后才向Supervisor delivered；不止于准备/Ready，checkpoint非审批。跨Node去重、自然人数/连接/入口归属、其它F07专属traffic来源、calendar/reset与当前applied/执行保持原owner后继，本片不承诺。PM工作树由Supervisor验收后回收；PM不得创建Supervisor或迁移认证。

## 实际实现、材料与 PM 独立验收

Worker `0bf44816`/`e4dc4ad1` 已分别集成为 PM `63582bd3`/`7c9029e0`，14个实际代码/材料文件逐字相同；后续仅本题文档。生产附属方法准确为 `NodeResourceHistoryReader.GetXrayOnlineHistory`，原HTTP interface第三分派→同reader/QueryTraffic→完整parser/target/safe.XrayOnline；原root/router/producer/writer/schema/polling不变。PM独立完整spec/diff/provider-consumer与材料输入/断言审核入口 `pm/spec-code-review.json`、`material-final-review.json`，不能以Worker PASS替代本人判断。

可运行入口为[参数化driver](../../../../tools/verification/node-online-history.py)、[正常浏览器检查](../../../../tools/verification/node-online-history.browser.mjs)、[样例](../../../../tools/verification/node-online-history.example.json)。Worker准确命令/前提/失败史与必要源路径在 `/work/xui/.local/node-online-history/worker/delivery.md`，其run3完整正常运行按该版本复用；PM未改旧proof。PM本人以派工前封存Alder原身份/认证/marker、预选key和全新DB正常执行如下命令，driver退出0，三个Controller进程均正常exit0；binary由assigned当前代码 `CGO_ENABLED=0 bash web/build-production.sh`正常构建并嵌入SPA，build-inputs/provenance留精确hash：

```sh
/work/xui/.local/node-online-observation/pm/venv/bin/python tools/verification/node-online-history.py \
 --input /work/xui/.local/node-online-history/pm/selection.json \
 --out /work/xui/.local/node-online-history/pm/normal-run \
 --db /work/xui/.local/node-online-history/pm/controller.sqlite \
 --key /work/xui/.local/node-online-history/pm/controller-key.b64 \
 --profile /work/xui/.local/user-resources/node-test-vm-20261012.json \
 --binary web/xpanel-controller \
 --node-binaries /work/xui/.local/node-online-history/pm/bin \
 --core-binary /work/xui/.local/pm08-n04-f07-1524/xray \
 --playwright-module /work/xui/.local/node-traffic-history/worker/browser/node_modules/playwright-core/index.mjs
```

正常Clients/Binding/Draft/Compile/显式Push产生本次新身份与不可变来源，opaque NodeID实际回包为 `afa0b28ce82d04615dbc0c974faa4491`。外部VM沿已交#2075 supported InitNode准备/原固定官方26.7.28 Core，不宣称重验Bootstrap下载；原默认30秒poll真正建立历史，没有seed。单条VLESS真实目标收到预选marker，持流64秒/64次heartbeat覆盖以下两个非空观察，关闭后成功空；原ClientID为 `pm2077-alder-historical-client`，身份数取原列表长度：

| sample_id | 原client_ids | 原Node observed_at UTC | 原中心 received_at UTC |
|---|---|---|---|
| 1 | [] | 15:26:48.993266497 | 15:26:49.000045627 |
| 2 | [pm2077-alder-historical-client] | 15:27:19.000736229 | 15:27:19.007202366 |
| 3 | [pm2077-alder-historical-client] | 15:27:48.977144302 | 15:27:48.983536966 |
| 4 | [] | 15:28:18.980752415 | 15:28:18.988064182 |

均2026-10-16。本人独立 `pm/independent-audit.py` 对预选hash/oracle、官方RPC完整key/CLI、每份DB原raw SHA、七字段/原duration、HTTP精确页和正常DOM/图点/全部ID对应；SQLite固定九位与HTTP省略末零按同一纳秒时刻比较，不改变原时间。正常Statistics limit1初页/续页及显式重读从原上界1/2取得新1/2/3，关流后静态四页；半开首两点范围只含首点，同值两个非空sample均保留。完整可读详情/实际时间离散图已本人查看，缺错与成功空的公共测试另列，不用合成raw冒真实Core证明。

同DB-key新Controller/browser回看全部原sample_id/observed_at/received_at与七字段，页read_at独立前进。真实history表读错产生安全HTTP500/无data/request_id，原首点/cursor/read_at/未读完保留，同页显式重试恢复。主动fault DDL在纯GET窗口外，SQLite恢复表名规范化两处DDL引号的原件如实保留，所有表/行/BLOB不变；之后静态GET前后46项完整schema、22表全部列/行/BLOB严格相同。四种正常浏览器阶段共38条API请求均GET（7/11/10/10）；调用链Node.Get→QueryTraffic→纯parser/projector不SSH/Task/写，原后台poll/计量独立分类，不冒全进程零后台或穷尽内核exec审计。

必要公共Go资源/online同库集成、REST/资源/Statistics组件、同文件抽取validator涉及的原Dashboard/Node详情回归、TypeScript及最终正常build均通过。PM日志为 `pm/{go-read,web-resource,web-statistics,web-node-resources,production-build-final}.log`；Worker直接受影响HTTP/router/原online guard公共补证按最终14文件同文版本复用。没有全仓lint/coverage或旧2075/2067全矩阵要求，无本片获准债。

原件集中 `/work/xui/.local/node-online-history/{pm,worker}/`；PM `normal-run/`含raw/HTTP/DOM/PNG/流生命周期/正常binary/三个进程/完整DB与静态读比较，独立审计 `pm/independent-audit.json`。VM原四目录/两binary/两units恢复，停止后与还原启动前八文件hash逐字相同；本人再次实查原active/enabled服务、七个非DB文件hash、挂载与无关PID337/345/352保持，本题VM和本地端口退出，恢复后的原Agent自然推进旧state.db不冒运行中字节冻结。`pm/resource-closeout.json`、`vm-final-live.txt`、`vm-resource-map.json`和Worker同名映射给11份PM必要Node state/config/unit/运行材料、两端源码/本次binary/输入-key/失败史路径；小型远端proof原件按映射保全，新增重复binary已退出/删除，无新mount，旧保全资源不动。PM已结束VM操作并将唯一控制交回Supervisor，不迁移认证。

精确最终PR head/merge、Worker delivered1557后的业务验收/自然终态/原生归档与Git回收取原[#2077](https://github.com/wcyws/xui/issues/2077)、[唯一PR #2078](https://github.com/wcyws/xui/pull/2078)及消息箱；不能从本段亲验提前推定这些生命周期。完整目标仍按前述收口条件，跨Node在线去重、人数/精确连接及F07缺专属traffic来源保持原owner后继。
