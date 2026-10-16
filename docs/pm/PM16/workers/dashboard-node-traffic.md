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

待唯一正式 Worker 实际实施后原位填写；不预写成功。

## PM 独立验收与交付

待固定成果和独立亲验后原位填写；产品合并、Worker/本题资源收口的精确结果只取原 Issue/消息箱。
