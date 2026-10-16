# 正常 Statistics 三类 scope 接收观察历史 #2069

## 结果、责任与版本

v1，integrating `PM09-2069` 直属稳定 `SUPERVISOR`；唯一 [#2069](https://github.com/wcyws/xui/issues/2069)，领域 [#805](https://github.com/wcyws/xui/issues/805)，原目标 [#1403](https://github.com/wcyws/xui/issues/1403)。能力授权原件 `/work/xui/.local/supervisor-scope-history-20261016/assignment.md`，本文件是唯一执行合同。基线 `e6fbd02cd4189e0035b06777099c06b894d5d52d`；唯一产品分支 `codex/pm09-node-scope-history-2069`，PM assigned `/work/xui/.worktrees/pm09-node-scope-history-2069`。

交付正常 `/statistics` 每 Node 的 client/inbound/outbound 三类原计数接收历史：原始 scope_id 可发现/选择、精确三整数 B 与 row 时间、真实接收时间离散点、UTC 范围、真实续页/重读/错误恢复、同 DB-key 新 Controller/browser 回看。一个内聚结果覆盖三 scope；原 Node/system/Xray 查询和当前 mode 保持。不是区间消费、全局 B 或人数，不能按当前 Binding/Draft 过滤历史。

唯一正式 `WORKER-PM09-2069`，直属 `PM09-2069`，默认 `gpt-6.1-sol/high`、never/full、root 自有环境。来源/语义/ownership 已核清，剩余是有界读侧集成，采用默认配置。Worker assigned `/work/xui/.worktrees/worker-pm09-node-scope-history-2069`，detached 从包含本合同的冻结 head 启动，只返回提交，不开第二产品分支/PR。PM 只管理该 Worker，无辅助 agent。Worker 独占产品及可运行材料，PM 独占合同/current/catalog与本人运行记录，负责独立验收/合并及 Worker/必要资源收口。

本 Role 用户要求/提醒：直接读完整适用 spec、实际 provider/consumer 与固定 Reference，不拿摘要或 PASS 代业务依据；零/成功空/缺行/不可消费/HTTP SQL 错误保真，三类本地 cycle 不是中心 B；不 SUM/差分累计、不补零或时间、不推当前 ready/施限。随交可运行最小材料，PM 派工前预先不同输入/新 DB-key，审断言后本人亲跑；checkpoint 是纠偏，不是审批。普通技术自主；关键产品/ownership/未授权路径或业务删除沿 Worker→PM→Supervisor，仅停冲突部分。无获准未完成债。不重做 #2060/#2062/#2064/#2066/#2068，不恢复 accepted，不管理独立文档 Supervisor。

## 唯一启动与完整适用正文

从 assigned `docs/README.md` 唯一链，完整读 USER_REQUIREMENTS、DELIVERY 适用范围及本合同。直接读 PRODUCT 的产品定义/P0、两层流量与清零、Node usage、Dashboard/非目标/不可违反边界；ARCHITECTURE 总体/runtime、Node 历史、垂直领域与依赖方向；STATUS 当前协调/相关主链/保全，DELIVERY_STAGES 流量/遥测相关纵向链。PM09 README 当前任务；PM10 README 的累计出口与历史/账本边界；PM16 README/WEB/PLAN 的 Statistics 正文。

按 catalog README 定位 C28-F03/C29-F11、C01-F38/C01-F07/C02-F08，以及 C00-F04/C02-F01 本链完整适用注入/路由合同；CSV/MD 同名字段核同文、双方 edge 核实。旧 [Node历史](node-traffic-history.md#范围读dto与错误)与[资源历史](node-resource-history.md#范围-get-与安全数据合同)的 DTO/错误/正常页面边界保留，不能修改旧冻结证明三 scope 已交。

各自实读生产源码：`telemetry/parse_node_snapshot.go,saved_observation.go,observation_view.go,traffic_history.go,resource_history.go,poll_node_snapshot.go`；`store/snapshots/traffic_history.go`；dashboard 两种已有 reader、httpapi/dashboard 两种 handler；app/controller.go 与 router.go；ApiClient/types/restApiClient、StatisticsPage 及现 resource 面板。已读未变可复用，不遍历所有 PM/历史。

统一工具 `/work/xui/tools/role-mailbox/role-mailbox`，DB `/work/xui/.local/role-mailbox/state.sqlite3`；本人 `WORKER-PM09-2069`、上级 `PM09-2069`。完整取 WORKFLOW 的连接、回执报告；PM 再取管理、创建、收口。启动核真实 thread/非空 turn、配置/权限/持久列表、HOME/CODEX_HOME、cwd/detached/HEAD/允许路径后 report status。首个真实集成向 PM checkpoint 并继续；交付后 delivered 与真实 final，PM 验收不转交 Supervisor。unknown 只核原请求，不重建。

## 原件与实际链路

原默认 polling→真实共享 SSH/CLI/Agent→原完整 parser/目标检查→3010 `node_traffic_history` 完整 raw；本题原 C01-F38 `QueryTraffic`→三 scope 安全投影→C28-F03 附属 `NodeScopeHistoryReader`→C02-F01 附属 GET→production REST/C29-F11。原 writer/schema/调度/资源与 F11-F12/latest/health 不变；GET 不调用会 SSH 的 getNodeTraffic，不触发 Task/采集/写入/回填。

新增 `ProjectScopeSample(sample, scope)` 先原 ParseNodeSnapshot，再原 observationTargetMatches 完整关联校验，随后才读 traffic。复用现 projectDirections 的原字段/整数映射，不能以 node-only ProjectTrafficSample 或 Node counter 是否存在决定 scope 可用。所有原成功关联段都受完整校验；整体坏 raw、必要段结构错误、非空成功 traffic 错 NodeID、成功 confirmation/cycle 错目标仍整页安全 500，不跳坏点或返回部分页。

## 精确范围 GET、DTO 与错误

唯一新入口 **`GET /api/v1/nodes/{id}/scope-history?scope=client|inbound|outbound&from=...&to=...&limit=...&cursor=...`**；bodyless、native PathValue 唯一 Node 目标；原 common envelope/request_id，成功及失败均 `Cache-Control: no-store`。

- scope 必需且仅单数 `client`、`inbound`、`outbound`，不加别名。from/to 必需，带时区 RFC3339/Nano，正规化 UTC，from < to，严格 `[from,to)`；无默认范围。limit 省略 200，显式十进制数字整数 1..500；cursor 省略新快照，显式非空 opaque 字符串续读。重复参数、空/畸形值、错误 scope、坏或不匹配 cursor 为 400 INVALID_ARGUMENT；一般未知参数沿旧风格，不改变旧接口行为。
- 请求参数/cursor 合法后真实 Node.Get，再同库 QueryTraffic；缺 Node 404 NOT_FOUND，依赖缺失 503 UNAVAILABLE，真实 SQL/持久时间/parser/完整目标失败 500 INTERNAL_ERROR/generic，内部保 cause，无 raw/任意错误路径或默认数据泄出。空范围及存在但未采集 Node 是 HTTP200 `items:[]`。
- received_at 升序、sample_id 升序；初页最大 sample_id 固定本次范围快照上界，所有续页沿严格大于最后 `(received_at,sample_id)` 的 keyset、limit+1 判断真后页。cursor base64url JSON 绑定 `version:3`、准确 scope/Node/正规化 from/to/初始上界/最后时间-ID；旧 Node v1/resource v2 与三种 scope 不互用，不改旧 reader。显式重读才纳入新点，不伪造 offset、内存后页或首 N 全量。

HTTP200 data 恰为：

```text
{ node_id, scope: "client" | "inbound" | "outbound", from, to, read_at,
  items: [ { sample_id: decimal-string, received_at,
             source: "persisted_node_counters" | null,
             state: "available" | "scope_unavailable" | "traffic_error" | "source_mismatch",
             rows: null | [ { scope_id: original-string,
                              uplink_total: decimal-string, downlink_total: decimal-string,
                              cycle_usage: decimal-string, updated_at } ] } ],
  next_cursor: opaque-string | null }
```

sample_id/三原整数均十进制精确 string（原 int64，不经 float/JS Number 回显）；时间输出 UTC。rows 保原数组顺序/身份/原值，原 projectDirections 可最小复用。按以下优先顺序投影，不能消费失败段内默认值：

| 前提（已通过完整 parser/关联校验） | state | source | rows |
|---|---|---|---|
| traffic.error 非 null | traffic_error | null | null |
| 否则 traffic.NodeID 为空或 source 非 persisted_node_counters | source_mismatch | null | null |
| 否则所选 scope 原数组 nil/null/缺字段 | scope_unavailable | persisted_node_counters | null |
| 否则原数组（包括合法空数组） | available | persisted_node_counters | 原安全投影数组，空为 [] |

合法三 scope 数组不受 node:null 影响；scope_id 只保持身份，不推用户名/Relay/当前 Binding。read_at 只是本次页读完成，received_at 是原中心接收，updated_at 是各持久行原时间，非统一采样时钟；不新增 freshness/ready 规则。

## 正常 Statistics 对象发现与缺行

增加独立 `NodeScopeHistory` 面板，共享原真实 Node 选择，使用独立 scope/from/to/limit 控件及显式查询/重读/继续加载。初始不请求；保持现 Node/mode/resource 状态。请求身份包括 Node、API source（含 ABA）、scope、范围、limit、重读/续页和卸载，复用局部 generation/cleanup 隔离迟到。续页失败保原点/原 cursor 并明示本次快照未读完，可显式重试；新范围或重读不混旧续读。无新 timer/全局框架。

界面从**实际已加载 items 的 available rows**提取原 scope_id 候选，明确“已加载页发现的对象”，让用户选择某一原 ID；不要求预知 UUID、不请求当前 Client/Binding/Draft 清单。后页出现的新 ID 必须加入，不能把第一批列表称全范围全部对象。候选、已加载接收点数量/首尾时间、查询完整范围和还有记录/已读完均可读；成功空数组明确本点该 scope 没有行，范围无接收记录与不可消费分开。

选中 ID 后按每个已加载接收样本显示精确行/状态与三条离散点：available 数组含 ID 才画点；available 数组不含所选 ID 显示“该接收点缺少所选 scope_id 行”，包括 []，不补零、不把前后值连线。traffic_error/source_mismatch/scope_unavailable 各自明确，未选择 ID 提示选择；完整历史仍是接收样本，不是凭本地对象清单重建。

X 轴按实际 received_at 定位，不按索引等距、不平滑/插值/静默采样；坐标可近似，表/详情/tooltip 保原三整数 B 与 row updated_at、sample_id/received_at，read_at 分列。真实 0 正常画 0 点，不消失。说明本地 client cycle 非中心 B，inbound/outbound 不新增额度；累计/cycle 不是区间消费或速率，不 SUM/差分为账单、余额、人数，也不证明当前在线/代理/应用/施限。原计量/current mode/raw baseline/F11-F12/迟报/周期保持。

REST 新方法按所选 Node/scope/范围验证实际 DTO、精确 string、时间和 nullable/状态关系，沿 Result/安全 ApiError；正常 mock/unavailable 不造历史。只新增本能力，不重写旧 DTO/请求框架。

## 精确允许路径与单写者

Worker 只写以下产品/材料路径（现文件只作本能力最小变化）：

- 新 `internal/controller/telemetry/scope_history.go,scope_history_test.go`；现 `observation_view.go` 仅安全方向映射最小复用，原 parser/目标语义保持。
- 新 `internal/controller/dashboard/node_scope_history.go,node_scope_history_test.go`、`internal/controller/httpapi/dashboard/node_scope_history.go,node_scope_history_test.go`；两包现 `node_traffic_history.go,node_resource_history.go` 仅确需最小复用 range/cursor helper，不重构旧 reader。
- `internal/controller/app/controller.go`、新 `node_scope_history_integration_test.go`；`internal/controller/httpapi/router.go,router_test.go`，仅同 DB 注入/附属注册。
- `web/src/pages/StatisticsPage.tsx`；新 `web/src/features/statistics/NodeScopeHistory.tsx,NodeScopeHistoryChart.tsx,NodeScopeHistory.test.tsx`；`web/src/styles.css` 仅本面板；`web/src/api/ApiClient.ts,types.ts,restApiClient.ts,unavailableApiClient.ts,mockApiClient.ts,index.ts` 仅新能力/fixture/unavailable；新 `web/src/api/node-scope-history.test.ts,web/tests/NodeScopeHistory.component.test.mjs`，现 `web/tests/StatisticsPage.component.test.mjs` 仅必要整页回归。
- 新 `tools/verification/node-scope-history.py,node-scope-history.browser.mjs,node-scope-history.example.json`；旧材料/helpers 只读复用，无依赖/构建平台新增。
- 自有树 `.local/node-scope-history/`；共享持久原件 Worker 独占 `/work/xui/.local/node-scope-history/worker/`，PM 独占 `/work/xui/.local/node-scope-history/pm/`。秘密只在受限 local，不入 Git/GitHub。必要原件不能只留待回收树。

Worker 不写文档/catalog、不创建 PR/合并/关 Issue/收口自己；最小材料/实际函数路径及命令在交付摘要交 PM。PM 本题同一产品 PR 原位更新本合同、PM09 README；旧 Node/resource task 仅顶部后继/剩余；PM16 README/WEB/PLAN；PM10 README 历史与 B 边界；STATUS/ARCHITECTURE/DELIVERY_STAGES 本链；catalog C28-F03/C29-F11 精确实际字段、C01-F38 新 consumer 用途、C00-F04/C02-F01 注入/路由/实际日志及相关导航，CSV 与 FUNCTION_CONTRACTS 同文和双方 edges。C01-F07/C02-F08 关系未变不改，C23-F05 未来 B edge 保留。API_COMMANDS 新 GET 完整合同；active_module_map 仅确需本能力导航。永久 owner/Function IDs/points 不变。

不授权 Node 生产、contracts/traffic、store/snapshots/migrations/writer、PM10 账本/策略/计量、采集/Task/Push/代理、其它页、共享 Role 工具/Reference 或旧指定资源。必要缺路径先给反证交 PM→Supervisor 补授，不暗扩。

## 固定 Reference 与采用

PM 已实际读取固定 blob，Worker 必须各自实读同版本：

- 3x-ui `2730e4d071ae7d05225d44930463fccfa89b630e`，`frontend/src/pages/nodes/NodeHistoryPanel.tsx`：采用选 Node 后调用真实历史、使用来源时间和 cleanup；拒绝 Number/`||0`、失败回空、内存历史冒持久与新 timer。
- 1Panel `e7ef35740ccd5ea026e091ee15168a2ba35ab923`，`agent/app/service/monitor.go#LoadMonitorData`、`agent/app/repo/monitor.go`、`frontend/src/views/host/monitor/monitor/index.vue#search`：采用对象/明确范围→持久点→实际 CreatedAt→正常 consumer、repo 错误返回；拒绝补假时间/补零、监控平台/retention/速率或商业账本。

本机只读源码在 `/work/xui/reference_projects/MHSanaei__3x-ui` 与 `1panel-20260912`；读取用 `git -c safe.directory=<精确repo> -C <repo> show <commit>:<path>`，不修改 checkout。Reference 不替 XUI 累计/账本语义；原定向 findings §4–6/9 只按版本复用四 scope/B 来源边界，无 history/consumer 的旧结论已被 #2066/#2068 解决，不重开。

## 可运行材料与 PM 派工前独立亲验

Worker 随交 `python3 tools/verification/node-scope-history.py --input <外部JSON> --out <全新目录> --db <全新DB> --key <全新key> --profile <受限VM profile> --binary web/xpanel-controller --playwright-module <已有模块> [--ssh-port <隔离端口>]`，Chrome 参数可沿旧材料。正常 build 取 `bash web/build-production.sh`。完整输入 JSON 至少 alias/uncollected_alias/http_port、两批 samples（每批三 scope 各多个原 scope_id 和三 string/updated_at）、明确范围/limit1；不能硬编码 Worker oracle 或读旧 DB。Worker 自定不同示例，实际普通参数可补 help，PM 输入已先持久保存。

PM 预先不同 literal 在 `/work/xui/.local/node-scope-history/pm/pm-input-v1.json`：alias `Alder scopes PM09 2069`、未采集 `Lark uncollected PM09 2069`、HTTP19369、隔离 SSH20369；范围 `[2026-10-16T00:00:00Z,2026-10-17T00:00:00Z)`、limit1。client ID `69000000-0000-4000-8000-000000000001/2/3`，inbound `69100000-0000-4000-8000-000000000001/2/3`，outbound `69200000-0000-4000-8000-000000000001/2/3`。第一批含 ID1/2，第二批含 ID1/3（ID2 历史仍可选，第二点缺行，ID3 后页新发现）；三个 scope 原值分别独立，不按输出反填。全部数值/时间以该预先 JSON 为 oracle；第一行大整数超 JS 安全整数，另含真实零及 cycle 下降，旧逐行时间跨 2021/2023/2024。新 DB `controller.sqlite`、新 key `controller.key`、运行目录 `run-01` 均在 PM 共享根，不能覆盖 Worker 输入/原件。

优先沿 #2065 最小隔离真实 Node InitNode/CounterRepo/Agent/OpenSSH/CLI 方式提供可控两批三 scope 原行；只在本题独立 VM root/DB/端口和 mount namespace，不替换旧服务/binary/config/DB。输入是**明确的持久 counter 测试 fixture**，不冒真实用户代理业务流量/采集或中心 B；原默认生产 polling 至少建立两次真实接收，不能 seed 中央 history/latest。两批变化由外部输入驱动，状态准备可删除本题 fixture counter 行制造缺行，不删除/改变任何旧 Node 业务。新中心可仅 inventory fixture 采用隔离 Agent 真实 NodeID（原正常 Create 生成新 ID）；凭据/new uncollected Node 仍真实 HTTP。F11/F12 因 fixture 没有中心 Client/Binding/policy 而不可用分别记录，不能假称整个进程零执行。

VM `10.1.2.22` 按 current 授权；实现/首轮验证期间 Worker 独占本题 VM 执行权，材料交付须还原故障并停止自有进程/交回 PM。PM 收到明确交回后本人亲跑，不并发。旧服务/原件/binary/config 与本题进程退出留证，本题不需要 Docker。所有失败尝试原件保留。

最小完成证明：

1. 最终正常 embedded Controller/REST/new DB-key，原 default polling 真 SSH→CLI→Agent 建立至少两个点；各 scope 每份 raw/DB/HTTP/DOM 精确三值/原 ID/row 时间相符。正常 Statistics 对象发现/选择、后页新 ID/旧 ID 缺行不补零、limit1 真续页、按实际 received_at 定位、显式重读与 `[第一点received_at,第二点received_at)` 边界只含第一点。中央历史零 seed。
2. 真实零、成功 []、scope 不可用 null、traffic 段错、非计量来源及整体坏 raw/错目标，取足够公共 projection/reader/API 示例；node:null 不遮合法三数组、scope 错误不遮 system/Xray。无需为边界重跑完整旧 writer/迁移/F11/多 Node/Core 矩阵。
3. 真实 SQL 读取失败→安全 HTTP500/正常页面失败保事实→显式恢复；同 DB-key 新 Controller/browser 回看原点。暂停仅本题采集目标或新中心 metadata 改不可达后，GET/重读全 schema/表/列/行/BLOB 前后保持、源代码无 mutation；允许后台及它的 SSH/写入与 GET 独立分列，不作全进程零执行虚假承诺。
4. 定向 Go 公共 projection/reader/HTTP/composition/router、REST/组件迟到/候选发现/缺行与必要原 Node/resource 回归、TypeScript 与正常 build；按当前行为取最小证明，不全仓 test/lint、私 helper/call-count/覆盖率或安全专项。

PM 独立读 spec/diff/provider-consumer，审脚本输入/断言，再用以上预定不同输入/新 DB-key 本人亲跑关键链并核原件。约定材料缺项交原未 accepted Worker 补齐；PM 不长期代写产品或证明平台。整个能力及同 PR 文档/catalog同文/双方边、唯一产品 PR 合并/Issue闭合、Worker业务验收/自然归档和必要资源收口后才 PM delivered；PM assigned 树留 Supervisor 收口。精确 SHA/运行回执留原 Issue/消息箱，current 不堆过程流水。

## 实际接口、材料与 PM 独立验收

唯一 Worker 固定四提交 `b955b8bb`、`72f5f2f7`、`2617f552`、`18c8aa2e`，PM 集成为 `13b924f4`、`028cee3e`、`dfe232d8`、`02db67c6`；同一[产品 PR #2070](https://github.com/wcyws/xui/pull/2070)交付产品、可运行材料与全部获授权 current/catalog。以下是实际产品验收，精确最终 head/merge、Issue 关闭、Worker accepted/archive/Git 收口取原 Issue 与消息箱，不在提交内预写未来生命周期成功。

实际 Go 为 `NodeScopeHistoryQuery{Scope,From,To,Limit,Cursor}`、`NodeScopeHistory{Scope,NodeID,From,To,ReadAt,Items,NextCursor}`；`NewNodeScopeHistoryReader(nodeReader,historyReader,project).GetNodeScopeHistory(ctx,id,query)` 明确注入同库 Node.Get/QueryTraffic 与 `telemetry.ProjectScopeSample`，方法的 scope 在 query 中。新 handler `HandleGetNodeScopeHistory` 与 REST `getNodeScopeHistory(id,query)` 按上文冻结 DTO/错误执行。安全方向映射沿原 projectDirections，仅本入口把 row time 正规化 UTC；原 mapper/parser/目标检查、旧两个 reader/GET、writer/schema/poller均未改。

tracked 三份材料 `node-scope-history.py`、`.browser.mjs`、`.example.json` 直接接外部 JSON；只读复用旧 history 的 save/http/logical_snapshot。PM 本人先完整审输入、driver 与浏览器全部断言，再执行：

```sh
bash web/build-production.sh
/work/xui/.local/node-traffic-history/pm/venv/bin/python tools/verification/node-scope-history.py \
  --input /work/xui/.local/node-scope-history/pm/pm-input-v1.json \
  --out /work/xui/.local/node-scope-history/pm/run-01 \
  --db /work/xui/.local/node-scope-history/pm/controller.sqlite \
  --key /work/xui/.local/node-scope-history/pm/controller.key \
  --profile /work/xui/.local/user-resources/node-test-vm-20261012.json \
  --binary web/xpanel-controller \
  --playwright-module /work/xui/.local/node-traffic-history/worker/browser/node_modules/playwright-core/index.mjs \
  --ssh-port 20369
```

依赖为现有 paramiko 解释器、Chrome 与显式 playwright-core；无新项目依赖/构建平台。PM 派工前输入原 SHA256 `a022b97b577a3a43f216147f52bcc72a0346a82af49c94f6bda8fc923342fdef` 未变；Alder/Lark、新中央 DB/key、HTTP19369/隔离 SSH20369 与 Worker 的 Cedar/Juniper、19379/20379 及 `79…` ID不同。输入而非运行输出决定两批 `69…` IDs/精确大整数、真实零、cycle下降、不同旧纳秒行时间。

证明按来源分列：

- 构造/源码：PM 对照完整适用 spec、实际 diff/provider-consumer 与四份固定 blob；新 GET 只读原库，实际 C28-F03→C01-F38/C01-F07、C02-F01→C28-F03、C29-F11→C02-F01/C02-F08 双方与 edges 保持，C23-F05 仍未来 B 规划。23 个实际产品/材料路径全在 allowlist，未改 Node生产/账本/计量/其它页面或旧材料。catalog 五行源与镜像同文，实际符号/路径/路由日志已核；永久owner/IDs/points不变。
- 定向测试：PM 本人运行新公共投影/真实SQLite-HTTP装配/handler/router，scope REST/组件的发现/后页新ID/旧ID缺行/零/空与不可用/续页失败恢复、Node/API source含ABA/输入改回/重读/卸载迟到，原Node/resource基本回归、TypeScript及正常 production build均exit0。新增合法成功 Node A cycle 错目标例后仅重跑受影响公共投影。证据为 PM 根 `independent-checks.json`、各 Go/组件/TypeScript/build 日志；dashboard 包没有单独匹配测试，真实 reader 通过 app 同库公共 HTTP 集成覆盖，不冒报额外用例。无全仓 test/lint 或旧矩阵重验。
- 正常产品/运行：PM 在最终同一产品代码的正常嵌入 SPA/binary、新 DB/key亲跑材料exit0；原default30s真实SSH→CLI→隔离Agent生成 sample1/2，中心接收时间 `2026-10-16T10:34:17.273797482Z` / `2026-10-16T10:34:47.175218443Z`。三scope每份外部literal→原raw/DB→HTTP→实际DOM及tooltip精确对应；每scope首批ID1/2，后批ID1/3，后页新ID可发现、旧ID2仍可选而第二点明确缺行/不画点，零点正常。预定 `[第一接收,第二接收)` 各scope只含第一点。PM另本人从持久原件对照冻结input/raw/HTTP/DOM/边界读回，并已查看正常缺行和实际时间点图截图。
- 页面/恢复/重开：正常三scope各limit1真续页/显式重读，实际时间坐标/精确表，未采集Node和空范围、原Node/resource独立查询保持；真实SQL表暂不可读时HTTP500安全error/request_id、无data，正常页面保首批与原cursor/未读完，显式恢复成功。同DB-key新Controller/新browser回看原两个sample_id/接收时间/原行，read_at单列。`browser-failure-http.json`最终保存响应数组，其中status500条目保完整错误，后续成功保恢复；PM一次性回读探针误按单对象访问产生TypeError，按真实数组取500后通过，产品/材料未变，首次探针错误原件保留。
- 持久/纯读：PM run-01 normal与reopen两组GET前后，完整44个schema对象、21表/34行的全部列/BLOB分别exact equal；故障DDL前后独立保存，表重命名恢复的SQLite schema引用形式变化不混入GET比较，数据表内容保持。隔离sshd准确命令日志在GET前后原字节相同，浏览器实际请求全为GET；原后台不可达尝试与F11/F12另列，不假称全进程零执行。所有原件/最终binary、输入、raw、HTTP/DOM/PNG、全库快照及命令日志持久于 PM 根 `run-01/`，本人读回结论为 `production-independent-readback.json`。
- 资源/限制：Worker 明确交回后 PM 才串行亲跑；本题PM五个Controller均exit0，隔离Agent/sshd均停止，旧服务PID/binary/config前后原字节相同。VM执行权交回Supervisor；两轮Worker与本轮PM隔离fixture仅留作已下载tar原件的具名来源，无运行进程，不属于待执行任务。受限key/profile不入Git/GitHub，PM/Worker共享持久原件保留，指定旧资源不动。

来源counter是明确隔离CounterRepo测试fixture，不冒真实用户代理业务流量、Core采集或中心B。原F11实际提交fixture lifetime贡献，F12因无中心Client/Binding/policy而真实资格失败，原日志与完整DB分列保留；本读侧未修改它们。整体坏raw/错关联、成功[]/不可用null/段错/source不符、node:null不遮scope与原独立资源，用公共seam最小例证明。Worker首次run-01故障及后续run-02成功原件保留；PM运行只使用自己的预先输入/新DB-key，不转述Worker PASS。全局B任意范围/聚合、人数、F07缺专属连接/traffic来源及当前执行保证仍由原owner后继，无本片未完成债。
