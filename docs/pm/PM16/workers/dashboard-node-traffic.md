# Dashboard 每 Node 最近计量与中心 A 配额 — #2063

## 目标、责任与用户要求

合同 v1；唯一结果是正常 Dashboard 全部现有 Node 卡片显示中心最近保存的 traffic 观察与中心当前保存的 A quota/mode，可展开同份观察的 inbound/outbound/client 原行，时间、精确整数、零/未知/失败真实可辨。复用原 provider 与 30 秒纯 GET，保原管理健康、代理选择/手动检查及 system/Xray。无获准未完成债。

Integrating `PM16-2063` 直属 `SUPERVISOR`；[Issue #2063](https://github.com/wcyws/xui/issues/2063)，领域 [#5](https://github.com/wcyws/xui/issues/5)，上级 [#1403](https://github.com/wcyws/xui/issues/1403#issuecomment-6209152474)。唯一能力授权 `/work/xui/.local/supervisor-dashboard-traffic-20261016/assignment.md` 已完整读取，本文件为唯一 Worker 合同。PM09 保来源 owner，PM10 保策略/计量 owner，PM02 保详情 owner，PM16 保 Web owner。

本 Role 用户要求与提醒：最短路径、不造 fake/no-op/无需求机制，不自行改变关键业务；直接读完整适用 spec、实际 provider 与固定 Reference，摘要不替代正文。两层 A/B 与历史/当前执行分开，Node client 贡献不冒中心 B 或人数；不能用历史 cycle 和当前 quota 算余额/百分比/当前允许状态。小步提交并随结果交可运行材料；checkpoint 不等审批。业务删除与边界冲突给 PM 具体反证，按原链处理，仅停冲突部分。来源为原指派、USER_REQUIREMENTS、PRODUCT、DELIVERY。

PM assigned `/work/xui/.worktrees/pm16-dashboard-node-traffic-2063`，唯一产品分支 `codex/pm16-dashboard-node-traffic`，基线 `9db66b977a0d0cd7b9d633fca38fbdd7af01e49a`。Worker assigned `/work/xui/.worktrees/worker-pm16-dashboard-node-traffic-2063`，detached 从含本合同的冻结提交启动，返回提交由 PM 集成；不另建 Issue/分支/PR。本人消息箱 `WORKER-PM16-2063`，直接上级 `PM16-2063`；统一 `/work/xui/tools/role-mailbox/role-mailbox`。

PM `gpt-6.1-sol/max`、Worker 默认 `gpt-6.1-sol/high`、never/full，root 自有 HOME/CODEX_HOME/认证：已有稳定 DTO 上的有界 consumer，用默认配置，不用辅助 agent。创建结果、thread/turn/config/独立列表、启动与实际交付记录在本题 `.local`、Issue/消息箱，不预写成功。已 accepted、独立文档 Supervisor、#2056 树及指定 ref/bundle/历史资源保持。

## 启动、完整适用 spec 与直接来源

唯一启动 `docs/README.md` → USER_REQUIREMENTS → DELIVERY 完整启动范围 → 本文件；WORKFLOW 首次连接、回执/报告，管理/创建/收口按对应完整章节；GITHUB 按动作全文。首次核实际 assigned/detached/HEAD、自有环境及 model/effort/never/full 后 report status；首次真实集成 checkpoint；完整任务 delivered 后简短 final。范围内普通实现/环境选择自主继续，冲突沿 Worker→PM→SUPERVISOR。

必须完整读本题适用正文，不通读无关旧任务或已 accepted 运行流水：

- PRODUCT：产品定义、Controller 运行与交付、中心保存与节点应用、两层流量与限制、流量计数清零、Node usage 计量模式、Dashboard persisted Snapshot readiness、不可违反边界；ARCHITECTURE：总体/runtime、垂直领域、依赖方向。STATUS 当前协调、相关已有能力/主链缺口和协作与保全。
- catalog README；C29-F01/C28-F02/C02-F10/C03-F04/C01-F36/C23-F01 的完整 CSV/MD 合同及实际直接 edges；先核同名字段同文后读一次。C23-F04 只核自动刷新禁用原因。C02-F01 的 traffic-policy 附属 HTTP 映射不是 Web 直调 service。
- PM16 README 本题、当前领域合同及 Dashboard 段，WEB API boundary/Node saved details；`workers/dashboard-node-resources.md` 完整当前行为及最小材料部分，复用其未改 consumer/生产证明边界。
- PM09 `workers/node-latest-details.md` 的持久化与生产阶段、详情 API 与安全投影、正常 Nodes consumer；PM10 `workers/explicit-policy-entry.md` 的 A-only、同 owner/来源/计量模式、最小 HTTP/三态/网页合同。旧文 reset_policy 未实现说法由 `workers/node-a-auto-cycle.md` 的显式输入/有限规则、独立安全观察及实际接缝覆盖，本题只读当前设置。
- 实读 `web/src/api/{ApiClient,types,restApiClient}.ts` 对应接口/DTO/lossless validator、`web/src/pages/DashboardPage.tsx`、`features/dashboard/NodeResources.tsx`、`features/nodes/NodeDetails.tsx`；后端 `internal/controller/nodes/get.go`、`telemetry/observation_view.go`、`store/snapshots/observation.go`、`traffic/policy_service.go`、`httpapi/traffic/policy.go`、`app/controller.go` 的真实注入。补足本题必要直接依赖，不以没读当缺合同。

真实链：原 `NodeResources.getNodeDetail(id)` → bodyless/no-store C02-F10 → C03-F04 → C01-F36/GetObservation → 原安全持久投影。`getNodeQuota(id)` → GET `/api/v1/nodes/{id}/traffic-policy` → C02-F01 附属 handler → C23-F01 附属 `PolicyService.GetNodePolicy` → 同库 Node/A row；getter 不同步或 SSH。C23-F04/GetNodeTraffic 会 Run `xnode snapshot --json`，不能在本题调用。

## 冻结行为与输入输出

1. 每个原 health card 复用已取得的同份 SavedNodeDetail，不为 traffic 再请求同 Node 详情或另建采集/缓存链；另独立调用原 getNodeQuota。组件布局归 Worker，允许局部接线，不建通用状态框架/新 DTO/endpoint。
2. traffic 段显示原 `node_id/source/duration_ns/error`。成功 Node 行显示 `inbound_total/outbound_total/cycle_usage/updated_at`，分别标累计 inbound/outbound、本地 A cycle 和行时间。cycle 为原持久值，不由 lifetime 重算、不按当前 mode 追溯改口径、不把网卡累计当代理计量。
3. 本卡展开三个 scope，保持原数组顺序及全部历史贡献，不按当前 Binding 过滤；每行可读显示原 `scope_id/uplink_total/downlink_total/cycle_usage/updated_at`，方向 lifetime、本地 cycle 与 B 单位清晰。`clients` 是 Node 贡献，不能当中心 B、在线人数或当前绑定数。成功空数组、null 未取得、缺 Node counter、失败段分开，未知不得填 0。
4. quota 区明确“中心当前保存的 A 设置”，原 `quota_bytes` 精确十进制 B 和三种 `node_usage_mode` 可读且保 wire 名；0 是 0，非无限。reset_policy 可不展示；若展示只表中心设置，不冒 Node 已收到/将执行。本题不新增周期管理 UI。
5. 原 `received_at` 为中心最近收到观察、`read_at` 为这次中心读完成，各 traffic 行保原 `updated_at`，不改时间精度/混成统一采样时刻。显示历史观察，不推现在在线/ready/applied/enforced。quota GET 无观察时钟；不能伪造策略生效时间。历史 cycle 与中心当前设置可能非同策略/同一时点，**不计算余额、使用百分比、当前允许使用或执行状态**。
6. 详情和 quota 各自 loading/error/缺失与手动恢复，互不遮挡原资源或管理/代理操作。无观察 HTTP200/null 与读错分开；无策略404单独标未配置（仍保原安全错误信息/目标）；网络/SQL/invalid response 不伪为未配置，不自动创建默认。使用原 ApiError code/requestId。
7. 复用原 30 秒 refreshKey 和现手动重读方式，不加新 timer/频率。API 来源（含 ABA）、Node/删除、显式与定时刷新及卸载拒绝迟到，不把旧来源显示为新来源，不整页 remount。保原输入、选择和 Task 关联。只需局部复用现 generation/cleanup 机制。
8. 新增读路径只有上述 GET，无 SSH/POST/PATCH/Task/采集/同步/写库。原后台 30 秒 polling、10 分钟逐连接检查和用户显式操作保持，证明中分列其实际行为，不声称全进程零 SSH/零写。保 Nodes 详情/A 编辑和 #2060/#2062，不删业务或放宽输入。

不做 C28-F03 时间范围 history/图表、全局 B 聚合/当前全局施限、客户端或在线数、rich Task、全部 Dashboard；后继仍原 PM09/PM10/PM16 owner。本片无债，不重验已交 Apply/代理/限额全矩阵。

## Reference 实读与取舍

PM 核 `/work/xui/reference_projects/remnawave__backend` 固定 `b22970cc88481a7e278b5767721672a18f8b2ada`，实读 `src/modules/nodes/nodes.service.ts#getAllNodes` 与完整 `models/node.response.model.ts`。其列表投影中心节点 trafficLimitBytes/trafficUsedBytes，并独立组合 hotcache。采用每 Node 内呈现实际用量和设置；不采用 Number(bigint)、缺失填零、Redis/回连、onlineUsers 或商业倍率，不复制源码。Reference 不改变 XUI A/B/计量含义。Worker 自己实读固定源码并在实施段记采用/拒绝；只用局部 `git -c safe.directory=...`，不改共享 checkout/全局 Git 配置。

## 精确 allowlist 与文档单写者

Worker 只可改：

- `web/src/pages/DashboardPage.tsx`、`web/src/features/dashboard/NodeResources.tsx`、新 `web/src/features/dashboard/NodeTrafficQuota.tsx`。
- `web/src/pages/DashboardPage.test.tsx`、`web/tests/DashboardNodeResources.component.test.mjs`、新 `web/tests/DashboardNodeTrafficQuota.component.test.mjs`。
- 新 `tools/verification/dashboard-node-traffic.py`。自包含或只读 import/reuse 旧 resource/normal build/Chrome 材料；如需 browser JS 可由此脚本写进本次 out，不新增产品 companion。接受外部 input/new DB/key/port/out，保凭据在受限文件，不提交。
- 本文件“Worker 实施、材料与结果”小节，冻结正文由 PM 单写。

运行目录 Worker `/work/xui/.local/dashboard-node-traffic/worker/`，PM 独占 `/work/xui/.local/dashboard-node-traffic/pm/`。后端、API/DTO、schema/migrations、依赖包、其它页面与旧保全树禁止改；确需越界带代码反证报 PM。

PM 同一产品 PR 单写：本合同冻结/独立验收、PM16 README/WEB；PM09/PM10 README 仅本 reader/consumer 交接；STATUS/ARCHITECTURE/DELIVERY_STAGES 仅新增能力/剩余边界；FUNCTION_CONTRACTS 与 active_function_ownership 只 C29-F01/C28-F02 的责任/调用/状态/验证/路径/任务引用、C23-F01 与 C02-F01 实际新增 consumer 导航；active_call_edges 仅真实直接边两端；API_COMMANDS 仅原 Node detail/traffic-policy GET 消费者说明。原 C29-F01→C02-F10 已有，quota 应沿现 HTTP 附属映射 C29-F01→C02-F01→C23-F01，不造 Web→service 直调边/新 ID，不改永久 owner/points，不另开全局文档 PR。

## 随交材料、PM 独立输入与最小证明

Worker 随结果交可复跑正常 `bash web/build-production.sh` embedded Controller/SPA/Chrome 入口，使用现用户 VM 的真实 xnode/Agent/Xray，经默认 production polling 写新中心原 BLOB；不 seed observation、不 mock HTTP/采集冒来源。先读 `docs/archive/2026-10-12_USER_NODE_TEST_VM.md`，profile 只在程序内消费。复用 VM 身份时，仅新 DB 的中心 inventory 用 VM 实际 NodeID 作明确 fixture（HTTP Create 是 opaque 新 ID，原安全观察必须目标匹配）；新 credential 可正常 HTTP 创建。中心 quota fixture 可在新 DB 明确准备，不用会同步 SSH 的 PATCH 造只读证明，不能代替真实观察。原 VM、旧 DB/key/证据不动；若 VM 不满足，报告实际反证与最小所需，不自行重建。

PM 派工前固定独立 input `/work/xui/.local/dashboard-node-traffic/pm/production-input.json`：`Pine saved traffic 2063`、`Birch no observation or policy 2063`，port `20863`，不可达目标 `127.0.0.1:1`，中心 quota `9007199254741877`、mode `outbound_only`。另以本题新 DB 的真实中心设置 0 验证原 0 语义再恢复。当前只读 VM preflight 的 Node `ebb3a70325ed19a755a3c38939560ca9`，有正 traffic 四 scope；独立原件/oracle 在 PM 目录。静态输入先定，动态计量与本次原 SQLite BLOB/安全 DTO 逐项核，不按输出反填期望；PM 不用 Worker DB/key，亲跑前新建独立持久 key。

最小充分证据：

1. 公共 UI 证明四 scope 的原顺序/值/时间/B、大整数和真实 0、null/空/段 error、无观察/无策略及读取失败恢复。quota/详情彼此独立且保原资源/管理控件；source ABA/Node/刷新/卸载的迟到隔离及读无 mutation。只证明本结果，不加私有 helper/call-count 测试或穷举。
2. 正常 embedded SPA 同屏真实有流量 Node 与缺观察/策略 Node；保存实际 GET、SQLite 原 row/BLOB/hash、具体可见字段与截图，核 source、Node、行时间、received/read 与 lossless quota 原整数。设置来源标 fixture，真实观察仍必须来自默认 polling。
3. 最少一个真实观察读取失败、一个独立 quota 读取失败及恢复，保另一成功区域/其它 Node/管理操作。可复用原 received_at 解码错和 SQLite policy table 读失败方法，真实原件恢复，不改观察 raw 或业务 provider。完整段/字段矩阵用公共 UI 即可。
4. 停本题中心后同 DB/key 新进程/新 browser，Node 不可达时仍显示原观察/received_at，新 read_at 前进；亲等原实际 30 秒 GET，确认刷新不新增动作。可只改新中心 metadata 指向不可达目标，原后台 SSH/写行为分列，不重做网络/应用矩阵。
5. 聚焦相关 UI、TypeScript/正常 production build，diff 只含 allowlist。PM 独立审 spec/diff/provider/材料输入断言，以以上独立输入、新 DB/key 亲跑关键链，证据充分即合并、文档/Worker close/Git 与本题必要资源收口，不停在准备/PR Ready。

最终必要 source/input/result 保一次外置入口，Controller/browser 正常退出及本题端口释放；不复制完整项目/ignored/Gitadmin/历史包。不动 #2056 树、共享根、指定 refs/bundles 或 accepted Role。产品验收合并由 PM 完成，Supervisor 不代终验。

## Worker 实施、材料与结果

唯一 Worker 首次核验：root 自有 `/root` HOME、`/root/.codex` CODEX_HOME/认证与 gh wcyws；assigned clean detached `36f98b9aa033b7a9eafd6e0f9bcc5e775ddc67db`。原 thread `01a14350-fb59-7180-898f-5d0fc79ae327` live 为 `gpt-6.1-sol/high`，本 turn never/full。首次 status 已报，首次正常真实集成 checkpoint 为消息 1480；未另建分支/Issue/PR或辅助 agent。产品提交 `7edb3760`，固定材料提交 `0b3e56f6b8080d1130c423f0e34d319ad723a33d`；本节为 Worker 实施记录，产品验收/合并由 PM 独立完成。

实际实现仅新增 `NodeTrafficQuota`，由 `NodeResources` 把同份已取得的 detail/error 传入，不重复详情 GET。Node 原累计、本地 A cycle 和逐行时间直接显示；三个 scope 可展开，保原数组/全部历史贡献和精确十进制 B。段失败不消费默认值，null、成功空集合、缺 Node counter 和读取失败分开。中心 A 使用原 getNodeQuota 独立加载/重读，三种 mode 保 wire 名，真实 0 非无限；404 保原安全错误/code/request_id/目标，SQL/network/invalid 不伪为未配置。中心当前设置与历史观察分列，不计算余额/百分比/当前允许或执行。两条读侧沿原 refreshKey 与局部 generation/cleanup，手动恢复各自独立；未改变原 system/Xray、管理/选择/代理 Task、30 秒或后端/DTO/采集行为。

本人直接实读固定 Remnawave backend `b22970cc88481a7e278b5767721672a18f8b2ada` 的 `nodes.service.ts#getAllNodes` 和完整 `models/node.response.model.ts`：采用每 Node 中心对象与实际观察/设置并列；拒绝 `Number(bigint)`、缺失填零、hotcache/Redis/回连、onlineUsers 和商业倍率，不复制源码。六条指定 Function 的 CSV/MD 同名行为合同已逐字段核同文，直接边与真实 details/policy getter/投影/存储/production 注入已实读；机械核对在 Worker `catalog-check.json`。Reference 不改变 XUI A/B 与历史/当前执行含义。

可复跑入口为 `tools/verification/dashboard-node-traffic.py`，仅只读 import 原 resource 入口的 HTTP/save 两个小函数，browser JS 由本入口写入本次 out。需 Python paramiko、Node playwright-core、Chrome；外部 input 明确 `alias/uncollected_alias/http_port/unreachable_host/unreachable_port/quota_bytes/node_usage_mode`，quota 可用精确十进制字符串。DB/out 必须新路径；key 可为调用者预先创建的 owner-only 持久文件，缺失时生成一次并原样重用。profile 只在程序内消费，不输出秘密。正常嵌入 SPA 的实际命令：

```sh
CGO_ENABLED=0 bash web/build-production.sh
/work/xui/.local/dashboard-node-traffic/worker/venv/bin/python tools/verification/dashboard-node-traffic.py \
  --input /work/xui/.local/dashboard-node-traffic/worker/input.json \
  --out /work/xui/.local/dashboard-node-traffic/worker/run2 \
  --db /work/xui/.local/dashboard-node-traffic/worker/run2/controller.db \
  --key /work/xui/.local/dashboard-node-traffic/worker/run2/controller.key \
  --profile /work/xui/.local/user-resources/node-test-vm-20261012.json \
  --binary web/xpanel-controller \
  --playwright-module /work/xui/.local/dashboard-node-traffic/worker/browser/node_modules/playwright-core/index.mjs \
  --chrome /usr/bin/google-chrome
```

以上为已执行参数；重跑须换新 out/DB/key，PM 使用自己独立输入与目录。Worker 输入 `Maple saved traffic 2063` / `Swift no observation or policy 2063`、19263、127.0.0.1:1、`9007199254741879` / `max_in_out`，与 PM 冻结输入分离。仅新中心 inventory 的身份关联和中心 A 为明确 fixture，凭据经正常 HTTP 创建；观察不 seed，原用户 VM/身份/旧 DB-key未改。`run2` 完整退出 0，实际证据：

- `polling-saved-row.json` / `polling-saved-raw.json` / `stored-source-checks.json`：真实 VM → 原默认 polling → 新库原 BLOB；Node `ebb3a70325ed19a755a3c38939560ca9`，received_at `2026-10-16T06:13:43.234490798Z`，SHA256 `7e21617c104d8115658a7872b9b97e5b46a8d3d24a7b2ad9ee62e34b7772859b`。28 个原 traffic 标量逐项对照安全 DTO，含 Node、两 inbound、一 outbound、一 client 的原顺序/值/时间；实际 Node lifetime inbound `121373 B`、outbound `120710 B`、本地 A cycle `242083 B`，不以当前中心 max mode 追溯重算。
- `browser-live-*`、`central-a-get.json`：正常 `/` 同页两 Node，原 system/Xray 和管理/手动控件保持。DOM 逐字段核四 scope、原 B/行时间/接收及读取时间、精确 quota；另一 Node 无观察/策略。已查看实际截图。页面 6 请求全 GET。
- `detail-failure-http.json` / `browser-detail-failure-*`：仅新库 received_at 临时置为不可解析时间，真实 reader HTTP500；quota/另一 Node/管理控件保持，同页显式流量重读恢复。`quota-failure-http.json` / `browser-quota-failure-*`：仅本题库 policy table 临时改名，真实 SQL 读错 HTTP500/INTERNAL_ERROR，未冒未配置；traffic/system/另一 Node 管理保持，恢复原表后同页 GET 恢复。`zero-quota-http.json` / `browser-zero.*` 证明中心行实际改为 0 后原 GET/DOM 为 `0 B`，再恢复原大整数；全程不以 PATCH policy 同步 SSH造只读证明。两模式页面分别 7/10 请求全 GET，raw 未改，原时间/表/值均恢复。
- `offline-get.json` / `reopened-get.json` / `browser-reopen-*` / `result.json`：仅新中心 Node metadata PATCH 到不可达目标，停中心后同 DB/key 新进程/新 browser。原 observation/received_at/BLOB 保持，read_at 从 `2026-10-16T06:13:45.07954936Z` 到 `2026-10-16T06:14:19.641454264Z`。亲等原实际 30 秒刷新，仍仅推进读时刻；12 页面请求全 GET，Task 表为 0，未采集 Node 仍无 observation/policy 行。四次 Controller 退出均 0、浏览器关闭、19263 可重新 bind，必要 DB/key/输入/原件只保 Worker run2 入口。

真实后台行为单独保在 `controller-*.log`：原 polling 进行 SSH/健康与 traffic 持久化；新中心无 VM 历史 Client，首次 contribution commit 后资格同步报错，但完整观察独立 `saved=true`。不可达阶段原后台 SSH 连接失败。新 UI 路径只 GET，无 `getNodeTraffic`/采集/同步/Task，不冒称全进程零写/零 SSH。未重验 Bootstrap/Push/代理/全限额矩阵，history/全局 B/人数/当前执行仍为冻结范围外。

验证日志只在 Worker `logs/`：`traffic-component-final.log`、`resources-component-3.log`、`typecheck.log`、`normal-build.log` 和 `production-run2.log` 均成功，`git diff --check` 通过。公共 UI 覆盖大整数/三 mode/真实零/null/空/段错、独立 loading/error/恢复、source 与 Node ABA/显式及定时刷新/卸载迟到；原全部卡、选择/Cancel/手动 Task 保持。初次资源测试需补已有 fixture 的 quota 方法及按详情 URL 找请求，未改变产品来适应测试。首轮 run1 全关键 UI/生产行为通过，但末尾无 SO_REUSEADDR 的端口检查遇 TCP TIME_WAIT，材料修正后完整 run2 通过；失败原件和日志原位保留。本片无已知未完成债，PM 仍须独立输入亲验、同 PR canonical/产品合并及 Worker 收口，本节不预报 accepted/merged。

## PM 独立验收与交付

PM 已独立对照原指派、完整适用 PRODUCT/ARCHITECTURE/catalog/来源合同，审完固定产品、公共 UI 证明和全部 284 行可运行材料的输入/断言/副作用。Worker `7edb3760`→PM `33294675`，`0b3e56f6`→`96008e50`，`b8632f9d`→`2394e5ec`；产品 runtime 字节与已审 Worker 相同。PM 仅移除新增测试内一个未使用的 error factory，未删业务。新组件 82 行，原 NodeResources 只增加 import/传递同份 detail 两行，原 provider/DTO/后端/投影/存储/装配及旧资源材料 hash 全部未变，无新采集或通用状态机制。

派工前固定 PM 独立输入 `/work/xui/.local/dashboard-node-traffic/pm/production-input.json`、只读 VM 原件/oracle 和新 owner-only 持久 key；没有复用 Worker DB/key 或按结果反填期望。PM 本人执行 `bash web/build-production.sh`（task-local npm/Go cache）、两个 Dashboard focused 入口均 exit0；正常构建包含 TS、Vite staging 和真实嵌入式 Controller 编译。最终 traffic 测试含独立 loading 补证及未使用 helper 清理，原 resources 入口还执行原 probe/选择/Cancel/Task 证明。资源 harness 并行时记录一次非致命 WebSocket 端口警告，全部断言和退出成功；未改产品适配测试。

本人用正常 binary、原 VM、自己的 Pine/Birch/20863、精确 `9007199254741877` / `outbound_only` 新中心输入亲跑以下命令，完整退出0：

```sh
/work/xui/.local/dashboard-node-traffic/pm/venv/bin/python tools/verification/dashboard-node-traffic.py \
  --input /work/xui/.local/dashboard-node-traffic/pm/production-input.json \
  --out /work/xui/.local/dashboard-node-traffic/pm/production \
  --db /work/xui/.local/dashboard-node-traffic/pm/production/controller.db \
  --key /work/xui/.local/dashboard-node-traffic/pm/secret.key \
  --profile /work/xui/.local/user-resources/node-test-vm-20261012.json \
  --binary web/xpanel-controller \
  --playwright-module /work/xui/.local/dashboard-node-traffic/worker/browser/node_modules/playwright-core/index.mjs \
  --chrome /usr/bin/google-chrome
```

随后本人独立 SQL/HTTP/DOM 对照与实际截图检查，不只采用脚本 PASS：

- 新库 Node `ebb3a70325ed19a755a3c38939560ca9` 的实际 BLOB SHA256 `e029b17663d51c88fcef8550c7eaccf6fb44b2cee3d12aca2189e1fc062a7647`，received_at `2026-10-16T06:18:32.88356514Z`。Node 累计 inbound `121373 B`、outbound `120710 B`、原本地 A cycle `242083 B`，两 inbound/一 outbound/一 client 的原顺序、scope_id、方向 lifetime、本地 cycle/逐行时间全部与同份安全 DTO/页面一致；不以当前 outbound_only 重算旧 cycle。
- 正常 `/` 两 Node 同屏，Pine 的四 scope、原 system/Xray/管理与原操作可见；Birch 的未采集与无中心策略404分别保真实含义。中心 A 原 HTTP 数字 token、SQLite int64 和 DOM 均为精确 `9007199254741877 B`，未经过 Number 舍入；Node client 行保历史贡献，不冒中心 B 或人数。已看正常、SQL 失败及实际0截图，无余额或百分比计算。
- 仅本题库的 received_at 解码错与 policy 表临时改名分别产生原真实 HTTP500/INTERNAL_ERROR、request_id 且无成功 data；详情失败仍见 A，quota 失败仍见 traffic/system/管理，均在同页原按钮恢复。真实中心 A 置0后 GET/DOM 为 `0 B`、非无限，再恢复原大整数；原 raw/接收时间、表名和政策最终全部恢复。
- 同 DB/key 新 Controller/新 browser，Node 仅在新中心 metadata 指向不可达地址，原 observation/received_at/BLOB 全等；read_at 从 `2026-10-16T06:18:34.671428998Z` 前进到 `2026-10-16T06:19:09.232682569Z`。亲等原实际30秒 timer，两个 GET 读侧更新但历史观察不变。四次浏览器分别6/7/10/12个 API 请求全 bodyless GET，无 `/traffic`；选择/Cancel未写，Task表0，缺观察 Node 仍无观察/策略。
- 四个正常 Controller exit0、Chrome关闭、20863可重新bind；本人额外只读核 VM Agent/Xray仍 active，xnode/Agent二进制 hash 与本次运行前相同。只有新中心 inventory 身份关联/A 设置是明确 fixture；真实观察 exclusively 原 VM→默认生产 polling→同库 BLOB，未 seed/mutate VM、旧 DB-key 或以 fixture 代真实来源。

PM 实际输入/原件、`production/result.json`、`production-independent-audit.json`、`product-review.json`、build/focused/production 日志与截图均外置在本题 PM 目录。正常后台 polling 的 SSH/健康/入账写和新中心缺历史 Client 导致提交后的资格同步错误、离线目标 SSH 失败照实分列；页面 GET 不新增 mutation/SSH，不声称全进程零写/零 SSH。不重验已交 Bootstrap/Push/代理/全限额矩阵。

同产品 PR #2064 原位整理 PM16 README/WEB、PM09/PM10 reader-consumer 交接、STATUS/ARCHITECTURE/DELIVERY_STAGES 和既有 GET API 导航；catalog 实际只改获准四行字段、CSV/MD 同文与 C29-F01→C02-F01 一条 HTTP consumer 边，原详情边已有，未造 service 直调或改永久 owner/points。STATUS 保全段字节一致。完整相关正文/直接引用与实际 diff 已核，时间范围 history/图表、全局 B、人数、当前全局施限/rich Task 仍归原 owner 后继；本片无债。

PM 独立产品判断通过。产品合并、Worker acceptance/archive 和 Git/本题资源终态只取原 Issue/消息箱实际回执，不预报后续操作成功；PM 原 assigned 树在本人返回前保持，交直接上级按原职责收口。
