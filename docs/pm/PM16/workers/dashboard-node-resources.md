# Dashboard 每 Node 最近系统与 Xray 资源观察 — #2061

当前后继：[系统/Xray接收观察历史 #2067](../../PM09/workers/node-resource-history.md)复用原完整raw与安全字段，在独立Statistics资源面板消费范围点/精确详情/真实续页；原冻结及验收证明保持其交付时点，其他traffic scope/B范围与人数仍由原owner后继。

## 目标、责任与用户要求

唯一结果：正常 Dashboard 的全部现有 Node 卡片直接显示该 Node 最近已保存的 system/Xray 资源，包含原值、单位、中心接收与本次读取时间，以及未采集、段失败、字段 unavailable 和读取错误。复用已交 `getNodeDetail`、原 30 秒纯读刷新和持久观察；不重建采集、存储或接口，不改变 #2056 管理健康/代理检查含义。本合同 v1.1，基线 `5e29676d15c0bed206063e5949a7e569f4524dfa`；v1.1 仅修正复用现有 VM 时新中心 inventory fixture 的身份关联，不改产品合同或实现范围。

Integrating `PM16-2061` 直属稳定 `SUPERVISOR`，唯一 [Issue #2061](https://github.com/wcyws/xui/issues/2061)，领域 [#5](https://github.com/wcyws/xui/issues/5)，Supervisor [#1403](https://github.com/wcyws/xui/issues/1403#issuecomment-6208631236)。唯一原指派 `/work/xui/.local/supervisor-dashboard-resources-20261016/assignment.md` 已完整读取；本文件是唯一 Worker 合同，不复制成第二份任务。PM09 保持 telemetry/资源来源永久 owner，PM16 保持 Web owner。C29-F01 新消费 C02-F10→C03-F04→既有安全持久观察；C28-F02 原卡片链保持。流量总览/history、配额/客户端数聚合、rich Task 及其它 P0 属原 owner 后继，无本片获准未完成债。

本 Role 要求与提醒：直接读完整适用 spec、实际 provider/caller 和固定 Reference，摘要不替代正文；未知不填零，旧值不冒当前 ready/代理/应用/施限，网卡累计不冒网速，不创造在线用户数。普通展示/实现由 Worker 自主决定；范围、关键业务或未授权删除给 PM 具体反证，不能自行扩大。最短路径、小步提交，随结果交可复跑正常生产材料；PM 本人独立对照 spec/diff、独立输入亲验并合并同产品 PR/文档及收口唯一 Worker，整个能力才 delivered。来源：原指派、USER_REQUIREMENTS、DELIVERY 责任矩阵与任务决策边界。

PM assigned `/work/xui/.worktrees/pm16-dashboard-node-resources-2061`，唯一产品分支 `codex/pm16-dashboard-node-resources-2061`。Worker assigned `/work/xui/.worktrees/worker-pm16-dashboard-node-resources-2061`，detached 从包含本合同的 PM 冻结提交启动；返回提交由 PM 集成，不另开 Issue/分支/PR。本人消息箱 `WORKER-PM16-2061`、直接上级 `PM16-2061`；统一 `/work/xui/tools/role-mailbox/role-mailbox`，共享 DB 自动定位。

PM 当前 `gpt-6.1-sol/max`，Worker 初始 `gpt-6.1-sol/high`：已有稳定安全 GET 上的有界 UI 消费，默认足够；model/effort 分开传入，never/full，root 自有 HOME/CODEX_HOME/认证，不用辅助 agent。原创建结果、实际 thread/turn、配置、独立列表和启动回执保存在本题 `.local` 及原 Issue/消息箱，不预写成功。只管理此 Worker，不恢复 accepted Role、不接管独立文档 Supervisor。

## 启动与完整适用合同

唯一启动 `docs/README.md` → USER_REQUIREMENTS → DELIVERY 完整启动范围 → 本文件；PM route 为 PM_INDEX→PM16 README。WORKFLOW 按首次连接、回执/报告、管理者/创建及收口动作取完整章节；GITHUB 全文适用。首次现场核 assigned/detached/HEAD、root 自有环境/认证、实际 model/effort/never/full 后 status；首次真实集成 checkpoint，交付 delivered 后简短 final。checkpoint 不等审批，未被实际 gating 的原目标自动继续。

必须完整读取本题正文：

- PRODUCT：产品定义、Controller 运行与交付、Dashboard persisted Snapshot readiness；ARCHITECTURE：总体框架/Controller process、依赖方向；STATUS：当前协调、已有 Snapshot/Dashboard 能力与主链缺口、协作与保全。
- catalog README；FUNCTION_CONTRACTS 与 active_function_ownership 对应完整 C29-F01/C28-F02/C02-F10/C03-F04/N10-F01/N10-F02 行及直接 active_call_edges。CSV/MD 同名字段先核一致后读一次。Function 仅索引，不逐函数派工。
- PM16 README：当前 Node 最近完整观察、职责/边界/当前合同/当前状态、Dashboard 管理健康与代理检查；WEB：API boundary、Node saved details；PLAN 的 Dashboard/详情相关当前段。
- PM09 README：#2011/#2056 当前段、N10-F01/F02；`workers/node-latest-details.md` 的持久化与生产阶段、详情 API 安全投影、正常 Nodes consumer；`workers/node-health-probe.md` 的完整最小生产合同。旧验收/模型不是本轮指令。
- 实读 `web/src/api/{ApiClient,types,restApiClient}.ts` 中 getNodeDetail/SavedObservation/校验，`web/src/pages/DashboardPage.tsx`、`web/src/features/nodes/NodeDetails.tsx`，以及 `internal/controller/nodes/get.go`、`telemetry/observation_view.go`、`store/snapshots/observation.go`、`app/controller.go` 的装配和 `app/production_polling.go`→原 scheduler→正常 main。后端只读用于理解。

无需通读历史验收或重跑 #2056 代理、Bootstrap/Push/限额矩阵；#2011 稳定 provider 证据按未变版本复用，新 Dashboard 正常消费必须本次实证，不能用旧 Nodes 页面替代。

## 冻结行为与真实数据链

1. 当前 `getNodeHealthCards()` 列出的全部 Node 各自调用既有 `ApiClient.getNodeDetail(id)`；原 bodyless/no-store `GET /api/v1/nodes/{id}` 返回 `SavedNodeDetail{node,observation,read_at}`。只在本题局部接入原 30 秒 refreshKey；没有新 endpoint/DTO/schema/reader/cache/后台调度/全站请求框架。summary 不可用仍可显示现有卡片和独立资源。
2. 每卡正常可读地展示主要资源（CPU 原 busy 百分比/采样 ms、load1/5/15 原值、memory used/available/total B、根 disk path/used/free/total B、Xray PID/RSS B/version）。其余字段可在本卡折叠：swap total/free/used B、逐网卡 name/rx/tx 累计 B、uptime 秒、kernel release、runtime started_at/exit_status、automatic_restart_count、listeners protocol/address/port。字段名称与单位可本地化，不以原始 JSON 作为唯一 UI。
3. system 八段和 xray 四段按原安全 DTO 消费。所有 64 位整数是精确十进制字符串，不经过 JS Number；CPU/load 等原 float 保原义。网卡含 loopback/virtual，逐接口累计不合计、不差分为速率、不混 A/B 账本。NRestarts 仅自动重启，非历史重启总数；真实 0/PID0/成功空 listeners 与 null/unknown 分开。保 `duration_ns` 原采集耗时与段错误含义，不拿错误段内默认值冒成功。
4. 明示“最近已保存的历史观察”：`received_at` 是中心最近收到，`read_at` 是本次中心读完成。system/xray 近邻且非原子统一时刻；GET 时间不能替换原接收/采样时间。即使离线仍可读旧值/原时间，不能从旧值推当前 ready、代理可用、applied/enforced。资源没有新 freshness 状态机或阈值。
5. 无记录 `observation:null` 显示未采集；段 `error` 显示段失败，字段 null/unavailable 保未知，独立成功段保留；HTTP/network/invalid response 是资源读取失败，不能伪成未采集。一个 Node 的资源加载/失败不遮其它 Node、原管理状态、代理选择及手动 Task；可以手动重读恢复。
6. API 来源切换（含 ABA）、Node 变化/删除、显式/定时刷新和卸载隔离迟到。不得把旧来源数据短暂标成新来源；不整页 remount 或改其它页面。原 summary/cards、健康/代理定时周期、正常计量、选择/手动检查与 Nodes 详情保持。
7. 新读路径仅 GET，不调用 SSH/probe/Task/保存/Draft 初始化/F11/F12/其它写操作。正常 Controller 原后台 polling 的 SSH/持久化与新页面 GET 分开说明，不把后台活动冒成页面副作用或全系统零写。

## Reference 实读与技术取舍

PM 实核 `/work/xui/reference_projects/remnawave__backend` 固定 `b22970cc88481a7e278b5767721672a18f8b2ada`，实读 `src/modules/nodes/nodes.service.ts#getAllNodes/getOneNode`、完整 `models/node.response.model.ts`、`nodes-system-cache.service.ts`。列表与详情把中心 Node 同已取得 system/version/runtime 观察组合；XUI 采用这种呈现关系，复用同库安全 GET。不采用 Redis/Node 回连、缺失转 0、Number 大整数或 onlineUsers。Reference 不证明 XUI 当前执行，不扩新 cache/聚合后端。Worker 按 REFERENCES 自己实读这些固定源码并在实施段记采用/拒绝；Git 只命令局部 `-c safe.directory=...`，不改全局配置；不足再定向补。

## 精确 allowlist 与文档单写者

已逐路径核实际存在/新建。Worker 仅可修改：

- `web/src/pages/DashboardPage.tsx`、`web/src/pages/DashboardPage.test.tsx`。
- 新 `web/src/features/dashboard/NodeResources.tsx`；如采用同目录测试，仅新 `web/src/features/dashboard/NodeResources.test.tsx`。
- 新 `web/tests/DashboardNodeResources.component.test.mjs`。
- 新 `tools/verification/dashboard-node-resources.py`，必要新 companion 仅 `tools/verification/dashboard-node-resources.browser.mjs`、`tools/verification/dashboard-node-resources.example.json`（无秘密）。可明确复用既有运行入口，不要求另搭实验室；不要改 `node-health-probe.py` 或其旧资源。
- 本文件的“Worker 实施、材料与结果”小节，不能自行修改冻结正文。

Worker 运行材料 `/work/xui/.local/dashboard-node-resources/worker/`，PM 独占 `/work/xui/.local/dashboard-node-resources/pm/`；产品写入只在 assigned Worker 树，普通依赖/build/cache 在其自有目录。后端 `internal/cmd/migrations`、API/DTO、依赖/package、探测执行器、其它页面与旧保全树均不可改。若必要入口缺失，先给 PM 具体反证和路径，由 PM 沿原链处理；不暗扩 allowlist。

PM 单写本任务冻结/独立验收及 canonical：PM16 README/WEB/PLAN 的 Dashboard 段；PM09 README 仅本结果 provider-consumer 交接；STATUS 已有能力/相应主链资源缺口（保全段原样）；ARCHITECTURE/DELIVERY_STAGES 仅本能力实际接线/边界；API_COMMANDS 仅 GET node detail/Dashboard 说明；FUNCTION_CONTRACTS 与 active_function_ownership 仅 C29-F01 的调用/职责/副作用/最小证明/任务/paths、C02-F10 caller、C28-F02 资源剩余边界；active_call_edges 仅缺失的 C29-F01→C02-F10 真实新边。CSV/MD 同名字段与 caller/callee 同步，永久 owner/points/其它合同保持。同一产品 PR 交付，不另建全局文档 PR。

## 最小证明、独立输入与运行边界

Worker 随结果提供可重跑正常 Controller/embedded SPA/browser 入口或准确复用命令，接受 PM 外部 input JSON、新 DB/key、独立 alias/端口/输出目录；不直接 seed node_observations，不用 mock HTTP/采集冒真实来源。优先只读复用用户 VM 当前真实 xnode/Agent/Xray；VM/profile 使用前读 `docs/archive/2026-10-12_USER_NODE_TEST_VM.md`，受限 profile 只在程序内消费，不输出秘密或提交凭据。无需 Bootstrap/Push/安装、Docker 矩阵或触碰 10.1.2.3。若现有 VM 不满足，先报告已观察事实和最小需要，保留旧服务/DB/key及材料，不自行重置旧环境。

PM 派工前独立输入：正常主 Node alias `Cedar saved resources 2061`，未采集 Node alias `Willow uncollected resources 2061`；未采集目标由正常 HTTP 创建到 PM 新 DB，可用明确不可达的局部端口。实读 `nodes/create.go` 与 `telemetry/saved_observation.go` 确认：HTTP Create 固定生成新 opaque ID，而完整观察必须匹配现有 Node 身份；故复用现有 VM 时，仅新中心 Node inventory fixture 使用 VM 实际 NodeID，凭据仍由正常 HTTP 在新 key 下保存，不能改 VM 身份/旧 DB 或 seed 观察。此准备数据不冒正常 onboarding 证明。PM 亲跑前在自有 input 文件确定实际监听端口与随机持久 key，不能按输出反填期望。动态系统值以本次真实 polling 保存的原行/安全 DTO 为来源，核具体字段、单位和原 received_at；离线/同 key 重开必须保该原值/时间，read_at 独立前进。

最小充分证明：

1. 公共 UI/component 测试覆盖 system 八段/Xray 四段、精确 `9007199254741217`/uint64 字符串、原单位/零/PID0/空 listeners、缺观察/段 error/field unavailable/HTTP failure 和逐 Node 隔离。source/Node/刷新迟到及卸载用有意义用户行为证明，确保原健康/选择/手动入口仍能用；新页面读操作不调用 mutation。
2. 正常 build 的 Controller/executable 内嵌 SPA，经真实 VM→原 polling→SQLite observation→新 Dashboard；至少一真实资源 Node 和一未采集 Node 同屏。保留实际 DB 行/GET/browser 证据，核页面具体可见字段和原时间，不接受仅 PASS 文本。
3. 原 30 秒纯读刷新不新增动作；停止本题中心后用同 DB/key 重开、新 browser，Node 不可达时仍显示原值/received_at 和新的 read_at。可在本题新中心通过原 Node metadata API 临时指向不可达目标来固定旧观察，不改 VM/旧 DB；正常后台失败另记，不声称全系统零 SSH。
4. 最少一个真实存储读取失败与恢复，资源失败不遮原健康卡/其它 Node；字段/段错误的完整矩阵在公共 UI 足够，不为本片再操纵 VM。既有 GET 零写、上游采集与 #2056 证明按版本复用，补本页 GET 无 mutation 的最小证据即可。
5. 相关 focused UI、TypeScript、正常 production embedded build；实际 diff 只含 allowlist。PM 独立审 spec/diff/材料，并用上述不同输入、新 DB/key 亲跑关键链，证据足够即合并、Worker close 和 Git/资源收口。失败原件保留；不追覆盖率或重复旧 accepted 矩阵。

原 Issue/任务记录新事实；本题运行进程/临时资源由 owner 正常停止或清理，必要证明留下入口。不改/复用已保全旧 DB-key；c002、PM17 refs/bundles、旧 PM/Worker 与共享根保全。本结果完成后自然收口，不追加非紧密工作延任。

## Worker 实施、材料与结果

Worker 启动核验：assigned clean detached `83042fc0`、root 自有 HOME/CODEX_HOME、gh wcyws、原 thread `01a14328-4c24-7e32-b3cb-3666d7613ed3` 实际 `gpt-6.1-sol/high`、never/full 已现场核对。v1.1 上游 `e7a9afce` 实际集成为 `ddcd2d00`，原指令已 handled；产品实现 `3de385bf` 已由 PM 审阅并集成到 `bffe48a6`。本节为 Worker 唯一实施记录，canonical 与独立验收仍由 PM 单写。

每卡独立 `NodeResources` 直接消费原 `getNodeDetail`，原 refreshKey 每30秒带动同一 GET，无新计时器。主要资源直接可读，其余本卡折叠；精确字符串、B/%/ms/s/ns、零/PID0/成功空集合、中心 received/read 两时间及历史含义保持。system/xray 段失败隐藏该段值，字段 unavailable 保未知，独立错误可手动重读。资源局部 generation 隔离 source/Node/刷新迟到；原卡片来源也使用 generation 防 ABA 旧值闪现，保原健康/选择/Cancel/手动 Task。未改后端、DTO、其它页面或健康/代理语义，未删除业务/兜底流程。

Reference 本人实读 `/work/xui/reference_projects/remnawave__backend` 固定 `b22970cc88481a7e278b5767721672a18f8b2ada`：`nodes.service.ts#getAllNodes/getOneNode`、完整 `models/node.response.model.ts` 与 `nodes-system-cache.service.ts`。采用中心 Node 与已取得 system/version/runtime 组合展示的关系；拒绝 Redis/回连拓扑、Number 大整数转换、缺失填0和 onlineUsers，不复制其实现。六条本题 catalog CSV/MD 同名合同已程序逐字段核同文，直接边与实际 `NodeDetailReader`→安全投影→原保存/生产 scheduler→main 链已实读。

可复跑入口：`tools/verification/dashboard-node-resources.py`、同目录 `.browser.mjs` 与无秘密 `.example.json`。依赖 Python paramiko、Node playwright-core、正常 Chrome；默认 Chrome `/opt/google/chrome/chrome`，可用 `--chrome` 指定。先按正常 `bash web/build-production.sh` 生成 `web/xpanel-controller`（生产 SPA 编译进 executable），然后在 assigned 树执行：

```sh
/PYTHON_WITH_PARAMIKO tools/verification/dashboard-node-resources.py \
  --input /ABS/EXTERNAL_INPUT.json --out /ABS/NEW_OUTPUT_DIRECTORY \
  --db /ABS/NEW_CONTROLLER.db --key /ABS/NEW_PERSISTENT.key \
  --profile /work/xui/.local/user-resources/node-test-vm-20261012.json \
  --binary web/xpanel-controller \
  --playwright-module /ABS/playwright-core/index.mjs
```

输入为 alias/uncollected_alias/http_port/unreachable_host/unreachable_port，示例不替代 PM 自定输入。DB 必须新路径；key 可为调用者预先确定的 owner-only 新文件，缺失时入口生成随机持久 key，之后原样重用；out 必须新目录。入口只在程序内读受限 profile，凭据由正常 HTTP 新 key 保存。先只读 VM 当前 snapshot 取得实际 NodeID；仅新中心 inventory fixture 存该身份，未采集 Node 正常 HTTP 创建。观察仅来自原生产 polling，不 seed `node_observations`，不重做 onboarding/Bootstrap/Push/代理/施限，不改 VM 或旧 DB/key。

实际命令把以上参数分别设为 Worker 自有 `/work/xui/.local/dashboard-node-resources/worker/input.json`、`run4`、`run4/controller.db`、`run4/controller.key`，Python 为其 `venv/bin/python`，playwright 为其 `browser/node_modules/playwright-core/index.mjs`。主 alias `Olive saved resources 2061`、未采集 alias `Finch uncollected resources 2061`，监听19261，与 PM 冻结输入分离。命令退出0。完整结果位于 `/work/xui/.local/dashboard-node-resources/worker/run4/`：

- `polling-saved-row.json` / `polling-saved-raw.json` / `stored-source-checks.json`：原 SQLite BLOB、received_at/hash 及38项实际标量→安全DTO对照；真实 Node `ebb3a70325ed19a755a3c38939560ca9`，接收时间 `2026-10-16T05:30:29.272466285Z`，BLOB SHA256 `4afe762435a78c57224b747bcba008957142af905a1ec4891e1d952ffbc95d52`。
- `browser-live-detail.json` / `browser-live-checks.json` / `browser-live.txt` / `browser-live.png`：正常 embedded SPA 同屏实际CPU/load/memory/disk/Xray与折叠全部字段、原单位/时间及未采集Node；summary unavailable 仍显示独立卡片。页面4个API请求全GET。
- `browser-failure-http.json` / `browser-failure.txt` / `browser-failure.png` 及 `browser-failure-checks.json`：仅新DB该Node的实际 persisted received_at 改成不可解析时间，原 `GetObservation` 读取失败→安全HTTP500；另一未采集Node和原健康/手动入口仍可见。原时间恢复后同页显式重读成功，raw字节不改；5个页面API请求全GET。
- `offline-get.json` / `reopened-get.json` / `browser-reopen-*` / `result.json`：只将本题新中心Node metadata指向局部不可达地址，再用同DB/key新正常Controller与新browser；原资源/接收时间/BLOB保持，read_at从 `2026-10-16T05:30:30.874966807Z` 到 `2026-10-16T05:31:03.24921539Z`。实际等原30秒页面刷新，读取时间前进，原接收时间及资源保持；8个页面API请求全GET。

正常Controller四次启动均正常退出，浏览器均关闭，监听19261已释放，保留新DB/key与证据。原 polling 的 SSH/持久化与页面GET分列：正常VM首次traffic入账后因新中心无对应Client，原提交后资格同步报错，但完整资源观察独立 `saved=true`；离线阶段后台原SSH连接失败。以上未冒称全系统零写/零SSH，也不重验#2056代理矩阵。

验证：`node web/tests/DashboardNodeResources.component.test.mjs`、`npm --prefix web run typecheck`、正常 `CGO_ENABLED=0 bash web/build-production.sh`、上述run4及 `git diff --check` 均通过。公共 REST/component 覆盖完整字段单位/精确 `9007199254741217`/uint64、八字段四字段 unavailable、段失败保独立成功、真实零/PID0/空listeners、HTTP/network/invalid错误、七Node独立、source/Node ABA/显式与定时刷新/删除/卸载迟到，以及原选择/Cancel/手动入口；另直接证明全卡来源ABA pending不闪回旧卡。

失败原件保留：Worker `logs/component-initial-failure.txt`、`component-run2.log`、`run1`（浏览器误用 `/dashboard`，实际首页 `/`）、`run2`（材料误把原ErrorBlock普通文本当heading）及对应production日志；仅修正材料/测试假设，未增加产品兜底。run3先通过完整关键链，run4增加原SQLite标量对照后再次通过；build仅有原Vite大chunk提示。PM尚需独立输入亲验、同PR canonical集成、合并及Worker生命周期收口，本节不预报accepted/merged。

## PM 独立验收与交付

PM 已独立对照原指派、完整适用 PRODUCT/catalog/来源合同和真实 diff/provider/consumer，审完 Worker 的两个产品提交及全部运行材料源码/断言。`3de385bf`→PM `bffe48a6`，`2feba96d`→PM `abd074e7`；后者只补材料、全卡 ABA 公共证明和旧注释。原 API/DTO、后端/采集/投影/存储/装配文件字节未变，78行局部资源组件接原 refreshKey；没有新增动作、资源 freshness 或通用请求框架。

PM 派工前固定 Cedar/Willow 独立 aliases；亲跑前已在自有目录确定20861、新0600持久key，并独立只读 VM 记录实际身份/静态预期。真实 kernel `6.1.0-52-amd64`、memory total `1007337472 B`、swap total `0 B`、Xray `26.7.28`、PID `63209`及三条 listeners 均与后续安全 GET/DOM 一致；动态值另与本次 SQLite 原BLOB逐项核对，不能由输出反填预期。PM runtime、input/oracle、原件与审查入口在 `/work/xui/.local/dashboard-node-resources/pm/`，不复用 Worker/旧 DB-key。

本人执行 `bash web/build-production.sh`、`node web/tests/DashboardNodeResources.component.test.mjs` 均 exit0（最终日志 `normal-build-final.log`、`focused-ui-final.log`）；正常 build 含 TS、Vite staging 与真实 Controller executable 编译。本人按以下实际命令以独立新 DB/key、当前 VM、正常嵌入 SPA/Chrome 亲跑，退出0：

```sh
/work/xui/.local/dashboard-node-resources/pm/venv/bin/python tools/verification/dashboard-node-resources.py \
  --input /work/xui/.local/dashboard-node-resources/pm/production-input.json \
  --out /work/xui/.local/dashboard-node-resources/pm/production \
  --db /work/xui/.local/dashboard-node-resources/pm/production/controller.db \
  --key /work/xui/.local/dashboard-node-resources/pm/secret.key \
  --profile /work/xui/.local/user-resources/node-test-vm-20261012.json \
  --binary web/xpanel-controller \
  --playwright-module /work/xui/.local/dashboard-node-resources/worker/browser/node_modules/playwright-core/index.mjs \
  --chrome /usr/bin/google-chrome
```

独立输入为 `Cedar saved resources 2061` / `Willow uncollected resources 2061` /20861/127.0.0.1:1，预先创建的新key由四次正常Controller启动原样消费。`production/`保留实际输入、SQLite原BLOB/原行/hash、38个标量→安全DTO核对、HTTP/DOM文本/PNG及正常启动退出日志。本人审了具体结果与截图，并用独立 SQL/静态 oracle 再核：

- 正常 `/` 同屏 Cedar 的 CPU/load/memory/root disk/Xray 及本卡展开的其余真实资源、Willow 未采集；summary unavailable 不遮卡。原值/单位、真实零、接收和读取时间可见，原管理与显式代理按钮保留。
- 真实 VM→原生产 polling→同库 observation 的 `received_at=2026-10-16T05:35:55.075884246Z`，原 BLOB SHA256 `3727f15d227d0aa011ff7dd5e720c937bc22cdf5a1348c24a3cb1ad7ff914ab8`。仅在新 DB 将本行 received_at 暂改为不可解析值，原真实 reader 返回安全500/INTERNAL_ERROR；Willow 与原管理/手动入口仍可见。恢复原时间，同页显式重读成功，raw始终未改。
- 仅新中心 Node metadata 指向局部不可达目标后，同DB/key的新正常Controller/新browser仍读原完整观察。`read_at` 从 `2026-10-16T05:35:56.764784316Z` 前进到 `2026-10-16T05:36:29.285548275Z`；真实原30秒刷新仅推进读取时间，整个 observation、received_at与BLOB保持。离线卡管理unavailable与历史资源分别可见，不呈现当前ready保证。
- 三次正常页面分别4/5/8个 API 请求全为GET；Task表为0、Willow无观察行。新路径没有 probe/保存/Draft初始化/F11/F12；原后台 polling 的真实SSH与持久化分列：首次原traffic提交后的eligibility失败不抹完整观察，离线阶段原SSH失败照实保留，不冒称全系统零写/零SSH。

独立结果 `production/result.json`、`production-independent-audit.json`、`review-preflight.md` 与截图为证据入口。四个Controller正常退出、Chrome关闭，20861已重新bind核释放；VM Agent/Xray仍active，xnode/Agent二进制hash与亲跑前相同。仅本题新中心 inventory 为准备数据，不作为 onboarding/Bootstrap/Push/代理矩阵验收；64位极值/空listeners与迟到完整行为由公共UI证明。没有扩大后端或要求重跑旧accepted能力。

同产品PR原位同步PM16 README/WEB/PLAN、PM09 provider-consumer、STATUS/ARCHITECTURE/DELIVERY_STAGES、API与精确catalog三行/一条新edge；同名CSV/MD和caller/callee同步、永久owner/points及其它字段不变，STATUS保全段字节一致。资源/流量history、配额/客户端数聚合和richTask归原owner后继，无本片未完成债。独立产品判断通过；精确产品合并、Issue与唯一Worker验收/归档/Git资源终态只取原Issue2061/消息箱，不预写后续操作成功。
