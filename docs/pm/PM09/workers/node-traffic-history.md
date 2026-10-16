# 正常 Statistics：Node 接收观察历史 — #2065

当前后继：[系统/Xray接收观察历史 #2067](node-resource-history.md)复用原完整raw供独立资源面板；[三类scope历史 #2069](node-scope-history.md)沿同一QueryTraffic补client/inbound/outbound原行、已加载历史ID发现/选择、缺行不补零及真实续页。以下原冻结及验收证明保持其交付时点；全局B范围/聚合与人数仍由原owner后继。

## 目标、责任与版本

合同 v1.2，唯一 [Issue #2065](https://github.com/wcyws/xui/issues/2065)，领域 [#805](https://github.com/wcyws/xui/issues/805)，上级 [#1403](https://github.com/wcyws/xui/issues/1403)。能力授权为 `/work/xui/.local/supervisor-node-history-20261016/assignment.md`。Integrating `PM09-2065` 直属 `SUPERVISOR`；永久领域 owner 保持。

一次结果：原共用 polling/真实 SSH→CLI→Agent→parser → 同 Controller DB 追加接收观察 → 纯读范围/API → 正常 `/statistics` 真实 Node/时间范围、点图和精确表 → 同 DB/key 新 Controller/browser 回读。只交 node scope 的原 inbound_total/outbound_total/cycle_usage；没有获准未完成债。系统/Xray历史、其余三scope、全局B范围和Dashboard总览/人数仍由原 PM09/PM10/PM16 后继，不称完整 C28-F03/C29-F11 或全 Statistics。

本Role用户要求与提醒：最短真实链，直接读完整适用spec及固定Reference；不以摘要、旧findings或PASS代正文和实际产品证明。历史累计不是区间消费，cycle下降不诊断reset，当前mode不回算历史；不补零、插值、伪造时间/ready/执行。普通实现自主，小步提交；checkpoint不是审批。未授权业务删除、ownership/产品冲突给PM具体证据，沿 Worker→PM→SUPERVISOR，仅停冲突部分。#2060/#2062/#2064、所有accepted与指定资源保留；独立文档Supervisor不归本任务。

PM assigned `/work/xui/.worktrees/pm09-node-traffic-history`，唯一分支 `codex/pm09-node-traffic-history`，初始 `73d93417f5941ae36287bb2e27c4a09f19d307fa`。唯一正式 Worker `WORKER-PM09-2065`，parent `PM09-2065`，assigned `/work/xui/.worktrees/worker-pm09-node-traffic-history-2065`，detached 从含本合同的冻结提交启动，返回提交由PM集成；不另建Issue/branch/PR，不建辅助agent。PM `gpt-6.1-sol/max`，Worker默认 `gpt-6.1-sol/high`、never/full、自有root环境：跨域含义和直接链已核清，余下为有界持久化/范围读/Web集成。真实thread/turn/config/启动/取版和交付记录取本题 `.local`、原Issue及消息箱，不预写成功。

统一入口 `/work/xui/tools/role-mailbox/role-mailbox`，共享 `.local/role-mailbox/state.sqlite3`。Worker首次核验后status，首次真实集成checkpoint，整个结果交完delivered并自然final；只向PM报告。PM负责合同/current/catalog、独立验收、产品合并及Worker/必要资源收口，整个能力完成才向Supervisor delivered。

## 唯一启动与直接必读

从 assigned `docs/README.md` → USER_REQUIREMENTS → DELIVERY完整启动范围 → 本文件；WORKFLOW连接/回执报告全文，管理/收口按动作，GITHUB按动作全文。核实际cwd/detached/HEAD、允许路径、自有HOME/CODEX_HOME/认证、原生非空turn/模型权限和独立列表后status。范围内持续推进，不停在准备。

PM/Worker各自直接读以下完整适用语义；同版本已读复用，不展开accepted运行流水：

- PRODUCT的产品定义/P0、Controller运行、中心保存与应用、两层流量、清零、Node usage mode、Dashboard readiness、非目标/产品边界；ARCHITECTURE总体/runtime、垂直领域与PM09/PM10分工、实际polling及依赖方向。STATUS当前协调/本题主链缺口/保全；DELIVERY_STAGES相关遥测/流量纵向链。
- catalog README；完整CSV行及MD同名字段：C01-F35/F36/F37/F38、C22-F02/F03/F04、C28-F03、C29-F11，以及直接provider C01-F07、C23-F01/F11，装配C00-F03/F04/C02-F01/C02-F08和受限删除C01-F09/C03-F03/C02-F12/C29-F02；相关直接edges。CSV/MD先核同文再读一次。F04旧Worker task镜像漏链由PM同步修正。
- PM09 `node-latest-details.md` 的持久化/生产阶段、详情API/安全投影、正常consumer；PM16 `dashboard-node-resources.md`、`dashboard-node-traffic.md` 的完整当前行为；PM10 README账本读写/累计出口与来源、显式A getter；PM02 `unused-node-delete.md` 当前受限删除和 `c01-f09-node-repo-delete-407.md` 原generic合同。旧证据按未改版本复用。
- 实际 `app/controller.go` 的probePoller与 `production_polling.go`、telemetry/poll_node_snapshot.go、saved_observation.go、observation_view.go、原ParseNodeSnapshot；store/snapshots/observation.go、snapshot迁移/注册；store/nodes/delete_unused.go；contracts/traffic/snapshot.go、node/metrics的真实时间；原router/common/API client/Statistics路由/production build。实际没有 `internal/contracts/snapshot`，不为名字造抽象。

## 持久写入与阶段

1. 新migration **3010/create_node_traffic_history**，仅前向新增 `node_traffic_history`：`sample_id INTEGER PRIMARY KEY AUTOINCREMENT`、`node_id TEXT NOT NULL`（nodes FK ON UPDATE/DELETE RESTRICT）、`received_at TEXT NOT NULL`、`raw BLOB NOT NULL`；索引 `(node_id,received_at,sample_id)`。时间存固定宽度UTC九位小数 `2006-01-02T15:04:05.000000000Z`，存/查统一正规化后按真实时间比较，不能按变长RFC3339Nano排序。旧migration内容不改；现Definitions自动汇入，不重复注册。
2. 复用现 SavedNodeObservation/完整raw/原parser；C01-F37附属实际签名采用 `InsertTrafficSample(ctx, SavedNodeObservation) error`。每次真实接收追加一行，sample_id由库分配，request_id不作去重键；相同原值/旧行时间的新一轮仍是新点。绝不从latest回填伪造过去。
3. 共用PollNode同一次SSH/CLI/parser、原管理health保存之后固定现receivedAt；原F04/F11及提交后F12照旧，随后分别尝试latest与history，复用同一receivedAt/raw和现完整目标检查。transport/exit/整体parse失败无历史；已解析且通过原目标检查的包，段失败/缺node仍保存真实事实。成功段的错误NodeID仍拒存整份，不改变原traffic独立入账。
4. F11/F12失败不跳过有效history；history失败不撤销原health/F11/F12/latest或旧历史；各自尝试/原errors.Join保阶段cause，增加安全history保存阶段诊断，不泄raw。不得给原F11/F12改算法/事务/资格，或把latest改为MAX(history)。BuildController共用probePoller和原fallback均注入同callerDB的新writer，正常30秒与手动probe共实例/Task保持，无新调度/重试/补偿/采集。
5. DeleteUnused在原同tx九来源判断中只加history第十来源；任意历史行占用，沿原409/404/500与确认行为，不级联/清历史、不改generic Delete。无TTL、删除、压缩、rollup、缓存或额外保留策略。

## 范围读、DTO与错误

bodyless **`GET /api/v1/nodes/{id}/traffic-history?from=...&to=...&limit=...&cursor=...`**，native PathValue为唯一真实Node目标；正常common envelope/request_id，成功和错误均 `Cache-Control: no-store`。

- 必需from/to为带时区的RFC3339/RFC3339Nano，正规化UTC，`from < to`；严格 `[from,to)`，无缺省范围。limit省略200，显式整数1..500；cursor省略开始，显式非空opaque字符串续读。重复参数、空/畸形时间、非法limit/cursor或游标与Node/范围不匹配返回400 INVALID_ARGUMENT，无静默截断/换范围。一般未知参数按现风格，不扩输入别名。
- 顺序：先核请求参数和真实Node.Get，再只读同库C01-F38 `QueryTraffic(ctx,nodeID,range)`；不存在404 NOT_FOUND；缺reader依赖503 UNAVAILABLE；真实SQL/持久raw解析或完整目标关联破坏500 INTERNAL_ERROR/generic，原内部cause保留，无部分成功冒空。
- 按received_at升序、sample_id升序；初页只读取得当时最大sample_id作为本次范围快照上界，所有续页固定此上界，用严格大于最后 `(received_at,sample_id)` 的keyset读取。limit+1判还有数据，next_cursor只在确有下一页时非null。cursor绑定version、exactNode、正规化from/to、上界、最后时间/ID；实现可用base64url JSON，无密钥/新token机制。内部Go query/page/position类型由Worker据此明确定名，不能模糊成offset或按request_id消重。新接收点通过显式重读新开范围快照，不悄悄混入旧续页。

HTTP200 data恰为以下业务投影（时间均UTC，十进制字符串不经float/JS Number中转）：

```text
{ node_id, from, to, read_at,
  items: [ { sample_id: decimal-string, received_at,
             source: "persisted_node_counters" | null,
             state: "available" | "traffic_error" | "source_mismatch" | "node_missing",
             node: null | { inbound_total: decimal-string, outbound_total: decimal-string,
                            cycle_usage: decimal-string, updated_at } } ],
  next_cursor: opaque-string | null }
```

`items`正常空是 `[]`。每个样本严格依次执行：原parser → 原observationTargetMatches完整关联校验 → 本题traffic消费投影。parser或完整关联失败属于整体500，不降成HTTP200单行状态；成功traffic的非空NodeID错目标，以及原成功confirmation/cycle错目标，均沿原完整关联错误。仅在完整校验通过后，traffic.error非null为traffic_error；否则traffic.NodeID为空（原完整校验允许）或source不等于persisted_node_counters为source_mismatch，表示该行来源不可消费；否则node:null为node_missing；其余available含原三整数和原row updated_at（含真实0）。只有合法匹配来源输出source，其余null；不可用node恒null，不公开错误段内默认数值。raw、任意原错误/路径、其它scope/策略/confirmation不对外。read_at仅这次页读完成，不能替代received_at或row时间。history API不引入source freshness或ready规则。

C28-F03只实现Node子入口，NodeRepo.Get→本库history→安全投影；telemetry负责原parser/安全投影函数注入以保持依赖方向，dashboard无需复制parser。可复用现node整数DTO，不引入新全局contract包。GET不SSH、不调用按需getNodeTraffic/F11/F12/reset/probe/Task、无写入/自修复。当前A mode只通过原纯GET traffic-policy独立读取，getter语义保持。

## 正常 Statistics

替换现占位路由为StatisticsPage；使用正常production REST ApiClient、原Node list。明确选择真实Node、from/to（显示UTC与右端不含）、每批点数（默认200，可1..500）并显式查询；初始未选/未提交不自动采集或造点。支持重读当前范围与真实“继续加载”。续读失败保已加载点并明确未读完，可显式重试原cursor；重读另起快照，清旧续读。显示所查完整范围、已加载数量/首尾接收时间以及“还有记录/已读完本次快照”，不把首N点称全范围。

三条计量以实际received_at在X轴定位的离散点显示（小型SVG足够），精确数据表含sample_id/source/state/received_at、三原整数B及row updated_at；read_at独立显示。坐标可近似，tooltip/表始终原字符串，不能先Number再回显。无点/失败/缺node/来源不符/真实0分别清楚；不补零、连线插值或平滑空洞，不从重复值推新鲜或离线。

页面明确：中心接收观察时间不是Node采样时间；row updated_at不是统一快照时间；三累计/cycle不是区间消费或速率，cycle下降不解释某次reset。当前mode单列“中心当前保存设置；历史点当时mode未记录”，显示三种mode可读名及wire名，缺策略404和实际读取错误分开，与history互不遮挡/各自可显式恢复。无需显示quota，若显示也不可计算历史余额/百分比/施限。API来源含ABA、Node/范围/limit变化、重读、续页、卸载全部拒绝迟到；不能让旧请求覆盖新查询或把旧source短暂标成新source。复用现局部generation/cleanup，无新全局timer/刷新/请求框架，不改变Dashboard/Nodes/其它页。

## 精确产品允许路径与单写者

所有必要产品、接线、测试与运行材料由唯一Worker写；PM只写合同/current/catalog及独立运行记录。现文件仅本能力最小改动，新文件按以下名单：

- `internal/controller/telemetry/{poll_node_snapshot.go,saved_observation.go,observation_view.go}`；新 `traffic_history.go,traffic_history_test.go`。原parser/wire不改。
- `internal/controller/store/snapshots/` 新 `traffic_history.go,traffic_history_test.go`，必要repo seam仅现repository.go；`migrations/controller/snapshots/{migrations.go,migrations_test.go}`。
- `internal/controller/dashboard/` 新 `node_traffic_history.go,node_traffic_history_test.go`；`internal/controller/httpapi/dashboard/` 新同名两文件。
- `internal/controller/app/{controller.go,production_polling.go,migrations_test.go}`；新 `node_traffic_history_integration_test.go`；`internal/controller/httpapi/{router.go,router_test.go}`；`cmd/xpanel-controller/production_polling_integration_test.go`仅实际writer证明；`internal/controller/store/nodes/{delete_unused.go,delete_unused_test.go}`仅history引用。
- `web/src/pages/StatisticsPage.tsx,StatisticsPage.test.tsx`；新 `web/src/features/statistics/NodeTrafficHistory.tsx,NodeTrafficHistory.test.tsx`（可不拆组件）；`web/src/{App.tsx,styles.css,pages/index.ts}`；`web/src/api/{ApiClient.ts,types.ts,restApiClient.ts,unavailableApiClient.ts,mockApiClient.ts,index.ts}`仅本能力，新 `node-traffic-history.test.ts`；新 `web/tests/StatisticsPage.component.test.mjs`。
- 新 `tools/verification/node-traffic-history.py`；若需要小型browser/示例，明确允许新 `node-traffic-history.browser.mjs,node-traffic-history.example.json`。正常build复用，不改package依赖或build脚本。
- 自有worktree `.local/node-traffic-history/`；共享持久原件Worker独占 `/work/xui/.local/node-traffic-history/worker/`、PM独占 `/work/xui/.local/node-traffic-history/pm/`，DB/key/raw/HTTP/DOM/PNG/log及输入不能仅留将回收worktree。凭据不入Git/GitHub。Worker不修改本合同或其它docs，通过消息箱提交精确实现/结果由PM整理。

Node测试VM `10.1.2.22`按原USER_REQUIREMENTS授权，Worker执行期间为本题唯一测试写者；先读本机受限profile，不复制秘密。保既有二进制/服务/原件；只用本题隔离状态，需临时调整时保原事实并完成恢复，交回准确资源及控制权。PM亲跑前先取得交回，不能并发改VM。Docker宿主本题不必用。禁止Node计量/Core/Apply/Push、PM10 F11/F12、Task/代理规则、共享Role工具、Reference checkout及指定保全资源。必要缺路径先给PM具体影响，原任务补授，不暗扩/另建任务。

PM文档同一产品PR单写，精确范围取assignment“同一产品PR的文档授权”：本合同/PM09 README；PM16 README/WEB/PLAN仅Statistics/history；PM10 README仅来源/非账本/mode；PM02 README及unused-node-delete/c01-f09任务仅history第十占用；STATUS/ARCHITECTURE/DELIVERY_STAGES/API_COMMANDS仅实际链和剩余owner；四catalog源/镜像限定Function字段、真实双方edge和PM09/PM16路径。永久owner/ID/points保持，构造注入不造业务边，新薄HTTP不造Function。 原链补授 `pm09-2065-catalog-debug-fields-01` 另允许PM修改C00-F03/C02-F01的debug_event及MD Result / debug，仅同步3010/history GET的实际注册与日志，不写死预计数量；原APP_DB_MIGRATION_START/DONE等事件身份与产品日志保持，不为文档改代码。此为PM文档权限补齐，Worker产品合同仍与v1.1相同。

## 固定 Reference 与采用

两人各自实读并核固定blob，目录只读、Git命令局部safe.directory；来源定位为reviewer/findings.md §6和reference-files.json，不能用旧结论替current：

- 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e`，`internal/web/service/node.go#UpdateHeartbeat/AggregateNodeMetric`、`metric_history.go#append/aggregate`、`controller/node.go#history`、`frontend/src/pages/nodes/NodeHistoryPanel.tsx`。采用点时间/metric单位/正常API与consumer；其per-node内存历史不证明重开，拒绝ring/retention/gob、浮点精度转换、失败转空/补零、稀疏点等距连线。
- Remnawave backend `b22970cc88481a7e278b5767721672a18f8b2ada`，record-node-usage processor、upsert-history handler、nodes-usage-history repository/controller/service。采用writer→持久范围读→API分工；其reset=true增量按小时累加/SUM与XUI重复lifetime不同，拒绝reset-read、SUM累计、商业倍率、Redis/回连和缺天填0。
- 1Panel `e7ef35740ccd5ea026e091ee15168a2ba35ab923`，agent service/repo/model monitor及api/v2/monitor.go、frontend host/monitor/monitor/index.vue#search。采用日期范围/持久点/真实日期位置；其网卡速率来自前后counter差与interval，不复制为单点速率；拒绝空值补0、自动retention/监控配置平台。PM已实读以上相应函数/流程并核manifest固定文件同blob；Worker独立完成并报告取舍。

## 随交材料与 PM 本人亲验

Worker随结果交一个可运行正常生产入口：`python3 tools/verification/node-traffic-history.py --input <外部JSON> --out <新目录> --db <新DB> --key <新key路径>`，其它普通参数可明确加入help。必须支持PM不同预先literal、新DB/key/port，不硬编码Worker期望或读取其旧DB。脚本可复用只读现正常build/浏览器/HTTP helpers，先读断言，不能seed中心history冒writer；明确fixture/真实来源/输入/结果/限制及资源恢复，所有失败日志保留。

PM预先独立oracle（冻结前确定，不能按输出反填）：alias `Juniper-history-PM09-2065`，无记录alias `Sedge-uncollected-PM09-2065`；Node原第一组三整数 `9007199254741329/223/41`，row时间 `2021-06-07T08:09:10.123456789Z`；第二组 `9007199254741553/449/7`，row时间 `2023-02-03T04:05:06.987654321Z`；再真实接收相同第二组至少一次。来源为真实Node CounterRepo/Agent，cycle下降只读原值。实际NodeID沿正常身份/创建流程获取并写原件，不能假改wire。VM若必要状态前提与预期不同，由Worker先给最小可运行输入方案和保护/恢复办法，PM在实际运行前确定不同输入，不按输出改期望。

最小证据：

1. 正常production Controller（嵌入SPA/REST）与原共用SSH/CLI/Agent/default polling建立至少两个真实接收点，含大整数、旧row时间；重复轮原F11不重计且history仍追加。两个接收时间范围包含/排除，API limit=1及正常页面真实续读、实际时间点图/精确表与原raw/DB逐点对应；未采集空范围与真实0/段错误/缺node用最少输入区分。断源不造点。
2. 公共seam/真实SQLite的阶段反证：history INSERT真实ABORT保此前点、原独立latest/F11成功；原F11/F12失败时有效history仍保存。只做本题必要反证，不重跑全Core/多Node矩阵。
3. 同DB/key新Controller和新browser回看原点/接收时间；停止采集目标后，GET/重读的同库全行列/schema不变与零SSH/Task，和正常后台允许写入分列。真实范围SQL读错→移除故障→显式重读恢复；前向迁移/重开幂等；只有history引用的DeleteUnused409及无引用可删。
4. 必要定向Go/REST/组件/TypeScript/正常production build。范围/来源ABA/Node/重读/卸载迟到和真实keyset续读为必要行为，组件数据可测迟到，不能冒正常生产证明；无全仓test/lint、覆盖率/安全专项/逐层穷举。PM审脚本/断言/真实diff/provider-consumer并本人在新DB/key、不同输入亲跑关键链；材料缺项交原未accepted Worker补齐，PM不代写产品。

PM独立审阅、亲跑、全部授权current/catalog同文/双方边同步、唯一PR合并、Issue及Worker验收/自然归档/必要资源收口后才交付整目标。PM工作树留Supervisor按current收口，保全原件不随工作树回收丢失；精确生命周期留原Issue/消息箱，current不堆过程流水。


## 实际接口、材料与 PM 独立验收

唯一Worker产品及材料为 `361feb89`、`2d96f3ae`、`954024bb`、`b8578b61`；PM原产品树集成为 `84d9d6c4`、`7d8f4dd3`、`625e0a5f`、`d5d79d9e`，产品blob与Worker最终相同。实际API/Repository为本文冻结形状，内部typed范围为 `telemetry.TrafficRange{From,To,Limit,UpperID,After}`，页为 `TrafficPage{Samples,UpperID,Next}`；`dashboard.NodeTrafficHistoryReader.GetNodeTrafficHistory`经真实Node.Get、C01-F38及显式注入 `telemetry.ProjectTrafficSample` 完成只读链。完整产品、精确head验收/merge、Worker及资源终态取[唯一PR #2066](https://github.com/wcyws/xui/pull/2066)与原Issue，不在current预写生命周期。

随交入口为tracked Python/browser/example三文件；Python需paramiko，Chrome与playwright-core显式传路径。正常build先运行 `bash web/build-production.sh`；PM在自有venv使用以下入口（换新out/DB/key及本人input，不复用已有DB冒新证明）：

```sh
/work/xui/.local/node-traffic-history/pm/venv/bin/python tools/verification/node-traffic-history.py \
  --input /work/xui/.local/node-traffic-history/pm/pm-input-v1.json \
  --out /work/xui/.local/node-traffic-history/pm/run-01 \
  --db /work/xui/.local/node-traffic-history/pm/controller.sqlite \
  --key /work/xui/.local/node-traffic-history/pm/controller.key \
  --playwright-module /work/xui/.local/node-traffic-history/worker/browser/node_modules/playwright-core/index.mjs
```

PM已先完整审实际diff/provider-consumer及三份材料/断言，再亲用冻结Juniper/Sedge两组不同大整数/旧九位时间、不同current mode及client贡献、新DB/key执行。首两点由正常默认30秒polling经VM真实OpenSSH/CLI/Agent建立，原手动probe另存重复第二组/真实0/缺node/真实Node SQL段错误，共6点；重复接收不重记F11。原raw、DB、API、DOM逐字段对应，接收纳秒正规化逐字相等；两个范围包含/排除、limit1正常页面真实续读、实际时间离散SVG/精确表、独立当前mode、空范围及缺策略404均通过。真实范围表SQL500不遮当前mode，同页显式恢复；同DB/key新Controller和新browser回看原点/原时间。

本人另亲跑公共poller/真实SQLite历史ABORT与F11/F12失败的阶段隔离、时间keyset/重开、迁移前向/幂等、history-only受限删除；Statistics REST/组件的Node/范围/limit/source ABA/重读/续页失败原cursor重试/卸载迟到及独立mode错误恢复、TS/正常嵌入构建通过。产品微调后已重新正常build及组件，并用最终脚本亲跑生产入口。未跑全仓test/lint、覆盖率或已accepted完整旧矩阵。

证据和准确命令退出码：共享PM根的 `final-independent-results.json`、`web-independent-results.json`、`backend-independent.log`、`delete-history-only-result.json`、`independent-evidence-readback.json`；`run-01/`含全schema/所有表列行/BLOB前后、原raw/HTTP/DOM/PNG/DB-key和新进程回读。GET前后全库（含sqlite_sequence）及远端exec完全相同；原后台失败/管理独立处理另列，不称整个进程零采集。Worker的独立 `run-02/` 与首次材料失败 `run-01/` 原件均保留，PM根和Worker根互不覆盖。

证明边界：Node CounterRepo的明确数值、旧row时间/zero/missing/读错是本题隔离输入，不证明Core真实计量或ready；中央history/latest无seed。VM现有服务PID、二进制/config hash前后相同，本题独立Agent/sshd均停止，隔离NodeDB/log另包持久保存；远端本题隔离根和本地必要原件归原Issue证据，未触碰旧服务/指定保全。无scope扩大、产品债或业务删除；系统/Xray/其它scope/B范围仍原owner后继。
